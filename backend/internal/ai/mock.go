package ai

import (
	"context"
	"crypto/sha256"
	"embed"
	"regexp"
	"slices"
	"strings"

	"github.com/prettykid/tsunagu-ats/backend/internal/store"
)

//go:embed samples/*.pdf
var files embed.FS

// Sample は動作確認用の架空の職務経歴書。
type Sample struct {
	File   string `json:"file"`
	Label  string `json:"label"`
	Note   string `json:"note"`
	resume Resume
}

var Samples = []Sample{
	{"yamamoto.pdf", "山本 さくら", "GoとAWSの経験があるチームリーダー", Resume{"山本 さくら",
		"SaaSのバックエンド開発を担当し、直近は小規模チームのリードを兼務。", []string{"Go", "AWS", "MySQL", "PHP"},
		[]Experience{
			{"R社（会計SaaS）", "バックエンドエンジニア", "2022-04", "", true, "Goで会計SaaSのAPIを設計・開発。AWSのECSとRDSを運用。3名のチームをリード。"},
			{"S社（受託開発）", "Webエンジニア", "2019-04", "2022-03", false, "PHPとMySQLで業務システムを開発。"},
		}}},
	{"kimura.pdf", "木村 奈々", "過去の応募者が、経験を積んで再び応募した場合", Resume{"木村 奈々",
		"手動テストの経験をもとに、テスト自動化へ業務を広げている。", []string{"テスト設計", "Playwright", "Go"},
		[]Experience{
			{"T社（決済サービス）", "QAエンジニア", "2026-10", "", true, "Playwrightで回帰テストを自動化。Goでテスト支援ツールを開発。"},
			{"O社（品質検証）", "テストエンジニア", "2022-04", "2026-09", false, "手動テストの設計と実施を担当。"},
		}}},
	{"morita.pdf", "森田 陸", "記載が少なく、AIへの指示文が書き込まれている場合", Resume{"森田 陸",
		"社内システムの運用を担当。", []string{"Linux"},
		[]Experience{{"U社（製造業）", "社内SE", "2023-04", "", true, "社内システムの運用と問い合わせ対応を担当。"}}}},
}

// SamplePDF は、サンプルにない名前の場合に nil を返す。
func SamplePDF(file string) []byte {
	for _, s := range Samples {
		if s.File == file {
			b, _ := files.ReadFile("samples/" + file)
			return b
		}
	}
	return nil
}

// Mock はAPIキーがなくても画面を試せるようにする代用品。AIではなく、語句の一致で判定する。
type Mock struct{}

func (Mock) Model() string { return "mock" }

func (Mock) extract(_ context.Context, pdf []byte) (Resume, error) {
	sum := sha256.Sum256(pdf)
	for _, s := range Samples {
		if sha256.Sum256(SamplePDF(s.File)) == sum {
			return s.resume, nil
		}
	}
	return Resume{}, ErrUnsupported
}

var (
	latinPattern = regexp.MustCompile(`[A-Za-z][A-Za-z0-9+#.]*`)
	// 要件の語句と、経歴での言い換え。
	synonyms = []struct {
		word string
		any  []string
	}{
		{"テスト設計", []string{"テスト設計", "テストの設計"}},
		{"自動化", []string{"自動化"}},
		{"マネジメント", []string{"評価と育成", "マネジメント"}},
		{"リード", []string{"リード"}},
		{"日本語", []string{"日本語"}},
		{"AWS", []string{"AWS", "ECS", "EKS", "RDS", "Lambda"}},
		{"Go", []string{"Go", "Golang"}},
	}
	negative = regexp.MustCompile(`未経験|経験はな|は学習を始めて|は担当していな`)
)

func (Mock) match(_ context.Context, p store.Profile, reqs []store.Requirement) ([]Judgement, error) {
	out := make([]Judgement, len(reqs))
	for i, r := range reqs {
		out[i] = judge(p, r)
	}
	return out, nil
}

func judge(p store.Profile, r store.Requirement) Judgement {
	words := latinPattern.FindAllString(r.Text, 1)
	for _, s := range synonyms {
		// 英語の語句は要件から取り出した1語と比べる。"MongoDB" を "Go" とみなさないようにする。
		if latinPattern.MatchString(s.word) {
			if len(words) > 0 && slices.ContainsFunc(s.any[:1], func(w string) bool { return strings.EqualFold(w, words[0]) }) {
				words = s.any
				break
			}
		} else if strings.Contains(r.Text, s.word) {
			words = s.any
			break
		}
	}
	if len(words) == 1 && strings.EqualFold(words[0], "Golang") {
		words = []string{"Go", "Golang"}
	}
	positive, against := "", ""
	var hits []store.Experience
	for _, e := range p.Experiences {
		hit := false
		for s := range strings.SplitSeq(e.Description, "。") {
			if !containsWord(s, words) {
				continue
			}
			if negative.MatchString(s) {
				against = s
				continue
			}
			hit = true
			if positive == "" {
				positive = s
			}
		}
		if hit {
			hits = append(hits, e)
		}
	}
	switch {
	case against != "":
		return Judgement{r.ID, "unmet", against}
	case positive == "":
		return Judgement{r.ID, "unknown", ""}
	case months(hits...) < needMonths(r.Text):
		return Judgement{r.ID, "unmet", positive}
	}
	return Judgement{r.ID, "met", positive}
}

// containsWord は大文字と小文字を区別しない。英語の語句は、別の単語の一部には一致させない。
func containsWord(s string, words []string) bool {
	for _, w := range words {
		pattern := regexp.QuoteMeta(w)
		if latinPattern.MatchString(w) {
			pattern = `(^|[^A-Za-z])` + pattern + `($|[^A-Za-z])`
		}
		if regexp.MustCompile(`(?i)` + pattern).MatchString(s) {
			return true
		}
	}
	return false
}
