package career

import (
	"testing"
	"time"
)

func TestTotalMonths(t *testing.T) {
	now := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		in   []Period
		want int
	}{
		{"なし", nil, 0},
		{"1か月", []Period{{"2024-01", "2024-01"}}, 1},
		{"連続", []Period{{"2021-04", ""}, {"2018-04", "2021-03"}}, 105},
		{"一部が重複", []Period{{"2020-01", "2020-12"}, {"2020-07", "2021-06"}}, 18},
		{"完全に含まれる", []Period{{"2020-01", "2021-12"}, {"2020-03", "2020-05"}}, 24},
		{"空白期間", []Period{{"2020-01", "2020-03"}, {"2021-01", "2021-03"}}, 6},
		{"開始が不明", []Period{{"", "2021-03"}, {"2026-12", ""}}, 1},
	}
	for _, tt := range tests {
		if got := TotalMonths(tt.in, now); got != tt.want {
			t.Errorf("%s: %d, 期待値 %d", tt.name, got, tt.want)
		}
	}
	// 日本時間では翌年1月になる時刻
	if got := TotalMonths([]Period{{"2026-12", ""}}, time.Date(2026, 12, 31, 16, 0, 0, 0, time.UTC)); got != 2 {
		t.Errorf("日本時間の年越し: %d", got)
	}
}
