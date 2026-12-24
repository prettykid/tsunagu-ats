package simulator

import "testing"

// 要件1〜3は必須、4は歓迎。判定は m=met, x=unmet, ?=unknown で表す。
var reqs = []Requirement{{1, true}, {2, true}, {3, true}, {4, false}}

func person(id int64, verdicts string) Candidate {
	c := Candidate{ID: id}
	for i, v := range verdicts {
		c.Items = append(c.Items, Item{RequirementID: int64(i + 1),
			Verdict: map[rune]string{'m': Met, 'x': Unmet, '?': Unknown}[v]})
	}
	return c
}

func set(ids ...int64) map[int64]bool {
	m := map[int64]bool{}
	for _, id := range ids {
		m[id] = true
	}
	return m
}

func TestRun(t *testing.T) {
	pool := []Candidate{
		person(1, "mmmm"), person(2, "mm?x"), person(3, "mmx?"), person(4, "xmmm"), person(5, "m?mm"),
		person(6, "xx?m"), {ID: 7}, person(8, "mm"),
	}

	r := Run(reqs, set(1, 2, 3), pool)
	if want := (Count{1, 2, 3}); r.Current != want || r.Simulated != want {
		t.Errorf("変更なし: %+v / %+v", r.Current, r.Simulated)
	}
	if len(r.Unevaluated) != 2 {
		t.Errorf("未照合 = %+v", r.Unevaluated)
	}
	for i, want := range []int{2, 2, 3} {
		e := r.Requirements[i]
		if e.MatchedIfRelaxed == nil || *e.MatchedIfRelaxed != want || e.Largest != (i == 2) {
			t.Errorf("要件%d: %+v", i+1, e)
		}
	}
	if e := r.Requirements[3]; e.Must || e.MatchedIfRelaxed != nil || e.Largest {
		t.Errorf("歓迎要件: %+v", e)
	}

	r = Run(reqs, set(1, 2), pool)
	if r.Current.Matched != 1 || r.Simulated.Matched != 3 {
		t.Errorf("要件3を歓迎に変更: %+v / %+v", r.Current, r.Simulated)
	}
	isNew := map[int64]bool{}
	for _, c := range r.Candidates {
		isNew[c.ID] = c.IsNew
	}
	if isNew[1] || !isNew[2] || !isNew[3] || isNew[5] {
		t.Errorf("新たに対象となった人: %v", isNew)
	}
	if last := r.Candidates[len(r.Candidates)-1]; last.Category != NeedsCheck {
		t.Errorf("確認が必要な人は後ろに並べる: %+v", last)
	}
}

func TestLargest(t *testing.T) {
	r := Run(reqs, set(1, 2, 3), []Candidate{person(1, "xmmm"), person(2, "mxmm")})
	if !r.Requirements[0].Largest || !r.Requirements[1].Largest || r.Requirements[2].Largest {
		t.Errorf("同数の要件はすべて示す: %+v", r.Requirements)
	}
	r = Run(reqs, set(1, 2, 3), []Candidate{person(1, "xxmm")})
	for _, e := range r.Requirements {
		if e.Largest {
			t.Errorf("増えない場合は示さない: %+v", e)
		}
	}
	r = Run(reqs, set(1), []Candidate{person(1, "xmmm")})
	if r.Requirements[0].MatchedIfRelaxed != nil {
		t.Error("最後の必須要件は歓迎に変えられない")
	}
}
