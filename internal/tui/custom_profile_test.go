package tui

import (
	"strings"
	"testing"

	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/arthurschuelter/plutus/internal/portfolio"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// openProfiles goes from home to Switch profile, where Balanced is selected.
func openProfiles(t *testing.T, model tea.Model) tea.Model {
	t.Helper()
	for range 3 {
		model = press(t, model, keyRune('j'))
	}
	return press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
}

// openEditor goes from home to the custom profile editor via Custom, the
// last profile (two below Balanced).
func openEditor(t *testing.T, model tea.Model) tea.Model {
	t.Helper()
	model = openProfiles(t, model)
	model = press(t, model, keyRune('j'))
	model = press(t, model, keyRune('j'))
	return press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
}

// stripped is the view without colors and with runs of spaces collapsed, so
// checks do not depend on column widths.
func stripped(model tea.Model) string {
	return strings.Join(strings.FieldsFunc(ansi.Strip(model.View()), func(r rune) bool { return r == ' ' }), " ")
}

func TestProfilesListCustom(t *testing.T) {
	model, _ := newMainMenuModel(t)
	model = openProfiles(t, model)
	model = press(t, model, keyRune('j'))
	model = press(t, model, keyRune('j'))
	view := stripped(model)
	if !strings.Contains(view, "› Custom") {
		t.Fatalf("Switch profile should list Custom last:\n%s", view)
	}
	if !hasHelp(model.(Model).screens[screenProfile].ShortHelp(), "e", "edit targets") {
		t.Errorf("on Custom the help should offer e to edit")
	}
}

func TestCustomEditorStartsFromCurrentProfile(t *testing.T) {
	// Covers AE1.
	model, stub := newMainMenuModel(t)
	model = openEditor(t, model)
	view := stripped(model)
	if !strings.Contains(view, "Custom profile") {
		t.Fatalf("enter on Custom without targets should open the editor:\n%s", view)
	}
	for _, want := range []string{"› Brazilian Stocks ‹ 29% ›", "FIIs 20%", "Fixed Income 17%", "Treasure 17%", "International 14%", "Crypto 3%", "Total 100%"} {
		if !strings.Contains(view, want) {
			t.Errorf("editor lacks %q:\n%s", want, view)
		}
	}
	if len(stub.profileUpdates) != 0 {
		t.Errorf("opening the editor should save nothing, got %+v", stub.profileUpdates)
	}
}

func TestCustomEditorTotalGatesSave(t *testing.T) {
	// Covers AE2.
	model, stub := newMainMenuModel(t)
	model = openEditor(t, model)
	for range 6 {
		model = press(t, model, tea.KeyMsg{Type: tea.KeyRight})
	}
	view := stripped(model)
	if !strings.Contains(view, "‹ 35% ›") || !strings.Contains(view, "106%") || !strings.Contains(view, "6% over") {
		t.Fatalf("Stocks 35 should total 106%% with 6%% over:\n%s", view)
	}
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if len(stub.profileUpdates) != 0 {
		t.Fatalf("enter at 106%% must not save, got %+v", stub.profileUpdates)
	}

	model = press(t, model, keyRune('j')) // FIIs
	model = press(t, model, keyRune('1'))
	model = press(t, model, keyRune('4'))
	if view := stripped(model); !strings.Contains(view, "‹ 14% ›") || !strings.Contains(view, "Total 100%") {
		t.Fatalf("FIIs 14 should bring the total to 100%%:\n%s", view)
	}
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if len(stub.profileUpdates) != 1 {
		t.Fatalf("enter at 100%% should save once, got %+v", stub.profileUpdates)
	}
	update := stub.profileUpdates[0]
	if update.profile != portfolio.ProfileCustom || update.targets[portfolio.AllocationGroupStocks] != 35 || update.targets[portfolio.AllocationGroupFIIs] != 14 {
		t.Fatalf("saved %+v, want custom with stocks 35 and FIIs 14", update)
	}

	// Covers AE3: home now runs on the custom targets.
	view = stripped(model)
	if !strings.Contains(view, "Allocation · Custom") || !strings.Contains(view, "35%") {
		t.Fatalf("home should use the custom profile:\n%s", view)
	}
}

func TestCustomEditorLimits(t *testing.T) {
	model, _ := newMainMenuModel(t)
	model = openEditor(t, model)
	for _, r := range "250" {
		model = press(t, model, keyRune(r))
	}
	if view := stripped(model); !strings.Contains(view, "‹ 100% ›") {
		t.Errorf("typing 250 should stop at 100:\n%s", view)
	}
	model = press(t, model, tea.KeyMsg{Type: tea.KeyBackspace})
	if view := stripped(model); !strings.Contains(view, "‹ 10% ›") {
		t.Errorf("backspace should drop a digit:\n%s", view)
	}
	for range 15 {
		model = press(t, model, tea.KeyMsg{Type: tea.KeyLeft})
	}
	if view := stripped(model); !strings.Contains(view, "‹ 0% ›") || !strings.Contains(view, "missing") {
		t.Errorf("← should stop at 0 and the total say what is missing:\n%s", view)
	}
}

func TestCustomEditorEscDiscards(t *testing.T) {
	model, stub := newMainMenuModel(t)
	model = openEditor(t, model)
	model = press(t, model, keyRune('5'))
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEsc})
	if view := stripped(model); !strings.Contains(view, "Investor profile") {
		t.Fatalf("esc should go back to Switch profile:\n%s", view)
	}
	if len(stub.profileUpdates) != 0 {
		t.Fatalf("esc must not save, got %+v", stub.profileUpdates)
	}
	model = press(t, model, keyRune('j')) // back on Switch profile, Balanced is selected again
	model = press(t, model, keyRune('j'))
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if view := stripped(model); !strings.Contains(view, "‹ 29% ›") {
		t.Errorf("reopening should drop the discarded edit:\n%s", view)
	}
}

func TestCustomEditorPreviewFollowsEdits(t *testing.T) {
	model, _ := newMainMenuModel(t)
	model = openEditor(t, model)
	model = press(t, model, keyRune('4'))
	model = press(t, model, keyRune('2'))
	view := stripped(model)
	lines := strings.Split(view, "\n")
	found := false
	for _, line := range lines {
		if strings.Contains(line, "Brazilian Stocks") && strings.Contains(line, "█") && strings.Contains(line, "42%") {
			found = true
		}
	}
	if !found {
		t.Errorf("the preview bar for Stocks should show the edited 42%% target:\n%s", view)
	}
}

func TestCustomEditorSaveError(t *testing.T) {
	model, stub := newMainMenuModel(t)
	stub.failProfileUpdate = true
	model = openEditor(t, model)
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	view := stripped(model)
	if !strings.Contains(view, "Custom profile") || !strings.Contains(view, "‹ 29% ›") {
		t.Fatalf("a failed save should stay on the editor with the edits:\n%s", view)
	}
	if !strings.Contains(strings.ToLower(view), "500") && !strings.Contains(strings.ToLower(view), "error") {
		t.Errorf("the error should show:\n%s", view)
	}
}

func TestSwitchBackToStoredCustom(t *testing.T) {
	// Covers AE4.
	model, stub := newMainMenuModel(t)
	model = openEditor(t, model)
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // save the starting 100%

	// Home keeps its cursor on Switch profile, where Custom is now current.
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	model = press(t, model, keyRune('k'))
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // Aggressive
	if view := stripped(model); !strings.Contains(view, "Allocation · Aggressive") {
		t.Fatalf("should switch to Aggressive:\n%s", view)
	}
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // Switch profile, Aggressive current
	model = press(t, model, keyRune('j'))
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter}) // Custom, with stored targets
	if view := stripped(model); !strings.Contains(view, "Allocation · Custom") {
		t.Fatalf("enter on Custom with stored targets should switch without the editor:\n%s", view)
	}
	last := stub.profileUpdates[len(stub.profileUpdates)-1]
	if last.profile != portfolio.ProfileCustom || last.targets != nil {
		t.Fatalf("switching back should send only the profile, got %+v", last)
	}
}

func TestCustomEditorFitsAt80(t *testing.T) {
	ctx := homeContext(i18n.LocalePTBR, 80)
	s := newCustomProfileScreen(ctx)
	s.open()
	s.targets[0] = 35
	for _, line := range strings.Split(ansi.Strip(s.View()), "\n") {
		if w := ansi.StringWidth(line); w > frameLayout(ctx).mainInner {
			t.Errorf("line is %d cells, panel is %d: %q", w, frameLayout(ctx).mainInner, line)
		}
	}
}
