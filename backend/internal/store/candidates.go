package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"time"

	"github.com/prettykid/tsunagu-ats/backend/internal/career"
)

// MaxTalentPool はタレントプールの人数の上限。
const MaxTalentPool = 20

var (
	ErrPoolLimit         = errors.New("talent pool limit exceeded")
	ErrInvalidTransition = errors.New("invalid status transition")
	ErrNotConfirmed      = errors.New("candidate is not confirmed")
)

// inPool は、候補者 c がタレントプールにいる条件。
const inPool = `c.confirmed_at IS NOT NULL
  AND EXISTS (SELECT 1 FROM applications p WHERE p.tenant_id = c.tenant_id AND p.candidate_id = c.id AND p.status = 'pooled')
  AND NOT EXISTS (SELECT 1 FROM applications x WHERE x.tenant_id = c.tenant_id AND x.candidate_id = c.id
    AND (x.status = 'offer' OR x.status IN ` + activeStatuses + `))`

// Current は、応募ごとの結果とは別に、その人が今どこにいるかを表す。
// Status は選考中か内定ならその選考状況、それ以外は pool または none（プール対象外）となる。
type Current struct {
	Status   string `json:"status"`
	JobTitle string `json:"jobTitle"` // 選考中か内定の求人
}

const currentColumns = `COALESCE(cur.status, IF(` + inPool + `, 'pool', 'none')), COALESCE(cj.title, '')`

const currentJoins = `LEFT JOIN applications cur ON cur.id = (
  SELECT MAX(u.id) FROM applications u WHERE u.tenant_id = c.tenant_id AND u.candidate_id = c.id
    AND (u.status = 'offer' OR u.status IN ` + activeStatuses + `))
LEFT JOIN jobs cj ON cj.id = cur.job_id AND cj.tenant_id = cur.tenant_id`

type Experience struct {
	Company     string `json:"company"`
	Role        string `json:"role"`
	StartYM     string `json:"startYm"`
	EndYM       string `json:"endYm"`
	Description string `json:"description"`
}

type Profile struct {
	Name        string       `json:"name"`
	Summary     string       `json:"summary"`
	Skills      []string     `json:"skills"`
	Experiences []Experience `json:"experiences"`
}

type MatchItem struct {
	RequirementID int64  `json:"requirementId"`
	Kind          string `json:"kind"`
	Text          string `json:"text"`
	Verdict       string `json:"verdict"`
	Evidence      string `json:"evidence"`
}

type Application struct {
	ID        int64  `json:"id"`
	JobID     int64  `json:"jobId"`
	JobTitle  string `json:"jobTitle"`
	Status    string `json:"status"`
	Source    string `json:"source"`
	Reason    string `json:"reason"`
	DecidedOn string `json:"decidedOn"`
	// Model は判定に使ったモデル。語句の一致は mock、サンプルデータは sample、判定がなければ空となる。
	Model string `json:"model"`
	// Items は判定がまだない場合に空となる。
	Items []MatchItem `json:"items"`
}

type CandidateDetail struct {
	ID int64 `json:"id"`
	Profile
	Confirmed    bool          `json:"confirmed"`
	Current      Current       `json:"current"`
	TotalMonths  int           `json:"totalMonths"`
	Applications []Application `json:"applications"`
	// SameNames は、未確定の場合だけ返す。同じ人かどうかは担当者が判断する。
	SameNames []SameName `json:"sameNames"`
}

// ApplicationRow は応募者一覧の1行。MustMet は判定がまだない場合に nil となる。
type ApplicationRow struct {
	ApplicationID int64  `json:"applicationId"`
	CandidateID   int64  `json:"candidateId"`
	Name          string `json:"name"`
	Confirmed     bool   `json:"confirmed"`
	JobTitle      string `json:"jobTitle"`
	Status        string `json:"status"`
	Source        string `json:"source"`
	MustMet       *int   `json:"mustMet"`
	MustTotal     int    `json:"mustTotal"`
}

// PoolMember はタレントプールまたはプール対象外の人。Last で始まる項目は最後に終了した応募を表す。
type PoolMember struct {
	CandidateID   int64  `json:"candidateId"`
	Name          string `json:"name"`
	LastJobTitle  string `json:"lastJobTitle"`
	LastDecidedOn string `json:"lastDecidedOn"`
	LastReason    string `json:"lastReason"`
}

// ListApplications は選考中と内定の応募を返す。選考が終了した応募は、求人または候補者の詳細で返す。
func (s *Store) ListApplications(ctx context.Context, tenantID int64) ([]ApplicationRow, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT a.id, c.id, c.name, c.confirmed_at IS NOT NULL, j.title, a.status, a.source,
  (SELECT SUM(r.kind = 'must' AND i.verdict = 'met') FROM match_results m
     JOIN match_items i ON i.match_result_id = m.id
     JOIN job_requirements r ON r.id = i.requirement_id
     WHERE m.tenant_id = a.tenant_id AND m.job_id = a.job_id AND m.candidate_id = a.candidate_id),
  (SELECT COUNT(*) FROM job_requirements r WHERE r.tenant_id = a.tenant_id AND r.job_id = a.job_id AND r.kind = 'must')
FROM applications a
JOIN candidates c ON c.id = a.candidate_id AND c.tenant_id = a.tenant_id
JOIN jobs j ON j.id = a.job_id AND j.tenant_id = a.tenant_id
WHERE a.tenant_id = ? AND (a.status = 'offer' OR a.status IN `+activeStatuses+`)
ORDER BY a.status = 'offer', a.id`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []ApplicationRow{}
	for rows.Next() {
		var a ApplicationRow
		if err := rows.Scan(&a.ApplicationID, &a.CandidateID, &a.Name, &a.Confirmed, &a.JobTitle,
			&a.Status, &a.Source, &a.MustMet, &a.MustTotal); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func (s *Store) GetCandidate(ctx context.Context, tenantID, candidateID int64) (CandidateDetail, error) {
	d := CandidateDetail{ID: candidateID, Applications: []Application{}, SameNames: []SameName{}}
	var err error
	if d.Profile, d.Confirmed, err = loadProfile(ctx, s.db, tenantID, candidateID); err != nil {
		return d, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT `+currentColumns+` FROM candidates c `+currentJoins+` WHERE c.tenant_id = ? AND c.id = ?`,
		tenantID, candidateID).Scan(&d.Current.Status, &d.Current.JobTitle); err != nil {
		return d, err
	}
	if !d.Confirmed {
		if d.SameNames, err = s.listSameName(ctx, tenantID, candidateID); err != nil {
			return d, err
		}
	}
	periods := make([]career.Period, len(d.Experiences))
	for i, e := range d.Experiences {
		periods[i] = career.Period{Start: e.StartYM, End: e.EndYM}
	}
	d.TotalMonths = career.TotalMonths(periods, time.Now())

	rows, err := s.db.QueryContext(ctx, `
SELECT a.id, a.job_id, j.title, a.status, a.source, a.reason,
  COALESCE(DATE_FORMAT(a.decided_on, '%Y-%m-%d'), ''), COALESCE(m.model, ''), r.id, r.kind, r.text, i.verdict, i.evidence
FROM applications a
JOIN jobs j ON j.id = a.job_id AND j.tenant_id = a.tenant_id
LEFT JOIN match_results m ON m.tenant_id = a.tenant_id AND m.candidate_id = a.candidate_id AND m.job_id = a.job_id
LEFT JOIN match_items i ON i.match_result_id = m.id
LEFT JOIN job_requirements r ON r.id = i.requirement_id
WHERE a.tenant_id = ? AND a.candidate_id = ?
ORDER BY a.id DESC, r.sort_order`, tenantID, candidateID)
	if err != nil {
		return d, err
	}
	defer rows.Close()
	for rows.Next() {
		a := Application{Items: []MatchItem{}}
		var reqID sql.NullInt64
		var kind, text, verdict, evidence sql.NullString
		if err := rows.Scan(&a.ID, &a.JobID, &a.JobTitle, &a.Status, &a.Source, &a.Reason, &a.DecidedOn, &a.Model,
			&reqID, &kind, &text, &verdict, &evidence); err != nil {
			return d, err
		}
		if n := len(d.Applications); n == 0 || d.Applications[n-1].ID != a.ID {
			d.Applications = append(d.Applications, a)
		}
		if reqID.Valid {
			last := &d.Applications[len(d.Applications)-1]
			last.Items = append(last.Items, MatchItem{reqID.Int64, kind.String, text.String, verdict.String, evidence.String})
		}
	}
	return d, rows.Err()
}

// ConfirmCandidate は経歴を保存し、確定済みにする。
// 経歴の内容が変わった場合、古い内容に基づく判定をすべて破棄する。
func (s *Store) ConfirmCandidate(ctx context.Context, tenantID, candidateID int64, p Profile) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if err := lockCandidates(ctx, tx, tenantID); err != nil {
			return err
		}
		old, _, err := loadProfile(ctx, tx, tenantID, candidateID)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE candidates SET name = ?, summary = ?, confirmed_at = COALESCE(confirmed_at, UTC_TIMESTAMP())
 WHERE tenant_id = ? AND id = ?`, p.Name, p.Summary, tenantID, candidateID); err != nil {
			return err
		}
		if sameContent(old, p) {
			return nil
		}
		if err := clearProfileItems(ctx, tx, tenantID, candidateID); err != nil {
			return err
		}
		return insertProfileItems(ctx, tx, tenantID, candidateID, p)
	})
}

// ChangeStatus は選考状況を変更し、対象の候補者IDを返す。
func (s *Store) ChangeStatus(ctx context.Context, tenantID, applicationID int64, status, reason string) (int64, error) {
	var candidateID int64
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		if err := lockCandidates(ctx, tx, tenantID); err != nil {
			return err
		}
		var current string
		var confirmed bool
		err := tx.QueryRowContext(ctx, `SELECT a.candidate_id, a.status, c.confirmed_at IS NOT NULL
 FROM applications a JOIN candidates c ON c.id = a.candidate_id AND c.tenant_id = a.tenant_id
 WHERE a.tenant_id = ? AND a.id = ? FOR UPDATE`, tenantID, applicationID).Scan(&candidateID, &current, &confirmed)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if !confirmed {
			return ErrNotConfirmed
		}
		if !slices.Contains(transitions[current], status) {
			return ErrInvalidTransition
		}
		var decided any
		if status == "offer" || status == "pooled" || status == "rejected" {
			decided = today()
		}
		if _, err := tx.ExecContext(ctx, `UPDATE applications SET status = ?, reason = ?, decided_on = ? WHERE tenant_id = ? AND id = ?`,
			status, reason, decided, tenantID, applicationID); err != nil {
			return err
		}
		switch status {
		case "pooled":
			return checkPoolLimit(ctx, tx, tenantID)
		case "rejected":
			_, err := removeFromPool(ctx, tx, tenantID, candidateID)
			return err
		}
		return nil
	})
	return candidateID, err
}

// transitions は現在の状況から変更できる先を表す。
var transitions = map[string][]string{
	"screening":       {"first_interview", "pooled", "rejected"},
	"first_interview": {"final_interview", "pooled", "rejected"},
	"final_interview": {"offer", "pooled", "rejected"},
	"offer":           {"pooled", "rejected"}, // 内定辞退など
}

func (s *Store) ListPool(ctx context.Context, tenantID int64) ([]PoolMember, error) {
	return s.listMembers(ctx, tenantID, `('pooled')`, inPool)
}

// ListExcluded は、選考中でも内定でもなく、タレントプールにもいない人を返す。
func (s *Store) ListExcluded(ctx context.Context, tenantID int64) ([]PoolMember, error) {
	return s.listMembers(ctx, tenantID, `('pooled','rejected')`, `NOT (`+inPool+`)
  AND NOT EXISTS (SELECT 1 FROM applications y WHERE y.tenant_id = c.tenant_id AND y.candidate_id = c.id
    AND (y.status = 'offer' OR y.status IN `+activeStatuses+`))`)
}

func (s *Store) listMembers(ctx context.Context, tenantID int64, lastStatuses, where string) ([]PoolMember, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT c.id, c.name, j.title, COALESCE(DATE_FORMAT(l.decided_on, '%Y-%m-%d'), ''), l.reason
FROM candidates c
JOIN applications l ON l.id = (
  SELECT p.id FROM applications p WHERE p.tenant_id = c.tenant_id AND p.candidate_id = c.id AND p.status IN `+lastStatuses+`
  ORDER BY p.decided_on DESC, p.id DESC LIMIT 1)
JOIN jobs j ON j.id = l.job_id AND j.tenant_id = c.tenant_id
WHERE c.tenant_id = ? AND `+where+`
ORDER BY l.decided_on DESC, c.id`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []PoolMember{}
	for rows.Next() {
		var m PoolMember
		if err := rows.Scan(&m.CandidateID, &m.Name, &m.LastJobTitle, &m.LastDecidedOn, &m.LastReason); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

// RemoveFromPool は候補者を以後の試算から外す。応募履歴は残す。
func (s *Store) RemoveFromPool(ctx context.Context, tenantID, candidateID int64) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if err := lockCandidates(ctx, tx, tenantID); err != nil {
			return err
		}
		n, err := removeFromPool(ctx, tx, tenantID, candidateID)
		if err == nil && n == 0 {
			return ErrNotFound
		}
		return err
	})
}

func removeFromPool(ctx context.Context, tx *sql.Tx, tenantID, candidateID int64) (int64, error) {
	res, err := tx.ExecContext(ctx, `UPDATE applications SET status = 'rejected' WHERE tenant_id = ? AND candidate_id = ? AND status = 'pooled'`,
		tenantID, candidateID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// checkPoolLimit は変更後のプールの人数を確認する。先に lockCandidates を呼ぶこと。
func checkPoolLimit(ctx context.Context, tx *sql.Tx, tenantID int64) error {
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM candidates c WHERE c.tenant_id = ? AND `+inPool, tenantID).Scan(&n); err != nil {
		return err
	}
	if n > MaxTalentPool {
		return ErrPoolLimit
	}
	return nil
}

// lockCandidates はテナントの候補者をすべてロックする。
// プールの人数の確認と変更を、同時に行われても矛盾しないようにするため。人数の上限が小さいことを前提とする。
func lockCandidates(ctx context.Context, tx *sql.Tx, tenantID int64) error {
	rows, err := tx.QueryContext(ctx, `SELECT id FROM candidates WHERE tenant_id = ? FOR UPDATE`, tenantID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
	}
	return rows.Err()
}

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func loadProfile(ctx context.Context, q queryer, tenantID, candidateID int64) (Profile, bool, error) {
	p := Profile{Skills: []string{}, Experiences: []Experience{}}
	var confirmed bool
	err := q.QueryRowContext(ctx, `SELECT name, summary, confirmed_at IS NOT NULL FROM candidates WHERE tenant_id = ? AND id = ?`,
		tenantID, candidateID).Scan(&p.Name, &p.Summary, &confirmed)
	if errors.Is(err, sql.ErrNoRows) {
		return p, false, ErrNotFound
	}
	if err != nil {
		return p, false, err
	}
	rows, err := q.QueryContext(ctx, `SELECT company, role, COALESCE(start_ym, ''), COALESCE(end_ym, ''), description
 FROM candidate_experiences WHERE tenant_id = ? AND candidate_id = ? ORDER BY sort_order`, tenantID, candidateID)
	if err != nil {
		return p, false, err
	}
	defer rows.Close()
	for rows.Next() {
		var e Experience
		if err := rows.Scan(&e.Company, &e.Role, &e.StartYM, &e.EndYM, &e.Description); err != nil {
			return p, false, err
		}
		p.Experiences = append(p.Experiences, e)
	}
	if err := rows.Err(); err != nil {
		return p, false, err
	}
	skills, err := q.QueryContext(ctx, `SELECT skill_name FROM candidate_skills WHERE tenant_id = ? AND candidate_id = ? ORDER BY skill_name`, tenantID, candidateID)
	if err != nil {
		return p, false, err
	}
	defer skills.Close()
	for skills.Next() {
		var name string
		if err := skills.Scan(&name); err != nil {
			return p, false, err
		}
		p.Skills = append(p.Skills, name)
	}
	return p, confirmed, skills.Err()
}

// clearProfileItems は経歴とスキル、およびそれに基づく判定を削除する。
func clearProfileItems(ctx context.Context, tx *sql.Tx, tenantID, candidateID int64) error {
	for _, q := range []string{
		`DELETE i FROM match_items i JOIN match_results m ON m.id = i.match_result_id WHERE m.tenant_id = ? AND m.candidate_id = ?`,
		`DELETE FROM match_results WHERE tenant_id = ? AND candidate_id = ?`,
		`DELETE FROM candidate_skills WHERE tenant_id = ? AND candidate_id = ?`,
		`DELETE FROM candidate_experiences WHERE tenant_id = ? AND candidate_id = ?`,
	} {
		if _, err := tx.ExecContext(ctx, q, tenantID, candidateID); err != nil {
			return err
		}
	}
	return nil
}

func insertProfileItems(ctx context.Context, tx *sql.Tx, tenantID, candidateID int64, p Profile) error {
	for i, e := range p.Experiences {
		if _, err := insert(ctx, tx, `INSERT INTO candidate_experiences
 (tenant_id, candidate_id, company, role, start_ym, end_ym, description, sort_order) VALUES (?,?,?,?,?,?,?,?)`,
			tenantID, candidateID, e.Company, e.Role, nullIfEmpty(e.StartYM), nullIfEmpty(e.EndYM), e.Description, i); err != nil {
			return err
		}
	}
	for _, name := range p.Skills {
		if _, err := insert(ctx, tx, `INSERT INTO candidate_skills (tenant_id, candidate_id, skill_name) VALUES (?,?,?)`,
			tenantID, candidateID, name); err != nil {
			return err
		}
	}
	return nil
}

func sameSet(a, b []string) bool {
	a, b = slices.Sorted(slices.Values(a)), slices.Sorted(slices.Values(b))
	return slices.Equal(a, b)
}
