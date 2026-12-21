package tui

import (
	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/charmbracelet/bubbles/key"
)

type bindings struct {
	Up     key.Binding
	Down   key.Binding
	Select key.Binding
	Back   key.Binding
	Reload key.Binding
	Edit   key.Binding
	Quit   key.Binding
}

func newBindings(tr *i18n.Translator) bindings {
	return bindings{
		Up: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", tr.T(i18n.KeysUp)),
		),
		Down: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", tr.T(i18n.KeysDown)),
		),
		Select: key.NewBinding(
			key.WithKeys("enter", " "),
			key.WithHelp("enter", tr.T(i18n.KeysOpen)),
		),
		Back: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", tr.T(i18n.KeysBack)),
		),
		Reload: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", tr.T(i18n.KeysReload)),
		),
		Edit: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", tr.T(i18n.KeysEdit)),
		),
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q", tr.T(i18n.KeysQuit)),
		),
	}
}
