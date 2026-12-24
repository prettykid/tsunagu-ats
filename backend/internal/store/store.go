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

// Summary の応募者は1人を1つの状況だけで数えるため、InProgress から Excluded までの合計は Candidates と一致する。
type Summary struct {
	Jobs       int `json:"jobs"`
	Candidates int `json:"candidates"`
	InProgress int `json:"inProgress"`
	Offered    int `json:"offered"`
	TalentPool int `json:"talentPool"`
	Excluded   int `json:"excluded"`
}

func (s *Store) Summary(ctx context.Context, tenantID int64) (Summary, error) {
	var r Summary
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM jobs WHERE tenant_id = ?`, tenantID).Scan(&r.Jobs); err != nil {
		return r, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+currentColumns+` FROM candidates c `+currentJoins+` WHERE c.tenant_id = ?`, tenantID)
	if err != nil {
		return r, err
	}
	defer rows.Close()
	for rows.Next() {
		var cur Current
		if err := rows.Scan(&cur.Status, &cur.JobTitle); err != nil {
			return r, err
		}
		r.Candidates++
		switch cur.Status {
		case "offer":
			r.Offered++
		case "pool":
			r.TalentPool++
		case "none":
			r.Excluded++
		default:
			r.InProgress++
		}
	}
	return r, rows.Err()
}

// HasData は、データが1件でもあるかを返す。
func (s *Store) HasData(ctx context.Context, tenantID int64) (bool, error) {
	var found bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM jobs WHERE tenant_id = ?)
 OR EXISTS(SELECT 1 FROM candidates WHERE tenant_id = ?)`, tenantID, tenantID).Scan(&found)
	return found, err
}
