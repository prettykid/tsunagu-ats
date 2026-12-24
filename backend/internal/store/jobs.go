package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"time"
)

// MaxOpenJobs は同時に募集できる求人の上限。
const MaxOpenJobs = 5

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
	CandidateID int64   `json:"candidateId"`
	Name        string  `json:"name"`
	Status      string  `json:"status"`
	Source      string  `json:"source"`
	MustMet     *int    `json:"mustMet"`
	Current     Current `json:"current"`
}

type JobDetail struct {
	Job
	Applicants []JobApplicant `json:"applicants"`
}

type JobInput struct {
	Title        string
	Description  string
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
WHERE j.tenant_id = ? AND (? = 0 OR j.id = ?)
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
     WHERE m.tenant_id = a.tenant_id AND m.job_id = a.job_id AND m.candidate_id = a.candidate_id),
  `+currentColumns+`
FROM applications a JOIN candidates c ON c.id = a.candidate_id AND c.tenant_id = a.tenant_id
`+currentJoins+`
WHERE a.tenant_id = ? AND a.job_id = ? ORDER BY a.id`, tenantID, jobID)
	if err != nil {
		return JobDetail{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var a JobApplicant
		if err := rows.Scan(&a.CandidateID, &a.Name, &a.Status, &a.Source, &a.MustMet,
			&a.Current.Status, &a.Current.JobTitle); err != nil {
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
		open, err := lockOpenJobs(ctx, tx, tenantID)
		if err != nil {
			return err
		}
		if len(open) >= MaxOpenJobs {
			return ErrJobLimit
		}
		id, err = insert(ctx, tx, `INSERT INTO jobs (tenant_id, title, description, status) VALUES (?,?,?,'open')`,
			tenantID, in.Title, in.Description)
		if err != nil {
			return err
		}
		for i, r := range in.Requirements {
			if _, err := insert(ctx, tx, `INSERT INTO job_requirements (tenant_id, job_id, kind, text, sort_order) VALUES (?,?,?,?,?)`,
				tenantID, id, r.Kind, r.Text, i); err != nil {
				return err
			}
		}
		return nil
	})
	return id, err
}

// SetMustRequirements は must に含まれる要件を必須に、残りを歓迎に変える。
// 要件の文章は変わらないため、保存済みの判定はそのまま使える。
func (s *Store) SetMustRequirements(ctx context.Context, tenantID, jobID int64, must map[int64]bool) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if err := lockJob(ctx, tx, tenantID, jobID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE job_requirements SET kind = 'want' WHERE tenant_id = ? AND job_id = ?`, tenantID, jobID); err != nil {
			return err
		}
		for id := range must {
			if _, err := tx.ExecContext(ctx, `UPDATE job_requirements SET kind = 'must' WHERE tenant_id = ? AND job_id = ? AND id = ?`,
				tenantID, jobID, id); err != nil {
				return err
			}
		}
		return nil
	})
}

// SetJobStatus は募集を終了または再開する。選考中の応募には影響しない。
func (s *Store) SetJobStatus(ctx context.Context, tenantID, jobID int64, status string) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		open, err := lockOpenJobs(ctx, tx, tenantID)
		if err != nil {
			return err
		}
		if err := lockJob(ctx, tx, tenantID, jobID); err != nil {
			return err
		}
		if status == "open" && !slices.Contains(open, jobID) && len(open) >= MaxOpenJobs {
			return ErrJobLimit
		}
		_, err = tx.ExecContext(ctx, `UPDATE jobs SET status = ? WHERE tenant_id = ? AND id = ?`, status, tenantID, jobID)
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

// lockOpenJobs はテナントの求人をすべてロックし、募集中の求人のIDを返す。
func lockOpenJobs(ctx context.Context, tx *sql.Tx, tenantID int64) ([]int64, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id, status = 'open' FROM jobs WHERE tenant_id = ? FOR UPDATE`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		var open bool
		if err := rows.Scan(&id, &open); err != nil {
			return nil, err
		}
		if open {
			ids = append(ids, id)
		}
	}
	return ids, rows.Err()
}

func lockJob(ctx context.Context, tx *sql.Tx, tenantID, jobID int64) error {
	var id int64
	err := tx.QueryRowContext(ctx, `SELECT id FROM jobs WHERE tenant_id = ? AND id = ? FOR UPDATE`,
		tenantID, jobID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// today は日本時間の日付を返す。
func today() string {
	return time.Now().In(time.FixedZone("JST", 9*60*60)).Format(time.DateOnly)
}
