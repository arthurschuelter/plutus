package store

import (
	"testing"

	"github.com/arthurschuelter/plutus/internal/portfolio"
)

func TestApplyTransaction(t *testing.T) {
	h := &holding{}

	applyTransaction(h, "buy", 10, 10, 5, 0) // 10 units, cost 105
	if h.quantity != 10 || h.cost != 105 {
		t.Fatalf("after buy: quantity=%v cost=%v", h.quantity, h.cost)
	}

	applyTransaction(h, "buy", 10, 20, 0, 0) // avg 15.25, cost 305
	if h.quantity != 20 || h.cost != 305 {
		t.Fatalf("after second buy: quantity=%v cost=%v", h.quantity, h.cost)
	}

	applyTransaction(h, "sell", -5, 25, 1, 0) // removes 5 * 15.25 = 76.25
	if h.quantity != 15 || h.cost != 228.75 {
		t.Fatalf("after sell: quantity=%v cost=%v", h.quantity, h.cost)
	}

	applyTransaction(h, "split", 15, 0, 0, 0) // doubles units, same cost
	if h.quantity != 30 || h.cost != 228.75 {
		t.Fatalf("after split: quantity=%v cost=%v", h.quantity, h.cost)
	}

	applyTransaction(h, "adjust", 0, 0, 0, 71.25) // fixed income value becomes 300
	if h.quantity != 30 || h.cost != 300 {
		t.Fatalf("after adjust: quantity=%v cost=%v", h.quantity, h.cost)
	}

	applyTransaction(h, "dividend", 0, 0, 0, 0)
	applyTransaction(h, "fee", 0, 0, 2, 0)
	if h.quantity != 30 || h.cost != 300 {
		t.Fatalf("after dividend/fee: quantity=%v cost=%v", h.quantity, h.cost)
	}

	applyTransaction(h, "sell", -100, 30, 0, 0) // sell everything
	if h.quantity != 0 || h.cost != 0 {
		t.Fatalf("after full sell: quantity=%v cost=%v", h.quantity, h.cost)
	}
}

func TestInferAssetType(t *testing.T) {
	tests := map[string]string{
		"PETR4":  string(portfolio.ClassStock),
		"PETR3":  string(portfolio.ClassStock),
		"HGLG11": string(portfolio.ClassETF),
		"AAPL34": string(portfolio.ClassGlobal),
	}
	for symbol, want := range tests {
		if got := inferAssetType(symbol); got != want {
			t.Errorf("inferAssetType(%q) = %q, want %q", symbol, got, want)
		}
	}
}

func TestAssetClass(t *testing.T) {
	tests := []struct {
		assetType, exchange, currency string
		want                          portfolio.AssetClass
	}{
		{"stock", "B3", "BRL", portfolio.ClassStock},
		{"stock", "NASDAQ", "USD", portfolio.ClassGlobal},
		{"bdr", "B3", "BRL", portfolio.ClassGlobal},
		{"etf", "B3", "BRL", portfolio.ClassETF},
		{"fii", "B3", "BRL", portfolio.ClassFII},
		{"bond", "B3", "BRL", portfolio.ClassFix},
		{"cdb", "B3", "BRL", portfolio.ClassCDB},
		{"crypto", "CRYPTO", "USD", portfolio.AssetClass("crypto")},
	}
	for _, tc := range tests {
		if got := assetClass(tc.assetType, tc.exchange, tc.currency); got != tc.want {
			t.Errorf("assetClass(%q, %q, %q) = %q, want %q", tc.assetType, tc.exchange, tc.currency, got, tc.want)
		}
	}
}
