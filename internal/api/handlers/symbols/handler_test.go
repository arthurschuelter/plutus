package symbols

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/arthurschuelter/plutus/internal/api/cache"
)

type fakeStore struct {
	symbols []cache.Symbol
	err     error
}

func (f fakeStore) Symbols(context.Context) ([]cache.Symbol, error) {
	return f.symbols, f.err
}

func TestHandler(t *testing.T) {
	symbols := []cache.Symbol{{Name: "PETR4", Price: 12.5}}

	rec := httptest.NewRecorder()
	New(fakeStore{symbols: symbols}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/symbols", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var got Response
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(got.Symbols) != 1 || got.Symbols[0].Name != "PETR4" || got.Symbols[0].Price != 12.5 {
		t.Fatalf("symbols = %+v", got.Symbols)
	}
}

func TestHandlerStoreError(t *testing.T) {
	rec := httptest.NewRecorder()
	New(fakeStore{err: errors.New("boom")}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/symbols", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func (f fakeStore) Refresh(context.Context) ([]cache.Symbol, error) {
	return f.symbols, f.err
}

func TestRefreshHandler(t *testing.T) {
	rec := httptest.NewRecorder()
	NewRefresh(fakeStore{symbols: []cache.Symbol{{Name: "PETR4", Price: 12.5}}}).
		ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/symbols/refresh", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var got Response
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || len(got.Symbols) != 1 {
		t.Fatalf("response = %s (err %v), want one symbol", rec.Body.String(), err)
	}
}

func TestRefreshHandlerError(t *testing.T) {
	rec := httptest.NewRecorder()
	NewRefresh(fakeStore{err: errors.New("boom")}).
		ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/symbols/refresh", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}
