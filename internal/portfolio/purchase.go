package portfolio

import (
	"errors"
	"strings"
)

// ErrInvalidPurchase indicates a purchase without a symbol, a whole quantity
// above zero or a total cost above zero.
var ErrInvalidPurchase = errors.New("invalid purchase")

// ErrAssetTypeRequired indicates a purchase of an asset the database does not
// know yet, sent without a valid asset type.
var ErrAssetTypeRequired = errors.New("asset type required")

// ErrExposureRequired indicates a purchase of a new ETF sent without a valid
// exposure.
var ErrExposureRequired = errors.New("exposure required")

// AssetPurchase records buying an asset: Quantity units for TotalCost in
// total. Type is only needed for an asset the database does not know yet,
// and Exposure only when that new asset is an ETF.
type AssetPurchase struct {
	Symbol    string          `json:"symbol"`
	Quantity  float64         `json:"quantity"`
	TotalCost float64         `json:"totalCost"`
	Type      string          `json:"type,omitempty"`
	Exposure  AllocationGroup `json:"exposure,omitempty"`
}

// MinQuantity is the smallest number of units a holding can have: eight
// decimals, as the TUI shows them. Anything smaller would be stored but read
// back as a sold-out holding, losing the money spent on it.
const MinQuantity = 1e-8

// Valid reports whether the purchase has a symbol, at least MinQuantity
// units and a positive cost.
func (p AssetPurchase) Valid() bool {
	return strings.TrimSpace(p.Symbol) != "" && p.Quantity >= MinQuantity && p.TotalCost > 0
}

// UnitPrice is the price paid per unit.
func (p AssetPurchase) UnitPrice() float64 {
	if p.Quantity <= 0 {
		return 0
	}
	return p.TotalCost / p.Quantity
}

// KnownAsset is an asset the database knows, whether or not anyone holds it.
// Price is its latest stored close, or 0 when it has none.
type KnownAsset struct {
	Symbol   string     `json:"symbol"`
	Exchange string     `json:"exchange"`
	Type     string     `json:"type"`
	Class    AssetClass `json:"class"`
	Price    float64    `json:"price"`
	// Exposure is the allocation group the asset counts toward; empty for an
	// ETF whose exposure is not known.
	Exposure AllocationGroup `json:"exposure,omitempty"`
}

// Exchanges an asset can be listed on.
const (
	ExchangeB3     = "B3"
	ExchangeFixed  = "FIXED"
	ExchangeCrypto = "CRYPTO"
)

// AssetTypes are the asset types a purchase of a new asset may name, in the
// order a client should offer them.
var AssetTypes = []string{"stock", "fii", "etf", "stock-bdr", "cdb", "lca", "lci", "treasure", "fix", "crypto"}

// ExchangeForType returns the exchange a new asset of assetType is listed on,
// and false when assetType is not one of AssetTypes.
func ExchangeForType(assetType string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(assetType)) {
	case "stock", "fii", "etf", "stock-bdr":
		return ExchangeB3, true
	case "cdb", "lca", "lci", "treasure", "fix":
		return ExchangeFixed, true
	case "crypto":
		return ExchangeCrypto, true
	default:
		return "", false
	}
}
