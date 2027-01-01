package tui

import (
	"strings"

	"github.com/arthurschuelter/plutus/internal/portfolio"
)

// AssetClass and the class constants are shared with the API.
type AssetClass = portfolio.AssetClass

const (
	ClassStock    = portfolio.ClassStock
	ClassGlobal   = portfolio.ClassGlobal
	ClassETF      = portfolio.ClassETF
	ClassFII      = portfolio.ClassFII
	ClassFix      = portfolio.ClassFix
	ClassCDB      = portfolio.ClassCDB
	ClassLCA      = portfolio.ClassLCA
	ClassLCI      = portfolio.ClassLCI
	ClassTreasure = portfolio.ClassTreasure
	ClassCrypto   = portfolio.ClassCrypto
)

var classLabels = map[AssetClass]string{
	ClassStock:    "STK",
	ClassGlobal:   "BDR",
	ClassETF:      "ETF",
	ClassFII:      "FII",
	ClassFix:      "CDB",
	ClassLCA:      "LCA",
	ClassLCI:      "LCI",
	ClassTreasure: "TRS",
	ClassCrypto:   "CRY",
}

// ClassCDB: "CDB",
// ClassFix: "CDB/LCI/LCA",

func normalizeClass(class AssetClass) AssetClass {
	normalized := strings.ToLower(strings.TrimSpace(string(class)))
	normalized = strings.ReplaceAll(normalized, " ", "-")
	return AssetClass(normalized)
}

func translateClass(class AssetClass) string {
	class = normalizeClass(class)
	if class == "" {
		return "-"
	}
	if label, ok := classLabels[class]; ok {
		return label
	}
	return strings.ToUpper(string(class))
}

func isFixedIncome(class AssetClass) bool {
	switch normalizeClass(class) {
	case ClassFix, ClassCDB, ClassLCA, ClassLCI, ClassTreasure:
		return true
	default:
		return false
	}
}

// exposureLabels are short tags for what an ETF holds.
var exposureLabels = map[portfolio.AllocationGroup]string{
	portfolio.AllocationGroupStocks:        "STK",
	portfolio.AllocationGroupFIIs:          "FII",
	portfolio.AllocationGroupFixedIncome:   "FIX",
	portfolio.AllocationGroupTreasure:      "TRS",
	portfolio.AllocationGroupInternational: "INT",
	portfolio.AllocationGroupCrypto:        "CRY",
}

// classBadge is the class label, with an ETF's exposure appended, such as
// "ETF·INT" for an ETF of international stocks.
func classBadge(class AssetClass, exposure portfolio.AllocationGroup) string {
	label := translateClass(class)
	if normalizeClass(class) != ClassETF {
		return label
	}
	if tag, ok := exposureLabels[exposure]; ok {
		return label + "·" + tag
	}
	return label
}
