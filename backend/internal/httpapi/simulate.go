package httpapi

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/prettykid/tsunagu-ats/backend/internal/simulator"
)

func (h *handler) simulate(c echo.Context) error {
	id, err := jobID(c)
	if err != nil {
		return err
	}
	var r struct {
		MustRequirementIDs []int64 `json:"mustRequirementIds"`
	}
	if err := (&echo.DefaultBinder{}).BindBody(c, &r); err != nil {
		return invalid("入力の形式が正しくありません。")
	}
	ctx := c.Request().Context()
	job, err := h.store.GetJob(ctx, TenantID, id)
	if err != nil {
		return jobError(err)
	}
	var reqs []simulator.Requirement
	known := map[int64]bool{}
	for _, q := range job.Requirements {
		reqs = append(reqs, simulator.Requirement{ID: q.ID, Must: q.Kind == "must"})
		known[q.ID] = true
	}
	must := map[int64]bool{}
	for _, rid := range r.MustRequirementIDs {
		if !known[rid] {
			return invalid("この求人にない要件が含まれています。画面を再読み込みしてください。")
		}
		must[rid] = true
	}
	if len(must) == 0 {
		return invalid("必須要件を1件以上残してください。")
	}
	pool, err := h.store.PoolCandidates(ctx, TenantID, id)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, simulator.Run(reqs, must, pool))
}

func (h *handler) addToSelection(c echo.Context) error {
	id, err := jobID(c)
	if err != nil {
		return err
	}
	var r struct {
		CandidateID int64 `json:"candidateId"`
	}
	if err := (&echo.DefaultBinder{}).BindBody(c, &r); err != nil || r.CandidateID < 1 {
		return invalid("応募者の指定が正しくありません。")
	}
	if err := h.store.AddToSelection(c.Request().Context(), TenantID, id, r.CandidateID); err != nil {
		return jobError(err)
	}
	return h.respondJob(c, http.StatusCreated, id)
}
