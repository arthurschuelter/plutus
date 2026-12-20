package tui

import (
	"fmt"
	"io"
	"strings"

	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/arthurschuelter/plutus/internal/portfolio"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

type menuOption struct {
	label    string
	activate func() tea.Cmd
}

func (o menuOption) FilterValue() string { return o.label }
func (o menuOption) Title() string       { return o.label }
func (o menuOption) Description() string { return "" }

func opens(target screenID) func() tea.Cmd {
	return func() tea.Cmd { return navigateTo(target) }
}

func mainMenuOptions(tr *i18n.Translator) []menuOption {
	return []menuOption{
		{tr.T(i18n.StocksName), opens(screenStocks)},
		{tr.T(i18n.AllocationName), opens(screenAllocation)},
		{tr.T(i18n.MainMenuProfile), opens(screenProfile)},
		{tr.T(i18n.MainMenuUser), opens(screenUser)},
		{tr.T(i18n.MainMenuQuit), func() tea.Cmd { return tea.Quit }},
	}
}

type mainMenuScreen struct {
	ctx  *appContext
	list list.Model
	keys bindings
}

func newMainMenuScreen(ctx *appContext) *mainMenuScreen {
	return &mainMenuScreen{
		ctx:  ctx,
		list: buildMainMenu(ctx.tr, ctx.width, max(1, ctx.height-5)),
		keys: newBindings(ctx.tr),
	}
}

func (s *mainMenuScreen) Init() tea.Cmd { return nil }

func (s *mainMenuScreen) Update(msg tea.Msg) (screenModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.list.SetSize(msg.Width, max(1, msg.Height-5))
		return s, nil
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, s.keys.Quit):
			return s, tea.Quit
		case key.Matches(msg, s.keys.Select):
			if item, ok := s.list.SelectedItem().(menuOption); ok {
				return s, item.activate()
			}
			return s, nil
		}
	}

	var cmd tea.Cmd
	s.list, cmd = s.list.Update(msg)
	return s, cmd
}

func (s *mainMenuScreen) View() string {
	var b strings.Builder
	b.WriteString(headerMainMenu(s.ctx.tr, s.ctx.user, s.ctx.profile))
	b.WriteString(s.list.View())
	b.WriteString("\n")
	return b.String()
}

func (s *mainMenuScreen) ShortHelp() []key.Binding {
	return []key.Binding{s.keys.Up, s.keys.Down, s.keys.Select, s.keys.Quit}
}

func (s *mainMenuScreen) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{s.keys.Up, s.keys.Down},
		{s.keys.Select, s.keys.Quit},
	}
}

type menuDelegate struct{}

func (menuDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	option, ok := item.(menuOption)
	if !ok {
		return
	}
	if index == m.Index() {
		_, _ = fmt.Fprint(w, menuSelectedStyle.Render("> "+option.label))
		return
	}
	_, _ = fmt.Fprint(w, menuItemStyle.Render(option.label))
}

func (menuDelegate) Height() int                             { return 1 }
func (menuDelegate) Spacing() int                            { return 0 }
func (menuDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func buildMainMenu(tr *i18n.Translator, width, height int) list.Model {
	options := mainMenuOptions(tr)
	items := make([]list.Item, 0, len(options))
	for _, option := range options {
		items = append(items, option)
	}

	menu := list.New(items, menuDelegate{}, width, height)
	menu.SetShowTitle(false)
	menu.SetShowFilter(false)
	menu.SetFilteringEnabled(false)
	menu.SetShowStatusBar(false)
	menu.SetShowPagination(false)
	menu.SetShowHelp(false)
	menu.DisableQuitKeybindings()
	return menu
}

func headerMainMenu(tr *i18n.Translator, user portfolio.User, profile portfolio.Profile) string {
	var h strings.Builder
	h.WriteString(titleStyle.Render(appName))
	h.WriteString("\n")
	h.WriteString(subtitleStyle.Render(tr.T(i18n.MainMenuSubtitle)))
	h.WriteString("\n")
	h.WriteString(subtitleStyle.Render(tr.T(i18n.UserName) + ": " + user.Name))
	h.WriteString("\n")
	h.WriteString(subtitleStyle.Render(tr.T(i18n.ProfileName) + ": " + profileLabel(tr, profile)))
	h.WriteString("\n\n")
	return h.String()
}
