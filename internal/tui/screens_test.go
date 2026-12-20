package tui

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/arthurschuelter/plutus/internal/i18n"
	tea "github.com/charmbracelet/bubbletea"
)

type apiStub struct {
	assets  int
	symbols int
	luiza   int
}

func newAPIStub(t *testing.T) (*httptest.Server, *apiStub) {
	t.Helper()

	stub := &apiStub{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"users":[
			{"id":"arthur","name":"Arthur"},
			{"id":"luiza","name":"Luiza"}
		]}`)
	})
	mux.HandleFunc("GET /assets", func(w http.ResponseWriter, r *http.Request) {
		stub.assets++
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("user") == "luiza" {
			stub.luiza++
			_, _ = fmt.Fprint(w, `{"assets":[]}`)
			return
		}
		_, _ = fmt.Fprint(w, `{"assets":[
			{"symbol":"PETR4","quantity":10,"totalCost":100,"averageCost":10,"class":"stock"},
			{"symbol":"HGLG11","quantity":5,"totalCost":500,"averageCost":100,"class":"fii"}
		]}`)
	})
	mux.HandleFunc("GET /symbols", func(w http.ResponseWriter, r *http.Request) {
		stub.symbols++
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"symbols":[{"Name":"PETR4","Price":12}]}`)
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
	model, _ := newMainMenuModel(t)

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
}

func TestUserSelectionAndSwitch(t *testing.T) {
	model, stub := newMainMenuModel(t)

	if got := model.View(); !strings.Contains(got, "User: Arthur") {
		t.Fatalf("expected Arthur on menu:\n%s", got)
	}

	// Menu -> switch user (third menu row).
	model = press(t, model, keyRune('j'))
	model = press(t, model, keyRune('j'))
	model = press(t, model, keyRune('j'))
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if got := model.View(); !strings.Contains(got, "Choose a user") {
		t.Fatalf("expected user screen from menu:\n%s", got)
	}

	// Arthur is selected by default; move to Luiza.
	model = press(t, model, keyRune('j'))
	model = press(t, model, tea.KeyMsg{Type: tea.KeyEnter})
	if got := model.View(); !strings.Contains(got, "User: Luiza") {
		t.Fatalf("expected Luiza on menu:\n%s", got)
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
