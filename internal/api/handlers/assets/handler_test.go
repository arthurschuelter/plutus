package assets

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/arthurschuelter/plutus/internal/portfolio"
)

type fakeStore struct {
	assets  []portfolio.Asset
	err     error
	userIDs []string
}

func (f *fakeStore) Assets(_ context.Context, userID string) ([]portfolio.Asset, error) {
	f.userIDs = append(f.userIDs, userID)
	return f.assets, f.err
}

func TestHandler(t *testing.T) {
	assets := []portfolio.Asset{
		{Symbol: "PETR4", Label: "Petrobras", Quantity: 10, TotalCost: 100, AverageCost: 10, Class: portfolio.ClassStock},
		{Symbol: "HGLG11", Label: "CSHG Logística", Quantity: 5, TotalCost: 500, AverageCost: 100, Class: portfolio.ClassFII},
	}

	for _, tc := range []struct {
		name     string
		path     string
		wantUser string
		want     []portfolio.Asset
	}{
		{name: "default user", path: "/assets", wantUser: "", want: assets},
		{name: "explicit user", path: "/assets?user=1", wantUser: "1", want: assets},
		{name: "empty holdings", path: "/assets?user=2", wantUser: "2", want: []portfolio.Asset{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeStore{assets: tc.want}
			rec := httptest.NewRecorder()

			New(store).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}
			if len(store.userIDs) != 1 || store.userIDs[0] != tc.wantUser {
				t.Fatalf("store userIDs = %v, want [%q]", store.userIDs, tc.wantUser)
			}

			var got Response
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if len(got.Assets) != len(tc.want) {
				t.Fatalf("got %d assets, want %d", len(got.Assets), len(tc.want))
			}
			for i := range tc.want {
				if got.Assets[i] != tc.want[i] {
					t.Errorf("asset %d = %+v, want %+v", i, got.Assets[i], tc.want[i])
				}
			}
		})
	}
}

func TestHandlerUnknownUser(t *testing.T) {
	rec := httptest.NewRecorder()
	New(&fakeStore{err: portfolio.ErrUserNotFound}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets?user=999", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestHandlerStoreError(t *testing.T) {
	rec := httptest.NewRecorder()
	New(&fakeStore{err: errors.New("boom")}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}
