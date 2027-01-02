package tui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/arthurschuelter/plutus/internal/api/cache"
	"github.com/arthurschuelter/plutus/internal/portfolio"
)

type apiStub struct {
	assets            int
	symbols           int
	refreshes         int
	luiza             int
	updates           []portfolio.AssetUpdate
	profileUpdates    []profileUpdate
	profiles          map[string]portfolio.Profile
	customTargets     map[string]portfolio.Targets
	failProfileUpdate bool
	holdings          []portfolio.Asset
	prices            map[string]float64
	history           []portfolio.HistoryPoint
	historyUsers      []string
	known             []portfolio.KnownAsset
	purchases         []portfolio.AssetPurchase
	addError          string
}

func newAPIStub(t *testing.T) (*httptest.Server, *apiStub) {
	t.Helper()

	stub := &apiStub{
		holdings: []portfolio.Asset{
			{Symbol: "PETR4", Label: "Petrobras", Quantity: 10, TotalCost: 100, AverageCost: 10, Class: portfolio.ClassStock},
			{Symbol: "HGLG11", Label: "HGLG11", Quantity: 5, TotalCost: 500, AverageCost: 100, Class: portfolio.ClassFII},
			{Symbol: "CDB Demo", Label: "CDB Demo", Quantity: 1, TotalCost: 1000, AverageCost: 1000, Class: portfolio.ClassFix},
		},
		customTargets: map[string]portfolio.Targets{},
		profiles: map[string]portfolio.Profile{
			"arthur": portfolio.ProfileBalanced,
			"luiza":  portfolio.ProfileAggressive,
		},
		prices: map[string]float64{"PETR4": 12},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(usersResponse{Users: []portfolio.User{
			{ID: "arthur", Name: "Arthur", Profile: stub.profiles["arthur"], CustomTargets: stub.customTargets["arthur"]},
			{ID: "luiza", Name: "Luiza", Profile: stub.profiles["luiza"], CustomTargets: stub.customTargets["luiza"]},
		}})
	})
	mux.HandleFunc("PATCH /users", func(w http.ResponseWriter, r *http.Request) {
		if stub.failProfileUpdate {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		var update struct {
			Profile       portfolio.Profile `json:"profile"`
			CustomTargets portfolio.Targets `json:"customTargets"`
		}
		if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		userID := r.URL.Query().Get("user")
		stub.profileUpdates = append(stub.profileUpdates, profileUpdate{userID: userID, profile: update.Profile, targets: update.CustomTargets})
		if update.CustomTargets != nil {
			stub.customTargets[userID] = update.CustomTargets
		}
		if update.Profile == portfolio.ProfileCustom && stub.customTargets[userID] == nil {
			http.Error(w, "custom needs targets", http.StatusBadRequest)
			return
		}
		stub.profiles[userID] = update.Profile
		name := "Arthur"
		if userID == "luiza" {
			name = "Luiza"
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(userResponse{User: portfolio.User{
			ID: userID, Name: name, Profile: update.Profile, CustomTargets: stub.customTargets[userID],
		}})
	})
	mux.HandleFunc("GET /assets", func(w http.ResponseWriter, r *http.Request) {
		stub.assets++
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("user") == "luiza" {
			stub.luiza++
			_, _ = fmt.Fprint(w, `{"assets":[]}`)
			return
		}
		_ = json.NewEncoder(w).Encode(assetsResponse{Assets: stub.holdings})
	})
	mux.HandleFunc("PATCH /assets", func(w http.ResponseWriter, r *http.Request) {
		var update portfolio.AssetUpdate
		if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		stub.updates = append(stub.updates, update)
		for i := range stub.holdings {
			if stub.holdings[i].Symbol != update.Symbol {
				continue
			}
			if update.Liquidate {
				stub.holdings = append(stub.holdings[:i], stub.holdings[i+1:]...)
				break
			}
			if update.Quantity != nil {
				stub.holdings[i].Quantity = *update.Quantity
			}
			if update.Price != nil {
				stub.prices[strings.ToUpper(update.Symbol)] = *update.Price
			}
			if update.AveragePrice != nil {
				stub.holdings[i].TotalCost = *update.AveragePrice * float64(stub.holdings[i].Quantity)
				stub.holdings[i].AverageCost = *update.AveragePrice
			}
			if update.TotalCost != nil {
				stub.holdings[i].TotalCost = *update.TotalCost
				if stub.holdings[i].Quantity > 0 {
					stub.holdings[i].AverageCost = *update.TotalCost / float64(stub.holdings[i].Quantity)
				}
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(assetsResponse{Assets: stub.holdings})
	})
	mux.HandleFunc("GET /assets/known", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(knownAssetsResponse{Assets: stub.known})
	})
	mux.HandleFunc("POST /assets", func(w http.ResponseWriter, r *http.Request) {
		var p portfolio.AssetPurchase
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		stub.purchases = append(stub.purchases, p)
		if stub.addError != "" {
			http.Error(w, stub.addError, http.StatusBadRequest)
			return
		}
		stub.holdings = append(stub.holdings, portfolio.Asset{
			Symbol: p.Symbol, Label: p.Symbol, Quantity: p.Quantity,
			TotalCost: p.TotalCost, AverageCost: p.UnitPrice(), Class: portfolio.ClassStock,
		})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(addAssetResponse{
			Asset:  portfolio.KnownAsset{Symbol: p.Symbol, Exchange: portfolio.ExchangeB3},
			Assets: stub.holdings,
		})
	})
	mux.HandleFunc("GET /history", func(w http.ResponseWriter, r *http.Request) {
		stub.historyUsers = append(stub.historyUsers, r.URL.Query().Get("user"))
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(historyResponse{History: append([]portfolio.HistoryPoint{}, stub.history...)})
	})
	writeSymbols := func(w http.ResponseWriter) {
		symbols := make([]cache.Symbol, 0, len(stub.prices))
		for name, price := range stub.prices {
			symbols = append(symbols, cache.Symbol{Name: name, Price: price})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(symbolsResponse{Symbols: symbols})
	}
	mux.HandleFunc("GET /symbols", func(w http.ResponseWriter, _ *http.Request) {
		stub.symbols++
		writeSymbols(w)
	})
	mux.HandleFunc("POST /symbols/refresh", func(w http.ResponseWriter, _ *http.Request) {
		stub.refreshes++
		writeSymbols(w)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, stub
}
