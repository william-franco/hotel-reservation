package service

import (
	"fmt"
	"time"
)

// ParseDate parses YYYY-MM-DD to UTC date-only.
func ParseDate(s string) (time.Time, error) {
	s = stringsTrimDate(s)
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date")
	}
	return dateOnlyUTC(t), nil
}

func stringsTrimDate(s string) string {
	if len(s) >= 10 {
		return s[:10]
	}
	return s
}

func dateOnlyUTC(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}

// NightsBetween returns nights for [checkIn, checkOut) half-open interval.
func NightsBetween(checkIn, checkOut time.Time) int {
	d := int(checkOut.Sub(checkIn).Hours() / 24)
	if d < 1 {
		return 0
	}
	return d
}
