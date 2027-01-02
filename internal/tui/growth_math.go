package tui

import (
	"sort"
	"time"

	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/arthurschuelter/plutus/internal/portfolio"
)

// growthRange is the period the Growth screen summarizes.
type growthRange int

const (
	rangeMonth growthRange = iota
	rangeHalfYear
	rangeYear
	rangeAll
)

var growthRanges = []growthRange{rangeMonth, rangeHalfYear, rangeYear, rangeAll}

func (r growthRange) label() i18n.Key {
	switch r {
	case rangeMonth:
		return i18n.GrowthRangeMonth
	case rangeHalfYear:
		return i18n.GrowthRangeHalfYear
	case rangeYear:
		return i18n.GrowthRangeYear
	default:
		return i18n.GrowthRangeAll
	}
}

// start returns the first day of the range ending today. The "all" range has
// no start.
func (r growthRange) start(today time.Time) (time.Time, bool) {
	switch r {
	case rangeMonth:
		return today.AddDate(0, -1, 0), true
	case rangeHalfYear:
		return today.AddDate(0, -6, 0), true
	case rangeYear:
		return today.AddDate(-1, 0, 0), true
	default:
		return time.Time{}, false
	}
}

type historyPoint struct {
	date        time.Time
	value       float64
	contributed float64
}

// parseHistory converts API history into dated points, oldest first, dropping
// any entry whose date cannot be read.
func parseHistory(raw []portfolio.HistoryPoint) []historyPoint {
	points := make([]historyPoint, 0, len(raw))
	for _, p := range raw {
		date, err := time.Parse(portfolio.HistoryDateLayout, p.Date)
		if err != nil {
			continue
		}
		points = append(points, historyPoint{date: date, value: p.Value, contributed: p.Contributed})
	}
	sort.Slice(points, func(i, j int) bool { return points[i].date.Before(points[j].date) })
	return points
}

// pointAt returns the last point on or before date.
func pointAt(points []historyPoint, date time.Time) (historyPoint, bool) {
	i := sort.Search(len(points), func(i int) bool { return points[i].date.After(date) })
	if i == 0 {
		return historyPoint{}, false
	}
	return points[i-1], true
}

type growthSummary struct {
	valueChange   float64
	newInvestment float64
	assetGrowth   float64
	growthPct     float64
	hasPct        bool
}

// summarize splits the change in value over the range into money added and
// what the assets earned. "All" measures from an empty portfolio; other ranges
// measure from the last point on or before the range start, or from the first
// point when history is shorter than the range.
func summarize(points []historyPoint, r growthRange, today time.Time) growthSummary {
	if len(points) == 0 {
		return growthSummary{}
	}
	var base historyPoint
	if start, ok := r.start(today); ok {
		base = baseAt(points, start)
	}
	return growthBetween(base, points[len(points)-1])
}

// baseAt is the point a window starting at start measures from: the last
// point on or before start, or the first point when history is shorter.
func baseAt(points []historyPoint, start time.Time) historyPoint {
	if base, ok := pointAt(points, start); ok {
		return base
	}
	return points[0]
}

// growthBetween splits the change from base to end into money added and
// what the assets earned.
func growthBetween(base, end historyPoint) growthSummary {
	s := growthSummary{
		valueChange:   end.value - base.value,
		newInvestment: end.contributed - base.contributed,
	}
	s.assetGrowth = s.valueChange - s.newInvestment
	if denominator := base.value + s.newInvestment; denominator > 0 {
		s.growthPct = 100 * s.assetGrowth / denominator
		s.hasPct = true
	}
	return s
}

// chartWindow is the span the chart draws: the range clipped to the first
// recorded point, up to today.
func chartWindow(points []historyPoint, r growthRange, today time.Time) (time.Time, time.Time) {
	from := points[0].date
	if start, ok := r.start(today); ok && start.After(from) {
		from = start
	}
	to := today
	if last := points[len(points)-1].date; last.After(to) {
		to = last
	}
	return from, to
}

// resample takes one sample per column across [from, to]. Each sample is the
// last recorded point on or before its date, so days without a snapshot carry
// the previous values forward.
func resample(points []historyPoint, from, to time.Time, columns int) (values, contributed []float64) {
	values = make([]float64, columns)
	contributed = make([]float64, columns)
	span := to.Sub(from)
	for i := range columns {
		at := from
		if columns > 1 {
			at = from.Add(time.Duration(float64(span) * float64(i) / float64(columns-1)))
		}
		p, ok := pointAt(points, at)
		if !ok {
			p = points[0]
		}
		values[i], contributed[i] = p.value, p.contributed
	}
	return values, contributed
}
