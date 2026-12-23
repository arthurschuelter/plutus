package tui

import (
	"fmt"
	"strings"

	"github.com/arthurschuelter/plutus/internal/api/cache"
	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/arthurschuelter/plutus/internal/portfolio"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	allocationLabelWidth  = 16
	allocationShareWidth  = 8
	allocationValueWidth  = 16
	allocationGap         = "  "
	allocationMinBar      = 5
	allocationMaxBar      = 60
	allocationTargetColor = "39"
	allocationEmptyColor  = "#4d4d4d"
)

type allocationGroup struct {
	key       i18n.Key
	targetKey portfolio.AllocationGroup
	classes   []AssetClass
}

var allocationGroups = []allocationGroup{
	{i18n.AllocationGroupStocks, portfolio.AllocationGroupStocks, []AssetClass{ClassStock}},
	{i18n.AllocationGroupFIIs, portfolio.AllocationGroupFIIs, []AssetClass{ClassFII}},
	{i18n.AllocationGroupFixedIncome, portfolio.AllocationGroupFixedIncome, []AssetClass{ClassFix, ClassCDB, ClassLCA, ClassLCI, ClassTreasure}},
	{i18n.AllocationGroupInternational, portfolio.AllocationGroupInternational, []AssetClass{ClassGlobal}},
	{i18n.AllocationGroupETFs, portfolio.AllocationGroupETFs, []AssetClass{ClassETF}},
	{i18n.AllocationGroupCrypto, portfolio.AllocationGroupCrypto, []AssetClass{ClassCrypto}},
}

type allocationRow struct {
	group  int
	name   string
	value  float64
	share  float64
	target float64
}

type allocationScreen struct {
	ctx    *appContext
	keys   bindings
	cursor int
}

func newAllocationScreen(ctx *appContext) *allocationScreen {
	return &allocationScreen{
		ctx:  ctx,
		keys: newBindings(ctx.tr),
	}
}

func (s *allocationScreen) Init() tea.Cmd { return nil }

func (s *allocationScreen) Update(msg tea.Msg) (screenModel, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return s, nil
	}

	rows := allocationRows(s.ctx.assets, s.ctx.symbols, s.ctx.profile, s.ctx.tr)
	if len(rows) > 0 {
		s.cursor = clamp(s.cursor, 0, len(rows)-1)
	}

	switch {
	case key.Matches(keyMsg, s.keys.Quit):
		return s, tea.Quit
	case key.Matches(keyMsg, s.keys.Up):
		if s.cursor > 0 {
			s.cursor--
		}
	case key.Matches(keyMsg, s.keys.Down):
		if s.cursor < len(rows)-1 {
			s.cursor++
		}
	case key.Matches(keyMsg, s.keys.Select):
		if len(rows) > 0 {
			return s, navigateToGroup(screenAllocationDetail, rows[s.cursor].group)
		}
	case key.Matches(keyMsg, s.keys.Back):
		return s, navigateTo(screenMainMenu)
	case key.Matches(keyMsg, s.keys.Reload):
		return s, requestReload()
	}
	return s, nil
}

func (s *allocationScreen) View() string {
	var b strings.Builder
	b.WriteString(headerAllocation(s.ctx.tr))

	rows := allocationRows(s.ctx.assets, s.ctx.symbols, s.ctx.profile, s.ctx.tr)
	if s.ctx.loading {
		b.WriteString(s.ctx.tr.T(i18n.StocksLoading))
		b.WriteString("\n")
	} else if s.ctx.err != nil {
		b.WriteString(errorStyle.Render(s.ctx.err.Error()))
		b.WriteString("\n")
	} else if len(s.ctx.assets) == 0 {
		b.WriteString(s.ctx.tr.T(i18n.AllocationEmpty))
		b.WriteString("\n")
	} else {
		b.WriteString(s.renderChart(rows))
		b.WriteString("\n")
		b.WriteString(s.renderTotal(rows))
		b.WriteString("\n")
	}

	return b.String()
}

func (s *allocationScreen) ShortHelp() []key.Binding {
	return []key.Binding{s.keys.Up, s.keys.Down, s.keys.Select, s.keys.Back, s.keys.Reload, s.keys.Quit}
}

func (s *allocationScreen) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{s.keys.Up, s.keys.Down},
		{s.keys.Select, s.keys.Back},
		{s.keys.Reload, s.keys.Quit},
	}
}

func groupForClass(class AssetClass) int {
	class = normalizeClass(class)
	for i, group := range allocationGroups {
		for _, candidate := range group.classes {
			if class == candidate {
				return i
			}
		}
	}
	return len(allocationGroups)
}

func portfolioAssetValue(asset Asset, quotes map[string]cache.Symbol) float64 {
	if asset.Quantity == 0 {
		return 0
	}
	qty := float64(asset.Quantity)
	symbol := strings.ToUpper(strings.TrimSpace(asset.Symbol))
	if symbol != "" {
		if quote, ok := quotes[symbol]; ok {
			return quote.Price * qty
		}
	}
	if asset.AverageCost != 0 {
		return asset.AverageCost * qty
	}
	return asset.TotalCost
}

func allocationRows(assets []Asset, symbols []cache.Symbol, profile portfolio.Profile, tr *i18n.Translator) []allocationRow {
	quotes := make(map[string]cache.Symbol, len(symbols))
	for _, symbol := range symbols {
		quotes[strings.ToUpper(symbol.Name)] = symbol
	}

	totals := make([]float64, len(allocationGroups)+1)
	var total float64
	for _, asset := range assets {
		if asset.Quantity == 0 {
			continue
		}
		value := portfolioAssetValue(asset, quotes)
		totals[groupForClass(asset.Class)] += value
		total += value
	}

	rows := make([]allocationRow, 0, len(allocationGroups)+1)
	for i, group := range allocationGroups {
		row := newAllocationRow(tr.T(group.key), totals[i], total)
		row.group = i
		row.target = portfolio.ProfileTarget(profile, group.targetKey)
		rows = append(rows, row)
	}
	if other := totals[len(allocationGroups)]; other != 0 {
		row := newAllocationRow(tr.T(i18n.AllocationGroupOther), other, total)
		row.group = len(allocationGroups)
		rows = append(rows, row)
	}
	return rows
}

func newAllocationRow(name string, value, total float64) allocationRow {
	share := 0.0
	if total != 0 {
		share = 100 * value / total
	}
	return allocationRow{name: name, value: value, share: share}
}

func headerAllocation(tr *i18n.Translator) string {
	var h strings.Builder
	h.WriteString(titleStyle.Render(appName))
	h.WriteString("\n")
	h.WriteString(subtitleStyle.Render(tr.T(i18n.AllocationSubtitle)))
	h.WriteString("\n\n")
	return h.String()
}

func (s *allocationScreen) barWidth() int {
	width := s.ctx.width - allocationLabelWidth - allocationShareWidth - allocationValueWidth - 3*len(allocationGap)
	if s.ctx.width <= 0 {
		width = 80 - allocationLabelWidth - allocationShareWidth - allocationValueWidth - 3*len(allocationGap)
	}
	return clamp(width, allocationMinBar, allocationMaxBar)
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

func allocationProgress(width int) progress.Model {
	bar := progress.New(
		progress.WithWidth(width),
		progress.WithSolidFill(plutusColorName),
		progress.WithoutPercentage(),
		progress.WithFillCharacters('█', '░'),
	)
	bar.EmptyColor = allocationEmptyColor
	return bar
}

func allocationTargetProgress(width int) progress.Model {
	bar := progress.New(
		progress.WithWidth(width),
		progress.WithSolidFill(allocationTargetColor),
		progress.WithoutPercentage(),
		progress.WithFillCharacters('─', '─'),
	)
	bar.EmptyColor = allocationEmptyColor
	return bar
}

func (s *allocationScreen) renderChart(rows []allocationRow) string {
	barWidth := s.barWidth()
	bar := allocationProgress(barWidth)
	targetBar := allocationTargetProgress(barWidth)
	cursor := 0
	if len(rows) > 0 {
		cursor = clamp(s.cursor, 0, len(rows)-1)
	}
	lines := make([]string, 0, len(rows)*2)
	for i, row := range rows {
		selected := i == cursor
		labelText := row.name
		labelStyle := lipgloss.NewStyle().Width(allocationLabelWidth).MaxWidth(allocationLabelWidth).Inline(true)
		if selected {
			labelText = "> " + row.name
			labelStyle = selectedStyle.Width(allocationLabelWidth).MaxWidth(allocationLabelWidth).Inline(true)
		}
		label := labelStyle.Render(labelText)
		share := lipgloss.NewStyle().Width(allocationShareWidth).Align(lipgloss.Right).Render(
			fmt.Sprintf("%s%%", s.ctx.tr.FormatNumber(row.share)),
		)
		value := lipgloss.NewStyle().Width(allocationValueWidth).Align(lipgloss.Right).Render(
			"R$ " + s.ctx.tr.FormatNumber(row.value),
		)
		lines = append(lines, lipgloss.JoinHorizontal(
			lipgloss.Top,
			label, allocationGap,
			bar.ViewAs(row.share/100), allocationGap,
			share, allocationGap,
			value,
		))

		if row.target > 0 {
			targetLabel := footerStyle.Width(allocationLabelWidth).MaxWidth(allocationLabelWidth).Inline(true).Render(
				"  " + s.ctx.tr.T(i18n.AllocationTarget),
			)
			targetShare := footerStyle.Width(allocationShareWidth).Align(lipgloss.Right).Render(
				fmt.Sprintf("%s%%", s.ctx.tr.FormatNumber(row.target)),
			)
			lines = append(lines, lipgloss.JoinHorizontal(
				lipgloss.Top,
				targetLabel, allocationGap,
				targetBar.ViewAs(row.target/100), allocationGap,
				targetShare,
			))
		}
		if i < len(rows)-1 {
			lines = append(lines, "")
		}
	}
	return strings.Join(lines, "\n")
}

func (s *allocationScreen) renderTotal(rows []allocationRow) string {
	var total float64
	for _, row := range rows {
		total += row.value
	}

	barWidth := s.barWidth()
	label := totalStyle.Width(allocationLabelWidth).MaxWidth(allocationLabelWidth).Inline(true).Render(s.ctx.tr.T(i18n.AllocationTotal))
	bar := allocationProgress(barWidth).ViewAs(1)
	share := totalStyle.Width(allocationShareWidth).Align(lipgloss.Right).Render(
		fmt.Sprintf("%s%%", s.ctx.tr.FormatNumber(100)),
	)
	value := totalStyle.Width(allocationValueWidth).Align(lipgloss.Right).Render(
		"R$ " + s.ctx.tr.FormatNumber(total),
	)

	var b strings.Builder
	width := allocationLabelWidth + barWidth + allocationShareWidth + allocationValueWidth + 3*len(allocationGap)
	b.WriteString(separatorStyle.Render(strings.Repeat("─", width)))
	b.WriteString("\n")
	b.WriteString(lipgloss.JoinHorizontal(
		lipgloss.Top,
		label, allocationGap,
		bar, allocationGap,
		share, allocationGap,
		value,
	))
	return b.String()
}
