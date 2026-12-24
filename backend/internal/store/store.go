// Package store はMySQLへの接続とデータの読み書きを担当する。
package store

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"

	"github.com/prettykid/tsunagu-ats/backend/internal/config"
)

//go:embed schema.sql
var schema string

type Store struct {
	db *sql.DB
}

func Open(ctx context.Context, c config.Config) (*Store, error) {
	mc := mysql.NewConfig()
	mc.Net = "tcp"
	mc.Addr = c.DBAddr
	mc.DBName = c.DBName
	mc.User = c.DBUser
	mc.Passwd = c.DBPassword
	mc.ParseTime = true
	db, err := sql.Open("mysql", mc.FormatDSN())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	db.SetConnMaxLifetime(3 * time.Minute)
	s := &Store{db: db}
	if err := s.Ping(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("DBに接続できません: %w", err)
	}
	if err := s.migrate(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

func (s *Store) migrate(ctx context.Context) error {
	for _, stmt := range strings.Split(schema, ";") {
		if strings.TrimSpace(stmt) == "" {
			continue
		}
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("テーブルを作成できません: %w", err)
		}
	}
	return nil
}

type Summary struct {
	Jobs       int `json:"jobs"`
	Candidates int `json:"candidates"`
	InProgress int `json:"inProgress"`
	TalentPool int `json:"talentPool"`
}

func (s *Store) Summary(ctx context.Context, tenantID int64) (Summary, error) {
	var r Summary
	err := s.db.QueryRowContext(ctx, `
SELECT
  (SELECT COUNT(*) FROM jobs WHERE tenant_id = ? AND deleted_at IS NULL),
  (SELECT COUNT(*) FROM candidates WHERE tenant_id = ?),
  (SELECT COUNT(*) FROM applications WHERE tenant_id = ?
     AND status IN ('screening','first_interview','final_interview')),
  (SELECT COUNT(DISTINCT p.candidate_id) FROM applications p
     JOIN candidates c ON c.id = p.candidate_id AND c.tenant_id = p.tenant_id AND c.confirmed_at IS NOT NULL
     WHERE p.tenant_id = ? AND p.status = 'pooled' AND NOT EXISTS (
       SELECT 1 FROM applications a WHERE a.tenant_id = p.tenant_id AND a.candidate_id = p.candidate_id
         AND a.status IN ('screening','first_interview','final_interview','offer')))`,
		tenantID, tenantID, tenantID, tenantID,
	).Scan(&r.Jobs, &r.Candidates, &r.InProgress, &r.TalentPool)
	return r, err
}

// HasData は、削除済みの求人を含めてデータが1件でもあるかを返す。
func (s *Store) HasData(ctx context.Context, tenantID int64) (bool, error) {
	var found bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM jobs WHERE tenant_id = ?)
 OR EXISTS(SELECT 1 FROM candidates WHERE tenant_id = ?)`, tenantID, tenantID).Scan(&found)
	return found, err
}
