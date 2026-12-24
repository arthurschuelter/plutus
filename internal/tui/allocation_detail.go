package tui

import (
	"fmt"
	"strings"

	"github.com/arthurschuelter/plutus/internal/api/cache"
	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	allocationDetailAssetWidth  = 24
	allocationDetailQtyWidth    = 6
	allocationDetailValueWidth  = 16
	allocationDetailShareWidth  = 12
	allocationDetailTargetWidth = 12
	allocationDetailGap         = "  "
)

type allocationDetailScreen struct {
	ctx   *appContext
	keys  bindings
	group int
}

func newAllocationDetailScreen(ctx *appContext) *allocationDetailScreen {
	return &allocationDetailScreen{
		ctx:  ctx,
		keys: newBindings(ctx.tr),
	}
}

func (s *allocationDetailScreen) Init() tea.Cmd { return nil }

func (s *allocationDetailScreen) setGroup(group int) { s.group = group }

func (s *allocationDetailScreen) Update(msg tea.Msg) (screenModel, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return s, nil
	}

	switch {
	case key.Matches(keyMsg, s.keys.Quit):
		return s, tea.Quit
	case key.Matches(keyMsg, s.keys.Back):
		return s, navigateTo(screenAllocation)
	case key.Matches(keyMsg, s.keys.Reload):
		return s, requestReload()
	}
	return s, nil
}

func (s *allocationDetailScreen) View() string {
	var b strings.Builder
	b.WriteString(headerAllocationDetail(s.ctx.tr, s.group))

	rows := allocationGroupAssets(s.ctx.assets, s.ctx.symbols, s.group, s.ctx.tr)
	if s.ctx.loading {
		b.WriteString(s.ctx.tr.T(i18n.StocksLoading))
		b.WriteString("\n")
	} else if s.ctx.err != nil {
		b.WriteString(errorStyle.Render(s.ctx.err.Error()))
		b.WriteString("\n")
	} else if len(rows) == 0 {
		b.WriteString(s.ctx.tr.T(i18n.AllocationEmpty))
		b.WriteString("\n")
	} else {
		b.WriteString(s.renderTable(rows))
		b.WriteString("\n")
		b.WriteString(s.renderTotal(rows))
		b.WriteString("\n")
	}

	return b.String()
}

func (s *allocationDetailScreen) ShortHelp() []key.Binding {
	return []key.Binding{s.keys.Back, s.keys.Reload, s.keys.Quit}
}

func (s *allocationDetailScreen) FullHelp() [][]key.Binding {
	return [][]key.Binding{{s.keys.Back, s.keys.Reload, s.keys.Quit}}
}

type allocationAssetRow struct {
	name        string
	quantity    int
	value       float64
	share       float64
	targetShare float64
}

func allocationGroupName(tr *i18n.Translator, group int) string {
	if group >= 0 && group < len(allocationGroups) {
		return tr.T(allocationGroups[group].key)
	}
	return tr.T(i18n.AllocationGroupOther)
}

func allocationGroupAssets(assets []Asset, symbols []cache.Symbol, group int, tr *i18n.Translator) []allocationAssetRow {
	quotes := make(map[string]cache.Symbol, len(symbols))
	for _, symbol := range symbols {
		quotes[strings.ToUpper(symbol.Name)] = symbol
	}

	rows := make([]allocationAssetRow, 0)
	var total float64
	for _, asset := range assets {
		if asset.Quantity == 0 || groupForClass(asset.Class) != group {
			continue
		}
		value := portfolioAssetValue(asset, quotes)
		total += value
		rows = append(rows, allocationAssetRow{
			name:     truncate(asset.Name(), allocationDetailAssetWidth),
			quantity: asset.Quantity,
			value:    value,
		})
	}

	for i := range rows {
		if total != 0 {
			rows[i].share = 100 * rows[i].value / total
		}
	}
	if len(rows) > 0 {
		targetShare := 100 / float64(len(rows))
		for i := range rows {
			rows[i].targetShare = targetShare
		}
	}
	return rows
}

func headerAllocationDetail(tr *i18n.Translator, group int) string {
	var h strings.Builder
	h.WriteString(titleStyle.Render(appName))
	h.WriteString("\n")
	h.WriteString(subtitleStyle.Render(allocationGroupName(tr, group) + " — " + tr.T(i18n.AllocationDetailSubtitle)))
	h.WriteString("\n\n")
	return h.String()
}

func (s *allocationDetailScreen) renderTable(rows []allocationAssetRow) string {
	widths := []int{
		allocationDetailAssetWidth,
		allocationDetailQtyWidth,
		allocationDetailValueWidth,
		allocationDetailShareWidth,
		allocationDetailTargetWidth,
	}
	headers := []string{
		s.ctx.tr.T(i18n.StocksColumnAsset),
		s.ctx.tr.T(i18n.StocksColumnQty),
		s.ctx.tr.T(i18n.AllocationColumnValue),
		s.ctx.tr.T(i18n.AllocationColumnShare),
		s.ctx.tr.T(i18n.AllocationColumnTargetShare),
	}

	headerCells := make([]string, len(headers))
	for i, title := range headers {
		inner := lipgloss.NewStyle().Width(widths[i]).MaxWidth(widths[i]).Inline(true).Render(title)
		headerCells[i] = headerStyle.Padding(0, 1).Render(inner)
	}
	lines := []string{lipgloss.JoinHorizontal(lipgloss.Top, headerCells...)}

	for _, row := range rows {
		values := []string{
			row.name,
			fmt.Sprintf("%d", row.quantity),
			"R$ " + s.ctx.tr.FormatNumber(row.value),
			fmt.Sprintf("%s%%", s.ctx.tr.FormatNumber(row.share)),
			fmt.Sprintf("%s%%", s.ctx.tr.FormatNumber(row.targetShare)),
		}
		cells := make([]string, len(values))
		for i, value := range values {
			inner := lipgloss.NewStyle().Width(widths[i]).MaxWidth(widths[i]).Inline(true).Render(value)
			cells[i] = lipgloss.NewStyle().Padding(0, 1).Render(inner)
		}
		lines = append(lines, lipgloss.JoinHorizontal(lipgloss.Top, cells...))
	}
	return strings.Join(lines, "\n")
}

func (s *allocationDetailScreen) renderTotal(rows []allocationAssetRow) string {
	var total float64
	for _, row := range rows {
		total += row.value
	}

	widths := []int{
		allocationDetailAssetWidth,
		allocationDetailQtyWidth,
		allocationDetailValueWidth,
		allocationDetailShareWidth,
		allocationDetailTargetWidth,
	}
	values := []string{
		s.ctx.tr.T(i18n.AllocationTotal),
		"-",
		"R$ " + s.ctx.tr.FormatNumber(total),
		fmt.Sprintf("%s%%", s.ctx.tr.FormatNumber(100)),
		fmt.Sprintf("%s%%", s.ctx.tr.FormatNumber(100)),
	}
	cells := make([]string, len(values))
	for i, value := range values {
		inner := lipgloss.NewStyle().Width(widths[i]).MaxWidth(widths[i]).Inline(true).Render(value)
		cells[i] = totalStyle.Padding(0, 1).Render(inner)
	}

	width := 0
	for _, w := range widths {
		width += w + 2
	}

	var b strings.Builder
	b.WriteString(separatorStyle.Render(strings.Repeat("─", width)))
	b.WriteString("\n")
	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, cells...))
	return b.String()
}
