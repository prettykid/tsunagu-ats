package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/prettykid/tsunagu-ats/backend/internal/simulator"
)

// MaxActivePerJob は1求人あたりの選考中の応募者の上限。
const MaxActivePerJob = 3

var (
	ErrActiveLimit = errors.New("active application limit exceeded")
	ErrJobClosed   = errors.New("job is closed")
	ErrNotEligible = errors.New("candidate is not eligible")
)

// eligible は、候補者 c が求人（引数は jobID）の試算対象になる条件。
const eligible = `c.confirmed_at IS NOT NULL
  AND EXISTS (SELECT 1 FROM applications p WHERE p.tenant_id = c.tenant_id AND p.candidate_id = c.id AND p.status = 'pooled')
  AND NOT EXISTS (SELECT 1 FROM applications x WHERE x.tenant_id = c.tenant_id AND x.candidate_id = c.id
    AND (x.job_id = ? OR x.status = 'offer' OR x.status IN ` + activeStatuses + `))`

// PoolCandidates は求人の試算対象となる過去の応募者を、前回の選考結果と判定つきで返す。
func (s *Store) PoolCandidates(ctx context.Context, tenantID, jobID int64) ([]simulator.Candidate, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT c.id, c.name, j.title, COALESCE(DATE_FORMAT(l.decided_on, '%Y-%m-%d'), ''), l.reason,
  i.requirement_id, i.verdict, i.evidence
FROM candidates c
JOIN applications l ON l.id = (
  SELECT p.id FROM applications p WHERE p.tenant_id = c.tenant_id AND p.candidate_id = c.id AND p.status = 'pooled'
  ORDER BY p.decided_on DESC, p.id DESC LIMIT 1)
JOIN jobs j ON j.id = l.job_id AND j.tenant_id = c.tenant_id
LEFT JOIN match_results m ON m.tenant_id = c.tenant_id AND m.candidate_id = c.id AND m.job_id = ?
LEFT JOIN match_items i ON i.match_result_id = m.id
WHERE c.tenant_id = ? AND `+eligible+`
ORDER BY c.id, i.requirement_id`, jobID, tenantID, jobID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cs []simulator.Candidate
	for rows.Next() {
		c := simulator.Candidate{Items: []simulator.Item{}}
		var reqID sql.NullInt64
		var verdict, evidence sql.NullString
		if err := rows.Scan(&c.ID, &c.Name, &c.LastJobTitle, &c.LastDecidedOn, &c.LastReason, &reqID, &verdict, &evidence); err != nil {
			return nil, err
		}
		if n := len(cs); n == 0 || cs[n-1].ID != c.ID {
			cs = append(cs, c)
		}
		if reqID.Valid {
			last := &cs[len(cs)-1]
			last.Items = append(last.Items, simulator.Item{RequirementID: reqID.Int64, Verdict: verdict.String, Evidence: evidence.String})
		}
	}
	return cs, rows.Err()
}

// AddToSelection は過去の応募者を求人の書類選考に追加する。
func (s *Store) AddToSelection(ctx context.Context, tenantID, jobID, candidateID int64) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if err := lockJob(ctx, tx, tenantID, jobID); err != nil {
			return err
		}
		// 別の求人へ同時に追加されないよう、候補者もロックする。
		var id int64
		err := tx.QueryRowContext(ctx, `SELECT id FROM candidates WHERE tenant_id = ? AND id = ? FOR UPDATE`, tenantID, candidateID).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotEligible
		}
		if err != nil {
			return err
		}
		var status string
		var active int
		var ok bool
		if err := tx.QueryRowContext(ctx, `SELECT j.status,
  (SELECT COUNT(*) FROM applications a WHERE a.tenant_id = j.tenant_id AND a.job_id = j.id AND a.status IN `+activeStatuses+`),
  EXISTS (SELECT 1 FROM candidates c WHERE c.tenant_id = j.tenant_id AND c.id = ? AND `+eligible+`)
FROM jobs j WHERE j.tenant_id = ? AND j.id = ?`, candidateID, jobID, tenantID, jobID).Scan(&status, &active, &ok); err != nil {
			return err
		}
		switch {
		case status != "open":
			return ErrJobClosed
		case !ok:
			return ErrNotEligible
		case active >= MaxActivePerJob:
			return ErrActiveLimit
		}
		_, err = insert(ctx, tx, `INSERT INTO applications (tenant_id, candidate_id, job_id, status, source) VALUES (?,?,?,'screening','rediscovery')`,
			tenantID, candidateID, jobID)
		return err
	})
}
