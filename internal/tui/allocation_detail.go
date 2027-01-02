package tui

import (
	"fmt"
	"strings"

	"github.com/arthurschuelter/plutus/internal/api/cache"
	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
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
	ctx    *appContext
	keys   bindings
	index  int // into allocationGroups, or assetTypes when byType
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
	if index != s.index || byType != s.byType {
		s.cursor, s.offset = 0, 0
	}
	s.index, s.byType = index, byType
}

func (s *allocationDetailScreen) includes(asset Asset) bool {
	if s.byType {
		return typeForAsset(asset) == s.index
	}
	return groupForAsset(asset) == s.index
}

func (s *allocationDetailScreen) name() string {
	if s.byType {
		return assetTypeName(s.ctx.tr, s.index)
	}
	return allocationGroupName(s.ctx.tr, s.index)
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
		"\n\n" + ansi.Truncate(s.renderFocused(rows[s.cursor]), l.mainInner, "…")
}

func (s *allocationDetailScreen) ShortHelp() []key.Binding {
	return []key.Binding{s.keys.Up, s.keys.Down, s.keys.Back, s.keys.Reload, s.keys.Quit}
}

func (s *allocationDetailScreen) FullHelp() [][]key.Binding {
	return [][]key.Binding{{s.keys.Up, s.keys.Down}, {s.keys.Back, s.keys.Reload, s.keys.Quit}}
}

type allocationAssetRow struct {
	name        string
	group       int
	quantity    float64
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

// detailCols sizes the detail table. Asset, quantity, value, % gain and
// share always show; the even-split goal and then the R$ gain join while the
// asset name keeps holdingsNameRoom cells.
type detailCols struct {
	name, gain   int
	goal, amount bool
}

func detailColumns(width int) detailCols {
	c := detailCols{gain: holdingsGainNarrow}
	used := allocationDetailQtyWidth + allocationDetailValueWidth + c.gain + allocationDetailShareWidth + 4
	fits := func(extra int) bool {
		if width-used-extra < holdingsNameRoom {
			return false
		}
		used += extra
		return true
	}
	c.goal = fits(allocationDetailShareWidth + 1)
	if c.amount = fits(holdingsGainWide - holdingsGainNarrow); c.amount {
		c.gain = holdingsGainWide
	}
	c.name = max(10, width-used)
	return c
}

// cells lays out asset, quantity, value, gain, share and goal, dropping the
// goal when it does not fit. Every cell but the asset is right-aligned.
func (c detailCols) cells(values ...string) []string {
	widths := []int{c.name, allocationDetailQtyWidth, allocationDetailValueWidth, c.gain, allocationDetailShareWidth, allocationDetailShareWidth}
	out := make([]string, 0, len(values))
	for i, value := range values {
		if i == 5 && !c.goal {
			continue
		}
		value = truncate(value, widths[i])
		if i == 0 {
			out = append(out, fit(value, widths[i]))
		} else {
			out = append(out, padLeft(value, widths[i]))
		}
	}
	return out
}

// gainText is the gain cell: R$ and % when wide, % alone when narrow, or a
// dash when nothing was invested.
func (c detailCols) gainText(tr *i18n.Translator, value, invested float64) (string, float64) {
	if invested == 0 {
		return "—", 0
	}
	gain := value - invested
	pct := formatPct(tr, 100*gain/invested)
	if !c.amount {
		return pct, gain
	}
	return gainCells(formatSigned(tr, gain), pct, c.gain), gain
}

func (s *allocationDetailScreen) renderTable(rows []allocationAssetRow, width, visible int) string {
	tr := s.ctx.tr
	c := detailColumns(width)
	lines := []string{faintStyle.Render(strings.Join(c.cells(
		"  "+tr.T(i18n.StocksColumnAsset),
		tr.T(i18n.StocksColumnQty),
		tr.T(i18n.AllocationColumnValue),
		tr.T(i18n.OverviewGain),
		tr.T(i18n.AllocationColumnNow),
		tr.T(i18n.AllocationColumnGoal),
	), " "))}
	end := min(len(rows), s.offset+visible)
	for i := s.offset; i < end; i++ {
		row := rows[i]
		gainText, gain := c.gainText(tr, row.value, row.invested)
		cells := c.cells(
			"  "+row.name,
			tr.FormatQuantity(row.quantity),
			"R$ "+tr.FormatNumber(row.value),
			gainText,
			tr.FormatNumber(row.share)+"%",
			tr.FormatNumber(row.targetShare)+"%",
		)
		if i == s.cursor {
			line := strings.Join(cells, " ")
			lines = append(lines, focusRow("›"+line[1:], width))
			continue
		}
		gainStyle := signedStyle(gain)
		if row.invested == 0 {
			gainStyle = faintStyle
		}
		lines = append(lines, lipgloss.NewStyle().Foreground(classColor(row.group)).Render("▌")+
			textStyle.Render(strings.Join(cells[:3], " ")[1:]+" ")+
			gainStyle.Render(cells[3])+
			textStyle.Render(" "+strings.Join(cells[4:], " ")))
	}
	for len(lines) < visible+1 {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

func (s *allocationDetailScreen) renderTotal(rows []allocationAssetRow, width int) string {
	tr := s.ctx.tr
	var total, invested float64
	for _, row := range rows {
		total += row.value
		invested += row.invested
	}
	c := detailColumns(width)
	gainText, gain := c.gainText(tr, total, invested)
	cells := c.cells(
		"  "+tr.T(i18n.AllocationTotal),
		"",
		"R$ "+tr.FormatNumber(total),
		gainText,
		tr.FormatNumber(100)+"%",
		tr.FormatNumber(100)+"%",
	)
	return faintStyle.Render(strings.Repeat("─", width)) + "\n" +
		strongStyle.Render(strings.Join(cells[:3], " ")+" ") +
		signedStyle(gain).Bold(true).Render(cells[3]) +
		strongStyle.Render(" "+strings.Join(cells[4:], " "))
}

// renderFocused spells out how the focused asset's value is reached, so it
// can be checked against a broker statement: quantity × price = value, what
// was invested and the return on it.
func (s *allocationDetailScreen) renderFocused(row allocationAssetRow) string {
	tr := s.ctx.tr
	math := fmt.Sprintf("%s × R$ %s = R$ %s", tr.FormatQuantity(row.quantity), tr.FormatNumber(row.price), tr.FormatNumber(row.value))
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
