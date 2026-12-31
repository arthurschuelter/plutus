package quotes

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/arthurschuelter/plutus/internal/api/cache"
)

type fakeStore struct {
	symbols  []string
	stale    []string
	since    time.Time
	listErr  error
	saveErr  error
	saved    []cache.Symbol
	savedDay time.Time
}

func (f *fakeStore) QuotedSymbols(context.Context) ([]string, error) { return f.symbols, f.listErr }

func (f *fakeStore) StaleSymbols(_ context.Context, since time.Time) ([]string, error) {
	f.since = since
	return f.stale, f.listErr
}

func (f *fakeStore) SavePrices(_ context.Context, date time.Time, quotes []cache.Symbol) error {
	f.saved, f.savedDay = quotes, date
	return f.saveErr
}

type fakeProvider struct {
	quotes    []cache.Symbol
	err       error
	calls     int
	requested [][]string
}

func (f *fakeProvider) Fetch(_ context.Context, symbols []string) ([]cache.Symbol, error) {
	f.calls++
	f.requested = append(f.requested, symbols)
	return f.quotes, f.err
}

type fakeCache struct{ calls int }

func (f *fakeCache) Refresh(context.Context) ([]cache.Symbol, error) {
	f.calls++
	return []cache.Symbol{{Name: "BBAS3", Price: 14.82}}, nil
}

var now = time.Date(2026, 12, 31, 15, 0, 0, 0, time.Local)

func TestUpdateSavesFetchedPrices(t *testing.T) {
	store := &fakeStore{symbols: []string{"BBAS3"}}
	provider := &fakeProvider{quotes: []cache.Symbol{{Name: "BBAS3", Price: 14.82}}}

	n, err := Update(context.Background(), store, provider, now)
	if err != nil || n != 1 {
		t.Fatalf("Update = %d, %v; want 1, nil", n, err)
	}
	if len(store.saved) != 1 || store.saved[0].Price != 14.82 {
		t.Fatalf("saved = %+v", store.saved)
	}
	if want := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC); !store.savedDay.Equal(want) {
		t.Fatalf("saved day = %v, want %v", store.savedDay, want)
	}
}

func TestUpdateKeepsPartialResults(t *testing.T) {
	store := &fakeStore{symbols: []string{"BBAS3", "NOPE3"}}
	provider := &fakeProvider{quotes: []cache.Symbol{{Name: "BBAS3", Price: 14.82}}, err: errors.New("NOPE3: HTTP 404")}

	n, err := Update(context.Background(), store, provider, now)
	if n != 1 || err == nil || len(store.saved) != 1 {
		t.Fatalf("Update = %d, %v (saved %d); want 1 saved and an error", n, err, len(store.saved))
	}
}

func TestUpdateErrors(t *testing.T) {
	if _, err := Update(context.Background(), &fakeStore{listErr: errors.New("db")}, &fakeProvider{}, now); err == nil {
		t.Fatal("list error not returned")
	}
	store := &fakeStore{symbols: []string{"BBAS3"}, saveErr: errors.New("db")}
	if _, err := Update(context.Background(), store, &fakeProvider{quotes: []cache.Symbol{{Name: "BBAS3", Price: 1}}}, now); err == nil {
		t.Fatal("save error not returned")
	}
	provider := &fakeProvider{}
	if n, err := Update(context.Background(), &fakeStore{}, provider, now); n != 0 || err != nil || provider.calls != 0 {
		t.Fatalf("no symbols: n=%d err=%v calls=%d, want no fetch", n, err, provider.calls)
	}
}

func TestRefresherFetchesThenRefreshesCache(t *testing.T) {
	store := &fakeStore{symbols: []string{"BBAS3"}}
	provider := &fakeProvider{quotes: []cache.Symbol{{Name: "BBAS3", Price: 14.82}}}
	c := &fakeCache{}

	got, err := NewRefresher(store, provider, c).Refresh(context.Background())
	if err != nil || len(got) != 1 || provider.calls != 1 || c.calls != 1 || len(store.saved) != 1 {
		t.Fatalf("Refresh = %+v, %v (fetch %d, cache %d, saved %d)", got, err, provider.calls, c.calls, len(store.saved))
	}
}

func TestRefresherWithoutProviderStillRefreshesCache(t *testing.T) {
	c := &fakeCache{}
	if _, err := NewRefresher(&fakeStore{}, nil, c).Refresh(context.Background()); err != nil || c.calls != 1 {
		t.Fatalf("Refresh err=%v cache calls=%d, want cache refreshed", err, c.calls)
	}
}

func TestRefresherFetchFailureStillRefreshesCache(t *testing.T) {
	c := &fakeCache{}
	provider := &fakeProvider{err: errors.New("brapi down")}
	if _, err := NewRefresher(&fakeStore{symbols: []string{"BBAS3"}}, provider, c).Refresh(context.Background()); err != nil || c.calls != 1 {
		t.Fatalf("Refresh err=%v cache calls=%d, want cache refreshed", err, c.calls)
	}
}

func TestRefresherFetchSymbolsSavesOnlyThose(t *testing.T) {
	store := &fakeStore{symbols: []string{"BBAS3", "PETR4"}, stale: []string{"BBAS3", "WEGE3"}}
	provider := &fakeProvider{quotes: []cache.Symbol{{Name: "WEGE3", Price: 47.27}}}
	r := NewRefresher(store, provider, &fakeCache{})
	r.now = func() time.Time { return now }

	r.FetchSymbols(context.Background(), []string{"WEGE3"})

	if provider.calls != 1 || len(store.saved) != 1 || store.saved[0].Name != "WEGE3" {
		t.Fatalf("calls = %d, saved = %v, want one fetch saving WEGE3", provider.calls, store.saved)
	}
}

func TestRefresherFetchSymbolsSkipsWithoutProviderOrSymbols(t *testing.T) {
	NewRefresher(&fakeStore{}, nil, &fakeCache{}).FetchSymbols(context.Background(), []string{"WEGE3"})

	provider := &fakeProvider{}
	NewRefresher(&fakeStore{}, provider, &fakeCache{}).FetchSymbols(context.Background(), nil)
	if provider.calls != 0 {
		t.Fatalf("provider called %d times for no symbols", provider.calls)
	}
}

func TestRefresherFetchSymbolsSkipsFreshSymbols(t *testing.T) {
	store := &fakeStore{stale: []string{"PETR4"}}
	provider := &fakeProvider{}
	NewRefresher(store, provider, &fakeCache{}).FetchSymbols(context.Background(), []string{"bbas3"})
	if provider.calls != 0 {
		t.Fatalf("fetched %v, but BBAS3 was fetched in the last 24h", provider.requested)
	}
}

func TestRefresherFetchStalePricesFetchesOnlyStale(t *testing.T) {
	store := &fakeStore{symbols: []string{"BBAS3", "PETR4", "WEGE3"}, stale: []string{"WEGE3"}}
	provider := &fakeProvider{quotes: []cache.Symbol{{Name: "WEGE3", Price: 47.27}}}
	r := NewRefresher(store, provider, &fakeCache{})
	r.now = func() time.Time { return now }

	r.FetchStalePrices(context.Background())

	if len(provider.requested) != 1 || len(provider.requested[0]) != 1 || provider.requested[0][0] != "WEGE3" {
		t.Fatalf("requested = %v, want only [WEGE3]", provider.requested)
	}
	if want := now.Add(-FreshFor); !store.since.Equal(want) {
		t.Errorf("stale since = %v, want %v", store.since, want)
	}
	if len(store.saved) != 1 || store.saved[0].Name != "WEGE3" {
		t.Errorf("saved = %v", store.saved)
	}
}

func TestRefresherFetchStalePricesSkipsWhenAllFresh(t *testing.T) {
	provider := &fakeProvider{}
	NewRefresher(&fakeStore{symbols: []string{"BBAS3"}}, provider, &fakeCache{}).FetchStalePrices(context.Background())
	if provider.calls != 0 {
		t.Fatalf("provider called %d times with nothing stale", provider.calls)
	}

	NewRefresher(&fakeStore{stale: []string{"BBAS3"}, listErr: errors.New("db")}, provider, &fakeCache{}).FetchStalePrices(context.Background())
	NewRefresher(&fakeStore{stale: []string{"BBAS3"}}, nil, &fakeCache{}).FetchStalePrices(context.Background())
	if provider.calls != 0 {
		t.Fatalf("provider called after a store error or without a provider")
	}
}
