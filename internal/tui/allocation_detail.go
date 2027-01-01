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
	// allocationDetailChromeLines are the lines around the asset rows: the
	// header, the rule, the total, a blank line and the focused asset line.
	allocationDetailChromeLines = 5
)

type allocationDetailScreen struct {
	ctx   *appContext
	keys  bindings
	group int // an allocation group, or an asset type when byType is set
	// byType lists one asset type (from the Allocation screen's By type mode)
	// instead of one allocation group.
	byType bool
	cursor int
	offset int
}

func newAllocationDetailScreen(ctx *appContext) *allocationDetailScreen {
	return &allocationDetailScreen{
		ctx:  ctx,
		keys: newBindings(ctx.tr),
	}
}

func (s *allocationDetailScreen) Init() tea.Cmd { return nil }

func (s *allocationDetailScreen) setGroup(group int) { s.selectRows(group, false) }

func (s *allocationDetailScreen) setAssetType(kind int) { s.selectRows(kind, true) }

func (s *allocationDetailScreen) selectRows(index int, byType bool) {
	if index != s.group || byType != s.byType {
		s.cursor, s.offset = 0, 0
	}
	s.group, s.byType = index, byType
}

// includes reports whether an asset belongs to the listed group or type.
func (s *allocationDetailScreen) includes(asset Asset) bool {
	if s.byType {
		return typeForAsset(asset) == s.group
	}
	return groupForAsset(asset) == s.group
}

func (s *allocationDetailScreen) name() string {
	if s.byType {
		return assetTypeName(s.ctx.tr, s.group)
	}
	return allocationGroupName(s.ctx.tr, s.group)
}

func (s *allocationDetailScreen) rows() []allocationAssetRow {
	return allocationAssets(s.ctx.assets, s.ctx.symbols, s.includes)
}

func (s *allocationDetailScreen) Update(msg tea.Msg) (screenModel, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return s, nil
	}

	switch {
	case key.Matches(keyMsg, s.keys.Quit):
		return s, tea.Quit
	case key.Matches(keyMsg, s.keys.Up):
		if s.cursor > 0 {
			s.cursor--
		}
	case key.Matches(keyMsg, s.keys.Down):
		rows := s.rows()
		if s.cursor < len(rows)-1 {
			s.cursor++
		}
	case key.Matches(keyMsg, s.keys.Back):
		return s, navigateTo(screenAllocation)
	case key.Matches(keyMsg, s.keys.Reload):
		return s, requestReload()
	}
	return s, nil
}

func (s *allocationDetailScreen) Title() string {
	return s.ctx.tr.T(i18n.AllocationSubtitle) + " › " + s.name()
}

func (s *allocationDetailScreen) View() string {
	if line, ok := statusLine(s.ctx); ok {
		return line
	}
	rows := s.rows()
	if len(rows) == 0 {
		return mutedStyle.Render(s.ctx.tr.T(i18n.AllocationEmpty))
	}
	l := frameLayout(s.ctx)
	visible := max(1, l.mainInnerLines-allocationDetailChromeLines)
	s.cursor = clamp(s.cursor, 0, len(rows)-1)
	switch {
	case s.cursor < s.offset:
		s.offset = s.cursor
	case s.cursor >= s.offset+visible:
		s.offset = s.cursor - visible + 1
	}
	s.offset = clamp(s.offset, 0, max(0, len(rows)-visible))
	return s.renderTable(rows, l.mainInner, visible) + "\n" + s.renderTotal(rows, l.mainInner) +
		"\n\n" + s.renderFocused(rows[s.cursor])
}

func (s *allocationDetailScreen) ShortHelp() []key.Binding {
	return []key.Binding{s.keys.Up, s.keys.Down, s.keys.Back, s.keys.Reload, s.keys.Quit}
}

func (s *allocationDetailScreen) FullHelp() [][]key.Binding {
	return [][]key.Binding{{s.keys.Up, s.keys.Down}, {s.keys.Back, s.keys.Reload, s.keys.Quit}}
}

type allocationAssetRow struct {
	name        string
	group       int // the allocation group it counts toward; inks its marker
	quantity    int
	value       float64
	share       float64
	targetShare float64
	price       float64 // market price, or the average cost when not quoted
	quoted      bool
	invested    float64
}

func allocationGroupName(tr *i18n.Translator, group int) string {
	if group >= 0 && group < len(allocationGroups) {
		return tr.T(allocationGroups[group].key)
	}
	return tr.T(i18n.AllocationGroupOther)
}

// allocationAssets lists the held assets include accepts, with each one's
// share of their total.
func allocationAssets(assets []Asset, symbols []cache.Symbol, include func(Asset) bool) []allocationAssetRow {
	quotes := make(map[string]cache.Symbol, len(symbols))
	for _, symbol := range symbols {
		quotes[strings.ToUpper(symbol.Name)] = symbol
	}

	rows := make([]allocationAssetRow, 0)
	var total float64
	for _, asset := range assets {
		if asset.Quantity == 0 || !include(asset) {
			continue
		}
		value := portfolioAssetValue(asset, quotes)
		total += value
		quote, quoted := quotes[strings.ToUpper(strings.TrimSpace(asset.Symbol))]
		quoted = quoted && strings.TrimSpace(asset.Symbol) != ""
		price := asset.AverageCost
		if quoted {
			price = quote.Price
		}
		rows = append(rows, allocationAssetRow{
			name:     truncate(asset.Name(), allocationDetailAssetWidth),
			group:    groupForAsset(asset),
			quantity: asset.Quantity,
			value:    value,
			price:    price,
			quoted:   quoted,
			invested: asset.TotalCost,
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

func (s *allocationDetailScreen) renderTable(rows []allocationAssetRow, width, visible int) string {
	tr := s.ctx.tr
	widths := detailWidths(width)
	lines := []string{faintStyle.Render(detailCells(widths, []string{
		"  " + tr.T(i18n.StocksColumnAsset),
		tr.T(i18n.StocksColumnQty),
		tr.T(i18n.AllocationColumnValue),
		tr.T(i18n.AllocationColumnNow),
		tr.T(i18n.AllocationColumnGoal),
	}))}
	end := min(len(rows), s.offset+visible)
	for i := s.offset; i < end; i++ {
		row := rows[i]
		line := detailCells(widths, []string{
			"  " + row.name,
			fmt.Sprintf("%d", row.quantity),
			"R$ " + tr.FormatNumber(row.value),
			tr.FormatNumber(row.share) + "%",
			tr.FormatNumber(row.targetShare) + "%",
		})
		if i == s.cursor {
			lines = append(lines, focusRow("›"+line[1:], width))
			continue
		}
		lines = append(lines, lipgloss.NewStyle().Foreground(classColor(row.group)).Render("▌")+textStyle.Render(line[1:]))
	}
	for len(lines) < visible+1 {
		lines = append(lines, "")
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

// renderFocused spells out how the focused asset's value is reached, so it
// can be checked against a broker statement: quantity × price = value, what
// was invested and the return on it.
func (s *allocationDetailScreen) renderFocused(row allocationAssetRow) string {
	tr := s.ctx.tr
	math := fmt.Sprintf("%d × R$ %s = R$ %s", row.quantity, tr.FormatNumber(row.price), tr.FormatNumber(row.value))
	parts := []string{
		strongStyle.Render(strings.TrimSpace(row.name)) + "  " + textStyle.Render(math),
		mutedStyle.Render(tr.T(i18n.AllocationDetailInvested) + " R$ " + tr.FormatNumber(row.invested)),
	}
	if row.invested != 0 {
		change := 100 * (row.value - row.invested) / row.invested
		parts = append(parts, signedStyle(change).Render(formatPct(tr, change)))
	}
	if !row.quoted {
		parts = append(parts, faintStyle.Render(tr.T(i18n.AllocationDetailNoQuote)))
	}
	return strings.Join(parts, mutedStyle.Render(" · "))
}
