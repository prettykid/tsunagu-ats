// Package httpapi はHTTPの入出力を担当する。
package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/prettykid/tsunagu-ats/backend/internal/ai"
	"github.com/prettykid/tsunagu-ats/backend/internal/demo"
	"github.com/prettykid/tsunagu-ats/backend/internal/simulator"
	"github.com/prettykid/tsunagu-ats/backend/internal/store"
)

// TenantID はログイン機能がないPoCで使う固定のテナント。
const TenantID int64 = 1

type Store interface {
	Ping(ctx context.Context) error
	Summary(ctx context.Context, tenantID int64) (store.Summary, error)
	Reset(ctx context.Context, tenantID int64, data demo.Data) error

	ListJobs(ctx context.Context, tenantID int64) ([]store.Job, error)
	GetJob(ctx context.Context, tenantID, jobID int64) (store.JobDetail, error)
	CreateJob(ctx context.Context, tenantID int64, in store.JobInput) (int64, error)
	SetMustRequirements(ctx context.Context, tenantID, jobID int64, must map[int64]bool) error
	SetJobStatus(ctx context.Context, tenantID, jobID int64, status string) error

	PoolCandidates(ctx context.Context, tenantID, jobID int64) ([]simulator.Candidate, error)
	AddToSelection(ctx context.Context, tenantID, jobID, candidateID int64) error

	ListApplications(ctx context.Context, tenantID int64) ([]store.ApplicationRow, error)
	GetCandidate(ctx context.Context, tenantID, candidateID int64) (store.CandidateDetail, error)
	ConfirmCandidate(ctx context.Context, tenantID, candidateID int64, p store.Profile) error
	ChangeStatus(ctx context.Context, tenantID, applicationID int64, status, reason string) (int64, error)
	ListPool(ctx context.Context, tenantID int64) ([]store.PoolMember, error)
	ListExcluded(ctx context.Context, tenantID int64) ([]store.PoolMember, error)
	RemoveFromPool(ctx context.Context, tenantID, candidateID int64) error

	CheckAcceptable(ctx context.Context, tenantID, jobID int64) error
	Register(ctx context.Context, tenantID, jobID int64, source string, p store.Profile) (int64, error)
	Merge(ctx context.Context, tenantID, fromID, intoID int64) error
	MatchTarget(ctx context.Context, tenantID, jobID, candidateID int64) (store.Profile, error)
	SaveMatch(ctx context.Context, tenantID, jobID, candidateID int64, used store.Profile, model, promptVersion string, items []store.MatchItem) error
}

type handler struct {
	store    Store
	ai       ai.Provider
	demoMode bool
	recorded *ai.Recording
}

func New(s Store, provider ai.Provider, demoMode bool) *echo.Echo {
	h := &handler{store: s, ai: provider, demoMode: demoMode, recorded: ai.LoadRecording()}
	e := echo.New()
	e.HideBanner = true
	e.HTTPErrorHandler = handleError
	e.Use(middleware.Recover())
	e.Use(middleware.BodyLimit("1M"))

	api := e.Group("/api")
	api.GET("/health", h.health)
	api.GET("/summary", h.summary)
	api.POST("/demo/reset", h.resetDemo)
	api.GET("/jobs", h.listJobs)
	api.POST("/jobs", h.createJob)
	api.GET("/jobs/:id", h.getJob)
	api.PATCH("/jobs/:id", h.changeJobStatus)
	api.PUT("/jobs/:id/must-requirements", h.setMustRequirements)
	api.POST("/jobs/:id/simulate", h.simulate)
	api.POST("/jobs/:id/applications", h.addToSelection)
	api.GET("/ai", h.aiInfo)
	api.GET("/samples/:file", h.samplePDF)
	api.POST("/jobs/:id/match", h.match)
	api.GET("/candidates", h.listCandidates)
	api.POST("/candidates", h.registerCandidate)
	api.POST("/candidates/:id/merge", h.mergeCandidate)
	api.GET("/candidates/:id", h.getCandidate)
	api.PUT("/candidates/:id", h.confirmCandidate)
	api.PATCH("/applications/:id", h.changeStatus)
	api.GET("/talent-pool", h.listPool)
	api.GET("/excluded", h.listExcluded)
	api.DELETE("/talent-pool/:id", h.removeFromPool)
	return e
}

func (h *handler) health(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 2*time.Second)
	defer cancel()
	if err := h.store.Ping(ctx); err != nil {
		return newError(http.StatusServiceUnavailable, "db_unavailable", "データベースに接続できません。")
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

type summaryResponse struct {
	store.Summary
	DemoMode bool `json:"demoMode"`
}

func (h *handler) summary(c echo.Context) error {
	s, err := h.store.Summary(c.Request().Context(), TenantID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, summaryResponse{s, h.demoMode})
}

func (h *handler) resetDemo(c echo.Context) error {
	if !h.demoMode {
		return newError(http.StatusForbidden, "demo_disabled", "デモモードが無効のため、初期化できません。")
	}
	if err := h.store.Reset(c.Request().Context(), TenantID, demo.Sample()); err != nil {
		return err
	}
	return h.summary(c)
}

type apiError struct {
	status  int
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *apiError) Error() string { return e.Code + ": " + e.Message }

func newError(status int, code, message string) error {
	return &apiError{status, code, message}
}

// handleError は内部エラーの詳細をログだけに残し、画面には返さない。
func handleError(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}
	res := &apiError{http.StatusInternalServerError, "internal", "処理に失敗しました。時間をおいて再度お試しください。"}
	var ae *apiError
	var he *echo.HTTPError
	switch {
	case errors.As(err, &ae):
		res = ae
	case errors.As(err, &he):
		res = &apiError{he.Code, "http_error", http.StatusText(he.Code)}
	default:
		slog.Error("request failed", "method", c.Request().Method, "path", c.Path(), "error", err)
	}
	if err := c.JSON(res.status, map[string]any{"error": res}); err != nil {
		slog.Error("write response failed", "error", err)
	}
}
