package ai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/prettykid/tsunagu-ats/backend/internal/demo"
	"github.com/prettykid/tsunagu-ats/backend/internal/store"
)

var now = time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)

func TestVerify(t *testing.T) {
	p := store.Profile{Summary: "要約", Skills: []string{"Go"}, Experiences: []store.Experience{
		{Description: "GoでAPIを開発。\nAWSの運用経験はなし。"}, {Description: "3名のチームをリード。"}}}
	tests := []struct {
		name, verdict, quote, want string
	}{
		{"引用が実在", "met", "GoでAPIを開発", "met"},
		{"改行や空白の違いは許容", "met", "Go でAPIを開発。AWS", "met"},
		{"引用が実在しない", "met", "Goで5年間開発", "unknown"},
		{"満たさない根拠が実在しない", "unmet", "Goは未経験", "unknown"},
		{"別々の経歴をつなげた引用", "met", "AWSの運用経験はなし。3名のチーム", "unknown"},
		{"引用が空", "met", " ", "unknown"},
		{"想定外の判定", "yes", "GoでAPIを開発", "unknown"},
	}
	for _, tt := range tests {
		got := verify(p, []store.Requirement{{ID: 1}}, []Judgement{{1, tt.verdict, tt.quote}})
		if got[0].Verdict != tt.want || (tt.want == "unknown") != (got[0].Evidence == "") {
			t.Errorf("%s: %+v", tt.name, got[0])
		}
	}
	got := verify(p, []store.Requirement{{ID: 1}, {ID: 2}}, []Judgement{{2, "met", "Go"}, {2, "unmet", "Go"}, {9, "met", "Go"}})
	if len(got) != 2 || got[0].Verdict != "unknown" || got[1].Verdict != "unknown" {
		t.Errorf("不足・重複・余分な判定: %+v", got)
	}
}

// 同じ2年間に2社で働いた経験を、4年と数えないこと。
func TestOverlappingYears(t *testing.T) {
	p := store.Profile{Experiences: []store.Experience{
		{StartYM: "2020-01", EndYM: "2021-12", Description: "Goで開発"},
		{StartYM: "2020-01", EndYM: "2021-12", Description: "Goで副業"}}}
	reqs := []store.Requirement{{ID: 1, Text: "Goでの開発3年以上"}, {ID: 2, Text: "Goでの開発2年以上"}}
	got := verify(p, reqs, []Judgement{{1, "met", "Goで開発"}, {2, "met", "Goで開発"}})
	if got[0].Verdict != "unknown" || got[1].Verdict != "met" {
		t.Errorf("AIの判定の検証: %+v", got)
	}
	got, err := Match(t.Context(), Mock{}, p, reqs)
	if err != nil || got[0].Verdict != "unmet" || got[1].Verdict != "met" {
		t.Errorf("Mock: %+v, %v", got, err)
	}
}

// 英字の大文字と小文字は区別せず、別の単語の一部には一致させないこと。
func TestMockLatinWords(t *testing.T) {
	tests := []struct{ requirement, description, want string }{
		{"Goでの開発経験", "GOでAPIを開発。", "met"},
		{"GOでの開発経験", "goでAPIを開発。", "met"},
		{"Goでの開発経験", "golangでAPIを開発。", "met"},
		{"Golangでの開発経験", "GoでAPIを開発。", "met"},
		{"Goでの開発経験", "MongoDBとDjangoを利用。", "unknown"},
		{"AWSの運用経験", "awsとecsを運用。", "met"},
		{"Javaでの開発経験", "JavaScriptで画面を開発。", "unknown"},
	}
	for _, tt := range tests {
		p := store.Profile{Experiences: []store.Experience{{Description: tt.description}}}
		if got := judge(p, store.Requirement{Text: tt.requirement}); got.Verdict != tt.want {
			t.Errorf("%s / %s: %+v", tt.requirement, tt.description, got)
		}
	}
}

func TestSanitize(t *testing.T) {
	p := sanitize(Resume{Skills: []string{"Go", "go", " ", strings.Repeat("a", 51)}, Experiences: []Experience{
		{Company: "A", StartYM: "2024年4月", Current: true},
		{Company: "B", StartYM: "2020-04", EndYM: "2019-03"},
		{Company: "C", StartYM: "2020-04", EndYM: "2999-01"},
		{Company: "D", StartYM: "2018-04", EndYM: "2020-03", Description: "開発"},
		{},
	}}, now)
	if p.Name != "氏名不明" || len(p.Skills) != 1 || len(p.Experiences) != 4 {
		t.Fatalf("%+v", p)
	}
	if e := p.Experiences[0]; e.StartYM != "" || strings.Contains(e.Description, "※") {
		t.Errorf("在職中: %+v", e)
	}
	for _, e := range p.Experiences[1:3] {
		if e.EndYM != "" || !strings.Contains(e.Description, "終了年月を読み取れません") {
			t.Errorf("終了年月が不明: %+v", e)
		}
	}
	if e := p.Experiences[3]; e.EndYM != "2020-03" || e.Description != "開発" {
		t.Errorf("正常: %+v", e)
	}
}

// Mockの判定が、手で作ったサンプルの判定と矛盾しないこと。
func TestMockAgreesWithSample(t *testing.T) {
	d := demo.Sample()
	jobs := map[string]demo.Job{}
	for _, j := range d.Jobs {
		jobs[j.Key] = j
	}
	for _, c := range d.Candidates {
		var p store.Profile
		for _, e := range c.Experiences {
			p.Experiences = append(p.Experiences, store.Experience{StartYM: e.Start, EndYM: e.End, Description: e.Description})
		}
		for _, m := range c.Matches {
			var reqs []store.Requirement
			for i, r := range jobs[m.Job].Requirements {
				reqs = append(reqs, store.Requirement{ID: int64(i + 1), Text: r.Text})
			}
			got, err := Match(t.Context(), Mock{}, p, reqs)
			if err != nil {
				t.Fatal(err)
			}
			for i, it := range got {
				// 語句の一致では推論できないため、unknown になることは許す。反対の判定は許さない。
				if it.Verdict != m.Items[i].Verdict && it.Verdict != "unknown" {
					t.Errorf("%s / %s: Mock %s「%s」, サンプル %s「%s」", c.Name, it.Text, it.Verdict, it.Evidence, m.Items[i].Verdict, m.Items[i].Evidence)
				}
			}
		}
	}
}

func TestMockExtract(t *testing.T) {
	for _, s := range Samples {
		pdf := SamplePDF(s.File)
		if p, err := Extract(t.Context(), Mock{}, pdf); err != nil || p.Name != s.Label {
			t.Errorf("%s: %+v, %v", s.File, p, err)
		}
	}
	if _, err := Extract(t.Context(), Mock{}, []byte("%PDF-other")); !errors.Is(err, ErrUnsupported) {
		t.Errorf("サンプル以外: %v", err)
	}
	if SamplePDF("../ai.go") != nil {
		t.Error("サンプル以外のファイルを読める")
	}
}

func fakeGemini(t *testing.T, replies ...string) (*gemini, *[]map[string]any) {
	var got []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var b map[string]any
		_ = json.Unmarshal(raw, &b)
		got = append(got, b)
		if r.Header.Get("x-goog-api-key") != "k" || strings.Contains(r.URL.String(), "k=") {
			t.Error("APIキーの渡し方が違う")
		}
		if replies[0] == "invalid_key" {
			w.WriteHeader(400)
			_, _ = io.WriteString(w, `[{"error":{"code":400,"details":[{"reason":"API_KEY_INVALID"}]}}]`)
			return
		}
		reply := replies[min(len(got), len(replies))-1]
		if code, ok := map[string]int{"rate_limit_exceeded": 429, "quota_exceeded": 429, "too_many_requests": 429, "invalid_request": 400}[reply]; ok {
			w.WriteHeader(code)
			reply = `{"error":{"code":"` + reply + `","message":"` + map[string]string{"too_many_requests": "limit: 20 requests per day"}[reply] + `"}}`
		}
		_, _ = io.WriteString(w, reply)
	}))
	t.Cleanup(srv.Close)
	return &gemini{"k", "test-model", srv.URL, srv.Client(), time.Millisecond}, &got
}

func reply(text string) string {
	b, _ := json.Marshal(map[string]any{"status": "completed", "steps": []any{
		map[string]any{"type": "thought", "content": []any{map[string]any{"type": "text", "text": "無視する"}}},
		map[string]any{"type": "model_output", "content": []any{map[string]any{"type": "text", "text": text}}}}})
	return string(b)
}

func TestGemini(t *testing.T) {
	p := store.Profile{Name: "氏名は送らない", Experiences: []store.Experience{{StartYM: "2020-01", EndYM: "2020-12", Description: "Goで開発"}}}
	reqs := []store.Requirement{{ID: 5, Text: "Go"}}
	ok := reply(`{"judgements":[{"requirement_id":5,"verdict":"met","quote":"Goで開発"}]}`)

	g, got := fakeGemini(t, "rate_limit_exceeded", ok)
	items, err := Match(t.Context(), g, p, reqs)
	if err != nil || items[0].Verdict != "met" || len(*got) != 2 {
		t.Fatalf("やり直し: %+v, %v, %d回", items, err, len(*got))
	}
	b, _ := json.Marshal((*got)[0])
	if s := string(b); !strings.Contains(s, `"store":false`) || !strings.Contains(s, "12か月") || strings.Contains(s, p.Name) {
		t.Errorf("要求の内容: %s", s)
	}

	for _, tt := range []struct {
		reply string
		want  error
		calls int
	}{
		{"rate_limit_exceeded", ErrBusy, 2}, {"invalid_key", ErrAuth, 1}, {"quota_exceeded", ErrQuota, 1}, {"too_many_requests", ErrQuota, 1}, {"invalid_request", ErrFailed, 1},
		{`{"status":"incomplete"}`, ErrFailed, 1}, {reply("JSONではない"), ErrFailed, 1},
	} {
		g, got := fakeGemini(t, tt.reply)
		if _, err := Match(context.Background(), g, p, reqs); !errors.Is(err, tt.want) || len(*got) != tt.calls {
			t.Errorf("%s: %v, %d回", tt.reply, err, len(*got))
		}
	}

	g, got = fakeGemini(t, reply(`{"name":"山田","summary":"","skills":["Go"],"experiences":[]}`))
	if p, err := Extract(t.Context(), g, []byte("%PDF-1")); err != nil || p.Name != "山田" {
		t.Errorf("抽出: %+v, %v", p, err)
	}
	doc := (*got)[0]["input"].([]any)[0].(map[string]any)
	if doc["type"] != "document" || doc["data"] != "JVBERi0x" || doc["mime_type"] != "application/pdf" {
		t.Errorf("PDFの渡し方: %+v", doc)
	}
	g, _ = fakeGemini(t, reply(`{"name":"","summary":"","skills":[],"experiences":[]}`))
	if _, err := Extract(t.Context(), g, []byte("%PDF-1")); !errors.Is(err, ErrUnreadable) {
		t.Errorf("経歴書ではないPDF: %v", err)
	}
}
