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
	sortByName holdingsSort = iota
	sortByTotal
	sortByGain
	sortByGainPct
	holdingsSortCount
)

var holdingsSortLabels = [holdingsSortCount]i18n.Key{
	i18n.HoldingsSortName, i18n.HoldingsSortTotal, i18n.HoldingsSortGain, i18n.HoldingsSortGainPct,
}

func (o holdingsSort) next() holdingsSort { return (o + 1) % holdingsSortCount }
func (o holdingsSort) label() i18n.Key    { return holdingsSortLabels[o] }

// sortKey is the `s` binding; its help names the sort it switches to.
func (s *stocksScreen) sortKey() key.Binding {
	tr := s.ctx.tr
	return key.NewBinding(key.WithKeys("s"), key.WithHelp("s", fmt.Sprintf(tr.T(i18n.HoldingsSortedBy), tr.T(s.sort.next().label()))))
}

// sortStockRows orders the table: by name A to Z, or by total, gain in R$ or
// % gain from the largest down. Rows without that number (no price, or sold
// out) go last, and ties fall back to the name.
func sortStockRows(rows []stockRow, by holdingsSort) []stockRow {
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
		if c := cmp.Compare(vb, va); c != 0 {
			return c
		}
		return cmp.Compare(strings.ToLower(a.name), strings.ToLower(b.name))
	})
	return rows
}
