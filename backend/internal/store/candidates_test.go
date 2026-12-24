package store

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
)

func findRow(t *testing.T, s *Store, ctx context.Context, name string) ApplicationRow {
	t.Helper()
	list, err := s.ListApplications(ctx, testTenant)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range list {
		if a.Name == name {
			return a
		}
	}
	t.Fatalf("%s がない", name)
	return ApplicationRow{}
}

func expect(t *testing.T, name string, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Errorf("%s: %v, 期待値 %v", name, got, want)
	}
}

func TestGetCandidate(t *testing.T) {
	s, ctx := openTestStore(t)
	row := findRow(t, s, ctx, "渡辺 直樹")
	if row.MustMet == nil || *row.MustMet != 2 || row.MustTotal != 3 || !row.Confirmed {
		t.Errorf("一覧: %+v", row)
	}
	d, err := s.GetCandidate(ctx, testTenant, row.CandidateID)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Experiences) != 2 || len(d.Skills) != 4 || len(d.Applications) != 1 || len(d.Applications[0].Items) != 4 || d.TotalMonths < 105 {
		t.Errorf("詳細: %+v", d)
	}
	_, err = s.GetCandidate(ctx, otherTenant, row.CandidateID)
	expect(t, "他テナント", err, ErrNotFound)
}

func TestConfirmCandidate(t *testing.T) {
	s, ctx := openTestStore(t)
	id := findRow(t, s, ctx, "渡辺 直樹").CandidateID
	if _, err := s.db.Exec(`UPDATE candidates SET confirmed_at = NULL WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	load := func() CandidateDetail {
		d, err := s.GetCandidate(ctx, testTenant, id)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	d := load()
	if d.Confirmed {
		t.Fatal("未確認のはず")
	}
	_, err := s.ChangeStatus(ctx, testTenant, d.Applications[0].ID, "first_interview", "")
	expect(t, "未確認のまま選考を進める", err, ErrNotConfirmed)

	p := d.Profile
	p.Name = "渡辺 変更"
	expect(t, "他テナント", s.ConfirmCandidate(ctx, otherTenant, id, p), ErrNotFound)
	expect(t, "氏名だけ変更", s.ConfirmCandidate(ctx, testTenant, id, p), nil)
	if d = load(); !d.Confirmed || d.Name != "渡辺 変更" || len(d.Applications[0].Items) != 4 {
		t.Errorf("氏名の変更だけなら判定を残す: %+v", d)
	}
	p.Experiences = append([]Experience{}, p.Experiences...)
	p.Experiences[0].Description = "Goで開発。3名のチームをリード。"
	expect(t, "経歴を変更", s.ConfirmCandidate(ctx, testTenant, id, p), nil)
	if d = load(); d.Experiences[0].Description != p.Experiences[0].Description || len(d.Skills) != 4 || len(d.Applications[0].Items) != 0 {
		t.Errorf("経歴を変えたら判定を破棄する: %+v", d)
	}
}

func TestChangeStatus(t *testing.T) {
	s, ctx := openTestStore(t)
	row := findRow(t, s, ctx, "渡辺 直樹")
	change := func(status, reason string) error {
		_, err := s.ChangeStatus(ctx, testTenant, row.ApplicationID, status, reason)
		return err
	}
	senior := findJob(t, s, ctx, "シニアバックエンドエンジニア")
	poolSize := func() int {
		pool, err := s.PoolCandidates(ctx, testTenant, senior.ID)
		if err != nil {
			t.Fatal(err)
		}
		return len(pool)
	}

	expect(t, "段階を飛ばす", change("offer", ""), ErrInvalidTransition)
	expect(t, "一次面接へ", change("first_interview", ""), nil)
	expect(t, "同じ操作を繰り返す", change("first_interview", ""), ErrInvalidTransition)
	_, err := s.ChangeStatus(ctx, otherTenant, row.ApplicationID, "pooled", "理由")
	expect(t, "他テナント", err, ErrNotFound)
	if n := poolSize(); n != 12 {
		t.Errorf("変更前の試算対象 = %d", n)
	}
	expect(t, "プールに残す", change("pooled", "経験不足"), nil)
	if n := poolSize(); n != 13 {
		t.Errorf("不採用者が試算の対象に加わらない: %d", n)
	}
	expect(t, "終了後の変更", change("rejected", "理由"), ErrInvalidTransition)

	// 別の求人で選考し、残さないを選ぶと、以前のプール登録も外れる。
	expect(t, "選考に追加", s.AddToSelection(ctx, testTenant, senior.ID, row.CandidateID), nil)
	d, _ := s.GetCandidate(ctx, testTenant, row.CandidateID)
	_, err = s.ChangeStatus(ctx, testTenant, d.Applications[0].ID, "rejected", "辞退")
	expect(t, "プールに残さない", err, nil)
	d, _ = s.GetCandidate(ctx, testTenant, row.CandidateID)
	for _, a := range d.Applications {
		if a.Status != "rejected" {
			t.Errorf("プールに残っている: %+v", a)
		}
	}
	if d.Applications[1].Reason != "経験不足" {
		t.Errorf("以前の理由が失われた: %+v", d.Applications[1])
	}
}

func TestPool(t *testing.T) {
	s, ctx := openTestStore(t)
	list, err := s.ListPool(ctx, testTenant)
	if before, _ := s.ListExcluded(ctx, testTenant); len(before) != 0 {
		t.Errorf("初期のプール対象外: %+v", before)
	}
	if err != nil || len(list) != 12 || list[0].Name != "木村 奈々" {
		t.Fatalf("一覧: %+v, %v", list, err)
	}
	id := list[0].CandidateID
	expect(t, "他テナント", s.RemoveFromPool(ctx, otherTenant, id), ErrNotFound)
	expect(t, "削除", s.RemoveFromPool(ctx, testTenant, id), nil)
	excluded, err := s.ListExcluded(ctx, testTenant)
	if err != nil || len(excluded) != 1 || excluded[0].CandidateID != id || excluded[0].LastReason == "" {
		t.Errorf("プール対象外: %+v, %v", excluded, err)
	}
	if other, _ := s.ListExcluded(ctx, otherTenant); len(other) != 0 {
		t.Errorf("他テナントのプール対象外: %+v", other)
	}
	expect(t, "2回目の削除", s.RemoveFromPool(ctx, testTenant, id), ErrNotFound)
	if list, _ = s.ListPool(ctx, testTenant); len(list) != 11 {
		t.Errorf("削除後 = %d", len(list))
	}
	if d, _ := s.GetCandidate(ctx, testTenant, id); len(d.Applications) != 1 {
		t.Error("応募履歴が失われた")
	}
}

func TestPoolLimitUnderConcurrency(t *testing.T) {
	s, ctx := openTestStore(t) // プールは12名
	job := findJob(t, s, ctx, "QAエンジニア").ID
	var apps []int64
	for i := range 10 {
		res, err := s.db.Exec(`INSERT INTO candidates (tenant_id, name, summary, confirmed_at) VALUES (?,?,'',UTC_TIMESTAMP())`, testTenant, fmt.Sprint("追加", i))
		if err != nil {
			t.Fatal(err)
		}
		cid, _ := res.LastInsertId()
		res, err = s.db.Exec(`INSERT INTO applications (tenant_id, candidate_id, job_id, source) VALUES (?,?,?,'media')`, testTenant, cid, job)
		if err != nil {
			t.Fatal(err)
		}
		aid, _ := res.LastInsertId()
		apps = append(apps, aid)
	}
	var wg sync.WaitGroup
	errs := make([]error, len(apps))
	for i, id := range apps {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = s.ChangeStatus(ctx, testTenant, id, "pooled", "理由")
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil && !errors.Is(err, ErrPoolLimit) {
			t.Errorf("想定外のエラー: %v", err)
		}
	}
	if list, _ := s.ListPool(ctx, testTenant); len(list) != MaxTalentPool {
		t.Errorf("プールの人数 = %d", len(list))
	}
}

// 応募の結果と、その人の現在の状況を混同しないこと。
func TestCurrentState(t *testing.T) {
	s, ctx := openTestStore(t)
	row := findRow(t, s, ctx, "渡辺 直樹")
	backend, senior := findJob(t, s, ctx, "バックエンドエンジニア").ID, findJob(t, s, ctx, "シニアバックエンドエンジニア")
	check := func(name string, want Current, sum Summary) {
		t.Helper()
		sum.Jobs, sum.Candidates = 3, 16
		if got, err := s.Summary(ctx, testTenant); err != nil || got != sum ||
			got.InProgress+got.Offered+got.TalentPool+got.Excluded != got.Candidates {
			t.Errorf("%s 集計: %+v, %v", name, got, err)
		}
		d, err := s.GetCandidate(ctx, testTenant, row.CandidateID)
		if err != nil || d.Current != want {
			t.Errorf("%s 詳細: %+v, %v", name, d.Current, err)
		}
		job, err := s.GetJob(ctx, testTenant, backend)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range job.Applicants {
			if a.CandidateID == row.CandidateID && a.Current != want {
				t.Errorf("%s 求人: %+v", name, a)
			}
		}
	}
	check("選考中", Current{"screening", "バックエンドエンジニア"}, Summary{InProgress: 3, Offered: 1, TalentPool: 12, Excluded: 0})
	_, err := s.ChangeStatus(ctx, testTenant, row.ApplicationID, "pooled", "理由")
	expect(t, "プールに残す", err, nil)
	check("プール", Current{"pool", ""}, Summary{InProgress: 2, Offered: 1, TalentPool: 13, Excluded: 0})
	expect(t, "再会", s.AddToSelection(ctx, testTenant, senior.ID, row.CandidateID), nil)
	check("別の求人で選考中", Current{"screening", senior.Title}, Summary{InProgress: 3, Offered: 1, TalentPool: 12, Excluded: 0})
	d, _ := s.GetCandidate(ctx, testTenant, row.CandidateID)
	_, err = s.ChangeStatus(ctx, testTenant, d.Applications[0].ID, "rejected", "理由")
	expect(t, "残さない", err, nil)
	check("プール対象外", Current{"none", ""}, Summary{InProgress: 2, Offered: 1, TalentPool: 12, Excluded: 1})
}
