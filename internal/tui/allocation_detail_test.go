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
