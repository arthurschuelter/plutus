package portfolio

import (
	"errors"
	"strings"
)

type AssetClass string

const (
	ClassStock    AssetClass = "stock"
	ClassGlobal   AssetClass = "stock-bdr"
	ClassETF      AssetClass = "etf"
	ClassFII      AssetClass = "fii"
	ClassFix      AssetClass = "fix"
	ClassCDB      AssetClass = "cdb"
	ClassLCA      AssetClass = "lca"
	ClassLCI      AssetClass = "lci"
	ClassTreasure AssetClass = "treasure"
	ClassCrypto   AssetClass = "crypto"
)

type Asset struct {
	Symbol      string     `json:"symbol"`
	Label       string     `json:"label"`
	Quantity    float64    `json:"quantity"`
	TotalCost   float64    `json:"totalCost"`
	AverageCost float64    `json:"averageCost"`
	Class       AssetClass `json:"class"`
	// Exposure is the allocation group the asset counts toward; empty for an
	// ETF whose exposure is not known (see Exposure).
	Exposure AllocationGroup `json:"exposure,omitempty"`
}

// ErrAssetNotFound indicates the requested asset is not held by the user.
var ErrAssetNotFound = errors.New("asset not found")

// ErrInvalidAssetUpdate indicates an update is not valid for the asset class.
var ErrInvalidAssetUpdate = errors.New("invalid asset update")

// AssetUpdate describes a change to a single holding. Quantity and TotalCost
// apply to variable income holdings, while Price and AveragePrice apply to
// fixed income holdings. Liquidate removes a fixed income holding from the
// portfolio.
type AssetUpdate struct {
	Symbol       string   `json:"symbol"`
	Quantity     *float64 `json:"quantity,omitempty"`
	TotalCost    *float64 `json:"totalCost,omitempty"`
	Price        *float64 `json:"price,omitempty"`
	AveragePrice *float64 `json:"averagePrice,omitempty"`
	Liquidate    bool     `json:"liquidate,omitempty"`
}

// Name returns the display name for the asset.
func (a Asset) Name() string {
	if strings.TrimSpace(a.Symbol) == "" {
		return a.Label
	}
	return strings.ToUpper(strings.TrimSpace(a.Symbol))
}
