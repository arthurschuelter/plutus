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

type profileOption struct {
	profile portfolio.Profile
	label   string
}

func (o profileOption) FilterValue() string { return o.label }
func (o profileOption) Title() string       { return o.label }
func (o profileOption) Description() string { return "" }

func profileKey(profile portfolio.Profile) i18n.Key {
	switch profile {
	case portfolio.ProfileConservative:
		return i18n.ProfileConservative
	case portfolio.ProfileAggressive:
		return i18n.ProfileAggressive
	default:
		return i18n.ProfileBalanced
	}
}

func profileLabel(tr *i18n.Translator, profile portfolio.Profile) string {
	return tr.T(profileKey(profile))
}

type profileScreen struct {
	ctx  *appContext
	list list.Model
	keys bindings
}

func newProfileScreen(ctx *appContext) *profileScreen {
	menu := buildProfileMenu(ctx.tr, ctx.width, max(1, ctx.height-5))
	for i, profile := range portfolio.Profiles {
		if profile == ctx.profile {
			menu.Select(i)
			break
		}
	}
	return &profileScreen{
		ctx:  ctx,
		list: menu,
		keys: newBindings(ctx.tr),
	}
}

func (s *profileScreen) Init() tea.Cmd { return nil }

func (s *profileScreen) Update(msg tea.Msg) (screenModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.list.SetSize(msg.Width, max(1, msg.Height-5))
		return s, nil
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, s.keys.Quit):
			return s, tea.Quit
		case key.Matches(msg, s.keys.Back):
			return s, navigateTo(screenMainMenu)
		case key.Matches(msg, s.keys.Select):
			if item, ok := s.list.SelectedItem().(profileOption); ok {
				s.ctx.profile = item.profile
				return s, navigateTo(screenMainMenu)
			}
			return s, nil
		}
	}

	var cmd tea.Cmd
	s.list, cmd = s.list.Update(msg)
	return s, cmd
}

func (s *profileScreen) View() string {
	var b strings.Builder
	b.WriteString(headerProfile(s.ctx.tr))
	b.WriteString(s.list.View())
	b.WriteString("\n")
	return b.String()
}

func (s *profileScreen) ShortHelp() []key.Binding {
	return []key.Binding{s.keys.Up, s.keys.Down, s.keys.Select, s.keys.Back, s.keys.Quit}
}

func (s *profileScreen) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{s.keys.Up, s.keys.Down},
		{s.keys.Select, s.keys.Back},
		{s.keys.Quit},
	}
}

type profileDelegate struct{}

func (profileDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	option, ok := item.(profileOption)
	if !ok {
		return
	}
	if index == m.Index() {
		_, _ = fmt.Fprint(w, menuSelectedStyle.Render("> "+option.label))
		return
	}
	_, _ = fmt.Fprint(w, menuItemStyle.Render(option.label))
}

func (profileDelegate) Height() int                             { return 1 }
func (profileDelegate) Spacing() int                            { return 0 }
func (profileDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func buildProfileMenu(tr *i18n.Translator, width, height int) list.Model {
	items := make([]list.Item, 0, len(portfolio.Profiles))
	for _, profile := range portfolio.Profiles {
		items = append(items, profileOption{profile: profile, label: profileLabel(tr, profile)})
	}

	menu := list.New(items, profileDelegate{}, width, height)
	menu.SetShowTitle(false)
	menu.SetShowFilter(false)
	menu.SetFilteringEnabled(false)
	menu.SetShowStatusBar(false)
	menu.SetShowPagination(false)
	menu.SetShowHelp(false)
	menu.DisableQuitKeybindings()
	return menu
}

func headerProfile(tr *i18n.Translator) string {
	var h strings.Builder
	h.WriteString(titleStyle.Render(appName))
	h.WriteString("\n")
	h.WriteString(subtitleStyle.Render(tr.T(i18n.ProfileSubtitle)))
	h.WriteString("\n\n")
	return h.String()
}
