package tui

import (
	"strings"
	"testing"

	"github.com/arthurschuelter/plutus/internal/api/cache"
	"github.com/arthurschuelter/plutus/internal/i18n"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestAllocationDetailNavigatesAssets(t *testing.T) {
	ctx := &appContext{
		tr:     i18n.New(i18n.LocaleEN),
		width:  120,
		height: 40,
		assets: []Asset{
			{Symbol: "PETR4", Class: ClassStock, Quantity: 10, TotalCost: 300, AverageCost: 30},
			{Symbol: "WEGE3", Class: ClassStock, Quantity: 4, TotalCost: 160, AverageCost: 40},
		},
		symbols: []cache.Symbol{{Name: "PETR4", Price: 38.5}},
	}
	s := newAllocationDetailScreen(ctx)
	s.setGroup(0)

	view := ansi.Strip(s.View())
	if !strings.Contains(view, "› PETR4") || !strings.Contains(view, "10 × R$ 38.50 = R$ 385.00") {
		t.Fatalf("first asset should be focused with its value spelled out:\n%s", view)
	}

	s.Update(tea.KeyMsg{Type: tea.KeyDown})
	view = ansi.Strip(s.View())
	if !strings.Contains(view, "› WEGE3") || !strings.Contains(view, "4 × R$ 40.00 = R$ 160.00") {
		t.Fatalf("down should focus WEGE3:\n%s", view)
	}
	if !strings.Contains(view, "no quote, valued at cost") {
		t.Errorf("an unquoted asset should say it is valued at cost:\n%s", view)
	}

	s.Update(tea.KeyMsg{Type: tea.KeyDown}) // stays on the last row
	s.Update(tea.KeyMsg{Type: tea.KeyUp})
	if view = ansi.Strip(s.View()); !strings.Contains(view, "› PETR4") {
		t.Fatalf("up should return to PETR4:\n%s", view)
	}
}

func TestAllocationDetailShowsGain(t *testing.T) {
	ctx := &appContext{
		tr:     i18n.New(i18n.LocaleEN),
		width:  120,
		height: 40,
		assets: []Asset{
			{Symbol: "PETR4", Class: ClassStock, Quantity: 10, TotalCost: 300, AverageCost: 30},
			{Symbol: "WEGE3", Class: ClassStock, Quantity: 4, TotalCost: 200, AverageCost: 50},
		},
		symbols: []cache.Symbol{{Name: "PETR4", Price: 38.5}, {Name: "WEGE3", Price: 40}},
	}
	s := newAllocationDetailScreen(ctx)
	s.setGroup(0)
	view := ansi.Strip(s.View())
	// PETR4 385 on 300: +85 (+28.33%); WEGE3 160 on 200: -40 (-20%);
	// total 545 on 500: +45 (+9%).
	for _, want := range []string{"Gain", "+85.00", "+28.33%", "-40.00", "-20.00%", "+45.00", "+9.00%"} {
		if !strings.Contains(view, want) {
			t.Errorf("detail lacks %q:\n%s", want, view)
		}
	}

	// At 80 columns the R$ gain gives way, the % stays, nothing overflows.
	ctx.width = 80
	view = ansi.Strip(s.View())
	if !strings.Contains(view, "+28.33%") || strings.Contains(view, "+85.00") {
		t.Errorf("narrow detail should keep only the %% gain:\n%s", view)
	}
	for _, line := range strings.Split(view, "\n") {
		if w := ansi.StringWidth(line); w > frameLayout(ctx).mainInner {
			t.Errorf("line is %d cells, panel is %d: %q", w, frameLayout(ctx).mainInner, line)
		}
	}
}
