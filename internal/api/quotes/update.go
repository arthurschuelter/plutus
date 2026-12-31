package quotes

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/arthurschuelter/plutus/internal/api/cache"
)

// Provider fetches market quotes for symbols.
type Provider interface {
	Fetch(ctx context.Context, symbols []string) ([]cache.Symbol, error)
}

// FreshFor is how long a fetched price counts as current. Within it, a symbol
// is not fetched again except by an explicit refresh.
const FreshFor = 24 * time.Hour

// Store lists the symbols that have market quotes and saves their prices.
type Store interface {
	QuotedSymbols(ctx context.Context) ([]string, error)
	StaleSymbols(ctx context.Context, since time.Time) ([]string, error)
	SavePrices(ctx context.Context, date time.Time, quotes []cache.Symbol) error
}

// Update fetches current quotes for every quoted symbol and stores them as
// now's price. It saves whatever was fetched and returns how many prices
// were stored; err also reports the symbols that failed.
func Update(ctx context.Context, store Store, provider Provider, now time.Time) (int, error) {
	symbols, err := store.QuotedSymbols(ctx)
	if err != nil {
		return 0, fmt.Errorf("list quoted symbols: %w", err)
	}
	return fetchAndSave(ctx, store, provider, symbols, now)
}

// fetchAndSave fetches quotes for symbols and stores them as now's price.
func fetchAndSave(ctx context.Context, store Store, provider Provider, symbols []string, now time.Time) (int, error) {
	if len(symbols) == 0 {
		return 0, nil
	}
	quotes, fetchErr := provider.Fetch(ctx, symbols)
	if len(quotes) > 0 {
		date := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		if err := store.SavePrices(ctx, date, quotes); err != nil {
			return 0, errors.Join(fmt.Errorf("save prices: %w", err), fetchErr)
		}
	}
	if fetchErr != nil {
		return len(quotes), fmt.Errorf("fetch quotes (%d of %d failed): %w", len(symbols)-len(quotes), len(symbols), fetchErr)
	}
	return len(quotes), nil
}

// CacheRefresher reloads cached quotes from the database.
type CacheRefresher interface {
	Refresh(ctx context.Context) ([]cache.Symbol, error)
}

// Refresher fetches fresh market prices, then reloads the quote cache. When
// no provider is configured or the fetch fails, it still refreshes the cache
// from the prices already stored.
type Refresher struct {
	store    Store
	provider Provider
	cache    CacheRefresher
	now      func() time.Time
}

// NewRefresher builds a Refresher. provider may be nil.
func NewRefresher(store Store, provider Provider, cache CacheRefresher) *Refresher {
	return &Refresher{store: store, provider: provider, cache: cache, now: time.Now}
}

// Refresh updates prices from the provider and returns the refreshed quotes.
func (r *Refresher) Refresh(ctx context.Context) ([]cache.Symbol, error) {
	r.FetchPrices(ctx)
	return r.cache.Refresh(ctx)
}

// FetchPrices updates every stored price from the provider, however recent,
// and logs the outcome. It backs the explicit refresh. A failure never stops
// the caller; the last stored prices stay in use.
func (r *Refresher) FetchPrices(ctx context.Context) {
	if r.provider == nil {
		log.Println("asset prices not fetched: API_TOKEN is not set")
		return
	}
	n, err := Update(ctx, r.store, r.provider, r.now())
	if err != nil {
		log.Printf("asset prices fetched for %d assets, with errors: %v", n, err)
		return
	}
	log.Printf("asset prices fetched for %d assets", n)
}

// FetchStalePrices fetches only the symbols whose price was not fetched in
// the last FreshFor, so each asset costs at most one provider request a day.
// It runs at startup and logs the outcome; a failure never stops the caller.
func (r *Refresher) FetchStalePrices(ctx context.Context) {
	if r.provider == nil {
		log.Println("asset prices not fetched: API_TOKEN is not set")
		return
	}
	stale, err := r.store.StaleSymbols(ctx, r.now().Add(-FreshFor))
	if err != nil {
		log.Printf("asset prices not fetched: %v", err)
		return
	}
	if len(stale) == 0 {
		log.Println("asset prices not fetched: all were fetched in the last 24h")
		return
	}
	n, err := fetchAndSave(ctx, r.store, r.provider, stale, r.now())
	if err != nil {
		log.Printf("asset prices fetched for %d of %d not fetched in the last 24h, with errors: %v", n, len(stale), err)
		return
	}
	log.Printf("asset prices fetched for %d assets not fetched in the last 24h", n)
}

// FetchSymbols fetches the given symbols, such as an asset that was just
// bought, skipping any fetched in the last FreshFor. It logs the outcome,
// never fails the caller and does not touch the quote cache.
func (r *Refresher) FetchSymbols(ctx context.Context, symbols []string) {
	if r.provider == nil || len(symbols) == 0 {
		return
	}
	stale, err := r.store.StaleSymbols(ctx, r.now().Add(-FreshFor))
	if err != nil {
		log.Printf("asset prices for %v not fetched: %v", symbols, err)
		return
	}
	due := intersect(symbols, stale)
	if len(due) == 0 {
		return
	}
	n, err := fetchAndSave(ctx, r.store, r.provider, due, r.now())
	if err != nil {
		log.Printf("asset prices fetched for %d of %v, with errors: %v", n, due, err)
		return
	}
	log.Printf("asset prices fetched for %v", due)
}

// intersect returns the symbols that are also in stale, compared upper-case.
func intersect(symbols, stale []string) []string {
	isStale := make(map[string]bool, len(stale))
	for _, symbol := range stale {
		isStale[strings.ToUpper(strings.TrimSpace(symbol))] = true
	}
	var due []string
	for _, symbol := range symbols {
		key := strings.ToUpper(strings.TrimSpace(symbol))
		if isStale[key] {
			due = append(due, key)
		}
	}
	return due
}
