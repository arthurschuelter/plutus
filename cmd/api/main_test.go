package main

import (
	"testing"
	"time"

	"github.com/arthurschuelter/plutus/internal/api/store"
)

func TestPriceAge(t *testing.T) {
	now := time.Date(2026, 12, 31, 15, 0, 0, 0, time.Local)
	tests := []struct {
		date time.Time
		want string
	}{
		{time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), "today"},
		{time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC), "1 day ago"},
		{time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC), "10 days ago"},
	}
	for _, tc := range tests {
		if got := priceAge(tc.date, now); got != tc.want {
			t.Errorf("priceAge(%s) = %q, want %q", tc.date.Format("2006-01-02"), got, tc.want)
		}
	}
}

func TestUpdatedAt(t *testing.T) {
	date := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	if got := updatedAt(store.PriceUpdate{Date: date}); got != "2026-12-31" {
		t.Errorf("without a fetch time = %q, want the date only", got)
	}
	fetched := time.Date(2026, 12, 31, 18, 22, 0, 0, time.Local)
	if got := updatedAt(store.PriceUpdate{Date: date, FetchedAt: fetched}); got != "2026-12-31 18:22" {
		t.Errorf("with a fetch time = %q, want 2026-12-31 18:22", got)
	}
}
