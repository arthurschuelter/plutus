package tui

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/arthurschuelter/plutus/internal/api/cache"
	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// concentrationLimit is the share of the portfolio above which a single
// holding is flagged in By asset.
const concentrationLimit = 10.0

// By asset columns: value, share with its ▼ marker, gain and return. The
// return column is dropped, and the bar may shrink below the usual minimum,
// when the panel is too narrow for all of them.
const (
	assetValueWidth  = 14
	assetShareWidth  = 5
	assetMarkerWidth = 2
	assetGainWidth   = 13
	assetReturnWidth = 11
	assetNarrowBar   = 3
)

// assetColumns decides the bar width and whether the return column fits.
func assetColumns(width int) (barWidth int, showReturn bool) {
	fixed := allocationNameWidth + 2 + assetValueWidth + assetShareWidth + assetMarkerWidth + assetGainWidth
	if width-fixed-assetReturnWidth >= allocationMinBar {
		return clamp(width-fixed-assetReturnWidth, allocationMinBar, allocationMaxBar), true
	}
	return max(assetNarrowBar, width-fixed), false
}

// assetChromeLines are the By asset lines that are not rows: mode line,
// header, blank, rule and summary.
const assetChromeLines = 5

type assetSort int

const (
	sortByShare assetSort = iota
	sortByGain
)

// assetRow is one holding in By asset, with the group it counts toward for
// its ink.
type assetRow struct {
	asset Asset
	name  string
	group int
	value float64
	cost  float64
	share float64
}

func (r assetRow) gain() float64 { return r.value - r.cost }

func (r assetRow) returnPct() float64 {
	if r.cost == 0 {
		return 0
	}
	return 100 * r.gain() / r.cost
}

// assetRows lists every held asset, valued like the other Allocation modes,
// largest share first or largest gain in R$ first.
func assetRows(assets []Asset, symbols []cache.Symbol, by assetSort) []assetRow {
	quotes := quoteIndex(symbols)
	rows := make([]assetRow, 0, len(assets))
	var total float64
	for _, asset := range assets {
		if asset.Quantity == 0 {
			continue
		}
		value := portfolioAssetValue(asset, quotes)
		total += value
		rows = append(rows, assetRow{
			asset: asset,
			name:  asset.Name(),
			group: groupForAsset(asset),
			value: value,
			cost:  asset.TotalCost,
		})
	}
	for i := range rows {
		if total > 0 {
			rows[i].share = 100 * rows[i].value / total
		}
	}
	key := func(r assetRow) float64 { return r.value }
	if by == sortByGain {
		key = assetRow.gain
	}
	sort.SliceStable(rows, func(a, b int) bool {
		if key(rows[a]) != key(rows[b]) {
			return key(rows[a]) > key(rows[b])
		}
		return rows[a].name < rows[b].name
	})
	return rows
}

// sortKey switches the By asset sort; its help names the sort it opens.
func (s *allocationScreen) sortKey() key.Binding {
	next := i18n.KeysSortByGain
	if s.assetSort == sortByGain {
		next = i18n.KeysSortByShare
	}
	return key.NewBinding(key.WithKeys("s"), key.WithHelp("s", s.ctx.tr.T(next)))
}

func (s *allocationScreen) viewByAsset(l layout) string {
	tr := s.ctx.tr
	rows := assetRows(s.ctx.assets, s.ctx.symbols, s.assetSort)
	if len(rows) == 0 {
		return modeLine(tr, modeByAsset, l.mainInner) + "\n" + mutedStyle.Render(tr.T(i18n.AllocationEmpty))
	}
	cursor := clamp(s.assetCursor, 0, len(rows)-1)
	visible := max(1, l.mainInnerLines-assetChromeLines)
	switch {
	case cursor < s.assetOffset:
		s.assetOffset = cursor
	case cursor >= s.assetOffset+visible:
		s.assetOffset = cursor - visible + 1
	}
	s.assetOffset = clamp(s.assetOffset, 0, max(0, len(rows)-visible))

	barWidth, showReturn := assetColumns(l.mainInner)
	sorted := i18n.AllocationSortedByShare
	if s.assetSort == sortByGain {
		sorted = i18n.AllocationSortedByGain
	}
	header := fit("", allocationNameWidth+1) + fit(truncate(tr.T(sorted), barWidth), barWidth+1) +
		padLeft(tr.T(i18n.AllocationColumnAmount), assetValueWidth) +
		fit(padLeft(tr.T(i18n.AllocationColumnNow), assetShareWidth+1), assetShareWidth+assetMarkerWidth) +
		padLeft(tr.T(i18n.AllocationColumnGain), assetGainWidth)
	if showReturn {
		header += padLeft(tr.T(i18n.AllocationColumnReturn), assetReturnWidth)
	}
	lines := []string{modeLine(tr, modeByAsset, l.mainInner), mutedStyle.Render(header)}
	end := min(len(rows), s.assetOffset+visible)
	lines = append(lines, renderAssetRows(rows[s.assetOffset:end], rows, barWidth, cursor-s.assetOffset, s.assetSort, showReturn, tr)...)
	lines = append(lines, "", faintStyle.Render(strings.Repeat("─", l.mainInner)),
		ansi.Truncate(assetSummary(rows, cursor, s.assetSort, tr), l.mainInner, "…"))
	return pinBottom(lines, l.mainInnerLines)
}

// renderAssetRows draws the visible rows; all holds every row, so both bar
// scales cover the whole list, not just what is on screen.
func renderAssetRows(visible, all []assetRow, barWidth, cursor int, by assetSort, showReturn bool, tr *i18n.Translator) []string {
	var topShare, topGain float64
	for _, row := range all {
		topShare = math.Max(topShare, row.share)
		topGain = math.Max(topGain, math.Abs(row.gain()))
	}
	shareScale := barScale(topShare)

	lines := make([]string, 0, len(visible))
	for i, row := range visible {
		name, nameStyle := "  "+row.name, textStyle
		if i == cursor {
			name, nameStyle = "› "+row.name, accentStyle.Background(colorRowFocus)
		}
		bar := shareBar(row, barWidth, shareScale)
		if by == sortByGain {
			bar = gainBar(row.gain(), barWidth, topGain)
		}
		marker := "  "
		if row.share > concentrationLimit {
			marker = " ▼"
		}
		gain := padLeft(formatMoneySigned(tr, row.gain()), assetGainWidth)
		if showReturn {
			gain += padLeft(formatPct(tr, row.returnPct()), assetReturnWidth)
		}
		lines = append(lines, nameStyle.Render(fit(truncate(name, allocationNameWidth), allocationNameWidth))+" "+bar+" "+
			textStyle.Render(padLeft("R$ "+tr.FormatNumber(row.value), assetValueWidth)+
				padLeft(fmt.Sprintf("%.0f%%", row.share), assetShareWidth))+
			negativeStyle.Render(marker)+signedStyle(row.gain()).Render(gain))
	}
	return lines
}

// shareBar fills the asset's share in the ink of its group.
func shareBar(row assetRow, width int, scale float64) string {
	cells := clamp(int(math.Round(float64(width)*row.share/scale)), 0, width)
	return lipgloss.NewStyle().Foreground(classColor(row.group)).Render(strings.Repeat("█", cells)) +
		lipgloss.NewStyle().Foreground(colorTrack).Render(strings.Repeat(trackGlyph, width-cells))
}

// gainBar splits the bar at its middle: losses grow left in red, gains grow
// right in green, on one scale set by the largest absolute gain.
func gainBar(gain float64, width int, top float64) string {
	left := (width - 1) / 2
	right := width - 1 - left
	cells := 0
	if top > 0 {
		cells = int(math.Round(float64(right) * math.Abs(gain) / top))
	}
	track := lipgloss.NewStyle().Foreground(colorTrack)
	axis := faintStyle.Render("│")
	fill := signedStyle(gain)
	if gain < 0 {
		cells = min(cells, left)
		return track.Render(strings.Repeat(trackGlyph, left-cells)) + fill.Render(strings.Repeat("█", cells)) +
			axis + track.Render(strings.Repeat(trackGlyph, right))
	}
	cells = min(cells, right)
	return track.Render(strings.Repeat(trackGlyph, left)) + axis +
		fill.Render(strings.Repeat("█", cells)) + track.Render(strings.Repeat(trackGlyph, right-cells))
}

// assetSummary describes the focused asset, then the concentration count
// (share sort) or what the top gainers made of the total gain (gain sort).
func assetSummary(rows []assetRow, cursor int, by assetSort, tr *i18n.Translator) string {
	row := rows[cursor]
	name := lipgloss.NewStyle().Foreground(classColor(row.group)).Bold(true).Render(row.name)
	if by == sortByGain {
		line := name + "  " + signedStyle(row.gain()).Render(formatMoneySigned(tr, row.gain()))
		if top := topGainersLine(rows, tr); top != "" {
			line += mutedStyle.Render(" · " + top)
		}
		return line
	}

	over := 0
	for _, r := range rows {
		if r.share > concentrationLimit {
			over++
		}
	}
	count := tr.T(i18n.AllocationNoneOverLimit)
	switch {
	case over == 1:
		count = tr.T(i18n.AllocationOneOverLimit)
	case over > 1:
		count = fmt.Sprintf(tr.T(i18n.AllocationOverLimit), over)
	}
	return name + mutedStyle.Render(fmt.Sprintf("  R$ %s · %.0f%% · %s", tr.FormatNumber(row.value), row.share, count))
}

// topGainersLine says what share of the portfolio's net gain its (up to)
// three largest gains produced. It is empty when there is no net gain.
func topGainersLine(rows []assetRow, tr *i18n.Translator) string {
	var net, top float64
	gainers := 0
	for _, row := range rows {
		net += row.gain()
	}
	gains := make([]float64, 0, len(rows))
	for _, row := range rows {
		if row.gain() > 0 {
			gains = append(gains, row.gain())
		}
	}
	sort.Sort(sort.Reverse(sort.Float64Slice(gains)))
	for _, g := range gains[:min(3, len(gains))] {
		top += g
		gainers++
	}
	if net <= 0 || gainers == 0 {
		return ""
	}
	return fmt.Sprintf(tr.T(i18n.AllocationTopGainers), gainers, fmt.Sprintf("%.0f%%", 100*top/net))
}

// formatMoneySigned renders a gain or loss as "+R$ 1,500.00" or "-R$ 120.00".
func formatMoneySigned(tr *i18n.Translator, value float64) string {
	switch {
	case value > 0:
		return "+R$ " + tr.FormatNumber(value)
	case value < 0:
		return "-R$ " + tr.FormatNumber(-value)
	}
	return "R$ " + tr.FormatNumber(0)
}
