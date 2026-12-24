package httpapi

import (
	"errors"
	"net/http"
	"slices"

	"github.com/labstack/echo/v4"

	"github.com/prettykid/tsunagu-ats/backend/internal/ai"
)

func (h *handler) aiInfo(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]any{"model": h.ai.Model(), "available": h.aiAvailable(), "recorded": !h.recorded.Empty(), "recordedModel": h.recorded.Model(), "samples": ai.Samples})
}

func (h *handler) aiAvailable() bool {
	_, mock := h.ai.(ai.Mock)
	return !mock
}

// provider は画面で選ばれた方法を返す。AIを使えないときに、黙って語句の一致へ切り替えない。
func (h *handler) provider(method string) (ai.Provider, error) {
	switch {
	case method == "keyword":
		return ai.Mock{}, nil
	case method == "recorded":
		return h.recorded, nil
	case method != "ai":
		return nil, invalid("判定方法を選択してください。")
	case !h.aiAvailable():
		return nil, invalid("APIキーがないため、AIは使えません。「語句の一致」を選択してください。")
	}
	return h.ai, nil
}

func (h *handler) samplePDF(c echo.Context) error {
	b := ai.SamplePDF(c.Param("file"))
	if b == nil {
		return newError(http.StatusNotFound, "not_found", "サンプルが見つかりません。")
	}
	return c.Blob(http.StatusOK, "application/pdf", b)
}

// registerCandidate は選択されたサンプルの職務経歴書から経歴を読み取って登録する。
// 実在の人の経歴書をAIに送らないよう、ファイルは受け取らない。
func (h *handler) registerCandidate(c echo.Context) error {
	ctx := c.Request().Context()
	var r struct {
		JobID  int64  `json:"jobId"`
		Source string `json:"source"`
		Sample string `json:"sample"`
		Method string `json:"method"`
	}
	if err := (&echo.DefaultBinder{}).BindBody(c, &r); err != nil || r.JobID < 1 {
		return invalid("応募先の求人を選択してください。")
	}
	if !slices.Contains([]string{"media", "agent", "referral"}, r.Source) {
		return invalid("応募経路を選択してください。")
	}
	pdf := ai.SamplePDF(r.Sample)
	if pdf == nil {
		return invalid("職務経歴書を選択してください。")
	}
	provider, err := h.provider(r.Method)
	if err != nil {
		return err
	}
	// 登録できない応募のためにAIを呼ばないよう、先に確認する。
	if err := h.store.CheckAcceptable(ctx, TenantID, r.JobID); err != nil {
		return jobError(err)
	}
	p, err := ai.Extract(ctx, provider, pdf)
	if err != nil {
		return aiError(err)
	}
	id, err := h.store.Register(ctx, TenantID, r.JobID, r.Source, p)
	if err != nil {
		return jobError(err)
	}
	d, err := h.store.GetCandidate(ctx, TenantID, id)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, d)
}

func (h *handler) mergeCandidate(c echo.Context) error {
	id, err := candidateID(c)
	if err != nil {
		return err
	}
	var r struct {
		IntoCandidateID int64 `json:"intoCandidateId"`
	}
	if err := (&echo.DefaultBinder{}).BindBody(c, &r); err != nil || r.IntoCandidateID < 1 {
		return invalid("応募者の指定が正しくありません。")
	}
	if err := h.store.Merge(c.Request().Context(), TenantID, id, r.IntoCandidateID); err != nil {
		return candidateError(err)
	}
	return h.respondCandidate(c, r.IntoCandidateID)
}

// match は応募者1名を求人の要件と照合する。
// 1名ずつ処理するため、途中で失敗しても、終わった人の判定は残る。
func (h *handler) match(c echo.Context) error {
	ctx := c.Request().Context()
	id, err := jobID(c)
	if err != nil {
		return err
	}
	var r struct {
		CandidateID int64  `json:"candidateId"`
		Method      string `json:"method"`
	}
	if err := (&echo.DefaultBinder{}).BindBody(c, &r); err != nil || r.CandidateID < 1 {
		return invalid("応募者の指定が正しくありません。")
	}
	provider, err := h.provider(r.Method)
	if err != nil {
		return err
	}
	job, err := h.store.GetJob(ctx, TenantID, id)
	if err != nil {
		return jobError(err)
	}
	p, err := h.store.MatchTarget(ctx, TenantID, id, r.CandidateID)
	if err != nil {
		return candidateError(err)
	}
	items, err := ai.Match(ctx, provider, p, job.Requirements)
	if err != nil {
		return aiError(err)
	}
	if err := h.store.SaveMatch(ctx, TenantID, id, r.CandidateID, p, provider.Model(), ai.PromptVersion, items); err != nil {
		return candidateError(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

func aiError(err error) error {
	switch {
	case errors.Is(err, ai.ErrUnreadable):
		return newError(http.StatusUnprocessableEntity, "unreadable", "経歴を読み取れませんでした。再度お試しください。")
	case errors.Is(err, ai.ErrQuota):
		return newError(http.StatusServiceUnavailable, "ai_quota", "AIの1日の利用上限に達しました。「語句の一致」に切り替えると、続けて確認できます。")
	case errors.Is(err, ai.ErrBusy):
		return newError(http.StatusServiceUnavailable, "ai_busy", "AIが混み合っています。1分ほど待つか、「語句の一致」に切り替えてください。")
	case errors.Is(err, ai.ErrAuth):
		return newError(http.StatusBadGateway, "ai_auth", "APIキーが正しくありません。.env の GEMINI_API_KEY を確認し、起動し直してください。")
	case errors.Is(err, ai.ErrNoRecord):
		return newError(http.StatusUnprocessableEntity, "no_record", "この経歴と要件の組み合わせには、保存済みのAIの結果がありません。ほかの方法を選択してください。")
	case errors.Is(err, ai.ErrFailed):
		return newError(http.StatusBadGateway, "ai_failed", "AIの処理に失敗しました。再度お試しください。")
	}
	return err
}
