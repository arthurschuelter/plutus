package tui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/arthurschuelter/plutus/internal/api/cache"
	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/arthurschuelter/plutus/internal/portfolio"
	tea "github.com/charmbracelet/bubbletea"
)

type profileUpdate struct {
	userID  string
	profile portfolio.Profile
}

type apiStub struct {
	assets            int
	symbols           int
	luiza             int
	updates           []portfolio.AssetUpdate
	profileUpdates    []profileUpdate
	profiles          map[string]portfolio.Profile
	failProfileUpdate bool
	holdings          []portfolio.Asset
	prices            map[string]float64
}

func newAPIStub(t *testing.T) (*httptest.Server, *apiStub) {
	t.Helper()

	stub := &apiStub{
		holdings: []portfolio.Asset{
			{Symbol: "PETR4", Label: "Petrobras", Quantity: 10, TotalCost: 100, AverageCost: 10, Class: portfolio.ClassStock},
			{Symbol: "HGLG11", Label: "HGLG11", Quantity: 5, TotalCost: 500, AverageCost: 100, Class: portfolio.ClassFII},
			{Symbol: "CDB Demo", Label: "CDB Demo", Quantity: 1, TotalCost: 1000, AverageCost: 1000, Class: portfolio.ClassFix},
		},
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
			{ID: "arthur", Name: "Arthur", Profile: stub.profiles["arthur"]},
			{ID: "luiza", Name: "Luiza", Profile: stub.profiles["luiza"]},
		}})
	})
	mux.HandleFunc("PATCH /users", func(w http.ResponseWriter, r *http.Request) {
		if stub.failProfileUpdate {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		var update struct {
			Profile portfolio.Profile `json:"profile"`
		}
		if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		userID := r.URL.Query().Get("user")
		stub.profileUpdates = append(stub.profileUpdates, profileUpdate{userID: userID, profile: update.Profile})
		stub.profiles[userID] = update.Profile
		name := "Arthur"
		if userID == "luiza" {
			name = "Luiza"
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(userResponse{User: portfolio.User{
			ID: userID, Name: name, Profile: update.Profile,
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
	mux.HandleFunc("GET /symbols", func(w http.ResponseWriter, r *http.Request) {
		stub.symbols++
		symbols := make([]cache.Symbol, 0, len(stub.prices))
		for name, price := range stub.prices {
			symbols = append(symbols, cache.Symbol{Name: name, Price: price})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(symbolsResponse{Symbols: symbols})
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, stub
}

func keyRune(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

// runCmd executes a command tree and feeds every resulting message back into
// the model, mimicking the Bubble Tea runtime.
func runCmd(t *testing.T, model tea.Model, cmd tea.Cmd) tea.Model {
	t.Helper()
	if cmd == nil {
		return model
	}
	msg := cmd()
	if msg == nil {
		return model
	}
	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, c := range batch {
			model = runCmd(t, model, c)
		}
		return model
	}
	next, nextCmd := model.Update(msg)
	return runCmd(t, next, nextCmd)
}

func press(t *testing.T, model tea.Model, msg tea.Msg) tea.Model {
	t.Helper()
	next, cmd := model.Update(msg)
	return runCmd(t, next, cmd)
}

func newTestModel(t *testing.T) (tea.Model, *apiStub) {
	t.Helper()
	srv, stub := newAPIStub(t)
	model := tea.Model(New(srv.URL, i18n.New(i18n.LocaleEN)))
	model = runCmd(t, model, model.Init())
	return model, stub
}

func newMainMenuModel(t *testing.T) (tea.Model, *apiStub) {
	t.Helper()
	model, stub := newTestModel(t)
	model = press(t, model, tea.WindowSizeMsg{Width: 120, Height: 40})
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // user -> menu
	return model, stub
}

func TestLoadsAssetsFromAPI(t *testing.T) {
	model, stub := newMainMenuModel(t)

	if stub.assets != 1 || stub.symbols != 1 {
		t.Fatalf("API hits: assets=%d symbols=%d, want 1 each", stub.assets, stub.symbols)
	}

	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // menu -> stocks

	view := model.View()
	for _, want := range []string{"Listing all stocks", "PETR4", "HGLG11", "FII", "12.00"} {
		if !strings.Contains(view, want) {
			t.Errorf("stocks view missing %q:\n%s", want, view)
		}
	}
}

func TestScreenNavigation(t *testing.T) {
	model, _ := newTestModel(t)
	model = press(t, model, tea.WindowSizeMsg{Width: 120, Height: 40})

	if got := model.View(); !strings.Contains(got, "Choose a user") {
		t.Fatalf("expected user screen:\n%s", got)
	}
	if got := model.View(); !strings.Contains(got, "Arthur") || !strings.Contains(got, "Luiza") {
		t.Fatalf("expected users in selector:\n%s", got)
	}
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // user -> menu

	if got := model.View(); !strings.Contains(got, "Portfolio navigator") {
		t.Fatalf("expected main menu:\n%s", got)
	}
	if got := model.View(); !strings.Contains(got, "Profile: Balanced") {
		t.Fatalf("expected default balanced profile:\n%s", got)
	}

	// Main menu -> stocks -> menu.
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if got := model.View(); !strings.Contains(got, "Listing all stocks") {
		t.Fatalf("expected stocks screen:\n%s", got)
	}
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEsc})
	if got := model.View(); !strings.Contains(got, "Portfolio navigator") {
		t.Fatalf("expected main menu:\n%s", got)
	}

	// Menu -> allocation.
	model = press(t, model, keyRune('j'))
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if got := model.View(); !strings.Contains(got, "Portfolio allocation by class") {
		t.Fatalf("expected allocation screen:\n%s", got)
	}

	// Second group -> detail, carrying the selection over.
	model = press(t, model, keyRune('j'))
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if got := model.View(); !strings.Contains(got, "Assets in group") || !strings.Contains(got, "FIIs") {
		t.Fatalf("expected allocation detail for FIIs:\n%s", got)
	}
	if got := model.View(); !strings.Contains(got, "HGLG11") {
		t.Fatalf("detail screen missing group assets:\n%s", got)
	}

	// Detail -> allocation -> menu.
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEsc})
	if got := model.View(); !strings.Contains(got, "Portfolio allocation by class") {
		t.Fatalf("expected allocation screen after back:\n%s", got)
	}
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEsc})
	if got := model.View(); !strings.Contains(got, "Portfolio navigator") {
		t.Fatalf("expected main menu after back:\n%s", got)
	}
}

func TestReloadRefetchesFromAPI(t *testing.T) {
	model, stub := newMainMenuModel(t)
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // menu -> stocks

	model = press(t, model, keyRune('r'))
	if stub.assets != 2 || stub.symbols != 2 {
		t.Fatalf("API hits after reload: assets=%d symbols=%d, want 2 each", stub.assets, stub.symbols)
	}
	if got := model.View(); !strings.Contains(got, "PETR4") {
		t.Fatalf("expected stocks table after reload:\n%s", got)
	}
}

func TestEditAssetQuantity(t *testing.T) {
	model, stub := newMainMenuModel(t)
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // menu -> stocks

	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // PETR4 -> edit
	view := model.View()
	for _, want := range []string{"Edit asset", "PETR4", "Current quantity: 10", "Quantity: 10"} {
		if !strings.Contains(view, want) {
			t.Fatalf("edit view missing %q:\n%s", want, view)
		}
	}

	model = press(t, model, tea.KeyMsg{Type: tea.KeyUp})   // 11
	model = press(t, model, tea.KeyMsg{Type: tea.KeyDown}) // 10
	model = press(t, model, keyRune('+'))                  // 11
	if got := model.View(); !strings.Contains(got, "Quantity: 11") {
		t.Fatalf("expected quantity 11 in input:\n%s", got)
	}

	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // save
	if len(stub.updates) != 1 {
		t.Fatalf("updates = %+v", stub.updates)
	}
	update := stub.updates[0]
	if update.Symbol != "PETR4" || update.Quantity == nil || *update.Quantity != 11 || update.TotalCost != nil || update.Price != nil || update.AveragePrice != nil {
		t.Fatalf("update = %+v", update)
	}
	if got := model.View(); !strings.Contains(got, "Listing all stocks") {
		t.Fatalf("expected stocks screen after save:\n%s", got)
	}
}

func TestEditAssetFixedIncomeValue(t *testing.T) {
	model, stub := newMainMenuModel(t)
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // menu -> stocks
	model = press(t, model, keyRune('j'))
	model = press(t, model, keyRune('j'))                   // CDB Demo row
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // edit

	view := model.View()
	for _, want := range []string{"Edit asset", "CDB DEMO", "Price (R$): 1000.00", "Avg Price (R$): 1000.00"} {
		if !strings.Contains(view, want) {
			t.Fatalf("edit view missing %q:\n%s", want, view)
		}
	}

	model = press(t, model, tea.KeyMsg{Type: tea.KeyUp}) // price 1100
	model = press(t, model, tea.KeyMsg{Type: tea.KeyTab})
	model = press(t, model, tea.KeyMsg{Type: tea.KeyDown}) // avg price 900
	if got := model.View(); !strings.Contains(got, "Price (R$): 1100.00") || !strings.Contains(got, "Avg Price (R$): 900.00") {
		t.Fatalf("expected edited price and avg price:\n%s", got)
	}
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if len(stub.updates) != 1 {
		t.Fatalf("updates = %+v", stub.updates)
	}
	update := stub.updates[0]
	if update.Symbol != "CDB Demo" || update.Price == nil || *update.Price != 1100 ||
		update.AveragePrice == nil || *update.AveragePrice != 900 || update.Quantity != nil {
		t.Fatalf("update = %+v", update)
	}
	if got := model.View(); !strings.Contains(got, "Listing all stocks") || !strings.Contains(got, "1,100.00") {
		t.Fatalf("expected stocks screen with updated price:\n%s", got)
	}
}

func TestEditAssetTypeReplacesValue(t *testing.T) {
	model, stub := newMainMenuModel(t)
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // menu -> stocks
	model = press(t, model, keyRune('j'))
	model = press(t, model, keyRune('j'))
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // CDB Demo -> edit

	for _, r := range "8030" {
		model = press(t, model, keyRune(r))
	}
	if got := model.View(); !strings.Contains(got, "Price (R$): 8030") {
		t.Fatalf("expected typed price to replace prefilled value:\n%s", got)
	}

	model = press(t, model, tea.KeyMsg{Type: tea.KeyTab})
	for _, r := range "7900" {
		model = press(t, model, keyRune(r))
	}
	if got := model.View(); !strings.Contains(got, "Avg Price (R$): 7900") {
		t.Fatalf("expected typed avg price to replace prefilled value:\n%s", got)
	}

	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if len(stub.updates) != 1 {
		t.Fatalf("updates = %+v", stub.updates)
	}
	update := stub.updates[0]
	if update.Price == nil || *update.Price != 8030 || update.AveragePrice == nil || *update.AveragePrice != 7900 {
		t.Fatalf("update = %+v", update)
	}
	if got := model.View(); !strings.Contains(got, "Listing all stocks") {
		t.Fatalf("expected stocks screen after save:\n%s", got)
	}
}

func TestEditAssetTypeReplacesQuantity(t *testing.T) {
	model, stub := newMainMenuModel(t)
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // menu -> stocks
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // PETR4 -> edit

	for _, r := range "25" {
		model = press(t, model, keyRune(r))
	}
	if got := model.View(); !strings.Contains(got, "Quantity: 25") {
		t.Fatalf("expected typed quantity to replace prefilled value:\n%s", got)
	}

	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if len(stub.updates) != 1 {
		t.Fatalf("updates = %+v", stub.updates)
	}
	update := stub.updates[0]
	if update.Quantity == nil || *update.Quantity != 25 {
		t.Fatalf("update = %+v", update)
	}
	if got := model.View(); !strings.Contains(got, "Listing all stocks") {
		t.Fatalf("expected stocks screen after save:\n%s", got)
	}
}

func TestEditAssetInvestedValue(t *testing.T) {
	model, stub := newMainMenuModel(t)
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // menu -> stocks

	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // PETR4 -> edit
	view := model.View()
	for _, want := range []string{"Quantity: 10", "Invested Value (R$): 100.00"} {
		if !strings.Contains(view, want) {
			t.Fatalf("edit view missing %q:\n%s", want, view)
		}
	}

	model = press(t, model, tea.KeyMsg{Type: tea.KeyTab})
	for _, r := range "250" {
		model = press(t, model, keyRune(r))
	}
	if got := model.View(); !strings.Contains(got, "Invested Value (R$): 250") {
		t.Fatalf("expected edited invested value:\n%s", got)
	}

	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if len(stub.updates) != 1 {
		t.Fatalf("updates = %+v", stub.updates)
	}
	update := stub.updates[0]
	if update.Symbol != "PETR4" || update.Quantity == nil || *update.Quantity != 10 ||
		update.TotalCost == nil || *update.TotalCost != 250 || update.Price != nil || update.AveragePrice != nil {
		t.Fatalf("update = %+v", update)
	}
	if got := model.View(); !strings.Contains(got, "Listing all stocks") || !strings.Contains(got, "25.00") {
		t.Fatalf("expected stocks screen with recalculated avg price:\n%s", got)
	}
}

func TestLiquidateFixedIncomeAsset(t *testing.T) {
	model, stub := newMainMenuModel(t)
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // menu -> stocks
	model = press(t, model, keyRune('j'))
	model = press(t, model, keyRune('j'))
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // CDB Demo -> edit

	if got := model.View(); !strings.Contains(got, "liquidate") {
		t.Fatalf("expected liquidate option in help:\n%s", got)
	}
	model = press(t, model, keyRune('l'))
	if got := model.View(); !strings.Contains(got, "Liquidate this fixed income asset") {
		t.Fatalf("expected liquidation confirmation:\n%s", got)
	}

	// Esc cancels the confirmation without leaving the edit screen.
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEsc})
	if got := model.View(); !strings.Contains(got, "Edit asset") || len(stub.updates) != 0 {
		t.Fatalf("cancel should keep edit screen and skip update:\n%s", got)
	}

	model = press(t, model, keyRune('l'))
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if len(stub.updates) != 1 {
		t.Fatalf("updates = %+v", stub.updates)
	}
	update := stub.updates[0]
	if update.Symbol != "CDB Demo" || !update.Liquidate || update.Quantity != nil || update.Price != nil || update.AveragePrice != nil {
		t.Fatalf("update = %+v", update)
	}
	if got := model.View(); !strings.Contains(got, "Listing all stocks") || strings.Contains(got, "CDB DEMO") {
		t.Fatalf("expected stocks screen without liquidated asset:\n%s", got)
	}
}

func TestEditAssetValidationAndCancel(t *testing.T) {
	model, stub := newMainMenuModel(t)
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // menu -> stocks
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // PETR4 -> edit

	model = press(t, model, keyRune('.'))
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if len(stub.updates) != 0 {
		t.Fatalf("invalid input should not save: %+v", stub.updates)
	}
	if got := model.View(); !strings.Contains(got, "Invalid quantity") {
		t.Fatalf("expected validation error:\n%s", got)
	}

	model = press(t, model, tea.KeyMsg{Type: tea.KeyEsc})
	if got := model.View(); !strings.Contains(got, "Listing all stocks") {
		t.Fatalf("expected stocks screen after cancel:\n%s", got)
	}
	if len(stub.updates) != 0 {
		t.Fatalf("cancel should not save: %+v", stub.updates)
	}
}

func TestQuit(t *testing.T) {
	model, _ := newTestModel(t)
	if _, cmd := model.Update(keyRune('q')); cmd == nil {
		t.Fatal("q should quit from the user screen")
	}

	model, _ = newMainMenuModel(t)
	if _, cmd := model.Update(keyRune('q')); cmd == nil {
		t.Fatal("q should quit from the main menu")
	}
}

func TestProfileSelectionAndSwitch(t *testing.T) {
	model, stub := newMainMenuModel(t)

	if got := model.View(); !strings.Contains(got, "Profile: Balanced") {
		t.Fatalf("expected balanced profile by default:\n%s", got)
	}

	// Menu -> switch profile.
	model = press(t, model, keyRune('j'))
	model = press(t, model, keyRune('j'))
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	view := model.View()
	for _, want := range []string{"Choose an investor profile", "Conservative", "Balanced", "Aggressive"} {
		if !strings.Contains(view, want) {
			t.Fatalf("profile screen missing %q:\n%s", want, view)
		}
	}

	// Balanced is selected by default; move to Conservative.
	model = press(t, model, keyRune('k'))
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if got := model.View(); !strings.Contains(got, "Profile: Conservative") {
		t.Fatalf("expected conservative profile on menu:\n%s", got)
	}
	if len(stub.profileUpdates) != 1 {
		t.Fatalf("profile updates = %+v", stub.profileUpdates)
	}
	if update := stub.profileUpdates[0]; update.userID != "arthur" || update.profile != portfolio.ProfileConservative {
		t.Fatalf("profile update = %+v", update)
	}

	// Reopening the profile screen highlights the persisted profile.
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if got := model.View(); !strings.Contains(got, "> Conservative") {
		t.Fatalf("expected conservative selected:\n%s", got)
	}
}

func TestUserSelectionAndSwitch(t *testing.T) {
	model, stub := newMainMenuModel(t)

	if got := model.View(); !strings.Contains(got, "User: Arthur") {
		t.Fatalf("expected Arthur on menu:\n%s", got)
	}
	if got := model.View(); !strings.Contains(got, "Profile: Balanced") {
		t.Fatalf("expected Arthur's balanced profile on menu:\n%s", got)
	}

	// Menu -> switch user (third menu row).
	model = press(t, model, keyRune('j'))
	model = press(t, model, keyRune('j'))
	model = press(t, model, keyRune('j'))
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if got := model.View(); !strings.Contains(got, "Choose a user") {
		t.Fatalf("expected user screen from menu:\n%s", got)
	}
	if got := model.View(); !strings.Contains(got, "Arthur (Balanced)") || !strings.Contains(got, "Luiza (Aggressive)") {
		t.Fatalf("expected profiles linked to users:\n%s", got)
	}

	// Arthur is selected by default; move to Luiza.
	model = press(t, model, keyRune('j'))
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if got := model.View(); !strings.Contains(got, "User: Luiza") {
		t.Fatalf("expected Luiza on menu:\n%s", got)
	}
	if got := model.View(); !strings.Contains(got, "Profile: Aggressive") {
		t.Fatalf("expected Luiza's aggressive profile on menu:\n%s", got)
	}
	if stub.assets != 2 || stub.luiza != 1 {
		t.Fatalf("API hits: assets=%d luiza=%d, want 2 and 1", stub.assets, stub.luiza)
	}

	// Luiza has no assets: allocation screen should be empty.
	// Menu cursor stayed on "Switch user" (row 3), so move up to Allocation.
	model = press(t, model, keyRune('k'))
	model = press(t, model, keyRune('k'))
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if got := model.View(); !strings.Contains(got, "No assets to display.") {
		t.Fatalf("expected empty allocation for Luiza:\n%s", got)
	}
}

func TestProfileUpdateFailureKeepsProfile(t *testing.T) {
	model, stub := newMainMenuModel(t)

	model = press(t, model, keyRune('j'))
	model = press(t, model, keyRune('j'))
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // profile screen
	stub.failProfileUpdate = true
	model = press(t, model, keyRune('k'))
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})

	if got := model.View(); !strings.Contains(got, "Choose an investor profile") || !strings.Contains(got, "update profile") {
		t.Fatalf("expected profile screen with error:\n%s", got)
	}
	if got := model.View(); strings.Contains(got, "Profile: Conservative") {
		t.Fatalf("profile should not change on failure:\n%s", got)
	}
}
