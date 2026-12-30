package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestViewFitsTerminalHeight(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {120, 40}} {
		model, _ := newMainMenuModel(t)
		model = press(t, model, tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		lines := strings.Split(model.View(), "\n")
		if len(lines) != size[1] {
			t.Fatalf("%dx%d: view has %d lines, want %d", size[0], size[1], len(lines), size[1])
		}
		if !strings.Contains(lines[0], appName) {
			t.Fatalf("%dx%d: first line should carry the %s border title, got %q", size[0], size[1], appName, lines[0])
		}
	}
}
