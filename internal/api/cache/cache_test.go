package cache

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type fakeStore struct {
	hasPrices bool
	hasErr    error
	saveErr   error

	savedDate    time.Time
	savedSymbols []Symbol
	saveCalls    int
}

func (f *fakeStore) HasDailyPrices(context.Context, time.Time) (bool, error) {
	return f.hasPrices, f.hasErr
}

func (f *fakeStore) SaveDailyPrices(_ context.Context, date time.Time, symbols []Symbol) error {
	f.saveCalls++
	f.savedDate = date
	f.savedSymbols = symbols
	return f.saveErr
}

func writeCacheFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cache.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSyncDailySkipsWhenDBHasPrices(t *testing.T) {
	store := &fakeStore{hasPrices: true}
	updated, err := SyncDaily(context.Background(), store, filepath.Join(t.TempDir(), "missing.json"), time.Now())
	if err != nil {
		t.Fatalf("SyncDaily: %v", err)
	}
	if updated {
		t.Fatal("updated = true, want false")
	}
	if store.saveCalls != 0 {
		t.Fatalf("save calls = %d, want 0", store.saveCalls)
	}
}

func TestSyncDailyCreatesDailyPrices(t *testing.T) {
	path := writeCacheFile(t, `{"Symbols":[{"Name":"PETR4","Price":41.01},{"Name":"VALE3","Price":54.68}]}`)
	store := &fakeStore{}
	now := time.Date(2026, 12, 21, 15, 30, 0, 0, time.FixedZone("BRT", -3*60*60))

	updated, err := SyncDaily(context.Background(), store, path, now)
	if err != nil {
		t.Fatalf("SyncDaily: %v", err)
	}
	if !updated {
		t.Fatal("updated = false, want true")
	}
	if store.saveCalls != 1 {
		t.Fatalf("save calls = %d, want 1", store.saveCalls)
	}
	wantDate := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	if !store.savedDate.Equal(wantDate) {
		t.Fatalf("saved date = %v, want %v", store.savedDate, wantDate)
	}
	if len(store.savedSymbols) != 2 || store.savedSymbols[0].Name != "PETR4" || store.savedSymbols[1].Price != 54.68 {
		t.Fatalf("saved symbols = %+v", store.savedSymbols)
	}
}

func TestSyncDailyErrors(t *testing.T) {
	for _, tc := range []struct {
		name  string
		store *fakeStore
		path  string
	}{
		{name: "check error", store: &fakeStore{hasErr: errors.New("boom")}, path: "unused"},
		{name: "invalid file", store: &fakeStore{}, path: writeCacheFile(t, `not json`)},
		{name: "missing file", store: &fakeStore{}, path: filepath.Join(t.TempDir(), "missing.json")},
		{name: "save error", store: &fakeStore{saveErr: errors.New("boom")}, path: writeCacheFile(t, `{"Symbols":[{"Name":"PETR4","Price":41.01}]}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := SyncDaily(context.Background(), tc.store, tc.path, time.Now()); err == nil {
				t.Fatal("SyncDaily error = nil, want error")
			}
		})
	}
}

func TestReadFileEmptySymbols(t *testing.T) {
	path := writeCacheFile(t, `{"Symbols":[]}`)
	symbols, err := ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if len(symbols) != 0 {
		t.Fatalf("symbols = %+v, want empty", symbols)
	}
}
