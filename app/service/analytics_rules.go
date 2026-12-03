package service

import (
	"strings"
	"time"
)

const (
	defaultAnalyticsLimit = 10
	maxAnalyticsLimit     = 50
)

func NormalizeAnalyticsLimit(limit int) int {
	switch {
	case limit <= 0:
		return defaultAnalyticsLimit
	case limit > maxAnalyticsLimit:
		return maxAnalyticsLimit
	}
	return limit
}

func NormalizeAnalyticsPeriod(period string) (string, bool) {
	p := strings.ToLower(strings.TrimSpace(period))
	if p == "" {
		return "day", true
	}
	if p == "day" || p == "month" {
		return p, true
	}
	return "", false
}

// ParseDateRange memvalidasi parameter tanggal from dan to (format YYYY-MM-DD).
// Batas atas (to) dimajukan 1 hari agar mencakup seluruh hari tersebut (< to + 24h).
func ParseDateRange(fromRaw, toRaw string) (*time.Time, *time.Time, map[string]string) {
	errs := make(map[string]string)
	var (
		fromPtr *time.Time
		toPtr   *time.Time
	)

	fromRaw = strings.TrimSpace(fromRaw)
	toRaw = strings.TrimSpace(toRaw)

	if fromRaw != "" {
		parsed, err := time.ParseInLocation("2006-01-02", fromRaw, time.UTC)
		if err != nil {
			errs["from"] = "from harus berformat YYYY-MM-DD"
		} else {
			fromPtr = &parsed
		}
	}
	if toRaw != "" {
		parsed, err := time.ParseInLocation("2006-01-02", toRaw, time.UTC)
		if err != nil {
			errs["to"] = "to harus berformat YYYY-MM-DD"
		} else {
			endExclusive := parsed.Add(24 * time.Hour)
			toPtr = &endExclusive
		}
	}

	if fromPtr != nil && toPtr != nil && !toPtr.After(*fromPtr) {
		errs["to"] = "tanggal to harus sama dengan atau setelah tanggal from"
	}

	return fromPtr, toPtr, errs
}
