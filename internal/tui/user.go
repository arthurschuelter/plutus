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

type userOption struct {
	user    portfolio.User
	profile string
}

func (o userOption) FilterValue() string { return o.user.Name }
func (o userOption) Title() string       { return o.user.Name }
func (o userOption) Description() string { return o.profile }

type userScreen struct {
	ctx  *appContext
	list list.Model
	keys bindings
}

func newUserScreen(ctx *appContext) *userScreen {
	return &userScreen{
		ctx:  ctx,
		list: buildUserMenu(ctx.users, ctx.tr, ctx.width, max(1, ctx.height-5)),
		keys: newBindings(ctx.tr),
	}
}

func (s *userScreen) Init() tea.Cmd { return nil }

func (s *userScreen) rebuildList() {
	menu := buildUserMenu(s.ctx.users, s.ctx.tr, s.ctx.width, max(1, s.ctx.height-5))
	for i, user := range s.ctx.users {
		if user.ID == s.ctx.user.ID {
			menu.Select(i)
			break
		}
	}
	s.list = menu
}

func (s *userScreen) Update(msg tea.Msg) (screenModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.list.SetSize(msg.Width, max(1, msg.Height-5))
		return s, nil
	case usersMsg, profileUpdatedMsg:
		s.rebuildList()
		return s, nil
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, s.keys.Quit):
			return s, tea.Quit
		case key.Matches(msg, s.keys.Reload):
			return s, requestReload()
		case key.Matches(msg, s.keys.Back):
			if !s.ctx.startup {
				return s, navigateTo(screenMainMenu)
			}
			return s, nil
		case key.Matches(msg, s.keys.Select):
			if item, ok := s.list.SelectedItem().(userOption); ok {
				s.ctx.user = item.user
				s.ctx.profile = portfolio.NormalizeProfile(item.user.Profile)
				s.ctx.custom = item.user.CustomTargets
				s.ctx.assets = nil
				s.ctx.history = nil
				s.ctx.loading = true
				s.ctx.err = nil
				s.ctx.pending = 1
				s.ctx.startup = false
				return s, tea.Batch(
					fetchAssets(s.ctx.apiURL, item.user.ID),
					fetchHistory(s.ctx.apiURL, item.user.ID),
					navigateTo(screenMainMenu),
				)
			}
			return s, nil
		}
	}

	var cmd tea.Cmd
	s.list, cmd = s.list.Update(msg)
	return s, cmd
}

func (s *userScreen) Title() string { return s.ctx.tr.T(i18n.UserSubtitle) }

func (s *userScreen) View() string {
	var b strings.Builder
	b.WriteString("\n")

	switch {
	case s.ctx.loading:
		b.WriteString(mutedStyle.Render(s.ctx.tr.T(i18n.UsersLoading)))
		b.WriteString("\n")
	case s.ctx.err != nil:
		b.WriteString(errorText(s.ctx, s.ctx.err))
		b.WriteString("\n")
	case len(s.ctx.users) == 0:
		b.WriteString(mutedStyle.Render(s.ctx.tr.T(i18n.UsersEmpty)))
		b.WriteString("\n")
	default:
		b.WriteString(s.list.View())
		b.WriteString("\n")
	}
	return b.String()
}

func (s *userScreen) ShortHelp() []key.Binding {
	return []key.Binding{s.keys.Up, s.keys.Down, s.keys.Select, s.keys.Back, s.keys.Reload, s.keys.Quit}
}

func (s *userScreen) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{s.keys.Up, s.keys.Down},
		{s.keys.Select, s.keys.Back},
		{s.keys.Quit},
	}
}

type userDelegate struct{}

func (userDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	option, ok := item.(userOption)
	if !ok {
		return
	}
	profile := ""
	if option.profile != "" {
		profile = " (" + option.profile + ")"
	}
	if index == m.Index() {
		_, _ = fmt.Fprint(w, focusRow("› "+option.user.Name+profile, m.Width()))
		return
	}
	_, _ = fmt.Fprint(w, textStyle.Render("  "+option.user.Name)+faintStyle.Render(profile))
}

func (userDelegate) Height() int                             { return 1 }
func (userDelegate) Spacing() int                            { return 0 }
func (userDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func buildUserMenu(users []portfolio.User, tr *i18n.Translator, width, height int) list.Model {
	items := make([]list.Item, 0, len(users))
	for _, user := range users {
		items = append(items, userOption{
			user:    user,
			profile: profileLabel(tr, portfolio.NormalizeProfile(user.Profile)),
		})
	}

	menu := list.New(items, userDelegate{}, width, height)
	menu.SetShowTitle(false)
	menu.SetShowFilter(false)
	menu.SetFilteringEnabled(false)
	menu.SetShowStatusBar(false)
	menu.SetShowPagination(false)
	menu.SetShowHelp(false)
	menu.DisableQuitKeybindings()
	return menu
}
