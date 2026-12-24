package store

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/prettykid/tsunagu-ats/backend/internal/config"
	"github.com/prettykid/tsunagu-ats/backend/internal/demo"
)

// 画面で使うデータに触れないよう、テスト専用のテナントを使う。
const testTenant, otherTenant int64 = 900001, 900002

func openTestStore(t *testing.T) (*Store, context.Context) {
	t.Helper()
	addr := os.Getenv("TEST_DB_ADDR")
	if addr == "" {
		t.Skip("TEST_DB_ADDR がないため、DBを使うテストを省略")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	s, err := Open(ctx, config.Config{DBAddr: addr, DBName: "tsunagu", DBUser: "tsunagu", DBPassword: os.Getenv("DB_PASSWORD")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, id := range []int64{testTenant, otherTenant} {
			if err := s.Reset(context.Background(), id, demo.Data{}); err != nil {
				t.Error(err)
			}
		}
		s.Close()
	})
	if err := s.Reset(ctx, testTenant, demo.Sample()); err != nil {
		t.Fatal(err)
	}
	return s, ctx
}

func findJob(t *testing.T, s *Store, ctx context.Context, title string) JobDetail {
	t.Helper()
	jobs, err := s.ListJobs(ctx, testTenant)
	if err != nil {
		t.Fatal(err)
	}
	for _, j := range jobs {
		if j.Title == title {
			d, err := s.GetJob(ctx, testTenant, j.ID)
			if err != nil {
				t.Fatal(err)
			}
			return d
		}
	}
	t.Fatalf("%s がない", title)
	return JobDetail{}
}

func (s *Store) countMatches(t *testing.T, jobID int64) (results, items int) {
	t.Helper()
	err := s.db.QueryRow(`SELECT COUNT(DISTINCT m.id), COUNT(i.id) FROM match_results m
 LEFT JOIN match_items i ON i.match_result_id = m.id WHERE m.job_id = ?`, jobID).Scan(&results, &items)
	if err != nil {
		t.Fatal(err)
	}
	return
}

func input(d JobDetail) JobInput {
	return JobInput{d.Title, d.Description, d.Status, append([]Requirement{}, d.Requirements...)}
}

func TestGetJob(t *testing.T) {
	s, ctx := openTestStore(t)
	d := findJob(t, s, ctx, "シニアバックエンドエンジニア")
	if d.ActiveCount != 2 || len(d.Requirements) != 4 || len(d.Applicants) != 2 {
		t.Fatalf("想定外の内容: %+v", d)
	}
	if a := d.Applicants[1]; a.Name != "伊藤 サンプル" || a.MustMet == nil || *a.MustMet != 2 {
		t.Errorf("充足数が違う: %+v", a)
	}
}

func TestCreateJobLimitUnderConcurrency(t *testing.T) {
	s, ctx := openTestStore(t) // サンプルの求人は3件
	in := JobInput{"追加", "", "open", []Requirement{{Kind: "must", Text: "要件"}}}
	var wg sync.WaitGroup
	errs := make([]error, 6)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = s.CreateJob(ctx, testTenant, in)
		}()
	}
	wg.Wait()
	created := 0
	for _, err := range errs {
		if err == nil {
			created++
		} else if !errors.Is(err, ErrJobLimit) {
			t.Errorf("想定外のエラー: %v", err)
		}
	}
	if created != 2 {
		t.Errorf("登録できた件数 = %d", created)
	}
}

func TestUpdateJobMatches(t *testing.T) {
	const title = "シニアバックエンドエンジニア"
	tests := []struct {
		name           string
		edit           func(*JobInput)
		results, items int
	}{
		{"必須を歓迎に変更しても判定を残す", func(in *JobInput) { in.Requirements[2].Kind = "want" }, 14, 56},
		{"要件を削除すると、その判定だけ消す", func(in *JobInput) { in.Requirements = in.Requirements[:3] }, 14, 42},
		{"要件の文章を変えると判定を破棄する", func(in *JobInput) { in.Requirements[0].Text = "Goでの開発5年以上" }, 0, 0},
		{"要件を追加すると判定を破棄する", func(in *JobInput) {
			in.Requirements = append(in.Requirements, Requirement{Kind: "want", Text: "英語"})
		}, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, ctx := openTestStore(t)
			d := findJob(t, s, ctx, title)
			in := input(d)
			tt.edit(&in)
			if err := s.UpdateJob(ctx, testTenant, d.ID, in); err != nil {
				t.Fatal(err)
			}
			if r, i := s.countMatches(t, d.ID); r != tt.results || i != tt.items {
				t.Errorf("判定 %d 件, 項目 %d 件", r, i)
			}
			got := findJob(t, s, ctx, title).Requirements
			if len(got) != len(in.Requirements) {
				t.Fatalf("要件数 = %d", len(got))
			}
			for i, r := range got {
				if r.Text != in.Requirements[i].Text || r.Kind != in.Requirements[i].Kind {
					t.Errorf("要件 %d = %+v", i, r)
				}
			}
		})
	}
}

func TestDeleteJob(t *testing.T) {
	s, ctx := openTestStore(t)
	d := findJob(t, s, ctx, "バックエンドエンジニア") // 選考中1名、内定1名
	if err := s.DeleteJob(ctx, testTenant, d.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetJob(ctx, testTenant, d.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("削除した求人を取得できる: %v", err)
	}
	if err := s.DeleteJob(ctx, testTenant, d.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("2回目の削除: %v", err)
	}
	var moved, offers int
	if err := s.db.QueryRow(`SELECT SUM(status = 'pooled' AND reason = '求人削除' AND decided_on IS NOT NULL), SUM(status = 'offer')
 FROM applications WHERE job_id = ?`, d.ID).Scan(&moved, &offers); err != nil {
		t.Fatal(err)
	}
	if moved != 1 || offers != 1 {
		t.Errorf("プールへの移動 %d 名, 内定 %d 名", moved, offers)
	}
}

func TestTenantIsolation(t *testing.T) {
	s, ctx := openTestStore(t)
	d := findJob(t, s, ctx, "QAエンジニア")
	if jobs, err := s.ListJobs(ctx, otherTenant); err != nil || len(jobs) != 0 {
		t.Errorf("一覧: %v, %v", jobs, err)
	}
	if _, err := s.GetJob(ctx, otherTenant, d.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("取得: %v", err)
	}
	if err := s.UpdateJob(ctx, otherTenant, d.ID, input(d)); !errors.Is(err, ErrNotFound) {
		t.Errorf("編集: %v", err)
	}
	if err := s.DeleteJob(ctx, otherTenant, d.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("削除: %v", err)
	}
}
