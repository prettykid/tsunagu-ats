package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// MaxJobs は登録できる求人の上限。募集終了を含み、削除済みを除く。
const MaxJobs = 5

var (
	ErrNotFound = errors.New("not found")
	ErrJobLimit = errors.New("job limit exceeded")
)

const activeStatuses = `('screening','first_interview','final_interview')`

type Requirement struct {
	ID   int64  `json:"id"`
	Kind string `json:"kind"`
	Text string `json:"text"`
}

type Job struct {
	ID           int64         `json:"id"`
	Title        string        `json:"title"`
	Description  string        `json:"description"`
	Status       string        `json:"status"`
	ActiveCount  int           `json:"activeCount"`
	Requirements []Requirement `json:"requirements"`
}

// JobApplicant の MustMet は、判定がまだない場合に nil となる。
type JobApplicant struct {
	CandidateID int64  `json:"candidateId"`
	Name        string `json:"name"`
	Status      string `json:"status"`
	Source      string `json:"source"`
	MustMet     *int   `json:"mustMet"`
}

type JobDetail struct {
	Job
	Applicants []JobApplicant `json:"applicants"`
}

// JobInput の要件は文章で識別する。IDは受け取らない。
type JobInput struct {
	Title        string
	Description  string
	Status       string
	Requirements []Requirement
}

func (s *Store) ListJobs(ctx context.Context, tenantID int64) ([]Job, error) {
	return s.queryJobs(ctx, tenantID, 0)
}

// queryJobs は jobID が0の場合にすべての求人を返す。
func (s *Store) queryJobs(ctx context.Context, tenantID, jobID int64) ([]Job, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT j.id, j.title, j.description, j.status,
  (SELECT COUNT(*) FROM applications a WHERE a.tenant_id = j.tenant_id AND a.job_id = j.id AND a.status IN `+activeStatuses+`),
  r.id, r.kind, r.text
FROM jobs j JOIN job_requirements r ON r.job_id = j.id AND r.tenant_id = j.tenant_id
WHERE j.tenant_id = ? AND j.deleted_at IS NULL AND (? = 0 OR j.id = ?)
ORDER BY j.id, r.sort_order`, tenantID, jobID, jobID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	jobs := []Job{}
	for rows.Next() {
		var j Job
		var r Requirement
		if err := rows.Scan(&j.ID, &j.Title, &j.Description, &j.Status, &j.ActiveCount, &r.ID, &r.Kind, &r.Text); err != nil {
			return nil, err
		}
		if n := len(jobs); n == 0 || jobs[n-1].ID != j.ID {
			jobs = append(jobs, j)
		}
		last := &jobs[len(jobs)-1]
		last.Requirements = append(last.Requirements, r)
	}
	return jobs, rows.Err()
}

func (s *Store) GetJob(ctx context.Context, tenantID, jobID int64) (JobDetail, error) {
	jobs, err := s.queryJobs(ctx, tenantID, jobID)
	if err != nil {
		return JobDetail{}, err
	}
	if len(jobs) == 0 {
		return JobDetail{}, ErrNotFound
	}
	d := JobDetail{Job: jobs[0], Applicants: []JobApplicant{}}
	rows, err := s.db.QueryContext(ctx, `
SELECT c.id, c.name, a.status, a.source,
  (SELECT SUM(r.kind = 'must' AND i.verdict = 'met') FROM match_results m
     JOIN match_items i ON i.match_result_id = m.id
     JOIN job_requirements r ON r.id = i.requirement_id
     WHERE m.tenant_id = a.tenant_id AND m.job_id = a.job_id AND m.candidate_id = a.candidate_id)
FROM applications a JOIN candidates c ON c.id = a.candidate_id AND c.tenant_id = a.tenant_id
WHERE a.tenant_id = ? AND a.job_id = ? ORDER BY a.id`, tenantID, jobID)
	if err != nil {
		return JobDetail{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var a JobApplicant
		if err := rows.Scan(&a.CandidateID, &a.Name, &a.Status, &a.Source, &a.MustMet); err != nil {
			return JobDetail{}, err
		}
		d.Applicants = append(d.Applicants, a)
	}
	return d, rows.Err()
}

func (s *Store) CreateJob(ctx context.Context, tenantID int64, in JobInput) (int64, error) {
	var id int64
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		// 既存の行をロックし、同時に登録されても上限を超えないようにする。
		n, err := lockJobs(ctx, tx, tenantID)
		if err != nil {
			return err
		}
		if n >= MaxJobs {
			return ErrJobLimit
		}
		id, err = insert(ctx, tx, `INSERT INTO jobs (tenant_id, title, description, status) VALUES (?,?,?,?)`,
			tenantID, in.Title, in.Description, in.Status)
		if err != nil {
			return err
		}
		for i, r := range in.Requirements {
			if _, err := insertRequirement(ctx, tx, tenantID, id, i, r); err != nil {
				return err
			}
		}
		return nil
	})
	return id, err
}

// UpdateJob は、同じ文章の要件を引き継いで保存済みの判定を残す。
// 新しい文章の要件が増えた場合は、この求人の判定をすべて破棄する。
func (s *Store) UpdateJob(ctx context.Context, tenantID, jobID int64, in JobInput) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if err := lockJob(ctx, tx, tenantID, jobID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE jobs SET title = ?, description = ?, status = ? WHERE tenant_id = ? AND id = ?`,
			in.Title, in.Description, in.Status, tenantID, jobID); err != nil {
			return err
		}
		existing, err := requirementIDs(ctx, tx, tenantID, jobID)
		if err != nil {
			return err
		}
		added := false
		for i, r := range in.Requirements {
			if id, ok := existing[r.Text]; ok {
				delete(existing, r.Text)
				_, err = tx.ExecContext(ctx, `UPDATE job_requirements SET kind = ?, sort_order = ? WHERE tenant_id = ? AND id = ?`,
					r.Kind, i, tenantID, id)
			} else {
				added = true
				_, err = insertRequirement(ctx, tx, tenantID, jobID, i, r)
			}
			if err != nil {
				return err
			}
		}
		// existing に残っているのは、入力からなくなった要件。
		for _, id := range existing {
			if _, err := tx.ExecContext(ctx, `DELETE FROM match_items WHERE tenant_id = ? AND requirement_id = ?`, tenantID, id); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM job_requirements WHERE tenant_id = ? AND id = ?`, tenantID, id); err != nil {
				return err
			}
		}
		if !added {
			return nil
		}
		if _, err := tx.ExecContext(ctx, `DELETE i FROM match_items i JOIN match_results m ON m.id = i.match_result_id
 WHERE m.tenant_id = ? AND m.job_id = ?`, tenantID, jobID); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM match_results WHERE tenant_id = ? AND job_id = ?`, tenantID, jobID)
		return err
	})
}

// DeleteJob は求人を論理削除し、選考中の応募者をタレントプールに移す。
func (s *Store) DeleteJob(ctx context.Context, tenantID, jobID int64) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if err := lockJob(ctx, tx, tenantID, jobID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE jobs SET deleted_at = UTC_TIMESTAMP() WHERE tenant_id = ? AND id = ?`, tenantID, jobID); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `UPDATE applications SET status = 'pooled', reason = '求人削除', decided_on = ?
 WHERE tenant_id = ? AND job_id = ? AND status IN `+activeStatuses, today(), tenantID, jobID)
		return err
	})
}

func (s *Store) inTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func lockJobs(ctx context.Context, tx *sql.Tx, tenantID int64) (int, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id FROM jobs WHERE tenant_id = ? AND deleted_at IS NULL FOR UPDATE`, tenantID)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		n++
	}
	return n, rows.Err()
}

func lockJob(ctx context.Context, tx *sql.Tx, tenantID, jobID int64) error {
	var id int64
	err := tx.QueryRowContext(ctx, `SELECT id FROM jobs WHERE tenant_id = ? AND id = ? AND deleted_at IS NULL FOR UPDATE`,
		tenantID, jobID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func requirementIDs(ctx context.Context, tx *sql.Tx, tenantID, jobID int64) (map[string]int64, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id, text FROM job_requirements WHERE tenant_id = ? AND job_id = ?`, tenantID, jobID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := map[string]int64{}
	for rows.Next() {
		var id int64
		var text string
		if err := rows.Scan(&id, &text); err != nil {
			return nil, err
		}
		ids[text] = id
	}
	return ids, rows.Err()
}

func insertRequirement(ctx context.Context, tx *sql.Tx, tenantID, jobID int64, order int, r Requirement) (int64, error) {
	return insert(ctx, tx, `INSERT INTO job_requirements (tenant_id, job_id, kind, text, sort_order) VALUES (?,?,?,?,?)`,
		tenantID, jobID, r.Kind, r.Text, order)
}

// today は日本時間の日付を返す。
func today() string {
	return time.Now().In(time.FixedZone("JST", 9*60*60)).Format(time.DateOnly)
}
