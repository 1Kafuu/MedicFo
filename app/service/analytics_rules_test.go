package service

import "testing"

func TestNormalizeAnalyticsLimit(t *testing.T) {
	cases := map[int]int{-5: 10, 0: 10, 15: 15, 50: 50, 999: 50}
	for in, want := range cases {
		if got := NormalizeAnalyticsLimit(in); got != want {
			t.Errorf("NormalizeAnalyticsLimit(%d) = %d, want %d", in, got, want)
		}
	}
}

func TestNormalizeAnalyticsPeriod(t *testing.T) {
	cases := []struct {
		in     string
		want   string
		wantOK bool
	}{
		{"", "day", true},
		{"day", "day", true},
		{"MONTH", "month", true},
		{"week", "", false},
	}

	for _, tc := range cases {
		got, ok := NormalizeAnalyticsPeriod(tc.in)
		if got != tc.want || ok != tc.wantOK {
			t.Errorf("NormalizeAnalyticsPeriod(%q) = (%q, %v), want (%q, %v)", tc.in, got, ok, tc.want, tc.wantOK)
		}
	}
}

func TestParseDateRange(t *testing.T) {
	from, to, errs := ParseDateRange("2026-11-01", "2026-11-01")
	if len(errs) != 0 || from == nil || to == nil {
		t.Fatalf("same-day range should be valid, got errs=%v", errs)
	}
	if !to.After(*from) {
		t.Fatalf("to (%v) should be exclusive next day after from (%v)", to, from)
	}

	_, _, errs = ParseDateRange("bad-date", "2026-11-01")
	if errs["from"] == "" {
		t.Error("invalid from date should fail")
	}

	_, _, errs = ParseDateRange("2026-11-10", "2026-11-05")
	if errs["to"] == "" {
		t.Error("to < from should fail")
	}
}
