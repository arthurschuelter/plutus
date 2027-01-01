package tui

import (
	"fmt"
	"math"
	"strings"

	"github.com/arthurschuelter/plutus/internal/api/cache"
	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/arthurschuelter/plutus/internal/portfolio"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	allocationNameWidth = 15
	allocationNumsWidth = 14 // "  31%    24% ▲" (was 19 with the Δ column)
	allocationMinBar    = 6
	allocationMaxBar    = 44
	// nextContributionMinGap is how far under target (in points) a class must
	// be before it is suggested as the next contribution.
	nextContributionMinGap = 1.0
)

type allocationGroup struct {
	key       i18n.Key
	targetKey portfolio.AllocationGroup
}

// allocationGroups are the groups assets are allocated to, by exposure: an
// ETF counts toward the group of what it holds.
var allocationGroups = []allocationGroup{
	{i18n.AllocationGroupStocks, portfolio.AllocationGroupStocks},
	{i18n.AllocationGroupFIIs, portfolio.AllocationGroupFIIs},
	{i18n.AllocationGroupFixedIncome, portfolio.AllocationGroupFixedIncome},
	{i18n.AllocationGroupTreasure, portfolio.AllocationGroupTreasure},
	{i18n.AllocationGroupInternational, portfolio.AllocationGroupInternational},
	{i18n.AllocationGroupCrypto, portfolio.AllocationGroupCrypto},
}

type allocationRow struct {
	group  int
	name   string
	value  float64
	share  float64
	target float64
	total  float64
	count  int
}

type allocationScreen struct {
	ctx  *appContext
	keys bindings
	mode allocationMode
	// Each mode keeps its own cursor, so switching back lands where you were.
	cursor      int
	typeCursor  int
	assetCursor int
	assetOffset int
	assetSort   assetSort
}

func newAllocationScreen(ctx *appContext) *allocationScreen {
	return &allocationScreen{
		ctx:  ctx,
		keys: newBindings(ctx.tr),
	}
}

func (s *allocationScreen) Init() tea.Cmd { return nil }

func (s *allocationScreen) Title() string {
	return s.ctx.tr.T(i18n.AllocationSubtitle) + " · " + profileLabel(s.ctx.tr, s.ctx.profile)
}

func (s *allocationScreen) Update(msg tea.Msg) (screenModel, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return s, nil
	}

	groups := allocationRows(s.ctx.assets, s.ctx.symbols, s.ctx.profile, s.ctx.tr)
	var types []typeRow
	var assets []assetRow
	cursor, count := &s.cursor, len(groups)
	switch s.mode {
	case modeByType:
		types = typeRows(s.ctx.assets, s.ctx.symbols, s.ctx.tr)
		cursor, count = &s.typeCursor, len(types)
	case modeByAsset:
		assets = assetRows(s.ctx.assets, s.ctx.symbols, s.assetSort)
		cursor, count = &s.assetCursor, len(assets)
	}
	if count > 0 {
		*cursor = clamp(*cursor, 0, count-1)
	}

	switch {
	case key.Matches(keyMsg, s.keys.Quit):
		return s, tea.Quit
	case key.Matches(keyMsg, s.toggle()):
		s.mode = s.mode.next()
	case s.mode == modeByAsset && key.Matches(keyMsg, s.sortKey()):
		s.assetSort = 1 - s.assetSort
		s.assetCursor, s.assetOffset = 0, 0
	case key.Matches(keyMsg, s.keys.Up):
		if *cursor > 0 {
			*cursor--
		}
	case key.Matches(keyMsg, s.keys.Down):
		if *cursor < count-1 {
			*cursor++
		}
	case key.Matches(keyMsg, s.keys.Select):
		switch {
		case count == 0:
		case s.mode == modeByType:
			return s, navigateToType(screenAllocationDetail, types[*cursor].kind)
		case s.mode == modeByAsset:
			return s, navigateToAsset(screenEditAsset, assets[*cursor].asset)
		default:
			return s, navigateToGroup(screenAllocationDetail, groups[*cursor].group)
		}
	case key.Matches(keyMsg, s.keys.Back):
		return s, navigateTo(screenMainMenu)
	case key.Matches(keyMsg, s.keys.Reload):
		return s, requestReload()
	}
	return s, nil
}

func (s *allocationScreen) View() string {
	if line, ok := statusLine(s.ctx); ok {
		return line
	}
	if len(s.ctx.assets) == 0 {
		return mutedStyle.Render(s.ctx.tr.T(i18n.AllocationEmpty))
	}

	l := frameLayout(s.ctx)
	switch s.mode {
	case modeByType:
		return s.viewByType(l)
	case modeByAsset:
		return s.viewByAsset(l)
	}
	tr := s.ctx.tr
	rows := allocationRows(s.ctx.assets, s.ctx.symbols, s.ctx.profile, tr)
	cursor := clamp(s.cursor, 0, len(rows)-1)

	lines := []string{modeLine(tr, modeByGroup, l.mainInner), allocationHeader(tr, l.mainInner)}
	bars := renderAllocationBars(rows, l.mainInner, cursor, true)
	if l.mainInnerLines-len(bars)-7 > len(bars) {
		bars = spreadRows(bars)
	}
	lines = append(lines, bars...)

	row := rows[cursor]
	lines = append(lines, "",
		faintStyle.Render(strings.Repeat("─", l.mainInner)),
		lipgloss.NewStyle().Foreground(classColor(row.group)).Bold(true).Render(row.name)+
			mutedStyle.Render("  R$ "+tr.FormatNumber(row.value)+" · "+fmt.Sprintf(tr.T(i18n.AllocationAssetCount), row.count)),
	)
	return pinBottom(lines, l.mainInnerLines, nextContributionLine(rows, tr))
}

func (s *allocationScreen) ShortHelp() []key.Binding {
	return append(s.modeKeys(), s.keys.Up, s.keys.Down, s.keys.Select, s.keys.Back, s.keys.Reload, s.keys.Quit)
}

// modeKeys are the mode toggle and, in By asset, the sort key.
func (s *allocationScreen) modeKeys() []key.Binding {
	if s.mode == modeByAsset {
		return []key.Binding{s.toggle(), s.sortKey()}
	}
	return []key.Binding{s.toggle()}
}

func (s *allocationScreen) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		s.modeKeys(),
		{s.keys.Up, s.keys.Down},
		{s.keys.Select, s.keys.Back},
		{s.keys.Reload, s.keys.Quit},
	}
}

// groupForAsset returns the index in allocationGroups the asset counts
// toward, or len(allocationGroups) ("Other") when it has no exposure, such as
// an ETF whose exposure is not known.
func groupForAsset(asset Asset) int {
	exposure, ok := portfolio.Exposure(normalizeClass(asset.Class), asset.Exposure)
	if !ok {
		return len(allocationGroups)
	}
	return groupIndex(exposure)
}

func quoteIndex(symbols []cache.Symbol) map[string]cache.Symbol {
	quotes := make(map[string]cache.Symbol, len(symbols))
	for _, symbol := range symbols {
		quotes[portfolio.PriceKey(symbol.Name)] = symbol
	}
	return quotes
}

func portfolioAssetValue(asset Asset, quotes map[string]cache.Symbol) float64 {
	quote, ok := quotes[portfolio.PriceKey(asset.Symbol)]
	return asset.Value(quote.Price, ok)
}

type totals struct {
	value    float64
	invested float64
}

func (t totals) returnPct() float64 {
	if t.invested == 0 {
		return 0
	}
	return 100 * (t.value - t.invested) / t.invested
}

// portfolioTotals sums current value and invested cost over held assets.
func portfolioTotals(assets []Asset, symbols []cache.Symbol) totals {
	quotes := quoteIndex(symbols)
	var t totals
	for _, asset := range assets {
		if asset.Quantity == 0 {
			continue
		}
		t.value += portfolioAssetValue(asset, quotes)
		t.invested += asset.TotalCost
	}
	return t
}

func allocationRows(assets []Asset, symbols []cache.Symbol, profile portfolio.Profile, tr *i18n.Translator) []allocationRow {
	quotes := quoteIndex(symbols)

	values := make([]float64, len(allocationGroups)+1)
	counts := make([]int, len(allocationGroups)+1)
	var total float64
	for _, asset := range assets {
		if asset.Quantity == 0 {
			continue
		}
		value := portfolioAssetValue(asset, quotes)
		group := groupForAsset(asset)
		values[group] += value
		counts[group]++
		total += value
	}

	rows := make([]allocationRow, 0, len(allocationGroups)+1)
	for i, group := range allocationGroups {
		row := newAllocationRow(tr.T(group.key), values[i], total)
		row.group = i
		row.count = counts[i]
		row.target = portfolio.ProfileTarget(profile, group.targetKey)
		rows = append(rows, row)
	}
	if other := values[len(allocationGroups)]; other != 0 {
		row := newAllocationRow(tr.T(i18n.AllocationGroupOther), other, total)
		row.group = len(allocationGroups)
		row.count = counts[len(allocationGroups)]
		rows = append(rows, row)
	}
	return rows
}

func newAllocationRow(name string, value, total float64) allocationRow {
	share := 0.0
	if total != 0 {
		share = 100 * value / total
	}
	return allocationRow{name: name, value: value, share: share, total: total}
}

func clamp(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

// allocationScale is the share that fills a whole bar: the largest share or
// target rounded up to ten, so bars stay comparable within one view.
func allocationScale(rows []allocationRow) float64 {
	top := 0.0
	for _, row := range rows {
		top = math.Max(top, math.Max(row.share, row.target))
	}
	return barScale(top)
}

// barScale rounds the largest share in a view up to ten (at least 10%, at
// most 100%) so that share fills a whole bar.
func barScale(top float64) float64 {
	return math.Min(100, math.Ceil(math.Max(10, top)/10)*10)
}

func allocationBarWidth(width int) int {
	return clamp(width-allocationNameWidth-allocationNumsWidth-2, allocationMinBar, allocationMaxBar)
}

func allocationHeader(tr *i18n.Translator, width int) string {
	barWidth := allocationBarWidth(width)
	return mutedStyle.Render(fit("", allocationNameWidth+barWidth+2) +
		padLeft(tr.T(i18n.AllocationColumnNow), 5) +
		padLeft(tr.T(i18n.AllocationColumnGoal), 7) + "  ")
	// Δ column hidden for now:
	// padLeft(tr.T(i18n.AllocationColumnGoal), 7) + padLeft("Δ", 5) + "  ")
}

// renderAllocationBars draws one banknote-colored bar per class with the
// profile target as a tick. cursor < 0 means no row is selected.
func renderAllocationBars(rows []allocationRow, width, cursor int, selectable bool) []string {
	barWidth := allocationBarWidth(width)
	scale := allocationScale(rows)
	increase, decrease := nextContribution(rows), furthestOverTarget(rows)

	lines := make([]string, 0, len(rows))
	for i, row := range rows {
		color := classColor(row.group)
		name := "  " + row.name
		nameStyle := textStyle
		if selectable && i == cursor {
			name = "› " + row.name
			nameStyle = accentStyle
		}
		if selectable && i == cursor {
			nameStyle = nameStyle.Background(colorRowFocus)
		}
		label := nameStyle.Render(fit(truncate(name, allocationNameWidth), allocationNameWidth))

		bar := allocationBar(row, barWidth, scale, color)

		// The class to increase next and the one to decrease are flagged.
		marker := "  "
		switch i {
		case increase:
			marker = positiveStyle.Render(" ▲")
		case decrease:
			marker = negativeStyle.Render(" ▼")
		}
		// Δ column hidden for now. Under-target gaps read brightest, the
		// suggested class takes the accent:
		// gap := row.share - row.target
		// gapStyle := mutedStyle
		// switch {
		// case i == increase:
		// 	gapStyle = accentStyle
		// case gap < 0:
		// 	gapStyle = textStyle
		// }
		nums := textStyle.Render(padLeft(fmt.Sprintf("%.0f%%", row.share), 5)) +
			mutedStyle.Render(padLeft(fmt.Sprintf("%.0f%%", row.target), 7))
		nums += marker
		// if row.target > 0 || row.share > 0 {
		// 	nums += gapStyle.Render(padLeft(fmt.Sprintf("%+.0f", gap), 5) + marker)
		// }
		lines = append(lines, label+" "+bar+" "+nums)
	}
	return lines
}

// trackGlyph draws the empty part of a bar as a dotted checker. Braille dots
// render as real dots in every terminal font, while the ░ shade block is
// often drawn by the terminal itself as a flat translucent fill.
const trackGlyph = "⢕"

func allocationBar(row allocationRow, width int, scale float64, color lipgloss.Color) string {
	fill := int(math.Round(float64(width) * row.share / scale))
	fill = clamp(fill, 0, width)
	tick := -1
	if row.target > 0 {
		tick = clamp(int(math.Round(float64(width)*row.target/scale)), 0, width-1)
	}

	filled := lipgloss.NewStyle().Foreground(color)
	empty := lipgloss.NewStyle().Foreground(colorTrack)
	var b strings.Builder
	for i := 0; i < width; i++ {
		switch {
		case i == tick && i < fill:
			b.WriteString(lipgloss.NewStyle().Foreground(colorTick).Background(color).Render("│"))
		case i == tick:
			b.WriteString(lipgloss.NewStyle().Foreground(colorTick).Render("│"))
		case i < fill:
			b.WriteString(filled.Render("█"))
		default:
			b.WriteString(empty.Render(trackGlyph))
		}
	}
	return b.String()
}

// formatPct renders a percentage with the locale's decimal separator and an
// explicit sign, e.g. "+12.50%" or "-3,20%".
func formatPct(tr *i18n.Translator, value float64) string {
	sign := "+"
	if value == 0 {
		sign = ""
	}
	if value < 0 {
		sign = "-"
		value = -value
	}
	return sign + tr.FormatNumber(value) + "%"
}

// formatSigned renders an amount with an explicit sign in the locale's format.
func formatSigned(tr *i18n.Translator, value float64) string {
	if value < 0 {
		return "-" + tr.FormatNumber(-value)
	}
	return "+" + tr.FormatNumber(value)
}

// nextContribution returns the index of the class furthest under its target,
// or -1 when every class is within nextContributionMinGap of its target.
func nextContribution(rows []allocationRow) int {
	best, bestGap := -1, -nextContributionMinGap
	for i, row := range rows {
		if row.target <= 0 {
			continue
		}
		if gap := row.share - row.target; gap < bestGap {
			best, bestGap = i, gap
		}
	}
	return best
}

// furthestOverTarget returns the index of the class furthest over its
// target, or -1 when none is more than nextContributionMinGap over.
func furthestOverTarget(rows []allocationRow) int {
	worst, worstGap := -1, nextContributionMinGap
	for i, row := range rows {
		if gap := row.share - row.target; gap > worstGap {
			worst, worstGap = i, gap
		}
	}
	return worst
}

// contributionToTarget is the amount that brings a class to its target share
// when added to that class alone: (target*total - value) / (1 - target).
func contributionToTarget(row allocationRow) float64 {
	target := row.target / 100
	if target >= 1 {
		return 0
	}
	return math.Max(0, (target*row.total-row.value)/(1-target))
}

func nextContributionLine(rows []allocationRow, tr *i18n.Translator) string {
	i := nextContribution(rows)
	if i < 0 {
		return positiveStyle.Render(tr.T(i18n.OverviewOnTarget))
	}
	row := rows[i]
	return accentStyle.Render(tr.T(i18n.OverviewNext)+" → ") +
		lipgloss.NewStyle().Foreground(classColor(row.group)).Bold(true).Render(row.name) +
		mutedStyle.Render(fmt.Sprintf(" · R$ %s → %.0f%%", tr.FormatNumber(contributionToTarget(row)), row.target))
}
