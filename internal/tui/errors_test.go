package tui

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/arthurschuelter/plutus/internal/i18n"
	tea "github.com/charmbracelet/bubbletea"
)

// closedAddr returns a local address nothing listens on.
func closedAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	return addr
}

func TestAPIUnreachable(t *testing.T) {
	_, err := http.Get("http://" + closedAddr(t) + "/users")
	if err == nil || !apiUnreachable(fmt.Errorf("fetch users: %w", err)) {
		t.Fatalf("a refused connection should count as unreachable: %v", err)
	}
	if apiUnreachable(errors.New("fetch users: HTTP 500 Internal Server Error")) {
		t.Error("an error answered by the API is not unreachable")
	}
}

func TestStartupShowsFriendlyMessageAndRetries(t *testing.T) {
	addr := closedAddr(t)
	model := tea.Model(New("http://"+addr, i18n.New(i18n.LocaleEN)))
	model = runCmd(t, model, model.Init())
	model = press(t, model, tea.WindowSizeMsg{Width: 100, Height: 24})

	view := model.View()
	for _, want := range []string{"Can't reach the Plutus API at http://" + addr, "Start it with make server, then press r to try again."} {
		if !strings.Contains(view, want) {
			t.Errorf("view missing %q:\n%s", want, view)
		}
	}
	if strings.Contains(view, "connection refused") {
		t.Errorf("raw network error still shown:\n%s", view)
	}

	// Start the API on the same address, then retry.
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.Skipf("address %s could not be reused: %v", addr, err)
	}
	stubSrv, _ := newAPIStub(t)
	srv := httptest.NewUnstartedServer(stubSrv.Config.Handler)
	_ = srv.Listener.Close()
	srv.Listener = ln
	srv.Start()
	t.Cleanup(srv.Close)

	model = press(t, model, keyRune('r'))
	if view := model.View(); !strings.Contains(view, "Arthur") || strings.Contains(view, "Can't reach") {
		t.Errorf("r should load the users once the API is up:\n%s", view)
	}
}
