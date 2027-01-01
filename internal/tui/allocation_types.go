package tui

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/arthurschuelter/plutus/internal/api/cache"
	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/arthurschuelter/plutus/internal/portfolio"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// assetType is a kind of asset you buy (an ETF, a stock, a CDB...), as
// opposed to the allocation group its money counts toward. The Allocation
// screen's By type mode compares holdings by type.
type assetType struct {
	key     i18n.Key
	classes []AssetClass
}

var assetTypes = []assetType{
	{i18n.AssetTypeETFs, []AssetClass{ClassETF}},
	{i18n.AssetTypeStocks, []AssetClass{ClassStock}},
	{i18n.AssetTypeFIIs, []AssetClass{ClassFII}},
	{i18n.AssetTypeFixedIncome, []AssetClass{ClassFix, ClassCDB, ClassLCA, ClassLCI}},
	{i18n.AssetTypeTreasure, []AssetClass{ClassTreasure}},
	{i18n.AssetTypeBDRs, []AssetClass{ClassGlobal}},
	{i18n.AssetTypeCrypto, []AssetClass{ClassCrypto}},
}

// typeForAsset returns the index in assetTypes of the asset's type, or
// len(assetTypes) ("Other") for a class no type lists.
func typeForAsset(asset Asset) int {
	class := normalizeClass(asset.Class)
	for i, t := range assetTypes {
		for _, candidate := range t.classes {
			if class == candidate {
				return i
			}
		}
	}
	return len(assetTypes)
}

func assetTypeName(tr *i18n.Translator, kind int) string {
	if kind >= 0 && kind < len(assetTypes) {
		return tr.T(assetTypes[kind].key)
	}
	return tr.T(i18n.AllocationGroupOther)
}

// groupIndex returns the index in allocationGroups of group, or
// len(allocationGroups) ("Other") when it is not one of them.
func groupIndex(group portfolio.AllocationGroup) int {
	for i, g := range allocationGroups {
		if g.targetKey == group {
			return i
		}
	}
	return len(allocationGroups)
}

// typeSegment is the part of a type's value that counts toward one
// allocation group; it is drawn in that group's banknote ink.
type typeSegment struct {
	group int
	value float64
}

type typeRow struct {
	kind     int
	name     string
	value    float64
	cost     float64
	share    float64
	count    int
	segments []typeSegment // biggest first
}

func (r typeRow) returnPct() float64 {
	if r.cost == 0 {
		return 0
	}
	return 100 * (r.value - r.cost) / r.cost
}

// typeRows sums held assets by type, valued exactly as the group view values
// them, largest type first. Types with nothing held are left out.
func typeRows(assets []Asset, symbols []cache.Symbol, tr *i18n.Translator) []typeRow {
	quotes := quoteIndex(symbols)
	rows := make([]typeRow, len(assetTypes)+1)
	byGroup := make([]map[int]float64, len(rows))
	for i := range rows {
		rows[i] = typeRow{kind: i, name: assetTypeName(tr, i)}
		byGroup[i] = map[int]float64{}
	}
	var total float64
	for _, asset := range assets {
		if asset.Quantity == 0 {
			continue
		}
		kind := typeForAsset(asset)
		value := portfolioAssetValue(asset, quotes)
		rows[kind].value += value
		rows[kind].cost += asset.TotalCost
		rows[kind].count++
		byGroup[kind][groupForAsset(asset)] += value
		total += value
	}

	held := make([]typeRow, 0, len(rows))
	for i, row := range rows {
		if row.count == 0 {
			continue
		}
		if total != 0 {
			row.share = 100 * row.value / total
		}
		for group, value := range byGroup[i] {
			row.segments = append(row.segments, typeSegment{group: group, value: value})
		}
		sort.Slice(row.segments, func(a, b int) bool {
			if row.segments[a].value != row.segments[b].value {
				return row.segments[a].value > row.segments[b].value
			}
			return row.segments[a].group < row.segments[b].group
		})
		held = append(held, row)
	}
	sort.SliceStable(held, func(a, b int) bool { return held[a].value > held[b].value })
	return held
}

// typeNumsWidth is the value, share, asset count and return columns.
const typeNumsWidth = 14 + 7 + 8 + 11

// toggle is the key that switches modes; its help names the mode it opens.
func (s *allocationScreen) toggle() key.Binding {
	next := i18n.KeysByType
	if s.byType {
		next = i18n.KeysByGroup
	}
	return key.NewBinding(key.WithKeys("t"), key.WithHelp("t", s.ctx.tr.T(next)))
}

func (s *allocationScreen) updateByType(keyMsg tea.KeyMsg) tea.Cmd {
	rows := typeRows(s.ctx.assets, s.ctx.symbols, s.ctx.tr)
	if len(rows) > 0 {
		s.typeCursor = clamp(s.typeCursor, 0, len(rows)-1)
	}
	switch {
	case key.Matches(keyMsg, s.keys.Quit):
		return tea.Quit
	case key.Matches(keyMsg, s.toggle()):
		s.byType = false
	case key.Matches(keyMsg, s.keys.Up):
		if s.typeCursor > 0 {
			s.typeCursor--
		}
	case key.Matches(keyMsg, s.keys.Down):
		if s.typeCursor < len(rows)-1 {
			s.typeCursor++
		}
	case key.Matches(keyMsg, s.keys.Select):
		if len(rows) > 0 {
			return navigateToType(screenAllocationDetail, rows[s.typeCursor].kind)
		}
	case key.Matches(keyMsg, s.keys.Back):
		return navigateTo(screenMainMenu)
	case key.Matches(keyMsg, s.keys.Reload):
		return requestReload()
	}
	return nil
}

// modeLine names both modes and marks the active one, so the view is never
// ambiguous.
func modeLine(tr *i18n.Translator, byType bool) string {
	group, kind := tr.T(i18n.AllocationModeGroup), tr.T(i18n.AllocationModeType)
	if byType {
		return mutedStyle.Render("  "+group+"  ") + "  " + accentStyle.Render("‹ "+kind+" ›")
	}
	return accentStyle.Render("‹ "+group+" ›") + "  " + mutedStyle.Render("  "+kind+"  ")
}

func (s *allocationScreen) viewByType(l layout) string {
	tr := s.ctx.tr
	rows := typeRows(s.ctx.assets, s.ctx.symbols, tr)
	if len(rows) == 0 {
		return modeLine(tr, true) + "\n" + mutedStyle.Render(tr.T(i18n.AllocationEmpty))
	}
	cursor := clamp(s.typeCursor, 0, len(rows)-1)
	barWidth := typeBarWidth(l.mainInner)

	lines := []string{modeLine(tr, true), mutedStyle.Render(fit("", allocationNameWidth+barWidth+2) +
		padLeft(tr.T(i18n.AllocationColumnAmount), 14) + padLeft(tr.T(i18n.AllocationColumnNow), 7) +
		padLeft(tr.T(i18n.AllocationColumnAssets), 8) + padLeft(tr.T(i18n.AllocationColumnReturn), 11))}
	bars := renderTypeBars(rows, barWidth, cursor, tr)
	if l.mainInnerLines-len(bars)-7 > len(bars) {
		bars = spreadRows(bars)
	}
	lines = append(lines, bars...)
	lines = append(lines, "", faintStyle.Render(strings.Repeat("─", l.mainInner)), typeFocusLine(rows[cursor], tr))
	return pinBottom(lines, l.mainInnerLines)
}

func typeBarWidth(width int) int {
	return clamp(width-allocationNameWidth-typeNumsWidth-2, allocationMinBar, allocationMaxBar)
}

// renderTypeBars draws one bar per type, split into the banknote inks of the
// groups its money counts toward, biggest segment first.
func renderTypeBars(rows []typeRow, barWidth, cursor int, tr *i18n.Translator) []string {
	top := 10.0
	for _, row := range rows {
		top = math.Max(top, row.share)
	}
	scale := math.Min(100, math.Ceil(top/10)*10)

	lines := make([]string, 0, len(rows))
	for i, row := range rows {
		name, nameStyle := "  "+row.name, textStyle
		if i == cursor {
			name, nameStyle = "› "+row.name, accentStyle.Background(colorRowFocus)
		}
		label := nameStyle.Render(fit(truncate(name, allocationNameWidth), allocationNameWidth))
		nums := textStyle.Render(padLeft("R$ "+tr.FormatNumber(row.value), 14)+
			padLeft(fmt.Sprintf("%.0f%%", row.share), 7)+padLeft(fmt.Sprint(row.count), 8)) +
			signedStyle(row.returnPct()).Render(padLeft(formatPct(tr, row.returnPct()), 11))
		lines = append(lines, label+" "+typeBar(row, barWidth, scale)+" "+nums)
	}
	return lines
}

func typeBar(row typeRow, width int, scale float64) string {
	var b strings.Builder
	used, acc := 0, 0.0
	for _, seg := range row.segments {
		if row.value == 0 {
			break
		}
		acc += seg.value
		// The segment ends where its running share of the portfolio does.
		share := row.share * acc / row.value
		end := clamp(int(math.Round(float64(width)*share/scale)), used, width)
		b.WriteString(lipgloss.NewStyle().Foreground(classColor(seg.group)).Render(strings.Repeat("█", end-used)))
		used = end
	}
	b.WriteString(lipgloss.NewStyle().Foreground(colorTrack).Render(strings.Repeat(trackGlyph, width-used)))
	return b.String()
}

// typeFocusLine describes the focused type: the amount per group, in each
// group's ink, when it spans several (as ETFs do), otherwise its value and
// asset count.
func typeFocusLine(row typeRow, tr *i18n.Translator) string {
	if len(row.segments) > 1 {
		parts := make([]string, 0, len(row.segments))
		for _, seg := range row.segments {
			parts = append(parts, lipgloss.NewStyle().Foreground(classColor(seg.group)).
				Render(allocationGroupName(tr, seg.group)+" R$ "+tr.FormatNumber(seg.value)))
		}
		return strongStyle.Render(row.name) + mutedStyle.Render(" → ") + strings.Join(parts, mutedStyle.Render(" · "))
	}
	ink := lipgloss.NewStyle().Foreground(classColor(row.segments[0].group)).Bold(true)
	return ink.Render(row.name) + mutedStyle.Render("  R$ "+tr.FormatNumber(row.value)+" · "+fmt.Sprintf(tr.T(i18n.AllocationAssetCount), row.count))
}
