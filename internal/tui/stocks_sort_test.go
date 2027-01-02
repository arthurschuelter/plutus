package tui

import (
	"strings"
	"testing"

	"github.com/arthurschuelter/plutus/internal/i18n"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// holdingOrder is the asset names in the order the Holdings table shows them.
func holdingOrder(t *testing.T, s *stocksScreen, names ...string) []int {
	t.Helper()
	view := ansi.Strip(s.View())
	at := make([]int, len(names))
	for i, name := range names {
		at[i] = strings.Index(view, name)
		if at[i] < 0 {
			t.Fatalf("Holdings lacks %s:\n%s", name, view)
		}
	}
	return at
}

func ordered(at []int) bool {
	for i := 1; i < len(at); i++ {
		if at[i] < at[i-1] {
			return false
		}
	}
	return true
}

func TestHoldingsSorts(t *testing.T) {
	// typeTestAssets values: PETR4 3800 (+800, +26.67%), IVVB11 2000 (+500,
	// +33.33%), BOVA11 1200 (+200, +20%), CDB INTER 1000 (+100, +11.11%),
	// LCA BB 500 (0), GOLD11 60 (+10, +20%), SOLD3 sold out.
	s := newStocksScreen(typeTestContext())
	steps := []struct {
		title, next string
		order       []string
	}{
		{"original order", "by name", []string{"BOVA11", "IVVB11", "PETR4", "CDB Inter", "LCA BB", "GOLD11"}},
		{"by name", "by class", []string{"BOVA11", "CDB Inter", "GOLD11", "IVVB11", "LCA BB", "PETR4"}},
		{"by class", "by total", []string{"CDB Inter", "BOVA11", "IVVB11", "GOLD11", "LCA BB", "PETR4"}},
		{"by total", "by gain", []string{"PETR4", "IVVB11", "BOVA11", "CDB Inter", "LCA BB", "GOLD11"}},
		{"by gain", "by % gain", []string{"PETR4", "IVVB11", "BOVA11", "CDB Inter", "GOLD11", "LCA BB"}},
		{"by % gain", "original order", []string{"IVVB11", "PETR4", "BOVA11", "GOLD11", "CDB Inter", "LCA BB"}},
		{"original order", "by name", []string{"BOVA11", "IVVB11", "PETR4", "CDB Inter", "LCA BB", "GOLD11"}},
	}
	for i, step := range steps {
		if i > 0 {
			s.Update(keyRune('s'))
		}
		if !strings.Contains(s.Title(), step.title) {
			t.Errorf("step %d: title %q should say %q", i, s.Title(), step.title)
		}
		if !hasHelp(s.ShortHelp(), "s", step.next) {
			t.Errorf("step %d: help should offer s → %s: %v", i, step.next, s.ShortHelp())
		}
		if at := holdingOrder(t, s, step.order...); !ordered(at) {
			t.Errorf("step %d (%s): want order %v:\n%s", i, step.title, step.order, ansi.Strip(s.View()))
		}
	}
}

func TestHoldingsShowTotalValue(t *testing.T) {
	s := newStocksScreen(typeTestContext())
	view := ansi.Strip(s.View())
	if !strings.Contains(view, "Total") || !strings.Contains(view, "3,800.00") {
		t.Errorf("Holdings should show each position's total value (PETR4 100 × 38):\n%s", view)
	}
}

func TestHoldingsEditFollowsTheSort(t *testing.T) {
	m := New("http://127.0.0.1:1", i18n.New(i18n.LocaleEN))
	*m.ctx = *typeTestContext()
	m.screen = screenStocks
	stocks := m.screens[screenStocks]
	stocks.Update(keyRune('s'))
	stocks.Update(keyRune('s'))
	stocks.Update(keyRune('s')) // by total: PETR4 first
	_, cmd := stocks.Update(tea.KeyMsg{Type: tea.KeyEnter})
	msg, ok := cmd().(navigateMsg)
	if !ok || msg.asset.Symbol != "PETR4" {
		t.Fatalf("enter should edit the first row of the sorted table (PETR4), got %#v", msg)
	}
}
