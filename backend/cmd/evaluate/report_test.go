package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/prettykid/tsunagu-ats/backend/internal/ai"
	"github.com/prettykid/tsunagu-ats/backend/internal/store"
)

func TestTally(t *testing.T) {
	c := testCase{name: "A", reqs: make([]store.Requirement, 4), want: []string{met, unmet, unknown, unknown}}
	got := newTally()
	got.add(c, []store.MatchItem{{Verdict: met}, {Verdict: met}, {Verdict: met}, {Verdict: unknown}})
	if got.items != 4 || got.correct != 2 || got.falseMet() != 2 || len(got.misses) != 2 {
		t.Errorf("%+v", got)
	}
}

func TestReport(t *testing.T) {
	list, err := cases()
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := report(&b, ai.LoadRecording(), list); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "語句の一致の内訳") {
		t.Error(b.String())
	}
}
