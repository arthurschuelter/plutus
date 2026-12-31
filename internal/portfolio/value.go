package portfolio

import "strings"

// PriceKey normalizes a symbol for price lookups.
func PriceKey(symbol string) string {
	return strings.ToUpper(strings.TrimSpace(symbol))
}

// Value returns the asset's market value. A quoted price wins; without one the
// asset is valued at its average cost, then at its total cost.
func (a Asset) Value(price float64, quoted bool) float64 {
	if a.Quantity == 0 {
		return 0
	}
	qty := float64(a.Quantity)
	if quoted && PriceKey(a.Symbol) != "" {
		return price * qty
	}
	if a.AverageCost != 0 {
		return a.AverageCost * qty
	}
	return a.TotalCost
}

// TotalValue sums the market value of assets using prices keyed by PriceKey.
func TotalValue(assets []Asset, prices map[string]float64) float64 {
	var total float64
	for _, asset := range assets {
		price, ok := prices[PriceKey(asset.Symbol)]
		total += asset.Value(price, ok)
	}
	return total
}
