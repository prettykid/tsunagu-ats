package httpapi

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prettykid/tsunagu-ats/backend/internal/ai"
	"github.com/prettykid/tsunagu-ats/backend/internal/simulator"
	"github.com/prettykid/tsunagu-ats/backend/internal/store"
)

type fakePool struct {
	Store
	err error
}

func (f *fakePool) GetJob(context.Context, int64, int64) (store.JobDetail, error) {
	return store.JobDetail{Job: store.Job{ID: 1, Requirements: []store.Requirement{{ID: 10, Kind: "must"}, {ID: 11, Kind: "must"}}}}, nil
}
func (f *fakePool) PoolCandidates(context.Context, int64, int64) ([]simulator.Candidate, error) {
	return []simulator.Candidate{{ID: 5, Items: []simulator.Item{{RequirementID: 10, Verdict: "met"}, {RequirementID: 11, Verdict: "unmet"}}}}, nil
}
func (f *fakePool) AddToSelection(context.Context, int64, int64, int64) error { return f.err }

func TestSimulateAPI(t *testing.T) {
	const sim, add = "/api/jobs/1/simulate", "/api/jobs/1/applications"
	tests := []struct {
		name, path, body string
		err              error
		status           int
		contains         string
	}{
		{"試算", sim, `{"mustRequirementIds":[10]}`, nil, 200, `"simulated":{"matched":1,`},
		{"必須が0件", sim, `{"mustRequirementIds":[]}`, nil, 400, "1件以上"},
		{"別の求人の要件", sim, `{"mustRequirementIds":[99]}`, nil, 400, "この求人にない要件"},
		{"追加", add, `{"candidateId":5}`, nil, 201, `"id":1`},
		{"応募者の指定なし", add, `{}`, nil, 400, "invalid_input"},
		{"選考中の上限", add, `{"candidateId":5}`, store.ErrActiveLimit, 409, "3名"},
		{"募集終了", add, `{"candidateId":5}`, store.ErrJobClosed, 409, "募集終了"},
		{"対象外", add, `{"candidateId":5}`, store.ErrNotEligible, 409, "not_eligible"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			New(&fakePool{err: tt.err}, ai.Mock{}, true).ServeHTTP(rec, req)
			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.contains) {
				t.Errorf("status = %d, body = %s", rec.Code, rec.Body.String())
			}
		})
	}
}
