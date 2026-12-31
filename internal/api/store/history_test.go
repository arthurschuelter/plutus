package store

import "testing"

func TestNetContributions(t *testing.T) {
	tests := []struct {
		name string
		rows []cashFlow
		want float64
	}{
		{"empty history", nil, 0},
		{"buy adds cost and fee", []cashFlow{{txType: "buy", quantity: 10, price: 5, fee: 1}}, 51},
		{"sale removes its proceeds", []cashFlow{
			{txType: "buy", quantity: 10, price: 5},
			{txType: "sell", quantity: -10, price: 8},
		}, -30},
		{"sale fee reduces proceeds", []cashFlow{{txType: "sell", quantity: -2, price: 10, fee: 1}}, -19},
		{"adjustments add their amount", []cashFlow{
			{txType: "adjust", amount: 200},
			{txType: "adjust", amount: -50},
		}, 150},
		{"dividends, fees and splits are ignored", []cashFlow{
			{txType: "dividend", amount: 40},
			{txType: "fee", fee: 3, amount: 3},
			{txType: "split", quantity: 10},
		}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := netContributions(tt.rows); got != tt.want {
				t.Errorf("netContributions = %v, want %v", got, tt.want)
			}
		})
	}
}
