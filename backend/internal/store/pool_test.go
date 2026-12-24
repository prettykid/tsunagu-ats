package store

import (
	"errors"
	"sync"
	"testing"

	"github.com/prettykid/tsunagu-ats/backend/internal/simulator"
)

func TestSimulateWithSampleData(t *testing.T) {
	s, ctx := openTestStore(t)
	d := findJob(t, s, ctx, "シニアバックエンドエンジニア")
	pool, err := s.PoolCandidates(ctx, testTenant, d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(pool) != 12 {
		t.Fatalf("対象の人数 = %d", len(pool))
	}
	if c := pool[0]; c.Name != "田中 葵" || c.LastJobTitle != "バックエンドエンジニア" || c.LastDecidedOn != "2026-06-15" || c.LastReason == "" || len(c.Items) != 4 {
		t.Errorf("前回の選考結果: %+v", c)
	}
	var reqs []simulator.Requirement
	must := map[int64]bool{}
	for _, r := range d.Requirements {
		reqs = append(reqs, simulator.Requirement{ID: r.ID, Must: r.Kind == "must"})
		if r.Kind == "must" {
			must[r.ID] = true
		}
	}
	res := simulator.Run(reqs, must, pool)
	if res.Current.Matched != 1 || res.Current.NeedsCheck != 4 || len(res.Unevaluated) != 0 {
		t.Errorf("変更なし: %+v", res.Current)
	}
	for i, want := range []int{2, 3, 4} {
		if e := res.Requirements[i]; *e.MatchedIfRelaxed != want || e.Largest != (i == 2) {
			t.Errorf("%s: %+v", d.Requirements[i].Text, e)
		}
	}
	if other, err := s.PoolCandidates(ctx, otherTenant, d.ID); err != nil || len(other) != 0 {
		t.Errorf("他テナントから取得できる: %v, %v", other, err)
	}
}

func TestAddToSelection(t *testing.T) {
	s, ctx := openTestStore(t)
	senior := findJob(t, s, ctx, "シニアバックエンドエンジニア") // 選考中2名
	backend := findJob(t, s, ctx, "バックエンドエンジニア")
	qa := findJob(t, s, ctx, "QAエンジニア") // 募集終了
	pool, err := s.PoolCandidates(ctx, testTenant, senior.ID)
	if err != nil {
		t.Fatal(err)
	}
	suzuki, nakamura := pool[1].ID, pool[2].ID

	check := func(name string, got, want error) {
		t.Helper()
		if !errors.Is(got, want) {
			t.Errorf("%s: %v, 期待値 %v", name, got, want)
		}
	}
	check("他テナント", s.AddToSelection(ctx, otherTenant, senior.ID, suzuki), ErrNotFound)
	check("募集終了", s.AddToSelection(ctx, testTenant, qa.ID, nakamura), ErrJobClosed)
	check("応募済みの求人", s.AddToSelection(ctx, testTenant, backend.ID, nakamura), ErrNotEligible)
	check("選考中の人", s.AddToSelection(ctx, testTenant, backend.ID, senior.Applicants[0].CandidateID), ErrNotEligible)
	check("存在しない人", s.AddToSelection(ctx, testTenant, senior.ID, 1<<40), ErrNotEligible)

	check("追加", s.AddToSelection(ctx, testTenant, senior.ID, suzuki), nil)
	check("上限", s.AddToSelection(ctx, testTenant, senior.ID, nakamura), ErrActiveLimit)
	check("別の求人にも追加", s.AddToSelection(ctx, testTenant, backend.ID, suzuki), ErrNotEligible)

	d := findJob(t, s, ctx, "シニアバックエンドエンジニア")
	if a := d.Applicants[len(d.Applicants)-1]; a.CandidateID != suzuki || a.Source != "rediscovery" || a.Status != "screening" {
		t.Errorf("追加した応募: %+v", a)
	}
	if pool, _ := s.PoolCandidates(ctx, testTenant, backend.ID); len(pool) != 3 {
		t.Errorf("選考中の人がほかの求人の対象に残っている: %d名", len(pool))
	}
}

func TestAddToSelectionConcurrently(t *testing.T) {
	s, ctx := openTestStore(t)
	d := findJob(t, s, ctx, "シニアバックエンドエンジニア") // 空きは1名
	pool, err := s.PoolCandidates(ctx, testTenant, d.ID)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make([]error, 5)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = s.AddToSelection(ctx, testTenant, d.ID, pool[i].ID)
		}()
	}
	wg.Wait()
	added := 0
	for _, err := range errs {
		if err == nil {
			added++
		} else if !errors.Is(err, ErrActiveLimit) {
			t.Errorf("想定外のエラー: %v", err)
		}
	}
	if added != 1 {
		t.Errorf("追加できた人数 = %d", added)
	}
}
