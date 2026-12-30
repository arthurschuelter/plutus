// Package main provides a Bubble Tea interface for viewing symbols from the API.
package main

import (
	"log"
	"os"

	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/arthurschuelter/plutus/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	cfg, err := parseConfig(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}

	tr := i18n.New(cfg.locale)
	m := tui.New(cfg.apiURL, tr)
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}
