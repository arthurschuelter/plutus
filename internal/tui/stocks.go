package tui

import (
	"fmt"
	"strings"

	"github.com/arthurschuelter/plutus/internal/api/cache"
	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	nameWidth      = 24
	classWidth     = 5
	qtyWidth       = 6
	avgPriceWidth  = 12
	priceWidth     = 12
	variationWidth = 26
	tableWidth     = nameWidth + classWidth + qtyWidth + avgPriceWidth + priceWidth + variationWidth + 2*6
)

var stockColumnWidths = []int{nameWidth, classWidth, qtyWidth, avgPriceWidth, priceWidth, variationWidth}

type stocksScreen struct {
	ctx   *appContext
	table table.Model
	keys  bindings
}

func newStocksScreen(ctx *appContext) *stocksScreen {
	return &stocksScreen{
		ctx:   ctx,
		table: buildStocksTable(ctx),
		keys:  newBindings(ctx.tr),
	}
}

func (s *stocksScreen) Init() tea.Cmd { return nil }

func (s *stocksScreen) Update(msg tea.Msg) (screenModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.table.SetWidth(tableWidth)
		s.table.SetHeight(max(2, msg.Height-7))
		return s, nil
	case assetsMsg, symbolsMsg, assetUpdatedMsg:
		s.refreshRows()
		return s, nil
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, s.keys.Quit):
			return s, tea.Quit
		case key.Matches(msg, s.keys.Back):
			return s, navigateTo(screenMainMenu)
		case key.Matches(msg, s.keys.Reload):
			return s, requestReload()
		case key.Matches(msg, s.keys.Edit):
			rows := stockRows(s.ctx)
			if len(rows) == 0 {
				return s, nil
			}
			cursor := clamp(s.table.Cursor(), 0, len(rows)-1)
			if rows[cursor].hasAsset {
				return s, navigateToAsset(screenEditAsset, rows[cursor].asset)
			}
			return s, nil
		}
	}

	var cmd tea.Cmd
	s.table, cmd = s.table.Update(msg)
	return s, cmd
}

func (s *stocksScreen) refreshRows() {
	rows := stockTableRows(s.ctx)
	s.table.SetRows(rows)
	if len(rows) > 0 && (s.table.Cursor() < 0 || s.table.Cursor() >= len(rows)) {
		s.table.SetCursor(0)
	}
}

func (s *stocksScreen) View() string {
	var b strings.Builder
	b.WriteString(headerStocks(s.ctx.tr))

	rows := stockRows(s.ctx)
	if s.ctx.loading {
		b.WriteString(s.ctx.tr.T(i18n.StocksLoading))
		b.WriteString("\n")
	} else if s.ctx.err != nil {
		b.WriteString(errorStyle.Render(s.ctx.err.Error()))
		b.WriteString("\n")
	} else if len(rows) == 0 {
		b.WriteString(s.ctx.tr.T(i18n.StocksEmpty))
		b.WriteString("\n")
	} else {
		b.WriteString(s.renderTable(rows))
		b.WriteString("\n")
		b.WriteString(separatorStyle.Render(strings.Repeat("─", tableWidth)))
		b.WriteString("\n")
		b.WriteString(s.renderTotalRow())
		b.WriteString("\n")
	}

	return b.String()
}

func (s *stocksScreen) ShortHelp() []key.Binding {
	return []key.Binding{s.keys.Up, s.keys.Down, s.keys.Edit, s.keys.Back, s.keys.Reload, s.keys.Quit}
}

func (s *stocksScreen) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{s.keys.Up, s.keys.Down, s.keys.Edit},
		{s.keys.Back, s.keys.Reload, s.keys.Quit},
	}
}

func stockColumns(tr *i18n.Translator) []table.Column {
	return []table.Column{
		{Title: tr.T(i18n.StocksColumnAsset), Width: nameWidth},
		{Title: tr.T(i18n.StocksColumnClass), Width: classWidth},
		{Title: tr.T(i18n.StocksColumnQty), Width: qtyWidth},
		{Title: tr.T(i18n.StocksColumnAvgPrice), Width: avgPriceWidth},
		{Title: tr.T(i18n.StocksColumnPrice), Width: priceWidth},
		{Title: tr.T(i18n.StocksColumnVariation), Width: variationWidth},
	}
}

type stockRow struct {
	name     string
	asset    Asset
	hasAsset bool
	price    float64
	hasPrice bool
}

func stockRows(ctx *appContext) []stockRow {
	quotes := make(map[string]cache.Symbol, len(ctx.symbols))
	for _, symbol := range ctx.symbols {
		quotes[strings.ToUpper(symbol.Name)] = symbol
	}

	rows := make([]stockRow, 0, len(ctx.assets))
	for _, asset := range ctx.assets {
		rows = append(rows, AssetToRow(asset, quotes))
	}
	return rows
}

func AssetToRow(asset Asset, quotes map[string]cache.Symbol) stockRow {
	stockRow := stockRow{
		name:     truncate(asset.Name(), nameWidth),
		asset:    asset,
		hasAsset: true,
		price:    0,
		hasPrice: false,
	}

	symbol := strings.ToUpper(strings.TrimSpace(asset.Symbol))
	if symbol != "" {
		if quote, ok := quotes[symbol]; ok {
			stockRow.price = quote.Price
			stockRow.hasPrice = true
		}
	}
	if !stockRow.hasPrice && asset.AverageCost != 0 {
		stockRow.price = asset.AverageCost
		stockRow.hasPrice = true
	}

	return stockRow
}

func buildStocksTable(ctx *appContext) table.Model {
	styles := table.DefaultStyles()
	styles.Header = headerStyle.Padding(0, 1)
	styles.Cell = lipgloss.NewStyle().Padding(0, 1)
	styles.Selected = lipgloss.NewStyle().Background(lipgloss.Color("237")).Bold(true)

	return table.New(
		table.WithColumns(stockColumns(ctx.tr)),
		table.WithRows(stockTableRows(ctx)),
		table.WithFocused(true),
		table.WithWidth(tableWidth),
		table.WithHeight(max(2, ctx.height-7)),
		table.WithStyles(styles),
	)
}

func stockTableRows(ctx *appContext) []table.Row {
	rows := stockRows(ctx)
	result := make([]table.Row, 0, len(rows))
	for _, row := range rows {
		result = append(result, formatStockRow(row, ctx.tr))
	}
	return result
}

func formatStockRow(row stockRow, tr *i18n.Translator) table.Row {
	if !row.hasAsset || row.asset.Quantity == 0 {
		price := "-"
		if row.hasPrice {
			price = tr.FormatNumber(row.price)
		}
		return table.Row{row.name, "-", "-", "-", price, "-"}
	}

	asset := row.asset
	averageCost := asset.TotalCost / float64(asset.Quantity)
	price := "-"
	variationText := "-"
	if row.hasPrice {
		price = tr.FormatNumber(row.price)
		variation := row.price*float64(asset.Quantity) - asset.TotalCost
		pct := 0.0
		if averageCost != 0 {
			pct = 100 * row.price / averageCost
		}
		variationText = fmt.Sprintf("R$ %s (%s%%)", tr.FormatNumber(variation), tr.FormatNumber(pct))
	}

	class := translateClass(asset.Class)
	return table.Row{
		row.name,
		class,
		fmt.Sprintf("%d", asset.Quantity),
		tr.FormatNumber(averageCost),
		price,
		variationText,
	}
}

func headerStocks(tr *i18n.Translator) string {
	var h strings.Builder
	h.WriteString(titleStyle.Render(appName))
	h.WriteString("\n")
	h.WriteString(subtitleStyle.Render(tr.T(i18n.StocksSubtitle)))
	h.WriteString("\n\n")
	return h.String()
}

func (s *stocksScreen) renderTable(rows []stockRow) string {
	columns := stockColumns(s.ctx.tr)
	header := make([]string, len(columns))
	for i, col := range columns {
		inner := lipgloss.NewStyle().Width(col.Width).MaxWidth(col.Width).Inline(true).Render(col.Title)
		header[i] = headerStyle.Padding(0, 1).Render(inner)
	}

	cursor := s.table.Cursor()
	visible := s.table.Height()
	if visible < 1 {
		visible = len(rows)
	}
	start := 0
	if cursor >= visible {
		start = cursor - visible + 1
	}
	end := min(len(rows), start+visible)

	lines := make([]string, 0, 1+end-start)
	lines = append(lines, lipgloss.JoinHorizontal(lipgloss.Top, header...))
	for i := start; i < end; i++ {
		lines = append(lines, s.renderTableRow(rows[i], i == cursor))
	}
	return lipgloss.NewStyle().Height(visible + 1).Render(strings.Join(lines, "\n"))
}

func (s *stocksScreen) renderTableRow(row stockRow, selected bool) string {
	values := formatStockRow(row, s.ctx.tr)
	colored := row.hasAsset && row.asset.Quantity > 0 && row.hasPrice
	positive := true
	if colored && row.hasPrice {
		variation := row.price*float64(row.asset.Quantity) - row.asset.TotalCost
		positive = variation >= 0
	}

	cells := make([]string, len(values))
	for i, value := range values {
		inner := lipgloss.NewStyle().Width(stockColumnWidths[i]).MaxWidth(stockColumnWidths[i]).Inline(true).Render(value)
		style := lipgloss.NewStyle()
		isVariation := i == len(values)-1
		switch {
		case selected && isVariation && colored && positive:
			style = selectedPositiveStyle
		case selected && isVariation && colored:
			style = selectedNegativeStyle
		case selected:
			style = selectedStyle
		case isVariation && colored && positive:
			style = positiveStyle
		case isVariation && colored:
			style = negativeStyle
		}
		cells[i] = style.Padding(0, 1).Render(inner)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, cells...)
}

func (s *stocksScreen) renderTotalRow() string {
	tr := s.ctx.tr
	var (
		totalCost  float64
		totalValue float64
		matched    bool
	)
	for _, row := range stockRows(s.ctx) {
		if !row.hasAsset || row.asset.Quantity == 0 {
			continue
		}
		matched = true
		totalCost += row.asset.TotalCost
		if row.hasPrice {
			totalValue += row.price * float64(row.asset.Quantity)
		} else {
			totalValue += row.asset.TotalCost
		}
	}

	values := []string{tr.T(i18n.StocksTotal), "-", "-", "-", "-", "-"}
	variationStyle := totalStyle
	if matched {
		totalPrice := totalValue
		variation := totalValue - totalCost
		pct := 0.0
		if totalCost != 0 {
			pct = 100 * totalValue / totalCost
		}
		values[4] = tr.FormatNumber(totalPrice)
		values[5] = fmt.Sprintf("R$ %s (%s%%)", tr.FormatNumber(variation), tr.FormatNumber(pct))
		variationStyle = totalStyle.Inherit(positiveStyle)
		if variation < 0 {
			variationStyle = totalStyle.Inherit(negativeStyle)
		}
	}

	cells := make([]string, len(values))
	for i, value := range values {
		inner := lipgloss.NewStyle().Width(stockColumnWidths[i]).MaxWidth(stockColumnWidths[i]).Inline(true).Render(value)
		style := totalStyle
		if i == len(values)-1 {
			style = variationStyle
		}
		cells[i] = style.Padding(0, 1).Render(inner)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, cells...)
}
