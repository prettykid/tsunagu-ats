package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
)

var (
	ErrNotMatchable = errors.New("candidate is not a target of this job")
	ErrStale        = errors.New("profile changed during matching")
	ErrApplied      = errors.New("already applied to this job")
	ErrInSelection  = errors.New("candidate is in selection")
	ErrConfirmed    = errors.New("candidate is already confirmed")
)

// SameName は、未確定の応募者と氏名が同じ、登録済みの人。
type SameName struct {
	CandidateID   int64   `json:"candidateId"`
	Name          string  `json:"name"`
	Current       Current `json:"current"`
	LastJobTitle  string  `json:"lastJobTitle"`
	LastDecidedOn string  `json:"lastDecidedOn"`
	LastReason    string  `json:"lastReason"`
}

// listSameName は、空白の有無を区別せずに氏名を比べる。
func (s *Store) listSameName(ctx context.Context, tenantID, candidateID int64) ([]SameName, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT c.id, c.name, `+currentColumns+`, j.title, COALESCE(DATE_FORMAT(l.decided_on, '%Y-%m-%d'), ''), l.reason
FROM candidates me
JOIN candidates c ON c.tenant_id = me.tenant_id AND c.id <> me.id
  AND REPLACE(REPLACE(c.name, ' ', ''), '　', '') = REPLACE(REPLACE(me.name, ' ', ''), '　', '')
JOIN applications l ON l.id = (SELECT MAX(p.id) FROM applications p WHERE p.tenant_id = c.tenant_id AND p.candidate_id = c.id)
JOIN jobs j ON j.id = l.job_id AND j.tenant_id = c.tenant_id
`+currentJoins+`
WHERE me.tenant_id = ? AND me.id = ? ORDER BY c.id`, tenantID, candidateID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []SameName{}
	for rows.Next() {
		var n SameName
		if err := rows.Scan(&n.CandidateID, &n.Name, &n.Current.Status, &n.Current.JobTitle, &n.LastJobTitle, &n.LastDecidedOn, &n.LastReason); err != nil {
			return nil, err
		}
		list = append(list, n)
	}
	return list, rows.Err()
}

// CheckAcceptable は、求人が新しい応募を受けられるかを確認する。
func (s *Store) CheckAcceptable(ctx context.Context, tenantID, jobID int64) error {
	return s.inTx(ctx, func(tx *sql.Tx) error { return lockAcceptable(ctx, tx, tenantID, jobID) })
}

func lockAcceptable(ctx context.Context, tx *sql.Tx, tenantID, jobID int64) error {
	if err := lockJob(ctx, tx, tenantID, jobID); err != nil {
		return err
	}
	var status string
	var active int
	if err := tx.QueryRowContext(ctx, `SELECT j.status,
  (SELECT COUNT(*) FROM applications a WHERE a.tenant_id = j.tenant_id AND a.job_id = j.id AND a.status IN `+activeStatuses+`)
FROM jobs j WHERE j.tenant_id = ? AND j.id = ?`, tenantID, jobID).Scan(&status, &active); err != nil {
		return err
	}
	if status != "open" {
		return ErrJobClosed
	}
	if active >= MaxActivePerJob {
		return ErrActiveLimit
	}
	return nil
}

// Register は、読み取った経歴を未確定の応募者として登録する。
func (s *Store) Register(ctx context.Context, tenantID, jobID int64, source string, p Profile) (int64, error) {
	var id int64
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		if err := lockAcceptable(ctx, tx, tenantID, jobID); err != nil {
			return err
		}
		var err error
		if id, err = insert(ctx, tx, `INSERT INTO candidates (tenant_id, name, summary) VALUES (?,?,?)`, tenantID, p.Name, p.Summary); err != nil {
			return err
		}
		if err := insertProfileItems(ctx, tx, tenantID, id, p); err != nil {
			return err
		}
		_, err = insert(ctx, tx, `INSERT INTO applications (tenant_id, candidate_id, job_id, status, source) VALUES (?,?,?,'screening',?)`,
			tenantID, id, jobID, source)
		return err
	})
	return id, err
}

// Merge は、未確定の応募者 fromID が登録済みの intoID と同じ人だった場合に、応募を1人の履歴にまとめる。
// 経歴は新しい職務経歴書の内容に置き換え、担当者がもう一度確定する。
func (s *Store) Merge(ctx context.Context, tenantID, fromID, intoID int64) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if err := lockCandidates(ctx, tx, tenantID); err != nil {
			return err
		}
		p, confirmed, err := loadProfile(ctx, tx, tenantID, fromID)
		if err != nil {
			return err
		}
		if _, _, err := loadProfile(ctx, tx, tenantID, intoID); err != nil {
			return err
		}
		if confirmed {
			return ErrConfirmed
		}
		var same, busy, applied bool
		if err := tx.QueryRowContext(ctx, `SELECT
  c.id <> me.id AND REPLACE(REPLACE(c.name, ' ', ''), '　', '') = REPLACE(REPLACE(me.name, ' ', ''), '　', ''),
  EXISTS (SELECT 1 FROM applications a WHERE a.tenant_id = c.tenant_id AND a.candidate_id = c.id AND (a.status = 'offer' OR a.status IN `+activeStatuses+`)),
  EXISTS (SELECT 1 FROM applications a JOIN applications b ON b.tenant_id = a.tenant_id AND b.job_id = a.job_id
    WHERE a.tenant_id = c.tenant_id AND a.candidate_id = c.id AND b.candidate_id = me.id)
FROM candidates c JOIN candidates me ON me.tenant_id = c.tenant_id AND me.id = ?
WHERE c.tenant_id = ? AND c.id = ?`, fromID, tenantID, intoID).Scan(&same, &busy, &applied); err != nil {
			return err
		}
		switch {
		case !same:
			return ErrNotFound
		case busy:
			return ErrInSelection
		case applied:
			return ErrApplied
		}
		if _, err := tx.ExecContext(ctx, `UPDATE candidates SET name = ?, summary = ?, confirmed_at = NULL WHERE tenant_id = ? AND id = ?`,
			p.Name, p.Summary, tenantID, intoID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE applications SET candidate_id = ? WHERE tenant_id = ? AND candidate_id = ?`, intoID, tenantID, fromID); err != nil {
			return err
		}
		for _, id := range []int64{fromID, intoID} {
			if err := clearProfileItems(ctx, tx, tenantID, id); err != nil {
				return err
			}
		}
		if err := insertProfileItems(ctx, tx, tenantID, intoID, p); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM candidates WHERE tenant_id = ? AND id = ?`, tenantID, fromID)
		return err
	})
}

// MatchTarget は、判定してよい組み合わせかを確認し、判定に使う経歴を返す。
// 対象は、この求人で選考中の人と、シミュレーターの対象になる人。
func (s *Store) MatchTarget(ctx context.Context, tenantID, jobID, candidateID int64) (Profile, error) {
	p, confirmed, err := loadProfile(ctx, s.db, tenantID, candidateID)
	if err != nil {
		return p, err
	}
	if !confirmed {
		return p, ErrNotConfirmed
	}
	var ok bool
	err = s.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM applications a WHERE a.tenant_id = c.tenant_id AND a.candidate_id = c.id
    AND a.job_id = ? AND (a.status = 'offer' OR a.status IN `+activeStatuses+`)) OR (`+eligible+`)
FROM candidates c WHERE c.tenant_id = ? AND c.id = ?`, jobID, jobID, tenantID, candidateID).Scan(&ok)
	if err == nil && !ok {
		err = ErrNotMatchable
	}
	return p, err
}

// SaveMatch は判定を保存する。判定中に経歴が変わっていた場合は保存しない。
func (s *Store) SaveMatch(ctx context.Context, tenantID, jobID, candidateID int64, used Profile, model, promptVersion string, items []MatchItem) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if err := lockCandidates(ctx, tx, tenantID); err != nil {
			return err
		}
		now, confirmed, err := loadProfile(ctx, tx, tenantID, candidateID)
		if err != nil {
			return err
		}
		if !confirmed || !sameContent(now, used) {
			return ErrStale
		}
		for _, q := range []string{
			`DELETE i FROM match_items i JOIN match_results m ON m.id = i.match_result_id WHERE m.tenant_id = ? AND m.job_id = ? AND m.candidate_id = ?`,
			`DELETE FROM match_results WHERE tenant_id = ? AND job_id = ? AND candidate_id = ?`,
		} {
			if _, err := tx.ExecContext(ctx, q, tenantID, jobID, candidateID); err != nil {
				return err
			}
		}
		id, err := insert(ctx, tx, `INSERT INTO match_results (tenant_id, candidate_id, job_id, model, prompt_version) VALUES (?,?,?,?,?)`,
			tenantID, candidateID, jobID, model, promptVersion)
		if err != nil {
			return err
		}
		for _, it := range items {
			if _, err := insert(ctx, tx, `INSERT INTO match_items (tenant_id, match_result_id, requirement_id, verdict, evidence) VALUES (?,?,?,?,?)`,
				tenantID, id, it.RequirementID, it.Verdict, it.Evidence); err != nil {
				return err
			}
		}
		return nil
	})
}

func sameContent(a, b Profile) bool {
	return a.Summary == b.Summary && slices.Equal(a.Experiences, b.Experiences) && sameSet(a.Skills, b.Skills)
}
