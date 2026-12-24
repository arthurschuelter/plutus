package tui

import (
	"math"
	"testing"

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
	rows := allocationGroupAssets(assets, nil, 0, i18n.New(i18n.LocaleEN))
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
		{Symbol: "IVVB11", Class: ClassETF, Quantity: 2, TotalCost: 200},
		{Symbol: "GOOGL34", Class: ClassGlobal, Quantity: 4, TotalCost: 300},
		{Symbol: "BTC", Class: ClassCrypto, Quantity: 1, TotalCost: 500},
		{Symbol: "UNKNOWN", Class: AssetClass("other"), Quantity: 1, TotalCost: 100},
	}
	symbols := []cache.Symbol{
		{Name: "PETR4", Price: 12}, // 120
	}
	tr := i18n.New(i18n.LocaleEN)
	rows := allocationRows(assets, symbols, portfolio.ProfileBalanced, tr)

	if len(rows) != 7 {
		t.Fatalf("got %d rows, want 7", len(rows))
	}

	wantValues := []float64{120, 500, 1100, 300, 200, 500, 100}
	wantNames := []string{"Stocks", "FIIs", "Fixed Income", "International", "ETFs", "Crypto", "Other"}
	wantTargets := []float64{24, 15, 29, 10, 19, 3, 0}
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

	// Total is 2820, so stocks are 120/2820 = 4.2553%.
	if math.Abs(rows[0].share-100*120.0/2820.0) > 0.001 {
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
