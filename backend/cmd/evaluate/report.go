package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/prettykid/tsunagu-ats/backend/internal/ai"
	"github.com/prettykid/tsunagu-ats/backend/internal/store"
)

var verdicts = []string{met, unmet, unknown}

type miss struct{ name, job, text, want, got, evidence string }

type tally struct {
	cases, items, correct int
	table                 map[[2]string]int // [正解, 判定]
	misses                []miss
}

func newTally() tally { return tally{table: map[[2]string]int{}} }

func (t *tally) add(c testCase, got []store.MatchItem) {
	t.cases++
	for i, want := range c.want {
		t.items++
		t.table[[2]string{want, got[i].Verdict}]++
		if got[i].Verdict == want {
			t.correct++
		} else {
			t.misses = append(t.misses, miss{c.name, c.job, c.reqs[i].Text, want, got[i].Verdict, got[i].Evidence})
		}
	}
}

// falseMet は、満たすとはいえない要件を満たすと判定した件数。見落としにつながるため、最も重い誤りとして扱う。
func (t tally) falseMet() int {
	return t.table[[2]string{unmet, met}] + t.table[[2]string{unknown, met}]
}

func (t tally) rate() string {
	if t.items == 0 {
		return "未測定"
	}
	return fmt.Sprintf("%d件中 %d件（%.0f%%）", t.items, t.correct, 100*float64(t.correct)/float64(t.items))
}

func evaluate(p ai.Provider, list []testCase) (tally, error) {
	t := newTally()
	for _, c := range list {
		in, err := c.input(p)
		if err == nil {
			var got []store.MatchItem
			if got, err = ai.Match(context.Background(), p, in, c.reqs); err == nil {
				t.add(c, got)
			}
		}
		if err != nil && !errors.Is(err, ai.ErrNoRecord) {
			return t, err
		}
	}
	return t, nil
}

func report(w io.Writer, rec *ai.Recording, list []testCase) error {
	gemini, err := evaluate(rec, list)
	if err != nil {
		return err
	}
	// 同じ組み合わせで比べるため、語句の一致もAIで測った分だけを集計する。
	measured := slices.DeleteFunc(slices.Clone(list), func(c testCase) bool {
		in, err := c.input(rec)
		return err != nil || !rec.HasMatch(in, c.reqs)
	})
	if len(measured) == 0 {
		measured = list
	}
	keyword, err := evaluate(ai.Mock{}, measured)
	if err != nil {
		return err
	}
	p := func(format string, a ...any) { fmt.Fprintf(w, format+"\n", a...) }
	p("# 判定の精度\n\n`backend/cmd/evaluate` が作成したファイルです。手では編集しません。\n")
	p("## 測り方\n")
	p("- 架空の応募者と求人の組み合わせ%d件のうち、%d件をGeminiで測定しました。1件につき要件は4つあります。", len(list), gemini.cases)
	p("- 正解は、判定の基準（[仕様書](spec.md)の6章）に沿って開発時に決めたものです。採用担当者による確認は受けていません。")
	p("- 「リード」という記載だけでは、評価や育成を含む「マネジメント」の経験とは判断しない方針です。ここは人によって意見が分かれます。")
	p("- 1つの組み合わせにつき1回だけ測りました。同じ入力でも、AIの応答は変わることがあります。")
	p("- 件数が少なく、文章も短いため、実際の職務経歴書での精度を示すものではありません。")
	p("- モデルは `%s`、指示文の版は `%s` です。Goのコードによる検証を通した後の結果です。\n", rec.Source, ai.PromptVersion)
	p("## 結果\n")
	p("| 方法 | 正解との一致 | 満たすとはいえないのに「充足」とした件数 |\n| --- | --- | --- |")
	p("| Gemini | %s | %s |", gemini.rate(), countText(gemini, gemini.falseMet()))
	p("| 語句の一致（AIではない） | %s | %s |\n", keyword.rate(), countText(keyword, keyword.falseMet()))
	p("語句の一致の規則は、このサンプルデータに合わせて作りました。ほかの文章では、これより低くなります。\n")
	section(p, "Gemini", gemini)
	section(p, "語句の一致", keyword)
	return nil
}

func countText(t tally, n int) string {
	if t.items == 0 {
		return "未測定"
	}
	return fmt.Sprintf("%d件", n)
}

func section(p func(string, ...any), title string, t tally) {
	if t.items == 0 {
		return
	}
	label := map[string]string{met: "充足", unmet: "不足", unknown: "不明"}
	p("## %sの内訳\n", title)
	p("| 正解 ＼ 判定 | 充足 | 不足 | 不明 |\n| --- | --- | --- | --- |")
	for _, want := range verdicts {
		row := []string{label[want]}
		for _, got := range verdicts {
			row = append(row, fmt.Sprint(t.table[[2]string{want, got}]))
		}
		p("| %s |", strings.Join(row, " | "))
	}
	p("\n### 正解と異なる判定（%d件）\n", len(t.misses))
	if len(t.misses) == 0 {
		p("ありません。\n")
		return
	}
	p("| 応募者 | 求人 | 要件 | 正解 | 判定 | 根拠 |\n| --- | --- | --- | --- | --- | --- |")
	for _, m := range t.misses {
		p("| %s | %s | %s | %s | %s | %s |", m.name, m.job, m.text, label[m.want], label[m.got], strings.ReplaceAll(m.evidence, "|", "｜"))
	}
	p("")
}
