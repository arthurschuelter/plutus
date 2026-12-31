package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/arthurschuelter/plutus/internal/portfolio"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func day(s string) time.Time {
	d, err := time.Parse(portfolio.HistoryDateLayout, s)
	if err != nil {
		panic(err)
	}
	return d
}

func points(raw ...portfolio.HistoryPoint) []historyPoint {
	return parseHistory(raw)
}

func TestSummarizeSplitsNewInvestmentFromGrowth(t *testing.T) {
	history := points(
		portfolio.HistoryPoint{Date: "2026-11-30", Value: 10000, Contributed: 9000},
		portfolio.HistoryPoint{Date: "2026-12-30", Value: 11500, Contributed: 10000},
	)

	got := summarize(history, rangeMonth, day("2026-12-30"))

	if got.newInvestment != 1000 || got.assetGrowth != 500 || got.valueChange != 1500 {
		t.Fatalf("summary = %+v, want new 1000, growth 500, change 1500", got)
	}
	if !got.hasPct || got.growthPct != 500.0/11000*100 {
		t.Fatalf("pct = %v (has %v)", got.growthPct, got.hasPct)
	}
}

func TestSummarizeAllUsesZeroBaseline(t *testing.T) {
	history := points(
		portfolio.HistoryPoint{Date: "2026-01-10", Value: 5000, Contributed: 5000},
		portfolio.HistoryPoint{Date: "2026-12-30", Value: 13000, Contributed: 12000},
	)

	got := summarize(history, rangeAll, day("2026-12-30"))

	if got.newInvestment != 12000 || got.assetGrowth != 1000 || got.valueChange != 13000 {
		t.Fatalf("summary = %+v, want new 12000, growth 1000, change 13000", got)
	}
}

func TestSummarizeRangeBeforeFirstPointUsesFirstPoint(t *testing.T) {
	history := points(
		portfolio.HistoryPoint{Date: "2026-12-20", Value: 1000, Contributed: 1000},
		portfolio.HistoryPoint{Date: "2026-12-30", Value: 1300, Contributed: 1200},
	)

	got := summarize(history, rangeYear, day("2026-12-30"))

	if got.newInvestment != 200 || got.assetGrowth != 100 {
		t.Fatalf("summary = %+v, want new 200, growth 100", got)
	}
}

func TestSummarizeHidesPctWithoutBase(t *testing.T) {
	history := points(portfolio.HistoryPoint{Date: "2026-12-30", Value: 0, Contributed: 0})

	if got := summarize(history, rangeAll, day("2026-12-30")); got.hasPct {
		t.Fatalf("summary = %+v, want no percentage", got)
	}
}

func TestResampleCarriesGapsForward(t *testing.T) {
	history := points(
		portfolio.HistoryPoint{Date: "2026-12-01", Value: 100, Contributed: 90},
		portfolio.HistoryPoint{Date: "2026-12-04", Value: 130, Contributed: 95},
	)

	values, contributed := resample(history, day("2026-12-01"), day("2026-12-04"), 4)

	wantValues := []float64{100, 100, 100, 130}
	wantContributed := []float64{90, 90, 90, 95}
	for i := range wantValues {
		if values[i] != wantValues[i] || contributed[i] != wantContributed[i] {
			t.Fatalf("column %d = (%v, %v), want (%v, %v)", i, values[i], contributed[i], wantValues[i], wantContributed[i])
		}
	}
}

func TestGrowthChartSize(t *testing.T) {
	for _, tc := range []struct {
		name   string
		values []float64
	}{
		{"rising", []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}},
		{"flat", []float64{5, 5, 5, 5, 5, 5, 5, 5, 5, 5}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lines := renderGrowthChart(tc.values, tc.values, 5, 3)
			if len(lines) != 3 {
				t.Fatalf("lines = %d, want 3", len(lines))
			}
			for i, line := range lines {
				if w := lipgloss.Width(line); w != 5 {
					t.Errorf("line %d width = %d, want 5", i, w)
				}
				for _, r := range ansi.Strip(line) {
					if r != ' ' && (r < 0x2800 || r > 0x28FF) {
						t.Errorf("line %d has non-braille rune %q", i, r)
					}
				}
			}
			if !strings.ContainsFunc(strings.Join(lines, ""), func(r rune) bool { return r > 0x2800 && r <= 0x28FF }) {
				t.Error("chart has no plotted dots")
			}
		})
	}
}
