package portfolio

import "errors"

// Profile identifies an investor profile used to define allocation targets.
type Profile string

const (
	ProfileConservative Profile = "conservative"
	ProfileBalanced     Profile = "balanced"
	ProfileAggressive   Profile = "aggressive"
)

// Profiles lists the available investor profiles in display order.
var Profiles = []Profile{
	ProfileConservative,
	ProfileBalanced,
	ProfileAggressive,
}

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

// AllocationGroup identifies a top-level portfolio allocation group.
type AllocationGroup string

const (
	AllocationGroupStocks        AllocationGroup = "stocks"
	AllocationGroupFIIs          AllocationGroup = "fiis"
	AllocationGroupFixedIncome   AllocationGroup = "fixed_income"
	AllocationGroupInternational AllocationGroup = "international"
	AllocationGroupETFs          AllocationGroup = "etfs"
	AllocationGroupCrypto        AllocationGroup = "crypto"
)

var profileTargets = map[Profile]map[AllocationGroup]float64{
	ProfileConservative: {
		AllocationGroupStocks:        5,
		AllocationGroupFIIs:          10,
		AllocationGroupFixedIncome:   64,
		AllocationGroupInternational: 5,
		AllocationGroupETFs:          15,
		AllocationGroupCrypto:        1,
	},
	ProfileBalanced: {
		AllocationGroupStocks:        24,
		AllocationGroupFIIs:          15,
		AllocationGroupFixedIncome:   29,
		AllocationGroupInternational: 10,
		AllocationGroupETFs:          19,
		AllocationGroupCrypto:        3,
	},
	ProfileAggressive: {
		AllocationGroupStocks:        38,
		AllocationGroupFIIs:          9,
		AllocationGroupFixedIncome:   10,
		AllocationGroupInternational: 24,
		AllocationGroupETFs:          14,
		AllocationGroupCrypto:        5,
	},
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
