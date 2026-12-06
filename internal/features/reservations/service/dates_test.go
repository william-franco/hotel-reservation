package service

import (
	"testing"
	"time"
)

func TestNightsBetween(t *testing.T) {
	in := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	out := time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC)
	if got := NightsBetween(in, out); got != 3 {
		t.Fatalf("nights %d want 3", got)
	}
	if got := NightsBetween(in, in); got != 0 {
		t.Fatalf("same day %d", got)
	}
}
