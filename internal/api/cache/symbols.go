package cache

import (
	"context"
	"log"
)

// SymbolStore loads symbol quotes from the source of truth.
type SymbolStore interface {
	Symbols(ctx context.Context) ([]Symbol, error)
}

// SymbolCache stores symbol quotes in a cache.
type SymbolCache interface {
	Symbols(ctx context.Context) ([]Symbol, bool, error)
	SetSymbols(ctx context.Context, symbols []Symbol) error
}

// CachedSymbols reads quotes through a cache and falls back to the store.
type CachedSymbols struct {
	store SymbolStore
	cache SymbolCache
}

// NewCachedSymbols creates a cache-aside quote reader.
func NewCachedSymbols(store SymbolStore, cache SymbolCache) *CachedSymbols {
	return &CachedSymbols{store: store, cache: cache}
}

// Symbols returns cached quotes when available, otherwise loads them from the
// store and fills the cache. Cache failures do not fail the request.
func (c *CachedSymbols) Symbols(ctx context.Context) ([]Symbol, error) {
	if c.cache != nil {
		symbols, ok, err := c.cache.Symbols(ctx)
		switch {
		case err != nil:
			log.Printf("read symbol cache: %v", err)
		case ok:
			return symbols, nil
		}
	}

	symbols, err := c.store.Symbols(ctx)
	if err != nil {
		return nil, err
	}
	if c.cache != nil && len(symbols) > 0 {
		if err := c.cache.SetSymbols(ctx, symbols); err != nil {
			log.Printf("write symbol cache: %v", err)
		}
	}
	return symbols, nil
}

// Refresh reloads quotes from the store and overwrites the cache, so the next
// read serves current prices. A cache write failure is logged, not returned.
func (c *CachedSymbols) Refresh(ctx context.Context) ([]Symbol, error) {
	symbols, err := c.store.Symbols(ctx)
	if err != nil {
		return nil, err
	}
	if c.cache != nil {
		if err := c.cache.SetSymbols(ctx, symbols); err != nil {
			log.Printf("write symbol cache: %v", err)
		}
	}
	return symbols, nil
}
