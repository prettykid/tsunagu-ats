package httpapi

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prettykid/tsunagu-ats/backend/internal/ai"
	"github.com/prettykid/tsunagu-ats/backend/internal/store"
)

type fakeRegister struct {
	Store
	acceptErr, err error
	registered     string
	saved          []store.MatchItem
}

func (f *fakeRegister) CheckAcceptable(context.Context, int64, int64) error { return f.acceptErr }
func (f *fakeRegister) Register(_ context.Context, _, _ int64, _ string, p store.Profile) (int64, error) {
	f.registered = p.Name
	return 7, f.err
}
func (f *fakeRegister) GetCandidate(_ context.Context, _, id int64) (store.CandidateDetail, error) {
	return store.CandidateDetail{ID: id}, nil
}
func (f *fakeRegister) GetJob(context.Context, int64, int64) (store.JobDetail, error) {
	return store.JobDetail{Job: store.Job{ID: 1, Requirements: []store.Requirement{{ID: 5, Kind: "must", Text: "Go"}}}}, nil
}
func (f *fakeRegister) MatchTarget(context.Context, int64, int64, int64) (store.Profile, error) {
	return store.Profile{Experiences: []store.Experience{{StartYM: "2020-01", Description: "Goで開発"}}}, f.err
}
func (f *fakeRegister) SaveMatch(_ context.Context, _, _, _ int64, _ store.Profile, _, _ string, items []store.MatchItem) error {
	f.saved = items
	return nil
}
func (f *fakeRegister) Merge(context.Context, int64, int64, int64) error { return f.err }

func TestRegisterAPI(t *testing.T) {
	tests := []struct {
		name, body string
		acceptErr  error
		status     int
		contains   string
	}{
		{"登録", `{"jobId":1,"source":"media","sample":"yamamoto.pdf","method":"keyword"}`, nil, 201, `"id":7`},
		{"求人なし", `{"source":"media","sample":"yamamoto.pdf","method":"keyword"}`, nil, 400, "求人"},
		{"経路が不正", `{"jobId":1,"source":"rediscovery","sample":"yamamoto.pdf","method":"keyword"}`, nil, 400, "応募経路"},
		{"職務経歴書なし", `{"jobId":1,"source":"media"}`, nil, 400, "職務経歴書"},
		{"サンプル以外", `{"jobId":1,"source":"media","sample":"../ai.go"}`, nil, 400, "職務経歴書"},
		{"方法の指定なし", `{"jobId":1,"source":"media","sample":"yamamoto.pdf"}`, nil, 400, "判定方法"},
		{"キーなしでAI", `{"jobId":1,"source":"media","sample":"yamamoto.pdf","method":"ai"}`, nil, 400, "APIキーがない"},
		{"上限の求人", `{"jobId":1,"source":"media","sample":"yamamoto.pdf","method":"keyword"}`, store.ErrActiveLimit, 409, "limit_exceeded"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeRegister{acceptErr: tt.acceptErr}
			req := httptest.NewRequest("POST", "/api/candidates", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			New(f, ai.Mock{}, true).ServeHTTP(rec, req)
			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.contains) {
				t.Errorf("status = %d, body = %s", rec.Code, rec.Body.String())
			}
			if (f.registered != "") != (tt.status == 201) {
				t.Errorf("登録された氏名: %q", f.registered)
			}
		})
	}
}

func TestMatchAndMergeAPI(t *testing.T) {
	tests := []struct {
		name, method, path, body string
		err                      error
		status                   int
		contains                 string
	}{
		{"照合", "POST", "/api/jobs/1/match", `{"candidateId":7,"method":"keyword"}`, nil, 200, `"verdict":"met","evidence":"Goで開発"`},
		{"キーなしでAI", "POST", "/api/jobs/1/match", `{"candidateId":7,"method":"ai"}`, nil, 400, "APIキーがない"},
		{"応募者の指定なし", "POST", "/api/jobs/1/match", `{}`, nil, 400, "応募者"},
		{"未確定", "POST", "/api/jobs/1/match", `{"candidateId":7,"method":"keyword"}`, store.ErrNotConfirmed, 409, "not_confirmed"},
		{"まとめる", "POST", "/api/candidates/8/merge", `{"intoCandidateId":7}`, nil, 200, `"id":7`},
		{"選考中の人にまとめる", "POST", "/api/candidates/8/merge", `{"intoCandidateId":7}`, store.ErrInSelection, 409, "in_selection"},
		{"AIの状態", "GET", "/api/ai", "", nil, 200, `"available":false`},
		{"サンプル", "GET", "/api/samples/kimura.pdf", "", nil, 200, "%PDF-"},
		{"存在しないサンプル", "GET", "/api/samples/x.pdf", "", nil, 404, "not_found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeRegister{err: tt.err}
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			New(f, ai.Mock{}, true).ServeHTTP(rec, req)
			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.contains) {
				t.Errorf("status = %d, body = %.300s", rec.Code, rec.Body.String())
			}
			if tt.name == "照合" && (len(f.saved) != 1 || f.saved[0].Verdict != "met") {
				t.Errorf("保存した判定: %+v", f.saved)
			}
		})
	}
}

// キーがあっても「語句の一致」を選んだときは、AIを呼ばないこと。
func TestKeywordDoesNotCallAI(t *testing.T) {
	h := &handler{ai: ai.New("key", "model")}
	if p, err := h.provider("keyword"); err != nil || p.Model() != "mock" {
		t.Errorf("語句の一致: %v, %v", p, err)
	}
	if p, err := h.provider("ai"); err != nil || p.Model() != "model" {
		t.Errorf("AI: %v, %v", p, err)
	}
}
