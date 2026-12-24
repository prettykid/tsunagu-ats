// Package ai は職務経歴書からの経歴抽出と、要件ごとの判定を担当する。
// AIの出力はそのまま信用せず、sanitize と verify を通してから返す。
package ai

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/prettykid/tsunagu-ats/backend/internal/career"
	"github.com/prettykid/tsunagu-ats/backend/internal/store"
)

// PromptVersion は判定の指示文を変えたときに更新する。
const PromptVersion = "v1"

var (
	ErrUnreadable  = errors.New("ai: unreadable resume")
	ErrUnsupported = errors.New("ai: mock supports sample resumes only")
	ErrBusy        = errors.New("ai: rate limited or temporarily unavailable")
	ErrQuota       = errors.New("ai: daily quota exceeded")
	ErrAuth        = errors.New("ai: invalid api key")
	ErrNoRecord    = errors.New("ai: no recorded result")
	ErrFailed      = errors.New("ai: request failed")
)

// Resume は職務経歴書から読み取った内容。記載のない項目は空にする。
type Resume struct {
	Name        string       `json:"name"`
	Summary     string       `json:"summary"`
	Skills      []string     `json:"skills"`
	Experiences []Experience `json:"experiences"`
}

type Experience struct {
	Company     string `json:"company"`
	Role        string `json:"role"`
	StartYM     string `json:"start_ym"`
	EndYM       string `json:"end_ym"`
	Current     bool   `json:"is_current"`
	Description string `json:"description"`
}

type Judgement struct {
	RequirementID int64  `json:"requirement_id"`
	Verdict       string `json:"verdict"`
	Quote         string `json:"quote"`
}

// Provider はAIの呼び出しだけを担当する。
type Provider interface {
	Model() string
	extract(ctx context.Context, pdf []byte) (Resume, error)
	match(ctx context.Context, p store.Profile, reqs []store.Requirement) ([]Judgement, error)
}

// New は、APIキーがない場合にMockを使う。
func New(apiKey, model string) Provider {
	if apiKey == "" {
		return Mock{}
	}
	return newGemini(apiKey, model)
}

// Extract は職務経歴書を読み取り、保存できる形に整えて返す。
func Extract(ctx context.Context, a Provider, pdf []byte) (store.Profile, error) {
	r, err := a.extract(ctx, pdf)
	if err != nil {
		return store.Profile{}, err
	}
	p := sanitize(r, time.Now())
	if len(p.Experiences) == 0 && len(p.Skills) == 0 {
		return p, ErrUnreadable
	}
	return p, nil
}

// Match は要件ごとの判定を返す。結果は必ず要件と同じ数、同じ順になる。
func Match(ctx context.Context, a Provider, p store.Profile, reqs []store.Requirement) ([]store.MatchItem, error) {
	js, err := a.match(ctx, p, reqs)
	if err != nil {
		return nil, err
	}
	return verify(p, reqs, js), nil
}

// verify は、引用が経歴の中に実在しない判定と、総経験が要件の年数に届かないのに
// 満たすとした判定を unknown に変える。
func verify(p store.Profile, reqs []store.Requirement, js []Judgement) []store.MatchItem {
	sources := []string{p.Summary}
	for _, e := range p.Experiences {
		sources = append(sources, e.Role, e.Description)
	}
	sources = append(sources, p.Skills...)
	for i := range sources {
		sources[i] = compact(sources[i])
	}
	byID := map[int64]Judgement{}
	for _, j := range js {
		if _, dup := byID[j.RequirementID]; dup {
			j = Judgement{RequirementID: j.RequirementID} // 判定が矛盾しうるため採用しない
		}
		byID[j.RequirementID] = j
	}
	items := make([]store.MatchItem, len(reqs))
	for i, r := range reqs {
		items[i] = store.MatchItem{RequirementID: r.ID, Kind: r.Kind, Text: r.Text, Verdict: "unknown"}
		j := byID[r.ID]
		if j.Verdict == "met" && months(p.Experiences...) < needMonths(r.Text) {
			continue // 期間が重なる経歴の月数を二重に数えた可能性がある
		}
		quote := strings.TrimSpace(j.Quote)
		if (j.Verdict == "met" || j.Verdict == "unmet") && utf8.RuneCountInString(quote) <= 500 && found(sources, quote) {
			items[i].Verdict, items[i].Evidence = j.Verdict, quote
		}
	}
	return items
}

func found(sources []string, quote string) bool {
	q := compact(quote)
	if q == "" {
		return false
	}
	for _, s := range sources {
		if strings.Contains(s, q) {
			return true
		}
	}
	return false
}

// compact は改行や空白の違いだけで不一致にならないようにする。
func compact(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
}

func sanitize(r Resume, now time.Time) store.Profile {
	p := store.Profile{Name: cut(r.Name, 100), Summary: cut(r.Summary, 2000), Skills: []string{}, Experiences: []store.Experience{}}
	if p.Name == "" {
		p.Name = "氏名不明"
	}
	seen := map[string]bool{}
	for _, s := range r.Skills {
		s = strings.TrimSpace(s)
		key := strings.ToLower(s)
		if s == "" || utf8.RuneCountInString(s) > 50 || seen[key] || len(p.Skills) == 30 {
			continue
		}
		seen[key] = true
		p.Skills = append(p.Skills, s)
	}
	for _, e := range r.Experiences {
		if len(p.Experiences) == 20 {
			break
		}
		out := store.Experience{Company: cut(e.Company, 100), Role: cut(e.Role, 100), Description: cut(e.Description, 1900)}
		if out.Company == "" && out.Role == "" && out.Description == "" {
			continue
		}
		start, end := validMonth(e.StartYM, now), validMonth(e.EndYM, now)
		out.StartYM = start
		if !e.Current {
			out.EndYM = end
			// 終了年月の空欄は在職中を意味するため、読み取れなかったことを明示する。
			if end == "" || (start != "" && start > end) {
				out.EndYM = ""
				out.Description += "\n※終了年月を読み取れませんでした。確認して入力し、この行を削除してください。"
			}
		}
		p.Experiences = append(p.Experiences, out)
	}
	return p
}

func validMonth(ym string, now time.Time) string {
	m, err := career.Month(ym)
	if err != nil || m > career.CurrentMonth(now) {
		return ""
	}
	return ym
}

func cut(s string, n int) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// months は在籍月数の合計を返す。重なる期間は1回だけ数え、期間が不明な経歴は含めない。
func months(es ...store.Experience) int {
	ps := make([]career.Period, len(es))
	for i, e := range es {
		ps[i] = career.Period{Start: e.StartYM, End: e.EndYM}
	}
	return career.TotalMonths(ps, time.Now())
}

var yearsPattern = regexp.MustCompile(`(\d+)年以上`)

// needMonths は「3年以上」のような要件が求める月数を返す。年数の条件がなければ0となる。
func needMonths(text string) int {
	m := yearsPattern.FindStringSubmatch(text)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n * 12
}

func period(e store.Experience) string {
	if e.StartYM == "" {
		return "不明"
	}
	end := e.EndYM
	if end == "" {
		end = "現在"
	}
	return fmt.Sprintf("%s〜%s（%dか月）", e.StartYM, end, months(e))
}
