// Package career は職務経歴の期間を計算する。
package career

import (
	"fmt"
	"slices"
	"time"
)

var jst = time.FixedZone("JST", 9*60*60)

// Period は "2006-01" 形式の開始・終了年月。End が空の場合は在職中を表す。
type Period struct{ Start, End string }

// Month は年月を通算の月数に変換する。
func Month(ym string) (int, error) {
	t, err := time.Parse("2006-01", ym)
	if err != nil {
		return 0, fmt.Errorf("年月 %q が正しくありません", ym)
	}
	return t.Year()*12 + int(t.Month()), nil
}

// CurrentMonth は日本時間の今月を通算の月数で返す。
func CurrentMonth(now time.Time) int {
	now = now.In(jst)
	return now.Year()*12 + int(now.Month())
}

// TotalMonths は重複する期間を1回だけ数えた総経験月数を返す。
// 開始年月が不明な経歴は計算に含めない。
func TotalMonths(periods []Period, now time.Time) int {
	type span struct{ from, to int }
	var spans []span
	for _, p := range periods {
		from, err := Month(p.Start)
		if err != nil {
			continue
		}
		to := CurrentMonth(now)
		if p.End != "" {
			if to, err = Month(p.End); err != nil {
				continue
			}
		}
		if from <= to {
			spans = append(spans, span{from, to})
		}
	}
	slices.SortFunc(spans, func(a, b span) int { return a.from - b.from })
	total, counted := 0, 0
	for _, s := range spans {
		from := max(s.from, counted+1)
		if s.to >= from {
			total += s.to - from + 1
			counted = s.to
		}
	}
	return total
}
