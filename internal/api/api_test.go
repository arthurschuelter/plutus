package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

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

func (f fakeStore) Refresh(context.Context) ([]cache.Symbol, error) {
	return f.symbols, nil
}

func (f fakeStore) Users(context.Context) ([]portfolio.User, error) {
	return f.users, nil
}

func (f fakeStore) UpdateUserProfile(_ context.Context, userID string, profile portfolio.Profile, targets portfolio.Targets) (portfolio.User, error) {
	if userID == "" {
		userID = "1"
	}
	for _, user := range f.users {
		if user.ID == userID {
			user.Profile = profile
			return user, nil
		}
	}
	return portfolio.User{}, portfolio.ErrUserNotFound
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

func (f fakeStore) UpdateAsset(_ context.Context, userID string, update portfolio.AssetUpdate) ([]portfolio.Asset, error) {
	if userID == "" {
		userID = "1"
	}
	assets, ok := f.assets[userID]
	if !ok {
		return nil, portfolio.ErrUserNotFound
	}
	return assets, nil
}

func (f fakeStore) AddAsset(_ context.Context, userID string, p portfolio.AssetPurchase) (portfolio.KnownAsset, []portfolio.Asset, error) {
	if _, ok := f.assets[userID]; !ok {
		return portfolio.KnownAsset{}, nil, portfolio.ErrUserNotFound
	}
	return portfolio.KnownAsset{Symbol: p.Symbol, Exchange: portfolio.ExchangeB3}, f.assets[userID], nil
}

func (f fakeStore) KnownAssets(context.Context) ([]portfolio.KnownAsset, error) {
	return []portfolio.KnownAsset{{Symbol: "PETR4", Exchange: portfolio.ExchangeB3}}, nil
}

func (f fakeStore) FetchSymbols(context.Context, []string) {}

func (f fakeStore) RecordSnapshot(context.Context, string, time.Time) error {
	return nil
}

func (f fakeStore) History(_ context.Context, userID string) ([]portfolio.HistoryPoint, error) {
	if userID == "" {
		userID = "1"
	}
	if _, ok := f.assets[userID]; !ok {
		return nil, portfolio.ErrUserNotFound
	}
	return []portfolio.HistoryPoint{}, nil
}

func TestRoutes(t *testing.T) {
	store := fakeStore{
		symbols: []cache.Symbol{{Name: "PETR4", Price: 12}},
		users:   []portfolio.User{{ID: "1", Name: "arthur@example.com"}},
		assets: map[string][]portfolio.Asset{
			"1": {{Symbol: "PETR4", Quantity: 10, Class: portfolio.ClassStock}},
		},
	}
	mux := NewHandler(store, store, store)

	for _, tc := range []struct {
		path string
		want int
	}{
		{"/assets", http.StatusOK},
		{"/assets?user=1", http.StatusOK},
		{"/assets?user=999", http.StatusNotFound},
		{"/symbols", http.StatusOK},
		{"/users", http.StatusOK},
		{"/assets/known", http.StatusOK},
		{"/history?user=1", http.StatusOK},
		{"/history?user=999", http.StatusNotFound},
		{"/unknown", http.StatusNotFound},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rec.Code != tc.want {
			t.Errorf("GET %s status = %d, want %d", tc.path, rec.Code, tc.want)
		}
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, "/assets?user=1", strings.NewReader(`{"symbol":"PETR4","quantity":20}`))
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("PATCH /assets status = %d, want %d", rec.Code, http.StatusOK)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/assets?user=1", strings.NewReader(`{"symbol":"BBAS3","quantity":10,"totalCost":148.2}`))
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Errorf("POST /assets status = %d, want %d", rec.Code, http.StatusCreated)
	}

	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/symbols/refresh", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("POST /symbols/refresh status = %d, want %d", rec.Code, http.StatusOK)
	}

	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/history?user=1", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /history status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, "/users?user=1", strings.NewReader(`{"profile":"conservative"}`))
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("PATCH /users status = %d, want %d", rec.Code, http.StatusOK)
	}
}
