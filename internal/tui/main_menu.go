package tui

import (
	"fmt"
	"math"
	"strings"

	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

type menuOption struct {
	label    string
	target   screenID
	activate func() tea.Cmd
}

func opens(target screenID) func() tea.Cmd {
	return func() tea.Cmd { return navigateTo(target) }
}

func mainMenuOptions(tr *i18n.Translator) []menuOption {
	return []menuOption{
		{tr.T(i18n.StocksName), screenStocks, opens(screenStocks)},
		{tr.T(i18n.AllocationName), screenAllocation, opens(screenAllocation)},
		{tr.T(i18n.GrowthName), screenGrowth, opens(screenGrowth)},
		{tr.T(i18n.MainMenuProfile), screenProfile, opens(screenProfile)},
		{tr.T(i18n.MainMenuUser), screenUser, opens(screenUser)},
		{tr.T(i18n.MainMenuQuit), screenMainMenu, func() tea.Cmd { return tea.Quit }},
	}
}

// sectionOf maps a screen to the sidebar entry it belongs to.
func sectionOf(screen screenID) screenID {
	switch screen {
	case screenEditAsset, screenAddAsset:
		return screenStocks
	case screenAllocationDetail:
		return screenAllocation
	case screenCustomProfile:
		return screenProfile
	default:
		return screen
	}
}

// mainMenuScreen is the home screen: the sidebar has focus and the content
// area shows the portfolio overview.
type mainMenuScreen struct {
	ctx     *appContext
	options []menuOption
	cursor  int
	keys    bindings
}

func newMainMenuScreen(ctx *appContext) *mainMenuScreen {
	return &mainMenuScreen{
		ctx:     ctx,
		options: mainMenuOptions(ctx.tr),
		keys:    newBindings(ctx.tr),
	}
}

func (s *mainMenuScreen) Init() tea.Cmd { return nil }

func (s *mainMenuScreen) Title() string { return s.ctx.tr.T(i18n.MainMenuSubtitle) }

func (s *mainMenuScreen) Update(msg tea.Msg) (screenModel, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return s, nil
	}
	switch {
	case key.Matches(keyMsg, s.keys.Quit):
		return s, tea.Quit
	case key.Matches(keyMsg, s.keys.Up):
		s.cursor = (s.cursor + len(s.options) - 1) % len(s.options)
	case key.Matches(keyMsg, s.keys.Down):
		s.cursor = (s.cursor + 1) % len(s.options)
	case key.Matches(keyMsg, s.keys.Reload):
		return s, requestReload()
	case key.Matches(keyMsg, s.keys.Select):
		return s, s.options[s.cursor].activate()
	}
	return s, nil
}

// View is the overview body; frame lays it out as panels.
func (s *mainMenuScreen) View() string {
	return s.frame(frameLayout(s.ctx))
}

func (s *mainMenuScreen) ShortHelp() []key.Binding {
	return []key.Binding{s.keys.Up, s.keys.Down, s.keys.Select, s.keys.Reload, s.keys.Quit}
}

func (s *mainMenuScreen) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{s.keys.Up, s.keys.Down},
		{s.keys.Select, s.keys.Reload, s.keys.Quit},
	}
}

// sidebar renders the navigation panel. When the home screen has focus the
// cursor row is filled with the accent; elsewhere the active section is
// marked so the user always knows where they are.
func (s *mainMenuScreen) sidebar(l layout, current screenID) string {
	focused := current == screenMainMenu
	inner := l.sidebar - 4
	section := sectionOf(current)

	lines := make([]string, 0, l.body)
	lines = append(lines, "")
	for i, option := range s.options {
		label := truncate(option.label, inner-2)
		switch {
		case focused && i == s.cursor:
			lines = append(lines, focusRow("› "+label, inner))
		case !focused && option.target == section && option.target != screenMainMenu:
			lines = append(lines, accentStyle.Render("› "+label))
		default:
			lines = append(lines, textStyle.Render("  "+label))
		}
	}

	footer := []string{
		textStyle.Render(truncate(s.ctx.user.Name, inner)),
		mutedStyle.Render(truncate(profileLabel(s.ctx.tr, s.ctx.profile), inner)),
	}
	for len(lines) < l.body-2-len(footer) {
		lines = append(lines, "")
	}
	lines = append(lines, footer...)
	return panel(appName, strings.Join(lines, "\n"), l.sidebar, l.body, focused)
}

// frame renders the overview: a portfolio summary panel above the
// allocation panel.
func (s *mainMenuScreen) frame(l layout) string {
	const summaryHeight = 5
	summary := panel(s.Title(), s.summaryBody(l.mainInner), l.main, summaryHeight, false)
	allocTitle := s.ctx.tr.T(i18n.AllocationName) + " · " + profileLabel(s.ctx.tr, s.ctx.profile)
	alloc := panel(allocTitle, s.allocationBody(l.mainInner, l.body-summaryHeight-2), l.main, l.body-summaryHeight, false)
	return summary + "\n" + alloc
}

func (s *mainMenuScreen) summaryBody(width int) string {
	tr := s.ctx.tr
	if line, ok := statusLine(s.ctx); ok {
		return line
	}
	totals := portfolioTotals(s.ctx.assets, s.ctx.symbols)
	label := func(k i18n.Key) string { return mutedStyle.Render(fit(tr.T(k), 14)) }
	gain := totals.value - totals.invested
	gainText := signedStyle(gain).Render(fmt.Sprintf("%sR$ %s  %s",
		arrow(gain), tr.FormatNumber(math.Abs(gain)), formatPct(tr, totals.returnPct())))
	numbers := []string{
		label(i18n.OverviewTotal) + strongStyle.Render("R$ "+tr.FormatNumber(totals.value)),
		label(i18n.OverviewInvested) + textStyle.Render("R$ "+tr.FormatNumber(totals.invested)),
		label(i18n.OverviewGain) + gainText,
	}
	trend := trendLines(s.ctx, width-widest(numbers)-trendGap)
	return strings.Join(besideRight(numbers, trend, width), "\n")
}

func (s *mainMenuScreen) allocationBody(width, height int) string {
	if line, ok := statusLine(s.ctx); ok {
		return line
	}
	if len(s.ctx.assets) == 0 {
		return mutedStyle.Render(s.ctx.tr.T(i18n.AllocationEmpty))
	}
	rows := allocationRows(s.ctx.assets, s.ctx.symbols, s.ctx.targets(), s.ctx.tr)
	footer := []string{nextContributionLine(rows, s.ctx.tr)}
	if movers := moversLine(s.ctx); movers != "" {
		footer = []string{movers, "", footer[0]}
	}
	bars := renderAllocationBars(rows, width, -1, false)
	if height-len(bars)-2-len(footer) > len(rows) {
		bars = spreadRows(bars)
	}
	lines := append([]string{allocationHeader(s.ctx.tr, width)}, bars...)
	return pinBottom(lines, height, footer...)
}

// spreadRows puts a blank line between bars when there is room.
func spreadRows(lines []string) []string {
	out := make([]string, 0, len(lines)*2)
	for i, line := range lines {
		if i > 0 {
			out = append(out, "")
		}
		out = append(out, line)
	}
	return out
}

// statusLine reports loading and error states shared by every data view.
func statusLine(ctx *appContext) (string, bool) {
	switch {
	case ctx.loading:
		return mutedStyle.Render(ctx.tr.T(i18n.StocksLoading)), true
	case ctx.err != nil:
		return errorText(ctx, ctx.err), true
	}
	return "", false
}

// arrow marks the direction of a change; break-even gets none.
func arrow(value float64) string {
	switch {
	case value < 0:
		return "▼ "
	case value > 0:
		return "▲ "
	default:
		return ""
	}
}
