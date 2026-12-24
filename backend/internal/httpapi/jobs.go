package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/labstack/echo/v4"

	"github.com/prettykid/tsunagu-ats/backend/internal/store"
)

const (
	maxTitle        = 100
	maxDescription  = 2000
	maxRequirements = 6
	maxRequirement  = 200
)

type jobRequest struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	Requirements []struct {
		Kind string `json:"kind"`
		Text string `json:"text"`
	} `json:"requirements"`
}

func (r jobRequest) validate() (store.JobInput, error) {
	in := store.JobInput{
		Title:       strings.TrimSpace(r.Title),
		Description: strings.TrimSpace(r.Description),
	}
	switch {
	case in.Title == "":
		return in, invalid("職種名を入力してください。")
	case utf8.RuneCountInString(in.Title) > maxTitle:
		return in, invalid(fmt.Sprintf("職種名は%d文字以内で入力してください。", maxTitle))
	case utf8.RuneCountInString(in.Description) > maxDescription:
		return in, invalid(fmt.Sprintf("仕事内容は%d文字以内で入力してください。", maxDescription))
	case len(r.Requirements) > maxRequirements:
		return in, invalid(fmt.Sprintf("要件は必須と歓迎を合わせて%d件までです。", maxRequirements))
	}
	seen := map[string]bool{}
	hasMust := false
	for _, q := range r.Requirements {
		text := strings.TrimSpace(q.Text)
		switch {
		case q.Kind != "must" && q.Kind != "want":
			return in, invalid("要件の種類が正しくありません。")
		case text == "":
			return in, invalid("空の要件は登録できません。")
		case utf8.RuneCountInString(text) > maxRequirement:
			return in, invalid(fmt.Sprintf("要件は1件%d文字以内で入力してください。", maxRequirement))
		case seen[text]:
			return in, invalid(fmt.Sprintf("要件「%s」が重複しています。", text))
		}
		seen[text] = true
		hasMust = hasMust || q.Kind == "must"
		in.Requirements = append(in.Requirements, store.Requirement{Kind: q.Kind, Text: text})
	}
	if !hasMust {
		return in, invalid("必須要件を1件以上入力してください。")
	}
	return in, nil
}

func invalid(message string) error {
	return newError(http.StatusBadRequest, "invalid_input", message)
}

func (h *handler) listJobs(c echo.Context) error {
	jobs, err := h.store.ListJobs(c.Request().Context(), TenantID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"jobs": jobs, "limit": store.MaxOpenJobs})
}

func (h *handler) getJob(c echo.Context) error {
	id, err := jobID(c)
	if err != nil {
		return err
	}
	return h.respondJob(c, http.StatusOK, id)
}

func (h *handler) createJob(c echo.Context) error {
	in, err := bindJob(c)
	if err != nil {
		return err
	}
	id, err := h.store.CreateJob(c.Request().Context(), TenantID, in)
	if err != nil {
		return jobError(err)
	}
	return h.respondJob(c, http.StatusCreated, id)
}

func (h *handler) changeJobStatus(c echo.Context) error {
	id, err := jobID(c)
	if err != nil {
		return err
	}
	var r struct {
		Status string `json:"status"`
	}
	if err := (&echo.DefaultBinder{}).BindBody(c, &r); err != nil || (r.Status != "open" && r.Status != "closed") {
		return invalid("募集状況が正しくありません。")
	}
	if err := h.store.SetJobStatus(c.Request().Context(), TenantID, id, r.Status); err != nil {
		return jobError(err)
	}
	return h.respondJob(c, http.StatusOK, id)
}

func (h *handler) setMustRequirements(c echo.Context) error {
	job, must, err := h.bindMust(c)
	if err != nil {
		return err
	}
	if err := h.store.SetMustRequirements(c.Request().Context(), TenantID, job.ID, must); err != nil {
		return jobError(err)
	}
	return h.respondJob(c, http.StatusOK, job.ID)
}

// bindMust は、必須とする要件IDを受け取り、その求人の要件かどうかを検査する。
func (h *handler) bindMust(c echo.Context) (store.JobDetail, map[int64]bool, error) {
	var job store.JobDetail
	id, err := jobID(c)
	if err != nil {
		return job, nil, err
	}
	var r struct {
		MustRequirementIDs []int64 `json:"mustRequirementIds"`
	}
	if err := (&echo.DefaultBinder{}).BindBody(c, &r); err != nil {
		return job, nil, invalid("入力の形式が正しくありません。")
	}
	if job, err = h.store.GetJob(c.Request().Context(), TenantID, id); err != nil {
		return job, nil, jobError(err)
	}
	must := map[int64]bool{}
	for _, rid := range r.MustRequirementIDs {
		if !slices.ContainsFunc(job.Requirements, func(q store.Requirement) bool { return q.ID == rid }) {
			return job, nil, invalid("この求人にない要件が含まれています。画面を再読み込みしてください。")
		}
		must[rid] = true
	}
	if len(must) == 0 {
		return job, nil, invalid("必須要件を1件以上残してください。")
	}
	return job, must, nil
}

func (h *handler) respondJob(c echo.Context, status int, id int64) error {
	d, err := h.store.GetJob(c.Request().Context(), TenantID, id)
	if err != nil {
		return jobError(err)
	}
	return c.JSON(status, d)
}

func bindJob(c echo.Context) (store.JobInput, error) {
	var r jobRequest
	if err := (&echo.DefaultBinder{}).BindBody(c, &r); err != nil {
		return store.JobInput{}, invalid("入力の形式が正しくありません。")
	}
	return r.validate()
}

func jobID(c echo.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, jobError(store.ErrNotFound)
	}
	return id, nil
}

func jobError(err error) error {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return newError(http.StatusNotFound, "not_found", "求人が見つかりません。")
	case errors.Is(err, store.ErrJobLimit):
		return newError(http.StatusConflict, "limit_exceeded", fmt.Sprintf("同時に募集できる求人は%d件までです。", store.MaxOpenJobs))
	case errors.Is(err, store.ErrActiveLimit):
		return newError(http.StatusConflict, "limit_exceeded", fmt.Sprintf("選考中の応募者は1求人につき%d名までです。", store.MaxActivePerJob))
	case errors.Is(err, store.ErrJobClosed):
		return newError(http.StatusConflict, "job_closed", "募集終了の求人には応募者を追加できません。")
	case errors.Is(err, store.ErrNotEligible):
		return newError(http.StatusConflict, "not_eligible", "この応募者は追加できません。すでに選考中か、タレントプールから外れた可能性があります。")
	}
	return err
}
