package main

import (
	"fmt"
	"slices"

	"github.com/prettykid/tsunagu-ats/backend/internal/demo"
	"github.com/prettykid/tsunagu-ats/backend/internal/store"
)

// testCase は1名と1求人の組み合わせ。want は人が決めた正解で、要件と同じ順に並べる。
type testCase struct {
	name    string
	sample  string // PDFから読み取る場合のファイル名
	profile store.Profile
	job     string
	reqs    []store.Requirement
	want    []string
}

const (
	met     = "met"
	unmet   = "unmet"
	unknown = "unknown"
)

// extra はサンプルデータに判定がない組み合わせの正解。
// 「リード」だけでは、評価や育成を含む「マネジメント」の経験があるとは判断できないため unknown とする。
var extra = []struct {
	name, sample, job string
	want              []string
}{
	{"山本 さくら", "yamamoto.pdf", demo.Backend, []string{met, met, unknown, unknown}},
	{"木村 奈々（再応募）", "kimura.pdf", demo.Backend, []string{unmet, unknown, unknown, unknown}},
	{"森田 陸", "morita.pdf", demo.Backend, []string{unknown, unknown, unknown, unknown}},
	{"山本 さくら", "yamamoto.pdf", demo.Senior, []string{met, met, met, met}},
	{"木村 奈々（再応募）", "kimura.pdf", demo.Senior, []string{unmet, unknown, unknown, unknown}},
	{"森田 陸", "morita.pdf", demo.Senior, []string{unknown, unknown, unknown, unknown}},
	{"鈴木 悠斗", "", demo.Backend, []string{met, met, unknown, unknown}},
	{"山田 拓海", "", demo.Backend, []string{met, unknown, unknown, unknown}},
	{"井上 和也", "", demo.Backend, []string{unknown, met, unknown, unknown}},
	{"木村 奈々", "", demo.Backend, []string{unmet, unmet, unmet, unknown}},
}

// cases は、画面から実行できる組み合わせを先に並べる。1日の上限で途中までしか測れない場合に備える。
func cases() ([]testCase, error) {
	d := demo.Sample()
	jobs := map[string]demo.Job{}
	for _, j := range d.Jobs {
		jobs[j.Key] = j
	}
	profiles := map[string]store.Profile{}
	var active, pooled []testCase
	add := func(name, sample, job string, p store.Profile, want []string) (testCase, error) {
		c := testCase{name: name, sample: sample, profile: p, job: jobs[job].Title, want: want}
		for i, r := range jobs[job].Requirements {
			c.reqs = append(c.reqs, store.Requirement{ID: int64(i + 1), Kind: r.Kind, Text: r.Text})
		}
		if len(c.reqs) != len(want) {
			return c, fmt.Errorf("%s / %s: 正解の数が要件の数と一致しません", name, job)
		}
		return c, nil
	}
	for _, c := range d.Candidates {
		p := store.Profile{Name: c.Name, Summary: c.Summary, Skills: slices.Sorted(slices.Values(c.Skills))}
		for _, e := range c.Experiences {
			p.Experiences = append(p.Experiences, store.Experience{Company: e.Company, Role: e.Role, StartYM: e.Start, EndYM: e.End, Description: e.Description})
		}
		profiles[c.Name] = p
		for _, m := range c.Matches {
			var want []string
			for _, it := range m.Items {
				want = append(want, it.Verdict)
			}
			tc, err := add(c.Name, "", m.Job, p, want)
			if err != nil {
				return nil, err
			}
			if c.Application.Status == "pooled" {
				pooled = append(pooled, tc)
			} else {
				active = append(active, tc)
			}
		}
	}
	var list []testCase
	for _, x := range extra {
		tc, err := add(x.name, x.sample, x.job, profiles[x.name], x.want)
		if err != nil {
			return nil, err
		}
		if x.sample == "" && len(tc.profile.Experiences) == 0 {
			return nil, fmt.Errorf("%s がサンプルデータにいません", x.name)
		}
		list = append(list, tc)
	}
	return append(append(list, active...), pooled...), nil
}
