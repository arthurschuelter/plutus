// Package cache manages the daily asset price cache in PostgreSQL.
package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Symbol is a quote for an asset symbol.
type Symbol struct {
	Name  string  `json:"Name"`
	Price float64 `json:"Price"`
}

// Store persists daily asset prices.
type Store interface {
	HasDailyPrices(ctx context.Context, date time.Time) (bool, error)
	SaveDailyPrices(ctx context.Context, date time.Time, symbols []Symbol) error
}

type file struct {
	Symbols []Symbol `json:"Symbols"`
}

// ReadFile loads symbols from the on-disk quote cache.
func ReadFile(path string) ([]Symbol, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var cached file
	if err := json.Unmarshal(data, &cached); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return cached.Symbols, nil
}

// SyncDaily ensures the database has one price value per asset for now's date.
// If the day's prices already exist, it does nothing; otherwise it stores the
// values from the quote cache file.
func SyncDaily(ctx context.Context, store Store, path string, now time.Time) (bool, error) {
	date := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	hasPrices, err := store.HasDailyPrices(ctx, date)
	if err != nil {
		return false, fmt.Errorf("check daily prices: %w", err)
	}
	if hasPrices {
		return false, nil
	}

	symbols, err := ReadFile(path)
	if err != nil {
		return false, err
	}
	if len(symbols) == 0 {
		return false, nil
	}
	if err := store.SaveDailyPrices(ctx, date, symbols); err != nil {
		return false, fmt.Errorf("save daily prices: %w", err)
	}
	return true, nil
}
