package store

import (
	"sync"
	"testing"
)

var newcomer = Profile{Name: "木村奈々", Summary: "再応募", Skills: []string{"Go"},
	Experiences: []Experience{{Company: "T社", StartYM: "2026-10", Description: "Goで開発"}}}

func TestRegisterAndMerge(t *testing.T) {
	s, ctx := openTestStore(t)
	backend, qa := findJob(t, s, ctx, "バックエンドエンジニア").ID, findJob(t, s, ctx, "QAエンジニア").ID
	pool, err := s.ListPool(ctx, testTenant)
	if err != nil {
		t.Fatal(err)
	}
	kimura := pool[0].CandidateID // 木村 奈々。QAエンジニアに応募済み

	_, err = s.Register(ctx, testTenant, qa, "media", newcomer)
	expect(t, "募集終了の求人", err, ErrJobClosed)
	_, err = s.Register(ctx, otherTenant, backend, "media", newcomer)
	expect(t, "他テナントの求人", err, ErrNotFound)
	id, err := s.Register(ctx, testTenant, backend, "agent", newcomer)
	expect(t, "登録", err, nil)
	d, err := s.GetCandidate(ctx, testTenant, id)
	if err != nil || d.Confirmed || len(d.SameNames) != 1 || d.SameNames[0].CandidateID != kimura || d.SameNames[0].LastReason == "" {
		t.Fatalf("同じ氏名の人: %+v, %v", d.SameNames, err)
	}

	expect(t, "他テナント", s.Merge(ctx, otherTenant, id, kimura), ErrNotFound)
	expect(t, "氏名が違う人", s.Merge(ctx, testTenant, id, pool[1].CandidateID), ErrNotFound)
	expect(t, "自分自身", s.Merge(ctx, testTenant, id, id), ErrNotFound)
	expect(t, "確定済みの人", s.Merge(ctx, testTenant, kimura, id), ErrConfirmed)
	expect(t, "まとめる", s.Merge(ctx, testTenant, id, kimura), nil)
	_, err = s.GetCandidate(ctx, testTenant, id)
	expect(t, "まとめた後の元の登録", err, ErrNotFound)
	d, err = s.GetCandidate(ctx, testTenant, kimura)
	if err != nil || d.Confirmed || len(d.Applications) != 2 || d.Applications[1].Reason == "" || d.Summary != "再応募" ||
		d.Current != (Current{"screening", "バックエンドエンジニア"}) || len(d.Experiences) != 1 || len(d.SameNames) != 0 {
		t.Errorf("まとめた結果: %+v, %v", d, err)
	}

	// 選考中の人には、別の応募をまとめられない。
	id, err = s.Register(ctx, testTenant, backend, "agent", newcomer)
	expect(t, "もう一度登録", err, nil)
	expect(t, "選考中の人にまとめる", s.Merge(ctx, testTenant, id, kimura), ErrInSelection)
	_, err = s.Register(ctx, testTenant, backend, "agent", newcomer)
	expect(t, "選考中が3名の求人", err, ErrActiveLimit)
	expect(t, "事前の確認", s.CheckAcceptable(ctx, testTenant, backend), ErrActiveLimit)

	// 同じ求人に応募したことがある人には、まとめられない。
	expect(t, "確定", s.ConfirmCandidate(ctx, testTenant, kimura, newcomer), nil)
	_, err = s.ChangeStatus(ctx, testTenant, d.Applications[0].ID, "pooled", "理由")
	expect(t, "プールに残す", err, nil)
	expect(t, "同じ求人への応募", s.Merge(ctx, testTenant, id, kimura), ErrApplied)
}

func TestRegisterLimitUnderConcurrency(t *testing.T) {
	s, ctx := openTestStore(t)
	backend := findJob(t, s, ctx, "バックエンドエンジニア").ID // 選考中1名
	var wg sync.WaitGroup
	errs := make([]error, 6)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = s.Register(ctx, testTenant, backend, "media", newcomer)
		}()
	}
	wg.Wait()
	ok := 0
	for _, err := range errs {
		if err == nil {
			ok++
		} else {
			expect(t, "上限", err, ErrActiveLimit)
		}
	}
	if ok != 2 {
		t.Errorf("登録できた人数 = %d", ok)
	}
}

func TestSaveMatch(t *testing.T) {
	s, ctx := openTestStore(t)
	job := findJob(t, s, ctx, "バックエンドエンジニア")
	pool, err := s.ListPool(ctx, testTenant)
	if err != nil {
		t.Fatal(err)
	}
	kimura := pool[0].CandidateID
	items := make([]MatchItem, len(job.Requirements))
	for i, r := range job.Requirements {
		items[i] = MatchItem{RequirementID: r.ID, Verdict: "unknown"}
	}
	unevaluated := func() int {
		n := 0
		cs, err := s.PoolCandidates(ctx, testTenant, job.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range cs {
			if len(c.Items) == 0 {
				n++
			}
		}
		return n
	}
	before := unevaluated()
	_, err = s.MatchTarget(ctx, otherTenant, job.ID, kimura)
	expect(t, "他テナント", err, ErrNotFound)
	p, err := s.MatchTarget(ctx, testTenant, job.ID, kimura)
	expect(t, "プールの人", err, nil)
	for range 2 { // もう一度判定しても、重複せず置き換わる
		expect(t, "保存", s.SaveMatch(ctx, testTenant, job.ID, kimura, p, "mock", "v1", items), nil)
	}
	if n := unevaluated(); n != before-1 {
		t.Errorf("未照合 %d → %d", before, n)
	}

	changed := p
	changed.Summary = "変更"
	expect(t, "経歴を変更", s.ConfirmCandidate(ctx, testTenant, kimura, changed), nil)
	expect(t, "古い経歴での判定", s.SaveMatch(ctx, testTenant, job.ID, kimura, p, "mock", "v1", items), ErrStale)
	expect(t, "プールから削除", s.RemoveFromPool(ctx, testTenant, kimura), nil)
	_, err = s.MatchTarget(ctx, testTenant, job.ID, kimura)
	expect(t, "プール対象外の人", err, ErrNotMatchable)

	id, err := s.Register(ctx, testTenant, job.ID, "media", newcomer)
	expect(t, "登録", err, nil)
	_, err = s.MatchTarget(ctx, testTenant, job.ID, id)
	expect(t, "未確定の人", err, ErrNotConfirmed)
	expect(t, "確定", s.ConfirmCandidate(ctx, testTenant, id, newcomer), nil)
	_, err = s.MatchTarget(ctx, testTenant, job.ID, id)
	expect(t, "選考中の人", err, nil)
}
