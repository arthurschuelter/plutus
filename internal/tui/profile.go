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
	case portfolio.ProfileCustom:
		return i18n.ProfileCustom
	default:
		return i18n.ProfileBalanced
	}
}

func profileLabel(tr *i18n.Translator, profile portfolio.Profile) string {
	return tr.T(profileKey(profile))
}

type profileScreen struct {
	ctx    *appContext
	list   list.Model
	keys   bindings
	edit   key.Binding
	saving bool
	err    error
}

func newProfileScreen(ctx *appContext) *profileScreen {
	screen := &profileScreen{
		ctx:  ctx,
		list: buildProfileMenu(ctx, frameLayout(ctx).mainInner, len(portfolio.Profiles)),
		keys: newBindings(ctx.tr),
		edit: key.NewBinding(key.WithKeys("e"), key.WithHelp("e", ctx.tr.T(i18n.CustomEdit))),
	}
	screen.setProfile(ctx.profile)
	return screen
}

func (s *profileScreen) Init() tea.Cmd { return nil }

func (s *profileScreen) setProfile(profile portfolio.Profile) {
	s.saving = false
	s.err = nil
	profile = portfolio.NormalizeProfile(profile)
	for i, candidate := range portfolio.Profiles {
		if candidate == profile {
			s.list.Select(i)
			return
		}
	}
}

func (s *profileScreen) Update(msg tea.Msg) (screenModel, tea.Cmd) {
	switch msg := msg.(type) {
	case profileUpdatedMsg:
		if !s.saving {
			return s, nil // the custom profile editor saved it
		}
		s.saving = false
		if msg.err != nil {
			s.err = msg.err
			return s, nil
		}
		return s, navigateTo(screenMainMenu)
	case tea.WindowSizeMsg:
		s.list.SetSize(frameLayout(s.ctx).mainInner, len(portfolio.Profiles))
		return s, nil
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, s.keys.Quit):
			return s, tea.Quit
		case key.Matches(msg, s.keys.Back):
			return s, navigateTo(screenMainMenu)
		case key.Matches(msg, s.edit) && s.onCustom():
			return s, navigateTo(screenCustomProfile)
		case key.Matches(msg, s.keys.Select):
			if s.saving {
				return s, nil
			}
			if item, ok := s.list.SelectedItem().(profileOption); ok {
				if item.profile == portfolio.NormalizeProfile(s.ctx.profile) {
					return s, navigateTo(screenMainMenu)
				}
				// Custom has nothing to switch to until its targets exist.
				if item.profile == portfolio.ProfileCustom && len(s.ctx.custom) == 0 {
					return s, navigateTo(screenCustomProfile)
				}
				s.saving = true
				s.err = nil
				return s, updateProfile(s.ctx.apiURL, s.ctx.user.ID, item.profile, nil)
			}
			return s, nil
		}
	}

	var cmd tea.Cmd
	s.list, cmd = s.list.Update(msg)
	return s, cmd
}

func (s *profileScreen) Title() string { return s.ctx.tr.T(i18n.ProfileSubtitle) }

func (s *profileScreen) View() string {
	lines := append([]string{""}, strings.Split(s.list.View(), "\n")...)
	rows, ok := s.previewRows()
	if ok {
		l := frameLayout(s.ctx)
		lines = append(lines,
			faintStyle.Render(strings.Repeat("─", l.mainInner)),
			allocationHeader(s.ctx.tr, l.mainInner),
		)
		lines = append(lines, renderAllocationBars(rows, l.mainInner, -1, false)...)
	}
	switch {
	case s.saving:
		lines = append(lines, "", mutedStyle.Render(s.ctx.tr.T(i18n.ProfileSaving)))
	case s.err != nil:
		lines = append(lines, "", errorText(s.ctx, s.err))
	}
	if !ok {
		return strings.Join(lines, "\n")
	}
	return pinBottom(lines, frameLayout(s.ctx).mainInnerLines, nextContributionLine(rows, s.ctx.tr))
}

// previewRows returns the user's current allocation against the highlighted
// profile's targets, so switching profiles is an informed choice.
func (s *profileScreen) previewRows() ([]allocationRow, bool) {
	item, ok := s.list.SelectedItem().(profileOption)
	if !ok || len(s.ctx.assets) == 0 || s.ctx.loading {
		return nil, false
	}
	return allocationRows(s.ctx.assets, s.ctx.symbols, s.ctx.targetsFor(item.profile), s.ctx.tr), true
}

func (s *profileScreen) onCustom() bool {
	item, ok := s.list.SelectedItem().(profileOption)
	return ok && item.profile == portfolio.ProfileCustom
}

func (s *profileScreen) ShortHelp() []key.Binding {
	if s.onCustom() {
		return []key.Binding{s.keys.Up, s.keys.Down, s.keys.Select, s.edit, s.keys.Back, s.keys.Quit}
	}
	return []key.Binding{s.keys.Up, s.keys.Down, s.keys.Select, s.keys.Back, s.keys.Quit}
}

func (s *profileScreen) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{s.keys.Up, s.keys.Down},
		{s.keys.Select, s.keys.Back},
		{s.keys.Quit},
	}
}

// profileDelegate marks the cursor row and labels the user's active profile.
type profileDelegate struct {
	ctx *appContext
}

func (d profileDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	option, ok := item.(profileOption)
	if !ok {
		return
	}
	suffix := ""
	if option.profile == portfolio.NormalizeProfile(d.ctx.profile) {
		suffix = " · " + d.ctx.tr.T(i18n.ProfileCurrent)
	}
	if index == m.Index() {
		_, _ = fmt.Fprint(w, focusRow("› "+option.label+suffix, m.Width()))
		return
	}
	_, _ = fmt.Fprint(w, textStyle.Render("  "+option.label)+mutedStyle.Render(suffix))
}

func (profileDelegate) Height() int                             { return 1 }
func (profileDelegate) Spacing() int                            { return 0 }
func (profileDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func buildProfileMenu(ctx *appContext, width, height int) list.Model {
	tr := ctx.tr
	items := make([]list.Item, 0, len(portfolio.Profiles))
	for _, profile := range portfolio.Profiles {
		items = append(items, profileOption{profile: profile, label: profileLabel(tr, profile)})
	}

	menu := list.New(items, profileDelegate{ctx: ctx}, width, height)
	menu.SetShowTitle(false)
	menu.SetShowFilter(false)
	menu.SetFilteringEnabled(false)
	menu.SetShowStatusBar(false)
	menu.SetShowPagination(false)
	menu.SetShowHelp(false)
	menu.DisableQuitKeybindings()
	return menu
}
