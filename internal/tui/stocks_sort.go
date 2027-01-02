package tui

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/charmbracelet/bubbles/key"
)

// holdingsSort is the order of the Holdings table; `s` cycles through them.
type holdingsSort int

const (
	sortOriginal holdingsSort = iota
	sortByName
	sortByClass
	sortByTotal
	sortByGain
	sortByGainPct
	holdingsSortCount
)

var holdingsSortLabels = [holdingsSortCount]i18n.Key{
	i18n.HoldingsSortOriginal, i18n.HoldingsSortName, i18n.HoldingsSortClass, i18n.HoldingsSortTotal, i18n.HoldingsSortGain, i18n.HoldingsSortGainPct,
}

func (o holdingsSort) next() holdingsSort { return (o + 1) % holdingsSortCount }
func (o holdingsSort) label() i18n.Key    { return holdingsSortLabels[o] }

// describe names the sort for the title and key help: "original order",
// or "by name", "by total" and so on.
func (o holdingsSort) describe(tr *i18n.Translator) string {
	if o == sortOriginal {
		return tr.T(i18n.HoldingsSortOriginal)
	}
	return fmt.Sprintf(tr.T(i18n.HoldingsSortedBy), tr.T(o.label()))
}

// sortKey is the `s` binding; its help names the sort it switches to.
func (s *stocksScreen) sortKey() key.Binding {
	return key.NewBinding(key.WithKeys("s"), key.WithHelp("s", s.sort.next().describe(s.ctx.tr)))
}

// sortStockRows orders the table: as the API lists the holdings, by name or
// class A to Z, or by total, gain in R$ or % gain from the largest down. Rows
// without that number (no price, or sold out) go last, and ties fall back to
// the name.
func sortStockRows(rows []stockRow, by holdingsSort) []stockRow {
	if by == sortOriginal {
		return rows
	}
	metric := func(r stockRow) (float64, bool) {
		switch by {
		case sortByTotal:
			return r.value(), r.hasPrice && r.asset.Quantity > 0
		case sortByGain:
			gain, _, ok := r.gain()
			return gain, ok
		case sortByGainPct:
			_, pct, ok := r.gain()
			return pct, ok
		}
		return 0, true
	}
	slices.SortStableFunc(rows, func(a, b stockRow) int {
		va, oka := metric(a)
		vb, okb := metric(b)
		if oka != okb {
			if oka {
				return -1
			}
			return 1
		}
		if by == sortByClass {
			if c := cmp.Compare(translateClass(a.asset.Class), translateClass(b.asset.Class)); c != 0 {
				return c
			}
		}
		if c := cmp.Compare(vb, va); c != 0 {
			return c
		}
		return cmp.Compare(strings.ToLower(a.name), strings.ToLower(b.name))
	})
	return rows
}
