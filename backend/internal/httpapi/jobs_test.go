package httpapi

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prettykid/tsunagu-ats/backend/internal/store"
)

type fakeJobs struct {
	Store
	err error
	got store.JobInput
}

func (f *fakeJobs) CreateJob(_ context.Context, _ int64, in store.JobInput) (int64, error) {
	f.got = in
	return 1, f.err
}
func (f *fakeJobs) DeleteJob(context.Context, int64, int64) error { return f.err }
func (f *fakeJobs) GetJob(context.Context, int64, int64) (store.JobDetail, error) {
	return store.JobDetail{Job: store.Job{ID: 1}}, f.err
}

func body(title, reqs string) string {
	return `{"title":"` + title + `","description":"","status":"open","requirements":[` + reqs + `]}`
}

func TestJobsAPI(t *testing.T) {
	must := `{"kind":"must","text":"Go"}`
	many := strings.TrimSuffix(strings.Repeat(must+",", 7), ",")
	tests := []struct {
		name, method, path, body string
		err                      error
		status                   int
		contains                 string
	}{
		{"登録", "POST", "/api/jobs", body(" QA ", `{"kind":"must","text":" Go "}`), nil, 201, `"id":1`},
		{"上限", "POST", "/api/jobs", body("QA", must), store.ErrJobLimit, 409, "limit_exceeded"},
		{"職種名なし", "POST", "/api/jobs", body(" ", must), nil, 400, "職種名"},
		{"職種名が長い", "POST", "/api/jobs", body(strings.Repeat("あ", 101), must), nil, 400, "100文字"},
		{"必須なし", "POST", "/api/jobs", body("QA", `{"kind":"want","text":"Go"}`), nil, 400, "必須要件"},
		{"重複", "POST", "/api/jobs", body("QA", must+`,{"kind":"want","text":"Go "}`), nil, 400, "重複"},
		{"要件が多い", "POST", "/api/jobs", body("QA", many), nil, 400, "6件"},
		{"種類が不正", "POST", "/api/jobs", body("QA", `{"kind":"x","text":"Go"}`), nil, 400, "種類"},
		{"JSONが不正", "POST", "/api/jobs", `{`, nil, 400, "invalid_input"},
		{"取得", "GET", "/api/jobs/1", "", nil, 200, `"id":1`},
		{"存在しない", "GET", "/api/jobs/9", "", store.ErrNotFound, 404, "not_found"},
		{"IDが不正", "GET", "/api/jobs/abc", "", nil, 404, "not_found"},
		{"削除", "DELETE", "/api/jobs/1", "", nil, 204, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeJobs{err: tt.err}
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			New(f, true).ServeHTTP(rec, req)
			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.contains) {
				t.Errorf("status = %d, body = %s", rec.Code, rec.Body.String())
			}
			if tt.name == "登録" && (f.got.Title != "QA" || f.got.Requirements[0].Text != "Go") {
				t.Errorf("前後の空白が残っている: %+v", f.got)
			}
		})
	}
}
