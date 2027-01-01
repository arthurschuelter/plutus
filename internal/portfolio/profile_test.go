package portfolio

import (
	"math"
	"testing"
)

func TestValidProfile(t *testing.T) {
	for _, profile := range Profiles {
		if !ValidProfile(profile) {
			t.Errorf("ValidProfile(%q) = false, want true", profile)
		}
		if got := NormalizeProfile(profile); got != profile {
			t.Errorf("NormalizeProfile(%q) = %q", profile, got)
		}
	}
	if ValidProfile(Profile("unknown")) {
		t.Error("ValidProfile(unknown) = true, want false")
	}
	if got := NormalizeProfile(Profile("unknown")); got != ProfileBalanced {
		t.Errorf("NormalizeProfile(unknown) = %q, want %q", got, ProfileBalanced)
	}
}

func TestProfileTargetsSumTo100(t *testing.T) {
	groups := AllocationGroups

	wantCrypto := map[Profile]float64{
		ProfileConservative: 1,
		ProfileBalanced:     3,
		ProfileAggressive:   5,
	}
	for _, profile := range Profiles {
		var total float64
		for _, group := range groups {
			target := ProfileTarget(profile, group)
			if target <= 0 {
				t.Errorf("%s/%s target = %.2f, want > 0", profile, group, target)
			}
			total += target
		}
		if math.Abs(total-100) > 0.001 {
			t.Errorf("%s targets sum to %.2f, want 100", profile, total)
		}
		if crypto := ProfileTarget(profile, AllocationGroupCrypto); crypto != wantCrypto[profile] {
			t.Errorf("%s crypto target = %.2f, want %.2f", profile, crypto, wantCrypto[profile])
		}
	}
}

func TestProfileTargetFallsBackToBalanced(t *testing.T) {
	got := ProfileTarget(Profile("unknown"), AllocationGroupStocks)
	want := ProfileTarget(ProfileBalanced, AllocationGroupStocks)
	if got != want {
		t.Errorf("fallback target = %.2f, want %.2f", got, want)
	}
}

func TestProfileTargetsAfterETFSplit(t *testing.T) {
	// Treasure's target is half of the former fixed income target.
	want := map[Profile][]float64{ // stocks, FIIs, fixed income, treasure, international, crypto
		ProfileConservative: {9, 14, 34, 34, 8, 1},
		ProfileBalanced:     {29, 20, 17, 17, 14, 3},
		ProfileAggressive:   {42, 13, 6, 7, 27, 5},
	}
	for profile, targets := range want {
		for i, group := range AllocationGroups {
			if got := ProfileTarget(profile, group); got != targets[i] {
				t.Errorf("%s/%s = %v, want %v", profile, group, got, targets[i])
			}
		}
	}
}

func TestExposure(t *testing.T) {
	for _, tc := range []struct {
		class  AssetClass
		stored AllocationGroup
		want   AllocationGroup
		ok     bool
	}{
		{ClassStock, "", AllocationGroupStocks, true},
		{ClassStock, AllocationGroupInternational, AllocationGroupStocks, true}, // only ETFs use the stored value
		{ClassFII, "", AllocationGroupFIIs, true},
		{ClassTreasure, "", AllocationGroupTreasure, true},
		{ClassCDB, "", AllocationGroupFixedIncome, true},
		{ClassETF, AllocationGroupTreasure, AllocationGroupTreasure, true},
		{ClassGlobal, "", AllocationGroupInternational, true},
		{ClassCrypto, "", AllocationGroupCrypto, true},
		{ClassETF, AllocationGroupInternational, AllocationGroupInternational, true},
		{ClassETF, AllocationGroupFixedIncome, AllocationGroupFixedIncome, true},
		{ClassETF, "", "", false},
		{ClassETF, "etfs", "etfs", false},
		{AssetClass("gold"), "", "", false},
	} {
		got, ok := Exposure(tc.class, tc.stored)
		if got != tc.want || ok != tc.ok {
			t.Errorf("Exposure(%s, %q) = (%q, %v), want (%q, %v)", tc.class, tc.stored, got, ok, tc.want, tc.ok)
		}
	}
}
