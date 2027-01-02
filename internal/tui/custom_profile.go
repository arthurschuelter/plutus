package tui

import (
	"fmt"
	"strings"

	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/arthurschuelter/plutus/internal/portfolio"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	customNameWidth  = 15
	customValueWidth = 9 // "‹ 100% ›"
)

// customProfileScreen edits the user's own allocation targets, one whole
// percentage per group, with a preview of the portfolio against them. It
// saves only when they add up to 100.
type customProfileScreen struct {
	ctx     *appContext
	keys    bindings
	less    key.Binding
	more    key.Binding
	save    key.Binding
	targets []int // in allocationGroups order
	cursor  int
	typed   bool // a digit was typed into the focused target since focusing it
	saving  bool
	err     error
}

func newCustomProfileScreen(ctx *appContext) *customProfileScreen {
	tr := ctx.tr
	return &customProfileScreen{
		ctx:  ctx,
		keys: newBindings(tr),
		less: key.NewBinding(key.WithKeys("left", "h"), key.WithHelp("←/→", tr.T(i18n.CustomAdjust))),
		more: key.NewBinding(key.WithKeys("right", "l")),
		save: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", tr.T(i18n.CustomSave))),
	}
}

func (s *customProfileScreen) Init() tea.Cmd { return nil }

func (s *customProfileScreen) Title() string { return s.ctx.tr.T(i18n.CustomTitle) }

// open starts from the stored custom targets, or the active profile's the
// first time.
func (s *customProfileScreen) open() tea.Cmd {
	targets := s.ctx.targetsFor(portfolio.ProfileCustom)
	s.targets = make([]int, len(allocationGroups))
	for i, group := range allocationGroups {
		s.targets[i] = int(targets[group.targetKey])
	}
	s.cursor, s.typed, s.saving, s.err = 0, false, false, nil
	return nil
}

func (s *customProfileScreen) total() int {
	sum := 0
	for _, t := range s.targets {
		sum += t
	}
	return sum
}

func (s *customProfileScreen) asTargets() portfolio.Targets {
	out := make(portfolio.Targets, len(s.targets))
	for i, group := range allocationGroups {
		out[group.targetKey] = float64(s.targets[i])
	}
	return out
}

func (s *customProfileScreen) Update(msg tea.Msg) (screenModel, tea.Cmd) {
	switch msg := msg.(type) {
	case profileUpdatedMsg:
		if !s.saving {
			return s, nil
		}
		s.saving = false
		if msg.err != nil {
			s.err = msg.err
			return s, nil
		}
		return s, navigateTo(screenMainMenu)
	case tea.KeyMsg:
		return s, s.handleKey(msg)
	}
	return s, nil
}

func (s *customProfileScreen) handleKey(msg tea.KeyMsg) tea.Cmd {
	if len(s.targets) == 0 {
		s.open()
	}
	value := &s.targets[s.cursor]
	switch {
	case key.Matches(msg, s.keys.Quit) && msg.String() == "ctrl+c":
		return tea.Quit
	case key.Matches(msg, s.keys.Back):
		return navigateTo(screenProfile)
	case key.Matches(msg, s.save):
		if s.saving || s.total() != 100 {
			return nil
		}
		s.saving, s.err = true, nil
		return updateProfile(s.ctx.apiURL, s.ctx.user.ID, portfolio.ProfileCustom, s.asTargets())
	case key.Matches(msg, s.keys.Up):
		s.cursor, s.typed = max(0, s.cursor-1), false
	case key.Matches(msg, s.keys.Down):
		s.cursor, s.typed = min(len(s.targets)-1, s.cursor+1), false
	case key.Matches(msg, s.less):
		*value, s.typed = max(0, *value-1), false
	case key.Matches(msg, s.more):
		*value, s.typed = min(100, *value+1), false
	case msg.Type == tea.KeyBackspace:
		*value, s.typed = *value/10, true
	case len(msg.Runes) == 1 && msg.Runes[0] >= '0' && msg.Runes[0] <= '9':
		digit := int(msg.Runes[0] - '0')
		if s.typed {
			*value = min(100, *value*10+digit)
		} else {
			*value = digit
		}
		s.typed = true
	}
	return nil
}

func (s *customProfileScreen) View() string {
	if len(s.targets) == 0 {
		s.open()
	}
	tr := s.ctx.tr
	l := frameLayout(s.ctx)
	lines := []string{faintStyle.Render(fit("  "+tr.T(i18n.CustomGroup), customNameWidth+2) + padLeft(tr.T(i18n.AllocationColumnGoal), customValueWidth))}
	for i, group := range allocationGroups {
		name := fit(truncate(tr.T(group.key), customNameWidth), customNameWidth)
		value := fmt.Sprintf("%d%%", s.targets[i])
		if i == s.cursor {
			lines = append(lines, focusRow("› "+name+padLeft("‹ "+value+" ›", customValueWidth), l.mainInner))
			continue
		}
		lines = append(lines, textStyle.Render("  "+name+padLeft(value+"  ", customValueWidth)))
	}
	lines = append(lines, s.totalLine())
	switch {
	case s.saving:
		lines = append(lines, mutedStyle.Render(tr.T(i18n.ProfileSaving)))
	case s.err != nil:
		lines = append(lines, errorText(s.ctx, s.err))
	default:
		lines = append(lines, "")
	}

	if len(s.ctx.assets) == 0 || s.ctx.loading {
		return strings.Join(lines, "\n")
	}
	rows := allocationRows(s.ctx.assets, s.ctx.symbols, s.asTargets(), tr)
	lines = append(lines, faintStyle.Render(strings.Repeat("─", l.mainInner)), allocationHeader(tr, l.mainInner))
	lines = append(lines, renderAllocationBars(rows, l.mainInner, -1, false)...)
	return pinBottom(lines, l.mainInnerLines, nextContributionLine(rows, tr))
}

// totalLine is plain at 100% and red, saying what is missing or over,
// otherwise.
func (s *customProfileScreen) totalLine() string {
	tr := s.ctx.tr
	total := s.total()
	text := "  " + fit(tr.T(i18n.CustomTotal), customNameWidth) + padLeft(fmt.Sprintf("%d%%  ", total), customValueWidth)
	switch {
	case total > 100:
		return negativeStyle.Render(text + "  " + fmt.Sprintf(tr.T(i18n.CustomOver), total-100))
	case total < 100:
		return negativeStyle.Render(text + "  " + fmt.Sprintf(tr.T(i18n.CustomMissing), 100-total))
	}
	return strongStyle.Render(text)
}

func (s *customProfileScreen) ShortHelp() []key.Binding {
	return []key.Binding{s.keys.Up, s.keys.Down, s.less, s.save, s.keys.Back}
}

func (s *customProfileScreen) FullHelp() [][]key.Binding {
	return [][]key.Binding{{s.keys.Up, s.keys.Down, s.less}, {s.save, s.keys.Back}}
}
