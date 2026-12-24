package httpapi

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prettykid/tsunagu-ats/backend/internal/ai"
	"github.com/prettykid/tsunagu-ats/backend/internal/demo"
	"github.com/prettykid/tsunagu-ats/backend/internal/store"
)

type fakeStore struct {
	Store
	err    error
	resets int
}

func (f *fakeStore) Ping(context.Context) error { return f.err }
func (f *fakeStore) Summary(context.Context, int64) (store.Summary, error) {
	return store.Summary{Jobs: 3}, f.err
}
func (f *fakeStore) Reset(context.Context, int64, demo.Data) error {
	f.resets++
	return f.err
}

func TestAPI(t *testing.T) {
	dbErr := errors.New("secret detail")
	tests := []struct {
		name, method, path string
		demoMode           bool
		err                error
		status, resets     int
		contains           string
	}{
		{"稼働確認", "GET", "/api/health", true, nil, 200, 0, `"ok"`},
		{"DB停止", "GET", "/api/health", true, dbErr, 503, 0, "db_unavailable"},
		{"件数", "GET", "/api/summary", true, nil, 200, 0, `"jobs":3`},
		{"内部エラー", "GET", "/api/summary", true, dbErr, 500, 0, `"internal"`},
		{"初期化", "POST", "/api/demo/reset", true, nil, 200, 1, `"demoMode":true`},
		{"デモモード無効", "POST", "/api/demo/reset", false, nil, 403, 0, "demo_disabled"},
		{"存在しないパス", "GET", "/api/none", true, nil, 404, 0, "http_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeStore{err: tt.err}
			rec := httptest.NewRecorder()
			New(f, ai.Mock{}, tt.demoMode).ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
			body := rec.Body.String()
			if rec.Code != tt.status || !strings.Contains(body, tt.contains) {
				t.Errorf("status = %d, body = %s", rec.Code, body)
			}
			if strings.Contains(body, "secret") {
				t.Errorf("内部エラーの詳細が含まれている: %s", body)
			}
			if f.resets != tt.resets {
				t.Errorf("初期化の回数 = %d", f.resets)
			}
		})
	}
}
