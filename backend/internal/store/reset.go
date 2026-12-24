package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/prettykid/tsunagu-ats/backend/internal/demo"
)

// 外部キーの参照元から順に削除する。
var tenantTables = []string{
	"match_items", "match_results", "applications", "candidate_skills",
	"candidate_experiences", "candidates", "job_requirements", "jobs",
}

// Reset はテナントのデータをすべて削除し、サンプルデータを登録する。
// 途中で失敗した場合は元のデータを残す。
func (s *Store) Reset(ctx context.Context, tenantID int64, data demo.Data) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, t := range tenantTables {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+t+" WHERE tenant_id = ?", tenantID); err != nil {
			return fmt.Errorf("%s を削除できません: %w", t, err)
		}
	}

	jobIDs := map[string]int64{}
	reqIDs := map[string][]int64{}
	for _, j := range data.Jobs {
		id, err := insert(ctx, tx, `INSERT INTO jobs (tenant_id, title, description, status) VALUES (?,?,?,?)`,
			tenantID, j.Title, j.Description, j.Status)
		if err != nil {
			return err
		}
		jobIDs[j.Key] = id
		for i, r := range j.Requirements {
			rid, err := insert(ctx, tx, `INSERT INTO job_requirements (tenant_id, job_id, kind, text, sort_order) VALUES (?,?,?,?,?)`,
				tenantID, id, r.Kind, r.Text, i)
			if err != nil {
				return err
			}
			reqIDs[j.Key] = append(reqIDs[j.Key], rid)
		}
	}

	now := time.Now().UTC()
	for _, c := range data.Candidates {
		cid, err := insert(ctx, tx, `INSERT INTO candidates (tenant_id, name, summary, confirmed_at) VALUES (?,?,?,?)`,
			tenantID, c.Name, c.Summary, now)
		if err != nil {
			return err
		}
		for i, e := range c.Experiences {
			if _, err := insert(ctx, tx, `INSERT INTO candidate_experiences
 (tenant_id, candidate_id, company, role, start_ym, end_ym, description, sort_order) VALUES (?,?,?,?,?,?,?,?)`,
				tenantID, cid, e.Company, e.Role, e.Start, nullIfEmpty(e.End), e.Description, i); err != nil {
				return err
			}
		}
		for _, sk := range c.Skills {
			if _, err := insert(ctx, tx, `INSERT INTO candidate_skills (tenant_id, candidate_id, skill_name) VALUES (?,?,?)`,
				tenantID, cid, sk); err != nil {
				return err
			}
		}
		a := c.Application
		if _, err := insert(ctx, tx, `INSERT INTO applications
 (tenant_id, candidate_id, job_id, status, source, reason, decided_on) VALUES (?,?,?,?,?,?,?)`,
			tenantID, cid, jobIDs[a.Job], a.Status, a.Source, a.Reason, nullIfEmpty(a.DecidedOn)); err != nil {
			return err
		}
		for _, m := range c.Matches {
			if len(m.Items) != len(reqIDs[m.Job]) {
				return fmt.Errorf("%s の判定数が要件数と一致しません", c.Name)
			}
			mid, err := insert(ctx, tx, `INSERT INTO match_results (tenant_id, candidate_id, job_id, model, prompt_version) VALUES (?,?,?,?,?)`,
				tenantID, cid, jobIDs[m.Job], "sample", "sample")
			if err != nil {
				return err
			}
			for i, it := range m.Items {
				if _, err := insert(ctx, tx, `INSERT INTO match_items (tenant_id, match_result_id, requirement_id, verdict, evidence) VALUES (?,?,?,?,?)`,
					tenantID, mid, reqIDs[m.Job][i], it.Verdict, it.Evidence); err != nil {
					return err
				}
			}
		}
	}
	return tx.Commit()
}

func insert(ctx context.Context, tx *sql.Tx, query string, args ...any) (int64, error) {
	res, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", strings.Fields(query)[2], err)
	}
	return res.LastInsertId()
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
