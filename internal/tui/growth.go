package tui

import (
	"math"
	"strings"
	"time"

	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/arthurschuelter/plutus/internal/portfolio"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	growthLabelWidth = 16 // "Change in value " / "Valorização     "
	growthMinChart   = 3  // chart rows below which the chart is left out
)

type historyResponse struct {
	History []portfolio.HistoryPoint `json:"history"`
}

type historyMsg struct {
	userID string
	points []portfolio.HistoryPoint
	err    error
}

type growthKeys struct {
	bindings
	Prev key.Binding
	Next key.Binding
}

// growthScreen charts the portfolio's value against the money put into it and
// splits the change over a range into new investment and asset growth.
type growthScreen struct {
	ctx     *appContext
	keys    growthKeys
	rng     growthRange
	points  []historyPoint
	loading bool
	err     error
	now     func() time.Time
}

func newGrowthScreen(ctx *appContext) *growthScreen {
	return &growthScreen{
		ctx: ctx,
		keys: growthKeys{
			bindings: newBindings(ctx.tr),
			Prev: key.NewBinding(
				key.WithKeys("left", "h"),
				key.WithHelp("←/h", ctx.tr.T(i18n.GrowthRange)),
			),
			Next: key.NewBinding(
				key.WithKeys("right", "l", "tab"),
				key.WithHelp("→/l", ctx.tr.T(i18n.GrowthRange)),
			),
		},
		rng: rangeAll,
		now: time.Now,
	}
}

func (s *growthScreen) Init() tea.Cmd { return nil }

func (s *growthScreen) Title() string { return s.ctx.tr.T(i18n.GrowthName) }

// open fetches the active user's history whenever the screen is shown.
func (s *growthScreen) open() tea.Cmd {
	s.loading = true
	return fetchHistory(s.ctx.apiURL, s.ctx.user.ID)
}

func (s *growthScreen) Update(msg tea.Msg) (screenModel, tea.Cmd) {
	switch msg := msg.(type) {
	case historyMsg:
		if msg.userID != s.ctx.user.ID {
			return s, nil
		}
		s.loading = false
		s.err = msg.err
		if msg.err == nil {
			s.points = parseHistory(msg.points)
		}
	case assetUpdatedMsg:
		// An edit records a new snapshot, so the history is stale.
		if msg.err == nil && s.ctx.user.ID != "" {
			return s, s.open()
		}
	case assetAddedMsg:
		// So does a purchase.
		if msg.err == nil && s.ctx.user.ID != "" {
			return s, s.open()
		}
	case tea.KeyMsg:
		return s, s.handleKey(msg)
	}
	return s, nil
}

func (s *growthScreen) handleKey(msg tea.KeyMsg) tea.Cmd {
	n := len(growthRanges)
	switch {
	case key.Matches(msg, s.keys.Quit):
		return tea.Quit
	case key.Matches(msg, s.keys.Prev):
		s.rng = growthRanges[(int(s.rng)+n-1)%n]
	case key.Matches(msg, s.keys.Next):
		s.rng = growthRanges[(int(s.rng)+1)%n]
	case key.Matches(msg, s.keys.Back):
		return navigateTo(screenMainMenu)
	case key.Matches(msg, s.keys.Reload):
		return tea.Batch(requestReload(), s.open())
	}
	return nil
}

func (s *growthScreen) View() string {
	tr := s.ctx.tr
	switch {
	case s.loading && len(s.points) == 0:
		return mutedStyle.Render(tr.T(i18n.StocksLoading))
	case s.err != nil:
		return errorStyle.Render(s.err.Error())
	case len(s.points) == 0:
		return mutedStyle.Render(tr.T(i18n.GrowthEmpty))
	}

	l := frameLayout(s.ctx)
	today := s.today()
	lines := []string{s.rangeBar(l.mainInner), ""}
	lines = append(lines, s.summaryLines(summarize(s.points, s.rng, today))...)
	lines = append(lines, "")

	if len(s.points) < 2 {
		return strings.Join(append(lines, mutedStyle.Render(tr.T(i18n.GrowthSinglePoint))), "\n")
	}
	chartRows := l.mainInnerLines - len(lines) - 1 // the date axis takes the last row
	if chartRows < growthMinChart {
		return strings.Join(lines, "\n")
	}
	return strings.Join(append(lines, s.chart(l.mainInner, chartRows, today)...), "\n")
}

func (s *growthScreen) today() time.Time {
	now := s.now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

// rangeBar lists the ranges with the selected one highlighted, and the chart
// legend on the right.
func (s *growthScreen) rangeBar(width int) string {
	tr := s.ctx.tr
	parts := make([]string, 0, len(growthRanges))
	for _, r := range growthRanges {
		label := " " + tr.T(r.label()) + " "
		if r == s.rng {
			parts = append(parts, accentStyle.Background(colorRowFocus).Render(label))
		} else {
			parts = append(parts, mutedStyle.Render(label))
		}
	}
	ranges := strings.Join(parts, " ")
	legend := accentStyle.Render("⣿ ") + mutedStyle.Render(tr.T(i18n.GrowthLegendValue)+"  ") +
		mutedStyle.Render("⣿ "+tr.T(i18n.GrowthLegendContributed))
	gap := width - lipgloss.Width(ranges) - lipgloss.Width(legend)
	if gap < 2 {
		return ranges
	}
	return ranges + strings.Repeat(" ", gap) + legend
}

func (s *growthScreen) summaryLines(sum growthSummary) []string {
	tr := s.ctx.tr
	label := func(k i18n.Key) string {
		return mutedStyle.Render(fit(tr.T(k), growthLabelWidth))
	}
	amount := func(v float64) string { return "R$ " + formatSigned(tr, v) }

	growth := arrow(sum.assetGrowth) + amount(sum.assetGrowth)
	if sum.hasPct {
		growth += "  " + formatPct(tr, sum.growthPct)
	}
	return []string{
		label(i18n.GrowthValueChange) + strongStyle.Render(amount(sum.valueChange)),
		label(i18n.GrowthNewInvestment) + textStyle.Render(amount(sum.newInvestment)),
		label(i18n.GrowthAssetGrowth) + signedStyle(sum.assetGrowth).Render(growth),
	}
}

// chart draws the braille plot with the scale on the left and the first and
// last dates underneath.
func (s *growthScreen) chart(width, rows int, today time.Time) []string {
	tr := s.ctx.tr
	from, to := chartWindow(s.points, s.rng, today)

	// Size the scale column from both series' extremes over the whole window.
	probeValues, probeContributed := resample(s.points, from, to, max(width*2, 2))
	lo, hi := chartScale(probeValues, probeContributed)
	top, bottom := formatWhole(tr, hi), formatWhole(tr, lo)
	scaleWidth := max(lipgloss.Width(top), lipgloss.Width(bottom)) + 1
	plotWidth := max(width-scaleWidth, 1)

	values, contributed := resample(s.points, from, to, plotWidth*2)
	plot := renderGrowthChart(values, contributed, plotWidth, rows)
	lines := make([]string, 0, rows+1)
	for i, line := range plot {
		scale := ""
		switch i {
		case 0:
			scale = top
		case rows - 1:
			scale = bottom
		}
		lines = append(lines, faintStyle.Render(padLeft(scale, scaleWidth-1)+" ")+line)
	}

	start, end := from.Format(portfolio.HistoryDateLayout), to.Format(portfolio.HistoryDateLayout)
	axisGap := max(plotWidth-len(start)-len(end), 1)
	lines = append(lines, faintStyle.Render(strings.Repeat(" ", scaleWidth)+start+strings.Repeat(" ", axisGap)+end))
	return lines
}

// formatWhole formats an amount without decimals in the locale's separators.
func formatWhole(tr *i18n.Translator, value float64) string {
	formatted := tr.FormatNumber(math.Round(value))
	return formatted[:len(formatted)-3]
}

func (s *growthScreen) ShortHelp() []key.Binding {
	return []key.Binding{s.keys.Next, s.keys.Back, s.keys.Reload, s.keys.Quit}
}

func (s *growthScreen) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{s.keys.Prev, s.keys.Next},
		{s.keys.Back, s.keys.Reload, s.keys.Quit},
	}
}
