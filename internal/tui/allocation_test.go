package tui

import (
	"math"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/arthurschuelter/plutus/internal/api/cache"
	"github.com/arthurschuelter/plutus/internal/i18n"
	"github.com/arthurschuelter/plutus/internal/portfolio"
)

func TestAllocationGroupTargetShare(t *testing.T) {
	assets := []Asset{
		{Symbol: "PETR4", Class: ClassStock, Quantity: 1, TotalCost: 100},
		{Symbol: "VALE3", Class: ClassStock, Quantity: 1, TotalCost: 300},
		{Symbol: "ITUB4", Class: ClassStock, Quantity: 1, TotalCost: 100},
	}
	rows := allocationAssets(assets, nil, func(a Asset) bool { return groupForAsset(a) == 0 })
	if len(rows) != 3 {
		t.Fatalf("got %d rows, want 3", len(rows))
	}
	var totalTarget float64
	for i, row := range rows {
		if math.Abs(row.targetShare-100.0/3.0) > 0.001 {
			t.Errorf("row %d targetShare = %.4f, want %.4f", i, row.targetShare, 100.0/3.0)
		}
		totalTarget += row.targetShare
	}
	if math.Abs(totalTarget-100) > 0.001 {
		t.Errorf("target shares sum to %.4f, want 100", totalTarget)
	}
}

func TestAllocationRows(t *testing.T) {
	assets := []Asset{
		{Symbol: "PETR4", Class: ClassStock, Quantity: 10, TotalCost: 100},
		{Symbol: "HGLG11", Class: ClassFII, Quantity: 5, TotalCost: 500},
		{Label: "CDB", Class: ClassFix, Quantity: 1, TotalCost: 1000, AverageCost: 1100},
		{Label: "Tesouro Selic", Class: ClassTreasure, Quantity: 1, TotalCost: 700, AverageCost: 750},
		{Symbol: "IVVB11", Class: ClassETF, Exposure: portfolio.AllocationGroupInternational, Quantity: 2, TotalCost: 200},
		{Symbol: "GOOGL34", Class: ClassGlobal, Quantity: 4, TotalCost: 300},
		{Symbol: "BTC", Class: ClassCrypto, Quantity: 1, TotalCost: 500},
		{Symbol: "UNKNOWN", Class: AssetClass("other"), Quantity: 1, TotalCost: 100},
	}
	symbols := []cache.Symbol{
		{Name: "PETR4", Price: 12}, // 120
	}
	tr := i18n.New(i18n.LocaleEN)
	rows := allocationRows(assets, symbols, portfolio.TargetsFor(portfolio.ProfileBalanced, nil), tr)

	if len(rows) != 7 {
		t.Fatalf("got %d rows, want 7", len(rows))
	}

	// IVVB11 is an ETF exposed to international stocks, so it counts there;
	// the Tesouro bond has a group of its own, apart from the CDB.
	wantValues := []float64{120, 500, 1100, 750, 500, 500, 100}
	wantNames := []string{"Brazilian Stocks", "FIIs", "Fixed Income", "Treasure", "International", "Crypto", "Other"}
	wantTargets := []float64{29, 20, 17, 17, 14, 3, 0}
	for i, row := range rows {
		if row.name != wantNames[i] {
			t.Errorf("row %d name = %q, want %q", i, row.name, wantNames[i])
		}
		if math.Abs(row.value-wantValues[i]) > 0.001 {
			t.Errorf("row %d value = %.2f, want %.2f", i, row.value, wantValues[i])
		}
		if math.Abs(row.target-wantTargets[i]) > 0.001 {
			t.Errorf("row %d target = %.2f, want %.2f", i, row.target, wantTargets[i])
		}
	}

	// Total is 3570, so stocks are 120/3570 = 3.3613%.
	if math.Abs(rows[0].share-100*120.0/3570.0) > 0.001 {
		t.Errorf("stocks share = %.4f", rows[0].share)
	}

	var totalShare float64
	for _, row := range rows {
		totalShare += row.share
	}
	if math.Abs(totalShare-100) > 0.001 {
		t.Errorf("shares sum to %.4f, want 100", totalShare)
	}
}

func TestAllocationETFWithoutExposureIsOther(t *testing.T) {
	assets := []Asset{
		{Symbol: "BOVA11", Class: ClassETF, Exposure: portfolio.AllocationGroupStocks, Quantity: 1, TotalCost: 100},
		{Symbol: "NEWX11", Class: ClassETF, Quantity: 1, TotalCost: 50},
	}
	rows := allocationRows(assets, nil, portfolio.TargetsFor(portfolio.ProfileBalanced, nil), i18n.New(i18n.LocaleEN))
	if rows[0].name != "Brazilian Stocks" || rows[0].value != 100 {
		t.Errorf("stocks row = %+v, want BOVA11's 100", rows[0])
	}
	last := rows[len(rows)-1]
	if last.name != "Other" || last.value != 50 {
		t.Errorf("last row = %+v, want NEWX11's 50 under Other", last)
	}
}

func TestAllocationBarsFlagTheLargestGaps(t *testing.T) {
	rows := []allocationRow{
		{group: 0, name: "Brazilian Stocks", share: 40, target: 29},        // 11 over: decrease
		{group: 1, name: "FIIs", share: 12, target: 20},          // 8 under
		{group: 2, name: "Fixed income", share: 5, target: 17},   // 12 under: increase
		{group: 3, name: "Treasure", share: 18, target: 17},      // 1 over, within the gap
		{group: 4, name: "International", share: 22, target: 14}, // 8 over
		{group: 5, name: "Crypto", share: 3, target: 3},
	}
	lines := renderAllocationBars(rows, 86, 0, false)
	for i, line := range lines {
		plain := ansi.Strip(line)
		up, down := strings.HasSuffix(plain, "▲"), strings.HasSuffix(plain, "▼")
		switch rows[i].name {
		case "Fixed income":
			if !up || down {
				t.Errorf("the group furthest under target should carry ▲: %q", plain)
			}
		case "Brazilian Stocks":
			if !down || up {
				t.Errorf("the group furthest over target should carry ▼: %q", plain)
			}
		default:
			if up || down {
				t.Errorf("%s should carry no target marker: %q", rows[i].name, plain)
			}
		}
		if strings.Contains(plain, "◀") {
			t.Errorf("the old ◀ marker should be gone: %q", plain)
		}
	}

	// Within a point of every target, nothing is flagged.
	for i := range rows {
		rows[i].share = rows[i].target + 0.5
	}
	for _, line := range renderAllocationBars(rows, 86, 0, false) {
		if plain := ansi.Strip(line); strings.ContainsAny(plain, "▲▼") {
			t.Errorf("no group is off target, yet %q is flagged", plain)
		}
	}
}
