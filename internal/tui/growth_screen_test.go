package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/arthurschuelter/plutus/internal/portfolio"
	tea "github.com/charmbracelet/bubbletea"
)

var growthHistory = []portfolio.HistoryPoint{
	{Date: "2026-11-30", Value: 10000, Contributed: 9000},
	{Date: "2026-12-15", Value: 10800, Contributed: 9500},
	{Date: "2026-12-30", Value: 11500, Contributed: 10000},
}

// openGrowth moves from the main menu to the Growth entry, with the screen's
// clock pinned so ranges are stable.
func openGrowth(t *testing.T, model tea.Model) tea.Model {
	t.Helper()
	m := model.(Model)
	m.screens[screenGrowth].(*growthScreen).now = func() time.Time { return time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC) }
	model = press(t, m, keyRune('j'))
	model = press(t, model, keyRune('j'))
	return press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
}

func TestGrowthScreenSummary(t *testing.T) {
	model, stub := newMainMenuModel(t)
	stub.history = growthHistory

	if view := model.View(); !strings.Contains(view, "Growth") {
		t.Fatalf("sidebar missing Growth:\n%s", view)
	}
	before := len(stub.historyUsers) // home already fetched it for the trend
	model = openGrowth(t, model)

	if len(stub.historyUsers) != before+1 || stub.historyUsers[len(stub.historyUsers)-1] != "arthur" {
		t.Fatalf("opening Growth should fetch arthur's history once more, requests = %v", stub.historyUsers)
	}
	view := model.View()
	for _, want := range []string{"Change in value", "R$ +11,500.00", "New investment", "R$ +10,000.00", "Asset growth", "R$ +1,500.00", "+15.00%", "2026-11-30", "2026-12-30"} {
		if !strings.Contains(view, want) {
			t.Errorf("growth view missing %q:\n%s", want, view)
		}
	}

	model = press(t, model, keyRune('l')) // All -> 1M
	view = model.View()
	for _, want := range []string{"R$ +1,000.00", "R$ +500.00", "+4.55%"} {
		if !strings.Contains(view, want) {
			t.Errorf("1M view missing %q:\n%s", want, view)
		}
	}
	model = press(t, model, keyRune('h')) // 1M -> All
	if view := model.View(); !strings.Contains(view, "R$ +11,500.00") {
		t.Errorf("expected All range after wrapping back:\n%s", view)
	}
}

func TestGrowthScreenEmptyAndSinglePoint(t *testing.T) {
	model, stub := newMainMenuModel(t)
	model = openGrowth(t, model)
	if view := model.View(); !strings.Contains(view, "History starts being recorded today") {
		t.Fatalf("expected empty state:\n%s", view)
	}

	stub.history = growthHistory[:1]
	model = press(t, model, keyRune('r'))
	view := model.View()
	if !strings.Contains(view, "Asset growth") || !strings.Contains(view, "two days of history") {
		t.Fatalf("expected summary without chart:\n%s", view)
	}
	if strings.Contains(view, "2026-11-30 ") {
		t.Fatalf("single point should not draw the chart axis:\n%s", view)
	}
}

func TestGrowthScreenRefetchesAfterEdit(t *testing.T) {
	model, stub := newMainMenuModel(t)
	model = openGrowth(t, model)
	before := len(stub.historyUsers)

	model.Update(assetUpdatedMsg{})
	_, cmd := model.Update(assetUpdatedMsg{assets: stub.holdings})
	runCmd(t, model, cmd)

	if len(stub.historyUsers) != before+1 {
		t.Fatalf("history requests = %d, want %d after an edit", len(stub.historyUsers), before+1)
	}
}

func TestGrowthScreenFitsAndTranslates(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {120, 40}} {
		model, stub := newMainMenuModel(t)
		stub.history = growthHistory
		model = openGrowth(t, model)
		model = press(t, model, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		lines := strings.Split(model.View(), "\n")
		if len(lines) != size[1] || !strings.Contains(lines[0], appName) {
			t.Fatalf("%dx%d: %d lines, first %q", size[0], size[1], len(lines), lines[0])
		}
	}

	tr := i18n.New(i18n.LocalePTBR)
	for key, want := range map[i18n.Key]string{
		i18n.GrowthName:          "Evolução",
		i18n.GrowthNewInvestment: "Aportes",
		i18n.GrowthAssetGrowth:   "Valorização",
	} {
		if got := tr.T(key); got != want {
			t.Errorf("PT %s = %q, want %q", key, got, want)
		}
	}
}
