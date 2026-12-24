package ai

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"slices"

	"github.com/prettykid/tsunagu-ats/backend/internal/store"
)

//go:embed recorded.json
var recordedJSON []byte

// Recording は、実際のGeminiの応答を保存したもの。APIキーがなくても、AIの結果を確認できるようにする。
// 応答は手を加えずに保存し、使うときに通常の応答と同じ検証を通す。
type Recording struct {
	Source   string                     `json:"model"` // 応答を返したモデル
	Extracts map[string]RecordedExtract `json:"extracts"`
	Matches  map[string]RecordedMatch   `json:"matches"`
}

type RecordedExtract struct {
	Date   string `json:"date"`
	Resume Resume `json:"resume"`
}

type RecordedMatch struct {
	Date       string              `json:"date"`
	Judgements []RecordedJudgement `json:"judgements"`
}

// RecordedJudgement の Index は要件の順番。要件IDは初期化のたびに変わるため、保存しない。
type RecordedJudgement struct {
	Index   int    `json:"index"`
	Verdict string `json:"verdict"`
	Quote   string `json:"quote"`
}

func ParseRecording(b []byte) (*Recording, error) {
	r := &Recording{}
	if err := json.Unmarshal(b, r); err != nil {
		return nil, err
	}
	if r.Extracts == nil {
		r.Extracts = map[string]RecordedExtract{}
	}
	if r.Matches == nil {
		r.Matches = map[string]RecordedMatch{}
	}
	return r, nil
}

// LoadRecording は同梱した応答を返す。
func LoadRecording() *Recording {
	r, err := ParseRecording(recordedJSON)
	if err != nil {
		panic("ai: recorded.json が正しくありません: " + err.Error()) // テストで検出する
	}
	return r
}

func (r *Recording) Empty() bool { return len(r.Extracts) == 0 && len(r.Matches) == 0 }

func (r *Recording) Model() string { return "recorded:" + r.Source }

func (r *Recording) extract(_ context.Context, pdf []byte) (Resume, error) {
	e, ok := r.Extracts[extractKey(pdf)]
	if !ok {
		return Resume{}, ErrNoRecord
	}
	return e.Resume, nil
}

func (r *Recording) match(_ context.Context, p store.Profile, reqs []store.Requirement) ([]Judgement, error) {
	m, ok := r.Matches[matchKey(p, reqs)]
	if !ok {
		return nil, ErrNoRecord
	}
	var js []Judgement
	for _, j := range m.Judgements {
		if j.Index >= 0 && j.Index < len(reqs) {
			js = append(js, Judgement{reqs[j.Index].ID, j.Verdict, j.Quote})
		}
	}
	return js, nil
}

// HasExtract と HasMatch は、すでに保存した応答をもう一度取得しないために使う。
func (r *Recording) HasExtract(pdf []byte) bool {
	_, ok := r.Extracts[extractKey(pdf)]
	return ok
}

func (r *Recording) HasMatch(p store.Profile, reqs []store.Requirement) bool {
	_, ok := r.Matches[matchKey(p, reqs)]
	return ok
}

// Recorder はAIを呼び出し、成功した応答を Recording に加える。
type Recorder struct {
	Provider
	To   *Recording
	Date string
}

func (r Recorder) extract(ctx context.Context, pdf []byte) (Resume, error) {
	res, err := r.Provider.extract(ctx, pdf)
	if err == nil {
		r.To.Extracts[extractKey(pdf)] = RecordedExtract{r.Date, res}
	}
	return res, err
}

func (r Recorder) match(ctx context.Context, p store.Profile, reqs []store.Requirement) ([]Judgement, error) {
	js, err := r.Provider.match(ctx, p, reqs)
	if err != nil {
		return js, err
	}
	m := RecordedMatch{Date: r.Date, Judgements: []RecordedJudgement{}}
	for _, j := range js {
		i := slices.IndexFunc(reqs, func(q store.Requirement) bool { return q.ID == j.RequirementID })
		m.Judgements = append(m.Judgements, RecordedJudgement{i, j.Verdict, j.Quote})
	}
	r.To.Matches[matchKey(p, reqs)] = m
	return js, nil
}

func extractKey(pdf []byte) string { return key(string(pdf)) }

// matchKey は、AIに渡す内容が同じなら同じ値になる。氏名と会社名は渡さないため含めない。
func matchKey(p store.Profile, reqs []store.Requirement) string {
	parts := []string{compact(p.Summary)}
	skills := slices.Clone(p.Skills)
	slices.Sort(skills)
	parts = append(append(parts, "skills"), skills...)
	for _, e := range p.Experiences {
		parts = append(parts, "experience", e.StartYM, e.EndYM, compact(e.Role), compact(e.Description))
	}
	for _, r := range reqs {
		parts = append(parts, "requirement", r.Text)
	}
	return key(parts...)
}

// key は指示文の版を含む。指示文を変えたら、以前の応答は使わない。
func key(parts ...string) string {
	b, _ := json.Marshal(append([]string{PromptVersion}, parts...))
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:12])
}
