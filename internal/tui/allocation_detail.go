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
	allocationDetailAssetWidth = 24
	allocationDetailQtyWidth   = 6
	allocationDetailValueWidth = 16
	allocationDetailShareWidth = 8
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

func (s *allocationDetailScreen) Title() string {
	return s.ctx.tr.T(i18n.AllocationSubtitle) + " › " + allocationGroupName(s.ctx.tr, s.group)
}

func (s *allocationDetailScreen) View() string {
	if line, ok := statusLine(s.ctx); ok {
		return line
	}
	rows := allocationGroupAssets(s.ctx.assets, s.ctx.symbols, s.group, s.ctx.tr)
	if len(rows) == 0 {
		return mutedStyle.Render(s.ctx.tr.T(i18n.AllocationEmpty))
	}
	l := frameLayout(s.ctx)
	return s.renderTable(rows, l.mainInner) + "\n" + s.renderTotal(rows, l.mainInner)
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

// detailWidths returns the asset, quantity, value, share and target-share
// column widths for a panel of the given inner width.
func detailWidths(width int) []int {
	fixed := allocationDetailQtyWidth + allocationDetailValueWidth + 2*allocationDetailShareWidth + 4
	return []int{
		max(10, width-fixed),
		allocationDetailQtyWidth,
		allocationDetailValueWidth,
		allocationDetailShareWidth,
		allocationDetailShareWidth,
	}
}

func detailCells(widths []int, values []string) string {
	cells := make([]string, len(values))
	for i, value := range values {
		value = truncate(value, widths[i])
		if i == 0 {
			cells[i] = fit(value, widths[i])
		} else {
			cells[i] = padLeft(value, widths[i])
		}
	}
	return strings.Join(cells, " ")
}

func (s *allocationDetailScreen) renderTable(rows []allocationAssetRow, width int) string {
	tr := s.ctx.tr
	widths := detailWidths(width)
	lines := []string{faintStyle.Render(detailCells(widths, []string{
		"  " + tr.T(i18n.StocksColumnAsset),
		tr.T(i18n.StocksColumnQty),
		tr.T(i18n.AllocationColumnValue),
		tr.T(i18n.AllocationColumnNow),
		tr.T(i18n.AllocationColumnGoal),
	}))}
	color := lipgloss.NewStyle().Foreground(classColor(s.group))
	for _, row := range rows {
		line := detailCells(widths, []string{
			"  " + row.name,
			fmt.Sprintf("%d", row.quantity),
			"R$ " + tr.FormatNumber(row.value),
			tr.FormatNumber(row.share) + "%",
			tr.FormatNumber(row.targetShare) + "%",
		})
		lines = append(lines, color.Render("▌")+textStyle.Render(line[1:]))
	}
	return strings.Join(lines, "\n")
}

func (s *allocationDetailScreen) renderTotal(rows []allocationAssetRow, width int) string {
	var total float64
	for _, row := range rows {
		total += row.value
	}
	widths := detailWidths(width)
	return faintStyle.Render(strings.Repeat("─", width)) + "\n" + strongStyle.Render(detailCells(widths, []string{
		"  " + s.ctx.tr.T(i18n.AllocationTotal),
		"",
		"R$ " + s.ctx.tr.FormatNumber(total),
		s.ctx.tr.FormatNumber(100) + "%",
		s.ctx.tr.FormatNumber(100) + "%",
	}))
}
