package tui

import (
	"cmp"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/charmbracelet/lipgloss"
)

const (
	trendDays        = 30
	trendSparkWide   = 16
	trendSparkNarrow = 10
	trendGap         = 2 // cells between the Overview numbers and the trend
)

// homeTrend is what the home Overview shows about the recent past, measured
// on snapshots only so it agrees with the Growth screen.
type homeTrend struct {
	month     growthSummary
	since     growthSummary
	sinceDate time.Time
	points    []historyPoint
	from, to  time.Time
}

// homeTrendOf needs at least two snapshots.
func homeTrendOf(points []historyPoint, now time.Time) (homeTrend, bool) {
	if len(points) < 2 {
		return homeTrend{}, false
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	start := today.AddDate(0, 0, -trendDays)
	end, prev := points[len(points)-1], points[len(points)-2]
	from := max(start.Unix(), points[0].date.Unix())
	return homeTrend{
		month:     growthBetween(baseAt(points, start), end),
		since:     growthBetween(prev, end),
		sinceDate: prev.date,
		points:    points,
		from:      time.Unix(from, 0).UTC(),
		to:        end.date,
	}, true
}

func (t homeTrend) spark(width int) string {
	values, _ := resample(t.points, t.from, t.to, width*2)
	return sparkline(values, width)
}

// trendLines renders the three right-hand lines of the Overview panel in at
// most room cells each: the wide labels when they fit, then the short ones,
// else nothing.
func trendLines(ctx *appContext, room int) []string {
	trend, ok := homeTrendOf(ctx.history, ctx.now())
	if !ok {
		return nil
	}
	tr := ctx.tr
	signed := func(v float64, pct string) string {
		text := fmt.Sprintf("%sR$ %s", arrow(v), tr.FormatNumber(math.Abs(v)))
		if pct != "" {
			text += " " + pct
		}
		return signedStyle(v).Render(text)
	}
	yesterday := trend.to.AddDate(0, 0, -1)
	sinceDate := trend.sinceDate.Format(tr.T(i18n.HomeDateLayout))

	sincePct := ""
	if trend.since.hasPct {
		sincePct = formatPct(tr, trend.since.growthPct)
	}
	wide := []string{
		accentStyle.Render(trend.spark(trendSparkWide)) + faintStyle.Render(" "+tr.T(i18n.HomeTrendDays)),
		signed(trend.month.assetGrowth, "") + mutedStyle.Render(" "+tr.T(i18n.HomeTrendLast30)),
		mutedStyle.Render(sinceLabel(tr, trend.sinceDate, yesterday, sinceDate, false)+" ") + signed(trend.since.assetGrowth, sincePct),
	}
	short := []string{
		accentStyle.Render(trend.spark(trendSparkNarrow)) + faintStyle.Render(" "+tr.T(i18n.HomeTrendDaysShort)),
		signed(trend.month.assetGrowth, "") + mutedStyle.Render(" "+tr.T(i18n.HomeTrendDaysShort)),
		mutedStyle.Render(sinceLabel(tr, trend.sinceDate, yesterday, sinceDate, true)+" ") + signed(trend.since.assetGrowth, ""),
	}
	for _, lines := range [][]string{wide, short} {
		if widest(lines) <= room {
			return lines
		}
	}
	return nil
}

// sinceLabel names the base of the since-previous change: yesterday, or the
// date of the previous snapshot when there was none yesterday.
func sinceLabel(tr *i18n.Translator, base, yesterday time.Time, date string, short bool) string {
	switch {
	case base.Equal(yesterday) && short:
		return tr.T(i18n.HomeOneDayShort)
	case base.Equal(yesterday):
		return tr.T(i18n.HomeSinceYesterday)
	case short:
		return date
	}
	return fmt.Sprintf(tr.T(i18n.HomeSinceDate), date)
}

func widest(lines []string) int {
	w := 0
	for _, line := range lines {
		w = max(w, lipgloss.Width(line))
	}
	return w
}

// besideRight places right-hand lines flush with the right edge of width,
// next to the left-hand ones, when both fit with a gap.
func besideRight(left, right []string, width int) []string {
	if len(right) == 0 {
		return left
	}
	out := make([]string, len(left))
	for i, line := range left {
		out[i] = line
		if i < len(right) {
			pad := width - lipgloss.Width(line) - lipgloss.Width(right[i])
			out[i] = line + strings.Repeat(" ", max(0, pad)) + right[i]
		}
	}
	return out
}

// moversLine names the best and worst holding by % gain, among holdings
// with a quantity and a price, as Holdings computes it. CDBs are left out.
// It is empty when fewer than two holdings qualify.
func moversLine(ctx *appContext) string {
	type mover struct {
		row stockRow
		pct float64
	}
	var movers []mover
	for _, row := range stockRows(ctx) {
		if normalizeClass(row.asset.Class) == ClassCDB {
			continue
		}
		if _, pct, ok := row.gain(); ok && row.asset.Quantity > 0 {
			movers = append(movers, mover{row, pct})
		}
	}
	if len(movers) < 2 {
		return ""
	}
	byName := func(a, b mover) bool { return strings.ToLower(a.row.name) < strings.ToLower(b.row.name) }
	best, worst := movers[0], movers[0]
	for _, m := range movers[1:] {
		if c := cmp.Compare(m.pct, best.pct); c > 0 || (c == 0 && byName(m, best)) {
			best = m
		}
		if c := cmp.Compare(m.pct, worst.pct); c < 0 || (c == 0 && byName(m, worst)) {
			worst = m
		}
	}
	tr := ctx.tr
	part := func(label i18n.Key, m mover) string {
		ink := lipgloss.NewStyle().Foreground(classColor(groupForAsset(m.row.asset))).Bold(true)
		return mutedStyle.Render(tr.T(label)+" ") + ink.Render(m.row.name) + signedStyle(m.pct).Render(" "+formatPct(tr, m.pct))
	}
	return part(i18n.HomeBest, best) + faintStyle.Render("  ·  ") + part(i18n.HomeWorst, worst)
}
