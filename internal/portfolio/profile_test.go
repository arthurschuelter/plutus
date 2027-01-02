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
	for _, profile := range FixedProfiles {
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

func TestTargetsFor(t *testing.T) {
	custom := Targets{
		AllocationGroupStocks: 50, AllocationGroupFIIs: 10, AllocationGroupFixedIncome: 10,
		AllocationGroupTreasure: 10, AllocationGroupInternational: 15, AllocationGroupCrypto: 5,
	}
	if got := TargetsFor(ProfileCustom, custom); got[AllocationGroupStocks] != 50 {
		t.Errorf("custom targets = %v, want the stored set", got)
	}
	if got := TargetsFor(ProfileCustom, nil); got[AllocationGroupStocks] != 29 {
		t.Errorf("custom without targets = %v, want balanced", got)
	}
	if got := TargetsFor(ProfileAggressive, custom); got[AllocationGroupStocks] != 42 {
		t.Errorf("a fixed profile ignores custom targets, got %v", got)
	}
	// The returned set is a copy: changing it leaves the profile alone.
	TargetsFor(ProfileBalanced, nil)[AllocationGroupStocks] = 99
	if got := ProfileTarget(ProfileBalanced, AllocationGroupStocks); got != 29 {
		t.Errorf("balanced stocks = %v after editing a copy, want 29", got)
	}
}

func TestValidTargets(t *testing.T) {
	for _, profile := range FixedProfiles {
		if !ValidTargets(TargetsFor(profile, nil)) {
			t.Errorf("%s targets should be valid", profile)
		}
	}
	all := func(stocks float64) Targets {
		return Targets{AllocationGroupStocks: stocks, AllocationGroupFIIs: 0, AllocationGroupFixedIncome: 0,
			AllocationGroupTreasure: 0, AllocationGroupInternational: 0, AllocationGroupCrypto: 0}
	}
	if !ValidTargets(all(100)) {
		t.Error("100/0/0/0/0/0 should be valid")
	}
	bad := map[string]Targets{
		"sum 99":  all(99),
		"sum 101": all(101),
		"over 100": func() Targets {
			t := all(101)
			t[AllocationGroupFIIs] = -1
			return t
		}(),
		"fraction": func() Targets {
			t := all(99.5)
			t[AllocationGroupFIIs] = 0.5
			return t
		}(),
		"missing group": func() Targets { t := all(100); delete(t, AllocationGroupCrypto); return t }(),
		"unknown group": func() Targets { t := all(100); t["gold"] = 0; return t }(),
		"empty":         nil,
	}
	for name, targets := range bad {
		if ValidTargets(targets) {
			t.Errorf("%s: ValidTargets = true, want false", name)
		}
	}
}
