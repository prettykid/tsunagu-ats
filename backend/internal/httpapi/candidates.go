package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/labstack/echo/v4"

	"github.com/prettykid/tsunagu-ats/backend/internal/career"
	"github.com/prettykid/tsunagu-ats/backend/internal/store"
)

const (
	maxName        = 100
	maxSummary     = 2000
	maxExperiences = 20
	maxSkills      = 30
	maxSkill       = 50
	maxReason      = 500
)

// validateProfile は前後の空白を取り除き、入力を検査する。
func validateProfile(p store.Profile, now time.Time) (store.Profile, error) {
	tooLong := func(s string, n int) bool { return utf8.RuneCountInString(s) > n }
	out := store.Profile{Name: strings.TrimSpace(p.Name), Summary: strings.TrimSpace(p.Summary),
		Skills: []string{}, Experiences: []store.Experience{}}
	switch {
	case out.Name == "":
		return out, invalid("氏名を入力してください。")
	case tooLong(out.Name, maxName):
		return out, invalid(fmt.Sprintf("氏名は%d文字以内で入力してください。", maxName))
	case tooLong(out.Summary, maxSummary):
		return out, invalid(fmt.Sprintf("要約は%d文字以内で入力してください。", maxSummary))
	case len(p.Experiences) > maxExperiences:
		return out, invalid(fmt.Sprintf("経歴は%d件までです。", maxExperiences))
	case len(p.Skills) > maxSkills:
		return out, invalid(fmt.Sprintf("スキルは%d件までです。", maxSkills))
	}
	for i, e := range p.Experiences {
		e = store.Experience{Company: strings.TrimSpace(e.Company), Role: strings.TrimSpace(e.Role),
			StartYM: strings.TrimSpace(e.StartYM), EndYM: strings.TrimSpace(e.EndYM), Description: strings.TrimSpace(e.Description)}
		label := fmt.Sprintf("経歴%d件目の", i+1)
		if e.Company == "" {
			return out, invalid(label + "会社名を入力してください。")
		}
		if tooLong(e.Company, maxName) || tooLong(e.Role, maxName) || tooLong(e.Description, maxSummary) {
			return out, invalid(label + "文字数が多すぎます。")
		}
		months := map[string]int{}
		for _, ym := range []string{e.StartYM, e.EndYM} {
			if ym == "" {
				continue
			}
			m, err := career.Month(ym)
			if err != nil {
				return out, invalid(label + "年月は「2024-04」の形式で入力してください。")
			}
			if m > career.CurrentMonth(now) {
				return out, invalid(label + "年月に未来の日付は指定できません。")
			}
			months[ym] = m
		}
		if e.StartYM != "" && e.EndYM != "" && months[e.StartYM] > months[e.EndYM] {
			return out, invalid(label + "終了年月が開始年月より前になっています。")
		}
		out.Experiences = append(out.Experiences, e)
	}
	seen := map[string]bool{}
	for _, name := range p.Skills {
		name = strings.TrimSpace(name)
		// DBの照合順序に合わせ、大文字と小文字を区別しない。
		key := strings.ToLower(name)
		if name == "" || seen[key] {
			continue
		}
		if tooLong(name, maxSkill) {
			return out, invalid(fmt.Sprintf("スキルは1件%d文字以内で入力してください。", maxSkill))
		}
		seen[key] = true
		out.Skills = append(out.Skills, name)
	}
	return out, nil
}

func (h *handler) listCandidates(c echo.Context) error {
	list, err := h.store.ListApplications(c.Request().Context(), TenantID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"applications": list})
}

func (h *handler) getCandidate(c echo.Context) error {
	id, err := candidateID(c)
	if err != nil {
		return err
	}
	return h.respondCandidate(c, id)
}

func (h *handler) confirmCandidate(c echo.Context) error {
	id, err := candidateID(c)
	if err != nil {
		return err
	}
	var p store.Profile
	if err := (&echo.DefaultBinder{}).BindBody(c, &p); err != nil {
		return invalid("入力の形式が正しくありません。")
	}
	if p, err = validateProfile(p, time.Now()); err != nil {
		return err
	}
	if err := h.store.ConfirmCandidate(c.Request().Context(), TenantID, id, p); err != nil {
		return candidateError(err)
	}
	return h.respondCandidate(c, id)
}

func (h *handler) changeStatus(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return candidateError(store.ErrNotFound)
	}
	var r struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	if err := (&echo.DefaultBinder{}).BindBody(c, &r); err != nil {
		return invalid("入力の形式が正しくありません。")
	}
	r.Reason = strings.TrimSpace(r.Reason)
	rejected := r.Status == "pooled" || r.Status == "rejected"
	switch {
	case !rejected && !slices.Contains([]string{"first_interview", "final_interview", "offer"}, r.Status):
		return invalid("選考状況が正しくありません。")
	case rejected && r.Reason == "":
		return invalid("不採用の理由を入力してください。")
	case utf8.RuneCountInString(r.Reason) > maxReason:
		return invalid(fmt.Sprintf("理由は%d文字以内で入力してください。", maxReason))
	}
	candidate, err := h.store.ChangeStatus(c.Request().Context(), TenantID, id, r.Status, r.Reason)
	if err != nil {
		return candidateError(err)
	}
	return h.respondCandidate(c, candidate)
}

func (h *handler) listPool(c echo.Context) error {
	list, err := h.store.ListPool(c.Request().Context(), TenantID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"members": list, "limit": store.MaxTalentPool})
}

func (h *handler) listExcluded(c echo.Context) error {
	list, err := h.store.ListExcluded(c.Request().Context(), TenantID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"members": list})
}

func (h *handler) removeFromPool(c echo.Context) error {
	id, err := candidateID(c)
	if err != nil {
		return err
	}
	if err := h.store.RemoveFromPool(c.Request().Context(), TenantID, id); err != nil {
		return candidateError(err)
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *handler) respondCandidate(c echo.Context, id int64) error {
	d, err := h.store.GetCandidate(c.Request().Context(), TenantID, id)
	if err != nil {
		return candidateError(err)
	}
	return c.JSON(http.StatusOK, d)
}

func candidateID(c echo.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, candidateError(store.ErrNotFound)
	}
	return id, nil
}

func candidateError(err error) error {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return newError(http.StatusNotFound, "not_found", "応募者が見つかりません。")
	case errors.Is(err, store.ErrNotConfirmed):
		return newError(http.StatusConflict, "not_confirmed", "経歴の内容を確定してから、選考を進めてください。")
	case errors.Is(err, store.ErrNotMatchable):
		return newError(http.StatusConflict, "not_matchable", "この応募者は、この求人の照合の対象ではありません。")
	case errors.Is(err, store.ErrStale):
		return newError(http.StatusConflict, "stale", "照合中に経歴が変更されました。もう一度照合してください。")
	case errors.Is(err, store.ErrConfirmed):
		return newError(http.StatusConflict, "already_confirmed", "すでに確定した応募者はまとめられません。")
	case errors.Is(err, store.ErrInSelection):
		return newError(http.StatusConflict, "in_selection", "登録済みの人が選考中または内定のため、まとめられません。")
	case errors.Is(err, store.ErrApplied):
		return newError(http.StatusConflict, "already_applied", "登録済みの人は、この求人にすでに応募しています。")
	case errors.Is(err, store.ErrInvalidTransition):
		return newError(http.StatusConflict, "invalid_transition", "選考状況がすでに変わっています。画面を再読み込みしてください。")
	case errors.Is(err, store.ErrPoolLimit):
		return newError(http.StatusConflict, "limit_exceeded", fmt.Sprintf("タレントプールは%d名までです。", store.MaxTalentPool))
	}
	return err
}
