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
	groups := []AllocationGroup{
		AllocationGroupStocks,
		AllocationGroupFIIs,
		AllocationGroupFixedIncome,
		AllocationGroupInternational,
		AllocationGroupETFs,
		AllocationGroupCrypto,
	}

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
