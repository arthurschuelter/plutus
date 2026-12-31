package portfolio

import "testing"

func TestTotalValue(t *testing.T) {
	prices := map[string]float64{"PETR4": 30}
	tests := []struct {
		name  string
		asset Asset
		want  float64
	}{
		{"quoted price times quantity", Asset{Symbol: "PETR4", Quantity: 10, AverageCost: 20, TotalCost: 200}, 300},
		{"symbol lookup ignores case and spaces", Asset{Symbol: " petr4 ", Quantity: 2, AverageCost: 20}, 60},
		{"falls back to average cost", Asset{Symbol: "VALE3", Quantity: 4, AverageCost: 50, TotalCost: 210}, 200},
		{"falls back to total cost", Asset{Symbol: "CDB", Quantity: 1, TotalCost: 1500}, 1500},
		{"zero quantity is worth nothing", Asset{Symbol: "PETR4", Quantity: 0, TotalCost: 100}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TotalValue([]Asset{tt.asset}, prices); got != tt.want {
				t.Errorf("TotalValue = %v, want %v", got, tt.want)
			}
		})
	}
}
