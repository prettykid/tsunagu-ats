package httpapi

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prettykid/tsunagu-ats/backend/internal/ai"
	"github.com/prettykid/tsunagu-ats/backend/internal/store"
)

type fakeCandidates struct {
	Store
	err error
	got store.Profile
}

func (f *fakeCandidates) GetCandidate(_ context.Context, _, id int64) (store.CandidateDetail, error) {
	return store.CandidateDetail{ID: id}, nil
}
func (f *fakeCandidates) ConfirmCandidate(_ context.Context, _, _ int64, p store.Profile) error {
	f.got = p
	return f.err
}
func (f *fakeCandidates) ChangeStatus(context.Context, int64, int64, string, string) (int64, error) {
	return 7, f.err
}
func (f *fakeCandidates) RemoveFromPool(context.Context, int64, int64) error { return f.err }

func TestCandidatesAPI(t *testing.T) {
	const put, patch = "/api/candidates/7", "/api/applications/3"
	profile := func(exp string) string {
		return `{"name":" 山田 ","skills":["Go","go"," "],"experiences":[` + exp + `]}`
	}
	tests := []struct {
		name, method, path, body string
		err                      error
		status                   int
		contains                 string
	}{
		{"確定", "PUT", put, profile(`{"company":"A","startYm":"2020-01"}`), nil, 200, `"id":7`},
		{"氏名なし", "PUT", put, `{"name":" "}`, nil, 400, "氏名"},
		{"年月の形式", "PUT", put, profile(`{"company":"A","startYm":"2020/1"}`), nil, 400, "2024-04"},
		{"期間が逆", "PUT", put, profile(`{"company":"A","startYm":"2021-01","endYm":"2020-01"}`), nil, 400, "より前"},
		{"未来の年月", "PUT", put, profile(`{"company":"A","startYm":"2999-01"}`), nil, 400, "未来"},
		{"次の選考へ", "PATCH", patch, `{"status":"first_interview"}`, nil, 200, `"id":7`},
		{"理由なしの不採用", "PATCH", patch, `{"status":"pooled","reason":" "}`, nil, 400, "理由"},
		{"書類選考には戻せない", "PATCH", patch, `{"status":"screening"}`, nil, 400, "選考状況"},
		{"未確定", "PATCH", patch, `{"status":"offer"}`, store.ErrNotConfirmed, 409, "not_confirmed"},
		{"変更できない状況", "PATCH", patch, `{"status":"offer"}`, store.ErrInvalidTransition, 409, "invalid_transition"},
		{"プールの上限", "PATCH", patch, `{"status":"pooled","reason":"x"}`, store.ErrPoolLimit, 409, "20名"},
		{"プールから削除", "DELETE", "/api/talent-pool/7", "", nil, 204, ""},
		{"プールにいない", "DELETE", "/api/talent-pool/7", "", store.ErrNotFound, 404, "not_found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeCandidates{err: tt.err}
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			New(f, ai.Mock{}, true).ServeHTTP(rec, req)
			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.contains) {
				t.Errorf("status = %d, body = %s", rec.Code, rec.Body.String())
			}
			if tt.name == "確定" && (f.got.Name != "山田" || len(f.got.Skills) != 1) {
				t.Errorf("入力の整形: %+v", f.got)
			}
		})
	}
}
