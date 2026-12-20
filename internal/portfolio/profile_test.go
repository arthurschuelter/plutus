package portfolio

import "testing"

func TestProfileTargetsSumTo100(t *testing.T) {
	groups := []AllocationGroup{
		AllocationGroupStocks,
		AllocationGroupFIIs,
		AllocationGroupFixedIncome,
		AllocationGroupInternational,
		AllocationGroupETFs,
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
		if total != 100 {
			t.Errorf("%s targets sum to %.2f, want 100", profile, total)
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
