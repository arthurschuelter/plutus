package tui

import (
	"math"
	"strings"
	"testing"

	"github.com/arthurschuelter/plutus/internal/api/cache"
	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/arthurschuelter/plutus/internal/portfolio"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// gainTestAssets has a large gain with a small %, a small gain with a large
// %, a loss, and a flat fixed income holding.
func gainTestAssets() ([]Asset, []cache.Symbol) {
	return []Asset{
		{Symbol: "BOVA11", Class: ClassETF, Exposure: portfolio.AllocationGroupStocks, Quantity: 10, TotalCost: 1000}, // 1200: +200, +20%
		{Symbol: "PETR4", Class: ClassStock, Quantity: 100, TotalCost: 3500},                                          // 3800: +300, +8.57%
		{Symbol: "HGLG11", Class: ClassFII, Quantity: 20, TotalCost: 3320},                                            // 3200: -120
		{Label: "LCA BB", Class: ClassLCA, Quantity: 1, TotalCost: 500, AverageCost: 500},                             // 500: 0
	}, []cache.Symbol{
		{Name: "BOVA11", Price: 120},
		{Name: "PETR4", Price: 38},
		{Name: "HGLG11", Price: 160},
	}
}

func TestAssetRowsByShare(t *testing.T) {
	rows := assetRows(typeTestAssets(), typeTestQuotes(), sortByShare)

	// SOLD3 has quantity 0 and is hidden.
	want := []string{"PETR4", "IVVB11", "BOVA11", "CDB Inter", "LCA BB", "GOLD11"}
	if len(rows) != len(want) {
		t.Fatalf("got %d rows, want %v", len(rows), want)
	}
	var total float64
	for i, row := range rows {
		if row.name != want[i] {
			t.Errorf("row %d = %s, want %s", i, row.name, want[i])
		}
		total += row.share
	}
	if math.Abs(total-100) > 0.001 {
		t.Errorf("shares sum to %.4f, want 100", total)
	}
	if got := rows[0].share; math.Abs(got-100*3800.0/8560) > 0.001 {
		t.Errorf("PETR4 share = %.4f, want %.4f", got, 100*3800.0/8560)
	}
	// A CDB's gain is its recorded value minus its cost, as everywhere else.
	if cdb := rows[3]; cdb.gain() != 100 || math.Abs(cdb.returnPct()-100.0/9) > 0.001 {
		t.Errorf("CDB Inter gain = %.2f (%.4f%%), want +100 (+11.11%%)", cdb.gain(), cdb.returnPct())
	}
	// The bar ink is the group the asset counts toward: BOVA11 is a stocks ETF.
	if rows[2].group != groupIndex(portfolio.AllocationGroupStocks) {
		t.Errorf("BOVA11 group = %d, want stocks", rows[2].group)
	}
}

func TestAssetRowsByGainRanksReais(t *testing.T) {
	assets, quotes := gainTestAssets()
	rows := assetRows(assets, quotes, sortByGain)

	// PETR4 (+R$ 300, 8.57%) outranks BOVA11 (+R$ 200, 20%); the loss is last.
	want := []string{"PETR4", "BOVA11", "LCA BB", "HGLG11"}
	for i, row := range rows {
		if row.name != want[i] {
			t.Fatalf("gain order = %v, want %v", rowNames(rows), want)
		}
	}
	if got := rows[3].gain(); got != -120 {
		t.Errorf("HGLG11 gain = %.2f, want -120", got)
	}
}

func rowNames(rows []assetRow) []string {
	names := make([]string, len(rows))
	for i, row := range rows {
		names[i] = row.name
	}
	return names
}

// toByAsset presses t until the screen shows By asset.
func toByAsset(t *testing.T, s *allocationScreen) string {
	t.Helper()
	s.Update(keyRune('t'))
	s.Update(keyRune('t'))
	view := ansi.Strip(s.View())
	if !strings.Contains(view, "‹ By asset ›") {
		t.Fatalf("two presses of t should open By asset:\n%s", view)
	}
	return view
}

func TestAllocationCyclesThreeModes(t *testing.T) {
	s := newAllocationScreen(typeTestContext())
	byGroup := ansi.Strip(s.View())
	if !strings.Contains(byGroup, "By type") || !strings.Contains(byGroup, "By asset") {
		t.Errorf("the mode line should name all three modes:\n%s", byGroup)
	}
	toByAsset(t, s)
	if !hasHelp(s.ShortHelp(), "t", "by group") {
		t.Errorf("By asset help should offer t → by group: %v", s.ShortHelp())
	}
	s.Update(keyRune('t'))
	if again := ansi.Strip(s.View()); again != byGroup {
		t.Errorf("three presses should restore the group view unchanged:\n%s\n---\n%s", again, byGroup)
	}
}

func TestAllocationByAssetShareSort(t *testing.T) {
	s := newAllocationScreen(typeTestContext())
	view := toByAsset(t, s)

	// PETR4 44%, IVVB11 23%, BOVA11 14% and CDB Inter 12% are over 10%.
	for _, want := range []string{"› PETR4", "44% ▲", "12% ▲", "+R$ 800.00", "+26.67%", "4 assets over the 10% limit"} {
		if !strings.Contains(view, want) {
			t.Errorf("By asset (share) lacks %q:\n%s", want, view)
		}
	}
	if strings.Contains(view, "6% ▲") {
		t.Errorf("LCA BB at 6%% is under the limit and must not be flagged:\n%s", view)
	}
	if !hasHelp(s.ShortHelp(), "s", "sort by gain") {
		t.Errorf("By asset help should offer s → sort by gain: %v", s.ShortHelp())
	}
}

func TestAllocationByAssetNoneOverLimit(t *testing.T) {
	ctx := typeTestContext()
	ctx.assets, ctx.symbols = nil, nil
	for i := range 11 {
		ctx.assets = append(ctx.assets, Asset{Label: string(rune('A' + i)), Class: ClassCDB, Quantity: 1, TotalCost: 100, AverageCost: 100})
	}
	s := newAllocationScreen(ctx)
	view := toByAsset(t, s)
	if strings.Contains(view, "▲") || !strings.Contains(view, "no asset over the 10% limit") {
		t.Errorf("eleven equal holdings are each 9%%, none over the limit:\n%s", view)
	}
}

func TestAllocationByAssetGainSort(t *testing.T) {
	ctx := typeTestContext()
	ctx.assets, ctx.symbols = gainTestAssets()
	s := newAllocationScreen(ctx)
	toByAsset(t, s)
	s.Update(keyRune('s'))
	view := ansi.Strip(s.View())

	petr, bova, hglg := strings.Index(view, "PETR4"), strings.Index(view, "BOVA11"), strings.Index(view, "HGLG11")
	if petr < 0 || petr > bova || bova > hglg {
		t.Fatalf("gain sort should list PETR4, BOVA11, then the loss HGLG11:\n%s", view)
	}
	// Net gain is 300 + 200 - 120 = 380; the two gainers made 500 of it.
	if !strings.Contains(view, "-R$ 120.00") || !strings.Contains(view, "top 2 gainers: 132% of the total gain") {
		t.Errorf("gain sort should show the loss and the top gainers' share:\n%s", view)
	}
	if !hasHelp(s.ShortHelp(), "s", "sort by share") {
		t.Errorf("gain sort help should offer s → sort by share: %v", s.ShortHelp())
	}

	// The sort survives leaving By asset and coming back.
	s.Update(keyRune('t'))
	s.Update(keyRune('t'))
	s.Update(keyRune('t'))
	if again := ansi.Strip(s.View()); again != view {
		t.Errorf("the gain sort should survive a full mode cycle:\n%s\n---\n%s", again, view)
	}
}

func TestAllocationByAssetScrollsToCursor(t *testing.T) {
	ctx := typeTestContext()
	ctx.assets, ctx.symbols = nil, nil
	for i := range 30 {
		// Distinct values keep the share order equal to the input order.
		ctx.assets = append(ctx.assets, Asset{Label: "Asset " + string(rune('A'+i/26)) + string(rune('a'+i%26)),
			Class: ClassCDB, Quantity: 1, TotalCost: float64(1000 - i), AverageCost: float64(1000 - i)})
	}
	s := newAllocationScreen(ctx)
	toByAsset(t, s)
	for range 19 {
		s.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	view := ansi.Strip(s.View())
	if !strings.Contains(view, "› Asset At") {
		t.Errorf("the 20th row should be focused and visible after scrolling:\n%s", view)
	}
	if strings.Contains(view, "Asset Aa ") {
		t.Errorf("the first row should have scrolled out of view:\n%s", view)
	}
}

func TestAllocationByAssetEditsAndComesBack(t *testing.T) {
	m := New("http://127.0.0.1:1", i18n.New(i18n.LocaleEN))
	*m.ctx = *typeTestContext()
	m.screen = screenAllocation
	press := func(msg tea.Msg) {
		t.Helper()
		next, cmd := m.Update(msg)
		m = next.(Model)
		for cmd != nil {
			out := cmd()
			nav, ok := out.(navigateMsg)
			if !ok {
				return
			}
			next, cmd = m.Update(nav)
			m = next.(Model)
		}
	}
	press(keyRune('t'))
	press(keyRune('t'))
	press(tea.KeyMsg{Type: tea.KeyEnter}) // PETR4, the largest share
	if m.screen != screenEditAsset || !strings.Contains(m.screens[screenEditAsset].Title(), "PETR4") {
		t.Fatalf("enter in By asset should edit PETR4, on screen %d: %s", m.screen, m.screens[m.screen].Title())
	}
	press(tea.KeyMsg{Type: tea.KeyEsc})
	if m.screen != screenAllocation {
		t.Fatalf("esc should return to Allocation, on screen %d", m.screen)
	}
	if view := ansi.Strip(m.screens[screenAllocation].View()); !strings.Contains(view, "‹ By asset ›") {
		t.Errorf("Allocation should still be in By asset:\n%s", view)
	}
}
