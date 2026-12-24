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

func TestGetJob(t *testing.T) {
	s, ctx := openTestStore(t)
	d := findJob(t, s, ctx, "シニアバックエンドエンジニア")
	if d.ActiveCount != 2 || len(d.Requirements) != 4 || len(d.Applicants) != 2 {
		t.Fatalf("想定外の内容: %+v", d)
	}
	if a := d.Applicants[1]; a.Name != "伊藤 航" || a.MustMet == nil || *a.MustMet != 2 {
		t.Errorf("充足数が違う: %+v", a)
	}
}

func TestCreateJobLimitUnderConcurrency(t *testing.T) {
	s, ctx := openTestStore(t) // 募集中の求人は2件
	in := JobInput{"追加", "", []Requirement{{Kind: "must", Text: "要件"}}}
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
	if created != 3 {
		t.Errorf("登録できた件数 = %d", created)
	}
}

func TestSetMustRequirements(t *testing.T) {
	const title = "シニアバックエンドエンジニア"
	s, ctx := openTestStore(t)
	d := findJob(t, s, ctx, title)
	r0, i0 := s.countMatches(t, d.ID)
	must := map[int64]bool{d.Requirements[0].ID: true, d.Requirements[3].ID: true}
	if err := s.SetMustRequirements(ctx, testTenant, d.ID, must); err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"must", "want", "want", "must"} {
		if got := findJob(t, s, ctx, title).Requirements[i]; got.Kind != want || got.ID != d.Requirements[i].ID || got.Text != d.Requirements[i].Text {
			t.Errorf("要件 %d = %+v", i, got)
		}
	}
	if r, i := s.countMatches(t, d.ID); r != r0 || i != i0 || r == 0 {
		t.Errorf("判定が変わった: %d 件, 項目 %d 件", r, i)
	}
}

func TestSetJobStatus(t *testing.T) {
	s, ctx := openTestStore(t) // 募集中2件、募集終了1件
	qa := findJob(t, s, ctx, "QAエンジニア").ID
	backend := findJob(t, s, ctx, "バックエンドエンジニア").ID
	for range 3 {
		if _, err := s.CreateJob(ctx, testTenant, JobInput{"追加", "", []Requirement{{Kind: "must", Text: "要件"}}}); err != nil {
			t.Fatal(err)
		}
	}
	expect(t, "上限で再開", s.SetJobStatus(ctx, testTenant, qa, "open"), ErrJobLimit)
	expect(t, "募集中をもう一度募集中に", s.SetJobStatus(ctx, testTenant, backend, "open"), nil)
	expect(t, "終了", s.SetJobStatus(ctx, testTenant, backend, "closed"), nil)
	if d := findJob(t, s, ctx, "バックエンドエンジニア"); d.Status != "closed" || d.ActiveCount != 1 {
		t.Errorf("終了後: %s, 選考中 %d 名", d.Status, d.ActiveCount)
	}
	expect(t, "空きがあれば再開", s.SetJobStatus(ctx, testTenant, qa, "open"), nil)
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
	if err := s.SetMustRequirements(ctx, otherTenant, d.ID, map[int64]bool{d.Requirements[0].ID: true}); !errors.Is(err, ErrNotFound) {
		t.Errorf("要件の変更: %v", err)
	}
	if err := s.SetJobStatus(ctx, otherTenant, d.ID, "open"); !errors.Is(err, ErrNotFound) {
		t.Errorf("募集の再開: %v", err)
	}
}
