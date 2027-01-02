package tui

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/arthurschuelter/plutus/internal/api/cache"
	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/arthurschuelter/plutus/internal/portfolio"
	"github.com/charmbracelet/x/ansi"
)

var errTest = errors.New("history unavailable")

var homeToday = time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

func homeDay(d int) time.Time { return time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, d) }

// homeHistory is a month of rising value. The last day adds R$ 1.000 of new
// money and R$ 85 of growth.
func homeHistory() []historyPoint {
	return []historyPoint{
		{date: homeDay(-40), value: 40000, contributed: 40000},
		{date: homeDay(-30), value: 48000, contributed: 47000},
		{date: homeDay(-10), value: 49500, contributed: 48000},
		{date: homeDay(-1), value: 50000, contributed: 48000},
		{date: homeDay(0), value: 51085, contributed: 49000},
	}
}

func homeContext(locale i18n.Locale, width int) *appContext {
	return &appContext{
		tr:      i18n.New(locale),
		width:   width,
		height:  24,
		user:    portfolio.User{ID: "arthur", Name: "Arthur"},
		profile: portfolio.ProfileBalanced,
		assets: []Asset{
			{Symbol: "EGIE3", Class: ClassStock, Quantity: 1, TotalCost: 580},
			{Symbol: "KNRI11", Class: ClassFII, Quantity: 1, TotalCost: 1950},
			{Symbol: "PETR4", Class: ClassStock, Quantity: 1, TotalCost: 2100},
			{Symbol: "SOLD3", Class: ClassStock, Quantity: 0, TotalCost: 0},
			{Symbol: "NOQT3", Class: ClassStock, Quantity: 1, TotalCost: 100},
		},
		symbols: []cache.Symbol{
			{Name: "EGIE3", Price: 1000},  // +72.41%
			{Name: "KNRI11", Price: 2000}, // +2.56%
			{Name: "PETR4", Price: 2500},  // +19.05%
			{Name: "SOLD3", Price: 10},
		},
		history: homeHistory(),
		now:     func() time.Time { return homeToday },
	}
}

func homeView(ctx *appContext) string { return ansi.Strip(newMainMenuScreen(ctx).View()) }

func TestTrendExcludesDeposits(t *testing.T) {
	// Covers AE1: R$ 1.000 deposited and R$ 85 earned on the last day.
	trend, ok := homeTrendOf(homeHistory(), homeToday)
	if !ok {
		t.Fatal("a month of history should give a trend")
	}
	if trend.since.assetGrowth != 85 {
		t.Errorf("since-previous growth = %v, want 85 (the deposit is not growth)", trend.since.assetGrowth)
	}
	// 30 days: from 48.000 (contributed 47.000) to 51.085 (49.000): 3.085 − 2.000.
	if trend.month.assetGrowth != 1085 {
		t.Errorf("30-day growth = %v, want 1085", trend.month.assetGrowth)
	}
	if !trend.sinceDate.Equal(homeDay(-1)) {
		t.Errorf("since date = %v, want yesterday", trend.sinceDate)
	}
}

func TestTrendShortHistoryMeasuresFromFirstPoint(t *testing.T) {
	points := homeHistory()[3:] // yesterday and today only
	trend, ok := homeTrendOf(points, homeToday)
	if !ok || trend.month.assetGrowth != 85 {
		t.Fatalf("two days of history should measure from the first: %+v ok=%v", trend.month, ok)
	}
}

func TestSparklineWidthAndShape(t *testing.T) {
	line := sparkline([]float64{1, 2, 3, 4, 5, 6, 7, 8}, 4)
	if n := len([]rune(line)); n != 4 {
		t.Fatalf("sparkline is %d cells, want 4: %q", n, line)
	}
	if strings.Contains(line, " ") {
		t.Errorf("a rising line should fill every cell: %q", line)
	}
	if flat := sparkline([]float64{5, 5, 5, 5}, 2); strings.TrimSpace(flat) == "" {
		t.Errorf("a flat series should still draw a line: %q", flat)
	}
}

func TestHomeShowsTrend(t *testing.T) {
	view := homeView(homeContext(i18n.LocalePTBR, 100))
	for _, want := range []string{"30 dias", "▲ R$ 1.085,00", "últimos 30 dias", "desde ontem", "▲ R$ 85,00"} {
		if !strings.Contains(view, want) {
			t.Errorf("home lacks %q:\n%s", want, view)
		}
	}
}

func TestHomeTrendNamesOlderBaseDate(t *testing.T) {
	// Covers AE2: no snapshot yesterday; the previous one is from 28/12.
	ctx := homeContext(i18n.LocalePTBR, 100)
	ctx.history = []historyPoint{
		{date: homeDay(-4), value: 50000, contributed: 48000},
		{date: homeDay(0), value: 50085, contributed: 48000},
	}
	if view := homeView(ctx); !strings.Contains(view, "desde 28/12") {
		t.Errorf("home should name the base date:\n%s", view)
	}
	ctx.tr = i18n.New(i18n.LocaleEN)
	if view := homeView(ctx); !strings.Contains(view, "since 12/28") {
		t.Errorf("English should use month/day:\n%s", view)
	}
}

func TestHomeWithoutTrend(t *testing.T) {
	// Covers AE3: one snapshot, or none (not loaded yet, or the fetch failed).
	for _, history := range [][]historyPoint{homeHistory()[4:], nil} {
		ctx := homeContext(i18n.LocaleEN, 100)
		ctx.history = history
		view := homeView(ctx)
		if strings.Contains(view, "30 days") || strings.Contains(view, "since") {
			t.Errorf("with %d snapshots there should be no trend:\n%s", len(history), view)
		}
		if !strings.Contains(view, "Invested") {
			t.Errorf("the Overview numbers should stay:\n%s", view)
		}
	}
}

func TestHomeTrendFitsAt80(t *testing.T) {
	// Covers AE5.
	ctx := homeContext(i18n.LocalePTBR, 80)
	view := homeView(ctx)
	if !strings.Contains(view, "1d ▲ R$ 85,00") || strings.Contains(view, "últimos 30 dias") {
		t.Errorf("80 columns should use the short labels:\n%s", view)
	}
	if en := homeView(homeContext(i18n.LocaleEN, 80)); !strings.Contains(en, "1d ▲ R$ 85.00") {
		t.Errorf("English at 80 columns should fit the trend too:\n%s", en)
	}
	for _, line := range strings.Split(view, "\n") {
		if w := ansi.StringWidth(line); w > 80 {
			t.Errorf("line is %d cells: %q", w, line)
		}
	}
}

func TestHomeBestAndWorst(t *testing.T) {
	// Covers AE4. SOLD3 is sold out and NOQT3 has no quote, so neither counts.
	view := homeView(homeContext(i18n.LocalePTBR, 100))
	if !strings.Contains(view, "Melhor EGIE3 +72,41%  ·  Pior KNRI11 +2,56%") {
		t.Errorf("home should name the best and worst holding:\n%s", view)
	}
	next := strings.Index(view, "Próximo aporte")
	if best := strings.Index(view, "Melhor"); best < 0 || next < 0 || best > next {
		t.Errorf("the best/worst line should sit above Next contribution:\n%s", view)
	}
}

func TestBestAndWorstRules(t *testing.T) {
	ctx := homeContext(i18n.LocaleEN, 100)
	// A loss is the worst, and a tie on the best goes to the first name.
	ctx.assets = []Asset{
		{Symbol: "ZZZZ3", Class: ClassStock, Quantity: 1, TotalCost: 100},
		{Symbol: "AAAA3", Class: ClassStock, Quantity: 1, TotalCost: 100},
		{Symbol: "LOSS3", Class: ClassStock, Quantity: 1, TotalCost: 100},
	}
	ctx.symbols = []cache.Symbol{{Name: "ZZZZ3", Price: 150}, {Name: "AAAA3", Price: 150}, {Name: "LOSS3", Price: 80}}
	if view := homeView(ctx); !strings.Contains(view, "Best AAAA3 +50.00%  ·  Worst LOSS3 -20.00%") {
		t.Errorf("want the tie broken by name and the loss as worst:\n%s", view)
	}

	// CDBs never count, even with the best or worst return.
	ctx.assets = append(ctx.assets,
		Asset{Label: "CDB Top", Class: ClassCDB, Quantity: 1, TotalCost: 100, AverageCost: 300},
		Asset{Label: "CDB Low", Class: ClassCDB, Quantity: 1, TotalCost: 100, AverageCost: 10})
	if view := homeView(ctx); strings.Contains(view, "CDB") || !strings.Contains(view, "Best AAAA3") {
		t.Errorf("CDBs should be left out of best/worst:\n%s", view)
	}

	// With one priced holding there is nothing to compare.
	ctx.assets = ctx.assets[:1]
	if view := homeView(ctx); strings.Contains(view, "Best") {
		t.Errorf("one holding should leave the line out:\n%s", view)
	}
}

func TestHomeKeepsAllocationAt80x24(t *testing.T) {
	ctx := homeContext(i18n.LocalePTBR, 80)
	view := homeView(ctx)
	for _, want := range []string{"Ações", "FIIs", "Renda Fixa", "Tesouro", "Internac", "Cripto", "Próximo aporte", "Melhor"} {
		if !strings.Contains(view, want) {
			t.Errorf("80x24 home lacks %q:\n%s", want, view)
		}
	}
}

func TestRootKeepsActiveUsersHistory(t *testing.T) {
	m := New("http://127.0.0.1:1", i18n.New(i18n.LocaleEN))
	m.ctx.user = portfolio.User{ID: "arthur"}
	raw := []portfolio.HistoryPoint{{Date: "2026-12-31", Value: 1, Contributed: 1}}

	model, _ := m.Update(historyMsg{userID: "luiza", points: raw})
	if got := model.(Model).ctx.history; len(got) != 0 {
		t.Fatalf("another user's history should be ignored, got %v", got)
	}
	model, _ = model.Update(historyMsg{userID: "arthur", err: errTest})
	if ctx := model.(Model).ctx; len(ctx.history) != 0 || ctx.err != nil {
		t.Fatalf("a failed fetch should leave no history and no error, got %v / %v", ctx.history, ctx.err)
	}
	model, _ = model.Update(historyMsg{userID: "arthur", points: raw})
	if got := model.(Model).ctx.history; len(got) != 1 {
		t.Fatalf("the active user's history should be kept, got %v", got)
	}
}
