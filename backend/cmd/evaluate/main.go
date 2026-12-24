// evaluate はAIの応答を recorded.json に保存し、人が決めた正解と比べて docs/accuracy.md を作る。
// 保存済みの応答は取得し直さない。1日の上限に達したら、翌日に続きから実行できる。
//
//	cd backend
//	go run ./cmd/evaluate             # 保存済みの応答だけで集計する
//	GEMINI_API_KEY=... go run ./cmd/evaluate -calls 20
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/prettykid/tsunagu-ats/backend/internal/ai"
	"github.com/prettykid/tsunagu-ats/backend/internal/store"
)

func main() {
	calls := flag.Int("calls", 0, "AIを呼び出す回数の上限")
	record := flag.String("record", "internal/ai/recorded.json", "応答の保存先")
	out := flag.String("out", "../docs/accuracy.md", "集計結果の保存先")
	flag.Parse()
	if err := run(*calls, *record, *out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(calls int, recordPath, outPath string) error {
	raw, err := os.ReadFile(recordPath)
	if err != nil {
		return err
	}
	rec, err := ai.ParseRecording(raw)
	if err != nil {
		return err
	}
	list, err := cases()
	if err != nil {
		return err
	}
	if calls > 0 {
		key := os.Getenv("GEMINI_API_KEY")
		if key == "" {
			return errors.New("GEMINI_API_KEY が設定されていません")
		}
		if err := collect(ai.New(key, rec.Source), rec, list, calls, recordPath); err != nil {
			fmt.Fprintln(os.Stderr, "途中で終了しました。保存済みの分だけを集計します:", err)
		}
	}
	var b bytes.Buffer
	if err := report(&b, rec, list); err != nil {
		return err
	}
	return os.WriteFile(outPath, b.Bytes(), 0o644)
}

// collect はまだ保存していない応答だけを取得し、1件ごとに保存する。
func collect(p ai.Provider, rec *ai.Recording, list []testCase, calls int, path string) error {
	r := ai.Recorder{Provider: p, To: rec, Date: time.Now().Format("2006-01-02")}
	left := calls
	do := func(label string, f func(context.Context) error) error {
		if left == 0 {
			return errors.New("指定した回数に達しました")
		}
		if left < calls {
			time.Sleep(7 * time.Second) // 短時間に続けて呼び出さない
		}
		left--
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		if err := f(ctx); err != nil {
			return fmt.Errorf("%s: %w", label, err)
		}
		fmt.Println("保存:", label)
		return save(path, rec)
	}
	for _, s := range ai.Samples {
		pdf := ai.SamplePDF(s.File)
		if rec.HasExtract(pdf) {
			continue
		}
		if err := do(s.File, func(ctx context.Context) error { _, err := ai.Extract(ctx, r, pdf); return err }); err != nil {
			return err
		}
	}
	for _, c := range list {
		p, err := c.input(rec)
		if err != nil {
			return err
		}
		if rec.HasMatch(p, c.reqs) {
			continue
		}
		if err := do(c.name+" / "+c.job, func(ctx context.Context) error { _, err := ai.Match(ctx, r, p, c.reqs); return err }); err != nil {
			return err
		}
	}
	return nil
}

// input は判定に渡す経歴を返す。PDFの場合は、同じ方法で読み取った結果を使う。
func (c testCase) input(p ai.Provider) (store.Profile, error) {
	if c.sample == "" {
		return c.profile, nil
	}
	return ai.Extract(context.Background(), p, ai.SamplePDF(c.sample))
}

func save(path string, rec *ai.Recording) error {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(rec); err != nil {
		return err
	}
	return os.WriteFile(path, b.Bytes(), 0o644)
}
