package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/arthurschuelter/plutus/internal/api/cache"
	"github.com/arthurschuelter/plutus/internal/portfolio"
)

type fakeStore struct {
	symbols []cache.Symbol
	users   []portfolio.User
	assets  map[string][]portfolio.Asset
}

func (f fakeStore) Symbols(context.Context) ([]cache.Symbol, error) {
	return f.symbols, nil
}

func (f fakeStore) Users(context.Context) ([]portfolio.User, error) {
	return f.users, nil
}

func (f fakeStore) Assets(_ context.Context, userID string) ([]portfolio.Asset, error) {
	if userID == "" {
		userID = "1"
	}
	assets, ok := f.assets[userID]
	if !ok {
		return nil, portfolio.ErrUserNotFound
	}
	return assets, nil
}

func TestRoutes(t *testing.T) {
	store := fakeStore{
		symbols: []cache.Symbol{{Name: "PETR4", Price: 12}},
		users:   []portfolio.User{{ID: "1", Name: "arthur@example.com"}},
		assets: map[string][]portfolio.Asset{
			"1": {{Symbol: "PETR4", Quantity: 10, Class: portfolio.ClassStock}},
		},
	}
	mux := NewHandler(store)

	for _, tc := range []struct {
		path string
		want int
	}{
		{"/assets", http.StatusOK},
		{"/assets?user=1", http.StatusOK},
		{"/assets?user=999", http.StatusNotFound},
		{"/symbols", http.StatusOK},
		{"/users", http.StatusOK},
		{"/unknown", http.StatusNotFound},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rec.Code != tc.want {
			t.Errorf("GET %s status = %d, want %d", tc.path, rec.Code, tc.want)
		}
	}
}
