package httpapi

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/prettykid/tsunagu-ats/backend/internal/simulator"
)

func (h *handler) simulate(c echo.Context) error {
	job, must, err := h.bindMust(c)
	if err != nil {
		return err
	}
	var reqs []simulator.Requirement
	for _, q := range job.Requirements {
		reqs = append(reqs, simulator.Requirement{ID: q.ID, Must: q.Kind == "must"})
	}
	pool, err := h.store.PoolCandidates(c.Request().Context(), TenantID, job.ID)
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
