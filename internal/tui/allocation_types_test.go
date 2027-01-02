package tui

import (
	"math"
	"strings"
	"testing"

	"github.com/arthurschuelter/plutus/internal/api/cache"
	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/arthurschuelter/plutus/internal/portfolio"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func typeTestAssets() []Asset {
	return []Asset{
		{Symbol: "BOVA11", Class: ClassETF, Exposure: portfolio.AllocationGroupStocks, Quantity: 10, TotalCost: 1000},
		{Symbol: "IVVB11", Class: ClassETF, Exposure: portfolio.AllocationGroupInternational, Quantity: 5, TotalCost: 1500},
		{Symbol: "PETR4", Class: ClassStock, Quantity: 100, TotalCost: 3000},
		{Label: "CDB Inter", Class: ClassCDB, Quantity: 1, TotalCost: 900, AverageCost: 1000},
		{Label: "LCA BB", Class: ClassLCA, Quantity: 1, TotalCost: 500, AverageCost: 500},
		{Symbol: "GOLD11", Class: AssetClass("gold"), Quantity: 1, TotalCost: 50},
		{Symbol: "SOLD3", Class: ClassStock, Quantity: 0, TotalCost: 0},
	}
}

func typeTestQuotes() []cache.Symbol {
	return []cache.Symbol{
		{Name: "BOVA11", Price: 120}, // 1200
		{Name: "IVVB11", Price: 400}, // 2000
		{Name: "PETR4", Price: 38},   // 3800
		{Name: "GOLD11", Price: 60},  // 60
	}
}

func TestTypeRowsGroupsByAssetType(t *testing.T) {
	rows := typeRows(typeTestAssets(), typeTestQuotes(), i18n.New(i18n.LocaleEN))

	// ETFs 3200, Stocks 3800, Fixed income 1500, Other 60; no FIIs row.
	wantNames := []string{"Brazilian Stocks", "ETFs", "Fixed income", "Other"}
	wantValues := []float64{3800, 3200, 1500, 60}
	wantCounts := []int{1, 2, 2, 1}
	if len(rows) != len(wantNames) {
		t.Fatalf("got %d rows %+v, want %v", len(rows), rows, wantNames)
	}
	total := 3800.0 + 3200 + 1500 + 60
	for i, row := range rows {
		if row.name != wantNames[i] || row.value != wantValues[i] || row.count != wantCounts[i] {
			t.Errorf("row %d = %s %.2f (%d assets), want %s %.2f (%d)", i, row.name, row.value, row.count, wantNames[i], wantValues[i], wantCounts[i])
		}
		if math.Abs(row.share-100*wantValues[i]/total) > 0.001 {
			t.Errorf("row %d share = %.4f, want %.4f", i, row.share, 100*wantValues[i]/total)
		}
	}

	// Return on cost: ETFs cost 2500 and are worth 3200.
	if got := rows[1].returnPct(); math.Abs(got-28) > 0.001 {
		t.Errorf("ETFs return = %.4f, want 28", got)
	}
}

func TestTypeRowsSplitETFsByExposure(t *testing.T) {
	rows := typeRows(typeTestAssets(), typeTestQuotes(), i18n.New(i18n.LocaleEN))
	etfs := rows[1]
	if len(etfs.segments) != 2 {
		t.Fatalf("ETF segments = %+v, want international and stocks", etfs.segments)
	}
	// Biggest first: IVVB11 (international, 2000) before BOVA11 (stocks, 1200).
	if etfs.segments[0].group != groupIndex(portfolio.AllocationGroupInternational) || etfs.segments[0].value != 2000 {
		t.Errorf("first segment = %+v, want international 2000", etfs.segments[0])
	}
	if etfs.segments[1].group != groupIndex(portfolio.AllocationGroupStocks) || etfs.segments[1].value != 1200 {
		t.Errorf("second segment = %+v, want stocks 1200", etfs.segments[1])
	}
}

func TestTypeRowsETFWithoutExposureIsOtherInk(t *testing.T) {
	assets := []Asset{{Symbol: "NEWX11", Class: ClassETF, Quantity: 1, TotalCost: 100}}
	rows := typeRows(assets, nil, i18n.New(i18n.LocaleEN))
	if len(rows) != 1 || rows[0].name != "ETFs" {
		t.Fatalf("rows = %+v, want one ETFs row", rows)
	}
	if seg := rows[0].segments[0]; seg.group != len(allocationGroups) {
		t.Errorf("segment group = %d, want Other (%d)", seg.group, len(allocationGroups))
	}
}

func TestTypeRowsTotalMatchesGroupTotal(t *testing.T) {
	tr := i18n.New(i18n.LocaleEN)
	assets, quotes := typeTestAssets(), typeTestQuotes()
	var byType, byGroup float64
	for _, row := range typeRows(assets, quotes, tr) {
		byType += row.value
	}
	for _, row := range allocationRows(assets, quotes, portfolio.TargetsFor(portfolio.ProfileBalanced, nil), tr) {
		byGroup += row.value
	}
	if math.Abs(byType-byGroup) > 0.001 {
		t.Errorf("type total %.2f != group total %.2f", byType, byGroup)
	}
}

func typeTestContext() *appContext {
	return &appContext{
		tr:      i18n.New(i18n.LocaleEN),
		width:   112,
		height:  24,
		profile: portfolio.ProfileBalanced,
		assets:  typeTestAssets(),
		symbols: typeTestQuotes(),
	}
}

func TestAllocationTogglesBetweenGroupAndType(t *testing.T) {
	s := newAllocationScreen(typeTestContext())
	byGroup := ansi.Strip(s.View())
	if !strings.Contains(byGroup, "‹ By group ›") || !strings.Contains(byGroup, "target") {
		t.Fatalf("allocation should open By group with targets:\n%s", byGroup)
	}
	if !hasHelp(s.ShortHelp(), "t", "by type") {
		t.Errorf("By group help should offer t → by type: %v", s.ShortHelp())
	}

	s.Update(keyRune('t'))
	byType := ansi.Strip(s.View())
	for _, want := range []string{"‹ By type ›", "ETFs", "Brazilian Stocks", "Fixed income", "assets", "return", "+28.00%"} {
		if !strings.Contains(byType, want) {
			t.Errorf("By type view lacks %q:\n%s", want, byType)
		}
	}
	if strings.Contains(byType, "target") || strings.Contains(byType, "FIIs") {
		t.Errorf("By type shows no targets and no empty types:\n%s", byType)
	}
	if !hasHelp(s.ShortHelp(), "t", "by group") {
		t.Errorf("By type help should offer t → by group: %v", s.ShortHelp())
	}

	s.Update(keyRune('t'))
	if again := ansi.Strip(s.View()); again != byGroup {
		t.Errorf("toggling back should restore the group view unchanged:\n%s\n---\n%s", again, byGroup)
	}
}

func TestAllocationTypeFocusLine(t *testing.T) {
	s := newAllocationScreen(typeTestContext())
	s.Update(keyRune('t'))
	s.Update(tea.KeyMsg{Type: tea.KeyDown}) // Stocks -> ETFs
	view := ansi.Strip(s.View())
	if !strings.Contains(view, "› ETFs") {
		t.Fatalf("down should focus ETFs:\n%s", view)
	}
	if !strings.Contains(view, "ETFs → International R$ 2,000.00 · Brazilian Stocks R$ 1,200.00") {
		t.Errorf("a type spanning groups should spell out each group:\n%s", view)
	}
}

func TestAllocationModeSurvivesLeaving(t *testing.T) {
	s := newAllocationScreen(typeTestContext())
	s.Update(keyRune('t'))
	s.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if view := ansi.Strip(s.View()); !strings.Contains(view, "‹ By type ›") {
		t.Errorf("the mode should survive leaving the screen:\n%s", view)
	}
}

func hasHelp(bindings []key.Binding, keyName, desc string) bool {
	for _, b := range bindings {
		if b.Help().Key == keyName && b.Help().Desc == desc {
			return true
		}
	}
	return false
}

func TestAllocationTypeOpensItsAssets(t *testing.T) {
	m := New("http://127.0.0.1:1", i18n.New(i18n.LocaleEN))
	*m.ctx = *typeTestContext()
	m.screen = screenAllocation
	alloc := m.screens[screenAllocation]

	alloc.Update(keyRune('t'))
	alloc.Update(tea.KeyMsg{Type: tea.KeyDown}) // Stocks -> ETFs
	_, cmd := alloc.Update(tea.KeyMsg{Type: tea.KeyEnter})
	msg, ok := cmd().(navigateMsg)
	if !ok || !msg.byType {
		t.Fatalf("enter in By type should navigate to a type, got %#v", msg)
	}
	next, _ := m.Update(msg)
	m = next.(Model)

	detail := m.screens[screenAllocationDetail]
	if got := detail.Title(); got != "Allocation › ETFs" {
		t.Errorf("detail title = %q, want Allocation › ETFs", got)
	}
	view := ansi.Strip(detail.View())
	if !strings.Contains(view, "BOVA11") || !strings.Contains(view, "IVVB11") || strings.Contains(view, "PETR4") {
		t.Errorf("the ETFs detail should list only ETFs:\n%s", view)
	}

	// Opening a group afterwards lists the group again.
	next, _ = m.Update(navigateMsg{to: screenAllocationDetail, group: groupIndex(portfolio.AllocationGroupStocks)})
	m = next.(Model)
	view = ansi.Strip(m.screens[screenAllocationDetail].View())
	if !strings.Contains(view, "PETR4") || !strings.Contains(view, "BOVA11") || strings.Contains(view, "IVVB11") {
		t.Errorf("the Stocks group detail should list PETR4 and BOVA11 (stocks exposure):\n%s", view)
	}
}
