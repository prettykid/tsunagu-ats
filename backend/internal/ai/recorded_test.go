package ai

import (
	"errors"
	"testing"

	"github.com/prettykid/tsunagu-ats/backend/internal/store"
)

// 同梱した応答が読めることと、保存した応答を別の要件IDでも使えること。
func TestRecording(t *testing.T) {
	LoadRecording()
	rec, err := ParseRecording([]byte(`{"model":"m"}`))
	if err != nil || !rec.Empty() || rec.Model() != "recorded:m" {
		t.Fatalf("%+v, %v", rec, err)
	}
	p := store.Profile{Name: "A", Summary: "要約", Skills: []string{"Go", "AWS"}, Experiences: []store.Experience{{Company: "X", StartYM: "2020-01", Description: "Goで開発"}}}
	reqs := []store.Requirement{{ID: 5, Text: "Go"}, {ID: 6, Text: "AWS"}}
	g, _ := fakeGemini(t, reply(`{"judgements":[{"requirement_id":6,"verdict":"met","quote":"実在しない引用"},{"requirement_id":5,"verdict":"met","quote":"Goで開発"}]}`))
	if _, err := Match(t.Context(), Recorder{g, rec, "2026-12-24"}, p, reqs); err != nil || !rec.HasMatch(p, reqs) {
		t.Fatalf("保存: %+v, %v", rec, err)
	}

	p.Name, p.Experiences[0].Company, p.Skills = "B", "Y", []string{"AWS", "Go"} // AIに渡さない違いと、順番だけの違い
	got, err := Match(t.Context(), rec, p, []store.Requirement{{ID: 15, Text: "Go"}, {ID: 16, Text: "AWS"}})
	if err != nil || got[0].Verdict != "met" || got[0].RequirementID != 15 || got[1].Verdict != "unknown" {
		t.Errorf("再利用と検証: %+v, %v", got, err)
	}
	p.Experiences[0].Description = "Goで開発。AWSを運用"
	if _, err := Match(t.Context(), rec, p, reqs); !errors.Is(err, ErrNoRecord) {
		t.Errorf("経歴を変えた場合: %v", err)
	}
	if _, err := Extract(t.Context(), rec, SamplePDF("kimura.pdf")); !errors.Is(err, ErrNoRecord) {
		t.Errorf("保存していないPDF: %v", err)
	}
}
