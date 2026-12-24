package demo

import (
	"strings"
	"testing"
)

func profile(c Candidate) string {
	var b strings.Builder
	b.WriteString(c.Summary)
	for _, e := range c.Experiences {
		b.WriteString("\n" + e.Description)
	}
	return b.String()
}

func TestSampleIsConsistent(t *testing.T) {
	d := Sample()
	jobs := map[string]Job{}
	for _, j := range d.Jobs {
		jobs[j.Key] = j
	}
	active := map[string]int{}
	pool := 0
	for _, c := range d.Candidates {
		a := c.Application
		if _, ok := jobs[a.Job]; !ok {
			t.Errorf("%s: 応募先 %q がない", c.Name, a.Job)
		}
		switch a.Status {
		case "screening", "first_interview", "final_interview":
			active[a.Job]++
		case "pooled":
			pool++
			if a.Reason == "" || a.DecidedOn == "" {
				t.Errorf("%s: 不採用の理由か日付がない", c.Name)
			}
		}
		for _, m := range c.Matches {
			if len(m.Items) != len(jobs[m.Job].Requirements) {
				t.Errorf("%s: 判定数 %d が要件数と一致しない", c.Name, len(m.Items))
			}
			for _, it := range m.Items {
				if it.Verdict == "unknown" {
					continue
				}
				if it.Evidence == "" || !strings.Contains(profile(c), it.Evidence) {
					t.Errorf("%s: 根拠 %q が経歴にない", c.Name, it.Evidence)
				}
			}
		}
	}
	if len(d.Jobs) > 5 || pool > 20 {
		t.Errorf("上限を超えている: 求人 %d, プール %d", len(d.Jobs), pool)
	}
	for k, n := range active {
		if n > 3 {
			t.Errorf("%s: 選考中が %d 名", k, n)
		}
	}
}

// docs/spec.md のデモシナリオと一致することを確認する。
func TestDemoScenario(t *testing.T) {
	d := Sample()
	var reqs []Requirement
	for _, j := range d.Jobs {
		if j.Key == Senior {
			reqs = j.Requirements
		}
	}
	count := func(relaxed int) (matched, needsCheck int) {
		for _, c := range d.Candidates {
			if c.Application.Status != "pooled" {
				continue
			}
			unmet, unknown := 0, 0
			for i, it := range c.Matches[0].Items {
				if reqs[i].Kind != "must" || i == relaxed {
					continue
				}
				switch it.Verdict {
				case "unmet":
					unmet++
				case "unknown":
					unknown++
				}
			}
			if unmet == 0 && unknown == 0 {
				matched++
			} else if unmet == 0 {
				needsCheck++
			}
		}
		return
	}
	if m, n := count(-1); m != 1 || n != 4 {
		t.Errorf("変更なし: 対象 %d, 確認が必要 %d", m, n)
	}
	for i, want := range []int{2, 3, 4} {
		if m, _ := count(i); m != want {
			t.Errorf("%s を歓迎に変更: 対象 %d, 期待値 %d", reqs[i].Text, m, want)
		}
	}
}
