package portfolio

import (
	"errors"
	"math"
)

// Profile identifies an investor profile used to define allocation targets.
type Profile string

const (
	ProfileConservative Profile = "conservative"
	ProfileBalanced     Profile = "balanced"
	ProfileAggressive   Profile = "aggressive"
	// ProfileCustom uses targets the user set, stored with the user.
	ProfileCustom Profile = "custom"
)

// FixedProfiles are the profiles whose targets are set in code.
var FixedProfiles = []Profile{
	ProfileConservative,
	ProfileBalanced,
	ProfileAggressive,
}

// Profiles lists the available investor profiles in display order.
var Profiles = append(append([]Profile{}, FixedProfiles...), ProfileCustom)

// Targets maps each allocation group to its target percentage.
type Targets map[AllocationGroup]float64

// ErrInvalidTargets indicates custom targets that are not six known groups
// with whole percentages from 0 to 100 adding up to 100.
var ErrInvalidTargets = errors.New("invalid targets")

// ErrInvalidProfile indicates that a profile is not one of the supported
// investor profiles.
var ErrInvalidProfile = errors.New("invalid profile")

// ValidProfile reports whether profile is a supported investor profile.
func ValidProfile(profile Profile) bool {
	for _, candidate := range Profiles {
		if profile == candidate {
			return true
		}
	}
	return false
}

// NormalizeProfile returns profile when supported, otherwise the balanced
// profile.
func NormalizeProfile(profile Profile) Profile {
	if ValidProfile(profile) {
		return profile
	}
	return ProfileBalanced
}

// AllocationGroup identifies a top-level portfolio allocation group: what an
// asset is exposed to. ETFs have no group of their own; each one counts
// toward the group of what it holds (see Exposure).
type AllocationGroup string

const (
	AllocationGroupStocks        AllocationGroup = "stocks"
	AllocationGroupFIIs          AllocationGroup = "fiis"
	AllocationGroupFixedIncome   AllocationGroup = "fixed_income"
	AllocationGroupTreasure      AllocationGroup = "treasure"
	AllocationGroupInternational AllocationGroup = "international"
	AllocationGroupCrypto        AllocationGroup = "crypto"
)

// AllocationGroups lists the groups in display order.
var AllocationGroups = []AllocationGroup{
	AllocationGroupStocks,
	AllocationGroupFIIs,
	AllocationGroupFixedIncome,
	AllocationGroupTreasure,
	AllocationGroupInternational,
	AllocationGroupCrypto,
}

// ValidAllocationGroup reports whether group is one of AllocationGroups.
func ValidAllocationGroup(group AllocationGroup) bool {
	for _, candidate := range AllocationGroups {
		if group == candidate {
			return true
		}
	}
	return false
}

// Exposure returns the allocation group an asset of class counts toward.
// Most classes have a fixed group. An ETF uses its stored exposure; without
// a valid one it has no group and is reported as "other".
func Exposure(class AssetClass, stored AllocationGroup) (AllocationGroup, bool) {
	switch class {
	case ClassStock:
		return AllocationGroupStocks, true
	case ClassFII:
		return AllocationGroupFIIs, true
	case ClassFix, ClassCDB, ClassLCA, ClassLCI:
		return AllocationGroupFixedIncome, true
	case ClassTreasure:
		return AllocationGroupTreasure, true
	case ClassGlobal:
		return AllocationGroupInternational, true
	case ClassCrypto:
		return AllocationGroupCrypto, true
	case ClassETF:
		return stored, ValidAllocationGroup(stored)
	default:
		return "", false
	}
}

var profileTargets = map[Profile]map[AllocationGroup]float64{
	// The former ETF target was split evenly over the other groups except
	// crypto, extra points going in the order listed. Treasure then took half
	// of the fixed income target (the extra point of an odd split to Treasure).
	ProfileConservative: {
		AllocationGroupStocks:        9,
		AllocationGroupFIIs:          14,
		AllocationGroupFixedIncome:   34,
		AllocationGroupTreasure:      34,
		AllocationGroupInternational: 8,
		AllocationGroupCrypto:        1,
	},
	ProfileBalanced: {
		AllocationGroupStocks:        29,
		AllocationGroupFIIs:          20,
		AllocationGroupFixedIncome:   17,
		AllocationGroupTreasure:      17,
		AllocationGroupInternational: 14,
		AllocationGroupCrypto:        3,
	},
	ProfileAggressive: {
		AllocationGroupStocks:        42,
		AllocationGroupFIIs:          13,
		AllocationGroupFixedIncome:   6,
		AllocationGroupTreasure:      7,
		AllocationGroupInternational: 27,
		AllocationGroupCrypto:        5,
	},
}

// TargetsFor returns a copy of the targets a profile uses: its fixed table,
// or for the custom profile the user's own set (balanced when there is none).
func TargetsFor(profile Profile, custom Targets) Targets {
	source := profileTargets[ProfileBalanced]
	switch {
	case profile == ProfileCustom && len(custom) > 0:
		source = custom
	case profile != ProfileCustom:
		if fixed, ok := profileTargets[profile]; ok {
			source = fixed
		}
	}
	out := make(Targets, len(source))
	for group, target := range source {
		out[group] = target
	}
	return out
}

// ValidTargets reports whether targets name every allocation group and no
// other, each a whole percentage from 0 to 100, adding up to 100.
func ValidTargets(targets Targets) bool {
	if len(targets) != len(AllocationGroups) {
		return false
	}
	var total float64
	for group, target := range targets {
		if !ValidAllocationGroup(group) || target < 0 || target > 100 || target != math.Trunc(target) {
			return false
		}
		total += target
	}
	return total == 100
}

// ProfileTarget returns the target percentage for a group under a profile.
// Unknown profiles fall back to the balanced profile.
func ProfileTarget(profile Profile, group AllocationGroup) float64 {
	targets, ok := profileTargets[profile]
	if !ok {
		targets = profileTargets[ProfileBalanced]
	}
	return targets[group]
}
