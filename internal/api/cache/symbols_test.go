package cache

import (
	"context"
	"errors"
	"testing"
)

type fakeSymbolStore struct {
	symbols []Symbol
	err     error
	calls   int
}

func (f *fakeSymbolStore) Symbols(context.Context) ([]Symbol, error) {
	f.calls++
	return f.symbols, f.err
}

type fakeSymbolCache struct {
	symbols    []Symbol
	ok         bool
	getErr     error
	setErr     error
	setCalls   int
	setSymbols []Symbol
}

func (f *fakeSymbolCache) Symbols(context.Context) ([]Symbol, bool, error) {
	return f.symbols, f.ok, f.getErr
}

func (f *fakeSymbolCache) SetSymbols(_ context.Context, symbols []Symbol) error {
	f.setCalls++
	f.setSymbols = symbols
	return f.setErr
}

func TestCachedSymbolsReturnsCacheHit(t *testing.T) {
	store := &fakeSymbolStore{symbols: []Symbol{{Name: "VALE3", Price: 54.68}}}
	cache := &fakeSymbolCache{symbols: []Symbol{{Name: "PETR4", Price: 41.01}}, ok: true}

	symbols, err := NewCachedSymbols(store, cache).Symbols(context.Background())
	if err != nil {
		t.Fatalf("Symbols: %v", err)
	}
	if len(symbols) != 1 || symbols[0].Name != "PETR4" {
		t.Fatalf("symbols = %+v, want cached PETR4", symbols)
	}
	if store.calls != 0 {
		t.Fatalf("store calls = %d, want 0", store.calls)
	}
}

func TestCachedSymbolsFillsCacheOnMiss(t *testing.T) {
	want := []Symbol{{Name: "PETR4", Price: 41.01}}
	store := &fakeSymbolStore{symbols: want}
	cache := &fakeSymbolCache{}

	symbols, err := NewCachedSymbols(store, cache).Symbols(context.Background())
	if err != nil {
		t.Fatalf("Symbols: %v", err)
	}
	if len(symbols) != 1 || symbols[0] != want[0] {
		t.Fatalf("symbols = %+v, want %+v", symbols, want)
	}
	if cache.setCalls != 1 || len(cache.setSymbols) != 1 || cache.setSymbols[0] != want[0] {
		t.Fatalf("cached symbols = %+v (calls=%d), want %+v", cache.setSymbols, cache.setCalls, want)
	}
}

func TestCachedSymbolsDoesNotCacheEmptyResult(t *testing.T) {
	store := &fakeSymbolStore{}
	cache := &fakeSymbolCache{}

	if _, err := NewCachedSymbols(store, cache).Symbols(context.Background()); err != nil {
		t.Fatalf("Symbols: %v", err)
	}
	if cache.setCalls != 0 {
		t.Fatalf("cache set calls = %d, want 0", cache.setCalls)
	}
}

func TestCachedSymbolsFallsBackOnCacheErrors(t *testing.T) {
	want := []Symbol{{Name: "PETR4", Price: 41.01}}
	store := &fakeSymbolStore{symbols: want}
	cache := &fakeSymbolCache{getErr: errors.New("boom"), setErr: errors.New("boom")}

	symbols, err := NewCachedSymbols(store, cache).Symbols(context.Background())
	if err != nil {
		t.Fatalf("Symbols: %v", err)
	}
	if len(symbols) != 1 || symbols[0] != want[0] {
		t.Fatalf("symbols = %+v, want %+v", symbols, want)
	}
	if store.calls != 1 || cache.setCalls != 1 {
		t.Fatalf("store calls = %d, cache set calls = %d; want 1, 1", store.calls, cache.setCalls)
	}
}

func TestCachedSymbolsReturnsStoreError(t *testing.T) {
	storeErr := errors.New("boom")
	store := &fakeSymbolStore{err: storeErr}
	cache := &fakeSymbolCache{ok: false}

	_, err := NewCachedSymbols(store, cache).Symbols(context.Background())
	if !errors.Is(err, storeErr) {
		t.Fatalf("Symbols error = %v, want %v", err, storeErr)
	}
	if cache.setCalls != 0 {
		t.Fatalf("cache set calls = %d, want 0", cache.setCalls)
	}
}

func TestCachedSymbolsWithoutCache(t *testing.T) {
	want := []Symbol{{Name: "PETR4", Price: 41.01}}
	store := &fakeSymbolStore{symbols: want}

	symbols, err := NewCachedSymbols(store, nil).Symbols(context.Background())
	if err != nil {
		t.Fatalf("Symbols: %v", err)
	}
	if len(symbols) != 1 || symbols[0] != want[0] {
		t.Fatalf("symbols = %+v, want %+v", symbols, want)
	}
}

func TestCachedSymbolsRefreshBypassesCache(t *testing.T) {
	want := []Symbol{{Name: "PETR4", Price: 42.5}}
	store := &fakeSymbolStore{symbols: want}
	cache := &fakeSymbolCache{symbols: []Symbol{{Name: "PETR4", Price: 41.01}}, ok: true}

	symbols, err := NewCachedSymbols(store, cache).Refresh(context.Background())
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if store.calls != 1 || len(symbols) != 1 || symbols[0].Price != 42.5 {
		t.Fatalf("Refresh = %+v (store calls %d), want fresh store price", symbols, store.calls)
	}
	if cache.setCalls != 1 || cache.setSymbols[0].Price != 42.5 {
		t.Fatalf("cache not overwritten: calls=%d symbols=%+v", cache.setCalls, cache.setSymbols)
	}
}

func TestCachedSymbolsRefreshToleratesCacheFailure(t *testing.T) {
	store := &fakeSymbolStore{symbols: []Symbol{{Name: "PETR4", Price: 42.5}}}
	cache := &fakeSymbolCache{setErr: errors.New("redis down")}

	if _, err := NewCachedSymbols(store, cache).Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh with failing cache: %v", err)
	}
	if _, err := NewCachedSymbols(store, nil).Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh without cache: %v", err)
	}
}

func TestCachedSymbolsRefreshStoreError(t *testing.T) {
	cache := &fakeSymbolCache{}
	_, err := NewCachedSymbols(&fakeSymbolStore{err: errors.New("db down")}, cache).Refresh(context.Background())
	if err == nil || cache.setCalls != 0 {
		t.Fatalf("Refresh err=%v setCalls=%d, want error and no cache write", err, cache.setCalls)
	}
}
