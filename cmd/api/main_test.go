package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/arthurschuelter/plutus/cmd/api/cache"
	"github.com/arthurschuelter/plutus/internal/portfolio"
)

func TestHandleAssets(t *testing.T) {
	assets := []portfolio.Asset{
		{Symbol: "PETR4", Label: "Petrobras", Quantity: 10, TotalCost: 100, AverageCost: 10, Class: portfolio.ClassStock},
		{Symbol: "HGLG11", Label: "CSHG Logística", Quantity: 5, TotalCost: 500, AverageCost: 100, Class: portfolio.ClassFII},
	}
	portfolios := map[string][]portfolio.Asset{
		"arthur": assets,
		"luiza":  {},
	}

	for _, tc := range []struct {
		name   string
		path   string
		userID string
		want   []portfolio.Asset
	}{
		{name: "default user", path: "/assets", want: assets},
		{name: "explicit user", path: "/assets?user=arthur", want: assets},
		{name: "empty user", path: "/assets?user=luiza", want: []portfolio.Asset{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()

			HandleAssets(portfolios, "arthur")(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}

			var got AssetsResponse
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

	rec := httptest.NewRecorder()
	HandleAssets(portfolios, "arthur")(rec, httptest.NewRequest(http.MethodGet, "/assets?user=nobody", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown user status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestHandleUsers(t *testing.T) {
	users := []userConfig{
		{ID: "arthur", Name: "Arthur", Assets: "assets.json"},
		{ID: "luiza", Name: "Luiza", Assets: "assets.luiza.json"},
	}

	rec := httptest.NewRecorder()
	HandleUsers(users)(rec, httptest.NewRequest(http.MethodGet, "/users", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var got UsersResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(got.Users) != 2 || got.Users[0].ID != "arthur" || got.Users[1].Name != "Luiza" {
		t.Fatalf("users = %+v", got.Users)
	}
}

func TestLoadPortfolios(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "users.json"), []byte(`[
		{"id":"arthur","name":"Arthur","assets":"arthur.json"},
		{"id":"luiza","name":"Luiza","assets":"luiza.json"}
	]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "arthur.json"), []byte(`[{"symbol":"PETR4","quantity":10,"class":"stock"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "luiza.json"), []byte(`[]`), 0o644); err != nil {
		t.Fatal(err)
	}

	users, portfolios, err := LoadPortfolios(filepath.Join(dir, "users.json"))
	if err != nil {
		t.Fatalf("LoadPortfolios: %v", err)
	}
	if len(users) != 2 || len(portfolios["arthur"]) != 1 || len(portfolios["luiza"]) != 0 {
		t.Fatalf("users=%+v portfolios=%+v", users, portfolios)
	}
}

func TestRoutes(t *testing.T) {
	symbols := []cache.Symbol{{Name: "PETR4", Price: 12}}
	assets := []portfolio.Asset{{Symbol: "PETR4", Quantity: 10, Class: portfolio.ClassStock}}
	users := []userConfig{{ID: "arthur", Name: "Arthur", Assets: "assets.json"}}
	mux := newMux(symbols, users, map[string][]portfolio.Asset{"arthur": assets})

	for _, tc := range []struct {
		path string
		want int
	}{
		{"/assets", http.StatusOK},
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
