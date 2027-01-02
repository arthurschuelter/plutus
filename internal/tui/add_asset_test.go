package tui

import (
	"strings"
	"testing"

	"github.com/arthurschuelter/plutus/internal/portfolio"
	tea "github.com/charmbracelet/bubbletea"
)

var knownForTests = []portfolio.KnownAsset{
	{Symbol: "BBAS3", Exchange: "B3", Type: "stock", Class: portfolio.ClassStock, Price: 14.82},
	{Symbol: "BBSE3", Exchange: "B3", Type: "stock", Class: portfolio.ClassStock, Price: 33.1},
	{Symbol: "PETR4", Exchange: "B3", Type: "stock", Class: portfolio.ClassStock, Price: 41.8},
	{Symbol: "HGLG11", Exchange: "B3", Type: "fii", Class: portfolio.ClassFII, Price: 160},
}

// openAddAsset goes from the main menu to Holdings and presses a.
func openAddAsset(t *testing.T) (tea.Model, *apiStub) {
	t.Helper()
	model, stub := newMainMenuModel(t)
	stub.known = knownForTests
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // menu -> holdings
	return press(t, model, keyRune('a')), stub
}

func typeText(t *testing.T, model tea.Model, text string) tea.Model {
	t.Helper()
	for _, r := range text {
		model = press(t, model, keyRune(r))
	}
	return model
}

func TestAddAssetSuggestsKnownAssets(t *testing.T) {
	model, _ := openAddAsset(t)

	view := model.View()
	for _, want := range []string{"Add asset", "BBAS3", "PETR4", "HGLG11", "14.82", "held 10"} {
		if !strings.Contains(view, want) {
			t.Errorf("add view missing %q:\n%s", want, view)
		}
	}

	model = typeText(t, model, "bb")
	view = model.View()
	if !strings.Contains(view, "BBAS3") || !strings.Contains(view, "BBSE3") || strings.Contains(view, "HGLG11") {
		t.Errorf("typing bb should leave only BB* suggestions:\n%s", view)
	}
	if strings.Contains(view, "New asset") {
		t.Errorf("a prefix of known assets should not be offered as a new asset:\n%s", view)
	}

	model = typeText(t, model, "x")
	if view := model.View(); !strings.Contains(view, "New asset") || !strings.Contains(view, "Type") {
		t.Errorf("an unknown symbol should ask for its type:\n%s", view)
	}
}

func TestAddAssetBuysKnownAsset(t *testing.T) {
	model, stub := openAddAsset(t)

	model = typeText(t, model, "bb")
	model = press(t, model, tea.KeyMsg{Type: tea.KeyDown})  // BBAS3 -> BBSE3
	model = press(t, model, tea.KeyMsg{Type: tea.KeyUp})    // back to BBAS3
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // pick, move to quantity
	model = typeText(t, model, "10")
	model = press(t, model, tea.KeyMsg{Type: tea.KeyTab})
	model = typeText(t, model, "148,2")

	if view := model.View(); !strings.Contains(view, "Unit price R$ 14.82") || !strings.Contains(view, "market R$ 14.82") {
		t.Errorf("missing price line:\n%s", view)
	}
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})

	want := portfolio.AssetPurchase{Symbol: "BBAS3", Quantity: 10, TotalCost: 148.2}
	if len(stub.purchases) != 1 || stub.purchases[0] != want {
		t.Fatalf("purchases = %+v, want [%+v]", stub.purchases, want)
	}
	view := model.View()
	if !strings.Contains(view, "Holdings (4)") || !strings.Contains(view, "BBAS3") {
		t.Errorf("expected Holdings with the new asset:\n%s", view)
	}
}

func TestAddAssetNewAssetSendsType(t *testing.T) {
	model, stub := openAddAsset(t)

	model = typeText(t, model, "NEWX11")
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // no suggestion, move on
	model = typeText(t, model, "3")
	model = press(t, model, tea.KeyMsg{Type: tea.KeyTab})
	model = typeText(t, model, "300")
	model = press(t, model, tea.KeyMsg{Type: tea.KeyTab}) // type field
	model = press(t, model, tea.KeyMsg{Type: tea.KeyRight})
	if view := model.View(); !strings.Contains(view, "‹ fii ›") {
		t.Errorf("type selector should show fii:\n%s", view)
	}
	press(t, model, tea.KeyMsg{Type: tea.KeyEnter})

	want := portfolio.AssetPurchase{Symbol: "NEWX11", Quantity: 3, TotalCost: 300, Type: "fii"}
	if len(stub.purchases) != 1 || stub.purchases[0] != want {
		t.Fatalf("purchases = %+v, want [%+v]", stub.purchases, want)
	}
}

func TestAddAssetValidatesBeforeSending(t *testing.T) {
	model, stub := openAddAsset(t)

	model = typeText(t, model, "PETR4")
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // quantity empty
	if view := model.View(); !strings.Contains(view, "Quantity must be a whole number above zero") {
		t.Errorf("missing quantity error:\n%s", view)
	}
	model = typeText(t, model, "abc5") // letters are dropped
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if view := model.View(); !strings.Contains(view, "Total paid must be above zero") {
		t.Errorf("missing total error:\n%s", view)
	}
	if len(stub.purchases) != 0 {
		t.Fatalf("purchases sent despite invalid form: %+v", stub.purchases)
	}
}

func TestAddAssetShowsAPIError(t *testing.T) {
	model, stub := openAddAsset(t)
	stub.addError = "unknown asset: type must be one of stock, fii"

	model = typeText(t, model, "PETR4")
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	model = typeText(t, model, "1")
	model = press(t, model, tea.KeyMsg{Type: tea.KeyTab})
	model = typeText(t, model, "40")
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})

	view := model.View()
	if !strings.Contains(view, "type must be one of stock, fii") || !strings.Contains(view, "Add asset") {
		t.Errorf("expected the API error on the form:\n%s", view)
	}
}

func TestAddAssetEscGoesBack(t *testing.T) {
	model, _ := openAddAsset(t)
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEsc})
	if view := model.View(); !strings.Contains(view, "Holdings (3)") {
		t.Errorf("esc should return to Holdings:\n%s", view)
	}
}

func TestAddAssetFromEmptyHoldings(t *testing.T) {
	model, stub := newMainMenuModel(t)
	stub.holdings = nil
	model = press(t, model, keyRune('r')) // reload with no holdings
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if view := model.View(); !strings.Contains(view, "No assets yet. Press a to add one.") {
		t.Fatalf("expected the empty holdings hint:\n%s", view)
	}
	if view := press(t, model, keyRune('a')).View(); !strings.Contains(view, "Add asset") {
		t.Errorf("a should open Add asset from empty holdings:\n%s", view)
	}
}

func TestAddAssetNewETFSendsExposure(t *testing.T) {
	model, stub := openAddAsset(t)

	model = typeText(t, model, "NEWE11")
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	model = typeText(t, model, "2")
	model = press(t, model, tea.KeyMsg{Type: tea.KeyTab})
	model = typeText(t, model, "200")
	model = press(t, model, tea.KeyMsg{Type: tea.KeyTab}) // type: stock
	model = press(t, model, tea.KeyMsg{Type: tea.KeyRight})
	model = press(t, model, tea.KeyMsg{Type: tea.KeyRight}) // etf
	if view := model.View(); !strings.Contains(view, "Exposure: Brazilian Stocks") {
		t.Fatalf("a new ETF should ask for its exposure:\n%s", view)
	}
	model = press(t, model, tea.KeyMsg{Type: tea.KeyTab}) // exposure
	for range 4 {
		model = press(t, model, tea.KeyMsg{Type: tea.KeyRight}) // stocks -> FIIs -> fixed income -> treasure -> international
	}
	if view := model.View(); !strings.Contains(view, "‹ International ›") {
		t.Fatalf("exposure selector should show International:\n%s", view)
	}
	press(t, model, tea.KeyMsg{Type: tea.KeyEnter})

	want := portfolio.AssetPurchase{Symbol: "NEWE11", Quantity: 2, TotalCost: 200, Type: "etf", Exposure: portfolio.AllocationGroupInternational}
	if len(stub.purchases) != 1 || stub.purchases[0] != want {
		t.Fatalf("purchases = %+v, want [%+v]", stub.purchases, want)
	}
}

func TestClassBadge(t *testing.T) {
	for _, tc := range []struct {
		class    AssetClass
		exposure portfolio.AllocationGroup
		want     string
	}{
		{ClassETF, portfolio.AllocationGroupInternational, "ETF·INT"},
		{ClassETF, portfolio.AllocationGroupFixedIncome, "ETF·FIX"},
		{ClassETF, portfolio.AllocationGroupTreasure, "ETF·TRS"},
		{ClassETF, "", "ETF"},
		{ClassStock, portfolio.AllocationGroupStocks, "STK"},
	} {
		if got := classBadge(tc.class, tc.exposure); got != tc.want {
			t.Errorf("classBadge(%s, %q) = %q, want %q", tc.class, tc.exposure, got, tc.want)
		}
	}
}
