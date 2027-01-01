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

// Holdings table columns. Asset, class, quantity, total and % gain always
// show; the unit price, the R$ gain and the average price join in that
// order while the asset name keeps holdingsNameRoom cells.
const (
	holdingsClassWidth   = 8 // fits "ETF·INT"
	holdingsQtyWidth     = 6
	holdingsPriceWidth   = 11
	holdingsGainWide     = 22
	holdingsGainNarrow   = 9
	holdingsGainPctWidth = 8 // "+123,45%"; the R$ gain fills the rest
	holdingsMinNameWidth = 10
	holdingsNameRoom     = 14
	holdingsChromeLines  = 3 // header, separator, total
)

type stocksScreen struct {
	ctx    *appContext
	keys   bindings
	add    key.Binding
	cursor int
	offset int
	sort   holdingsSort
}

func newStocksScreen(ctx *appContext) *stocksScreen {
	return &stocksScreen{
		ctx:  ctx,
		keys: newBindings(ctx.tr),
		add:  key.NewBinding(key.WithKeys("a"), key.WithHelp("a", ctx.tr.T(i18n.KeysAdd))),
	}
}

func (s *stocksScreen) Init() tea.Cmd { return nil }

func (s *stocksScreen) Title() string {
	tr := s.ctx.tr
	title := tr.T(i18n.StocksSubtitle)
	if n := len(s.ctx.assets); n > 0 {
		title += fmt.Sprintf(" (%d)", n)
	}
	return title + " · " + fmt.Sprintf(tr.T(i18n.HoldingsSortedBy), tr.T(s.sort.label()))
}

func (s *stocksScreen) Update(msg tea.Msg) (screenModel, tea.Cmd) {
	switch msg := msg.(type) {
	case assetsMsg, symbolsMsg, assetUpdatedMsg, assetAddedMsg:
		s.cursor = clamp(s.cursor, 0, max(0, len(s.ctx.assets)-1))
		return s, nil
	case tea.KeyMsg:
		rows := sortStockRows(stockRows(s.ctx), s.sort)
		switch {
		case key.Matches(msg, s.keys.Quit):
			return s, tea.Quit
		case key.Matches(msg, s.keys.Back):
			return s, navigateTo(screenMainMenu)
		case key.Matches(msg, s.keys.Reload):
			return s, requestReload()
		case key.Matches(msg, s.add):
			return s, navigateTo(screenAddAsset)
		case key.Matches(msg, s.sortKey()):
			s.sort = s.sort.next()
			s.cursor, s.offset = 0, 0
		case key.Matches(msg, s.keys.Up):
			if s.cursor > 0 {
				s.cursor--
			}
		case key.Matches(msg, s.keys.Down):
			if s.cursor < len(rows)-1 {
				s.cursor++
			}
		case key.Matches(msg, s.keys.Edit):
			if len(rows) == 0 {
				return s, nil
			}
			row := rows[clamp(s.cursor, 0, len(rows)-1)]
			if row.hasAsset {
				return s, navigateToAsset(screenEditAsset, row.asset)
			}
		}
	}
	return s, nil
}

func (s *stocksScreen) View() string {
	if line, ok := statusLine(s.ctx); ok {
		return line
	}
	rows := sortStockRows(stockRows(s.ctx), s.sort)
	if len(rows) == 0 {
		return mutedStyle.Render(s.ctx.tr.T(i18n.StocksEmpty))
	}

	l := frameLayout(s.ctx)
	cols := holdingsColumns(l.mainInner)
	visible := max(1, l.mainInnerLines-holdingsChromeLines)
	s.cursor = clamp(s.cursor, 0, len(rows)-1)
	switch {
	case s.cursor < s.offset:
		s.offset = s.cursor
	case s.cursor >= s.offset+visible:
		s.offset = s.cursor - visible + 1
	}
	s.offset = clamp(s.offset, 0, max(0, len(rows)-visible))

	lines := []string{cols.header(s.ctx.tr)}
	end := min(len(rows), s.offset+visible)
	for i := s.offset; i < end; i++ {
		lines = append(lines, cols.row(rows[i], s.ctx.tr, i == s.cursor))
	}
	for len(lines) < visible+1 {
		lines = append(lines, "")
	}
	lines = append(lines, faintStyle.Render(strings.Repeat("─", l.mainInner)), cols.total(rows, s.ctx.tr, l.mainInner))
	return strings.Join(lines, "\n")
}

func (s *stocksScreen) ShortHelp() []key.Binding {
	return []key.Binding{s.keys.Up, s.keys.Down, s.keys.Edit, s.add, s.sortKey(), s.keys.Back, s.keys.Reload, s.keys.Quit}
}

func (s *stocksScreen) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{s.keys.Up, s.keys.Down, s.keys.Edit, s.add, s.sortKey()},
		{s.keys.Back, s.keys.Reload, s.keys.Quit},
	}
}

type stockRow struct {
	name     string
	asset    Asset
	hasAsset bool
	price    float64
	hasPrice bool
	live     bool // price comes from a quote, not the average cost
}

func stockRows(ctx *appContext) []stockRow {
	quotes := quoteIndex(ctx.symbols)
	rows := make([]stockRow, 0, len(ctx.assets))
	for _, asset := range ctx.assets {
		rows = append(rows, AssetToRow(asset, quotes))
	}
	return rows
}

func AssetToRow(asset Asset, quotes map[string]cache.Symbol) stockRow {
	row := stockRow{
		name:     asset.Name(),
		asset:    asset,
		hasAsset: true,
	}

	symbol := strings.ToUpper(strings.TrimSpace(asset.Symbol))
	if symbol != "" {
		if quote, ok := quotes[symbol]; ok {
			row.price = quote.Price
			row.hasPrice = true
			row.live = true
		}
	}
	if !row.hasPrice && asset.AverageCost != 0 {
		row.price = asset.AverageCost
		row.hasPrice = true
	}
	return row
}

// gain returns the position's gain in R$ and as a return on cost.
func (r stockRow) gain() (float64, float64, bool) {
	if !r.hasAsset || r.asset.Quantity == 0 || !r.hasPrice {
		return 0, 0, false
	}
	gain := r.value() - r.asset.TotalCost
	pct := 0.0
	if r.asset.TotalCost != 0 {
		pct = 100 * gain / r.asset.TotalCost
	}
	return gain, pct, true
}

// value is the position's worth at the row's price.
func (r stockRow) value() float64 { return r.price * r.asset.Quantity }

// holdingsCols sizes the table for the panel. Narrow panels drop the unit
// price, the R$ gain and the average price (all still on the edit screen)
// so the asset name keeps room.
type holdingsCols struct {
	name, gain         int
	price, amount, avg bool // unit price, R$ gain, average price
}

func holdingsColumns(width int) holdingsCols {
	c := holdingsCols{gain: holdingsGainNarrow}
	used := holdingsClassWidth + holdingsQtyWidth + holdingsPriceWidth + c.gain + 4
	fits := func(extra int) bool {
		if width-used-extra < holdingsNameRoom {
			return false
		}
		used += extra
		return true
	}
	c.price = fits(holdingsPriceWidth + 1)
	if c.amount = fits(holdingsGainWide - holdingsGainNarrow); c.amount {
		c.gain = holdingsGainWide
	}
	c.avg = fits(holdingsPriceWidth + 1)
	c.name = max(holdingsMinNameWidth, width-used)
	return c
}

// join takes the cells in full order (name, class, qty, avg, price, total,
// gain) and drops the ones that do not fit.
func (c holdingsCols) join(sep string, cells ...string) string {
	shown := make([]string, 0, len(cells))
	for i, cell := range cells {
		if (i == 3 && !c.avg) || (i == 4 && !c.price) {
			continue
		}
		shown = append(shown, cell)
	}
	return strings.Join(shown, sep)
}

func (c holdingsCols) header(tr *i18n.Translator) string {
	h := func(k i18n.Key, w int, right bool) string {
		text := truncate(tr.T(k), w)
		if right {
			return padLeft(text, w)
		}
		return fit(text, w)
	}
	return faintStyle.Render(c.join(" ",
		h(i18n.StocksColumnAsset, c.name, false),
		h(i18n.StocksColumnClass, holdingsClassWidth, false),
		h(i18n.StocksColumnQty, holdingsQtyWidth, true),
		h(i18n.StocksColumnAvgPrice, holdingsPriceWidth, true),
		h(i18n.StocksColumnPrice, holdingsPriceWidth, true),
		h(i18n.StocksColumnTotal, holdingsPriceWidth, true),
		h(i18n.OverviewGain, c.gain, true),
	))
}

func (c holdingsCols) row(row stockRow, tr *i18n.Translator, selected bool) string {
	base := textStyle
	if selected {
		base = base.Background(colorRowFocus)
	}
	cell := func(style lipgloss.Style, text string, w int, right bool) string {
		text = truncate(text, w)
		if right {
			text = padLeft(text, w)
		} else {
			text = fit(text, w)
		}
		return style.Inherit(base).Render(text)
	}
	sep := base.Render(" ")

	name := "  " + row.name
	nameStyle := base
	if selected {
		name = "› " + row.name
		nameStyle = accentStyle
	}

	qty, avg, price, total, gainText := "—", "—", "—", "—", "—"
	priceStyle := textStyle
	gainStyle := faintStyle
	if row.hasAsset && row.asset.Quantity > 0 {
		qty = tr.FormatQuantity(row.asset.Quantity)
		avg = tr.FormatNumber(row.asset.TotalCost / row.asset.Quantity)
	}
	if row.hasPrice {
		price = tr.FormatNumber(row.price)
		if row.asset.Quantity > 0 {
			total = tr.FormatNumber(row.value())
		}
		if !row.live {
			priceStyle = mutedStyle
		}
	}
	if gain, pct, ok := row.gain(); ok {
		gainStyle = signedStyle(gain)
		gainText = formatPct(tr, pct)
		if c.amount {
			gainText = gainCells(formatSigned(tr, gain), gainText, c.gain)
		}
	}

	return c.join(sep,
		cell(nameStyle, name, c.name, false),
		cell(mutedStyle, classBadge(row.asset.Class, row.asset.Exposure), holdingsClassWidth, false),
		cell(textStyle, qty, holdingsQtyWidth, true),
		cell(mutedStyle, avg, holdingsPriceWidth, true),
		cell(priceStyle, price, holdingsPriceWidth, true),
		cell(textStyle, total, holdingsPriceWidth, true),
		cell(gainStyle, gainText, c.gain, true),
	)
}

func (c holdingsCols) total(rows []stockRow, tr *i18n.Translator, width int) string {
	var cost, value float64
	for _, row := range rows {
		if !row.hasAsset || row.asset.Quantity == 0 {
			continue
		}
		cost += row.asset.TotalCost
		if row.hasPrice {
			value += row.price * row.asset.Quantity
		} else {
			value += row.asset.TotalCost
		}
	}
	gain := value - cost
	pct := 0.0
	if cost != 0 {
		pct = 100 * gain / cost
	}
	gainText := formatPct(tr, pct)
	if c.amount {
		gainText = gainCells(formatSigned(tr, gain), gainText, c.gain)
	}
	// The portfolio value sits beside its label, not under the unit price
	// column, so it never reads as a sum of prices.
	left := fit("  "+tr.T(i18n.StocksTotal)+"  R$ "+tr.FormatNumber(value), width-c.gain-1)
	return strongStyle.Render(left) + " " +
		signedStyle(gain).Bold(true).Render(padLeft(gainText, c.gain))
}

// gainCells lays out the wide gain column as two right-aligned sub-columns,
// R$ then %, so both line up from row to row and with the total.
func gainCells(amount, pct string, width int) string {
	return padLeft(amount, width-holdingsGainPctWidth-1) + " " + padLeft(pct, holdingsGainPctWidth)
}
