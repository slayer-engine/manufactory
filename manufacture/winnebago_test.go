// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"errors"
	"math"
	"testing"
)

// epsilon is how near a bound must be to a figure to be it, in metres.
const epsilon = 1e-6

// TestTheWinnebagoKindIsOneGroupForEachOfFiveMaterials
//
//	tests: good.slots, good.Bounds
//	behaviour: a winnebago has five materials, stands on the ground and reaches 3.3 m
//	ft:id=manufacture.winnebago.the_winnebago_kind_is_one_group_for_each_of_five_materials
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheWinnebagoKindIsOneGroupForEachOfFiveMaterials(t *testing.T) {
	made := mustMake(t, "winnebago", 1)
	if got := len(made.slots()); got != 5 {
		t.Errorf("%d materials, want body, cab, tyre, glazing and entry", got)
	}
	bounds := made.Bounds()
	if math.Abs(bounds.Min.Y) > epsilon || bounds.Max.Y < 3.3-epsilon {
		t.Errorf("the winnebago spans %v to %v up, want the ground to "+
			"its roof", bounds.Min.Y, bounds.Max.Y)
	}
}

// TestTheWinnebagosWheelsAreOneMeshPlacedSixTimes
//
//	tests: makeOf
//	behaviour: one group has six members, the wheels, and the largest has seven
//	ft:id=manufacture.winnebago.the_winnebagos_wheels_are_one_mesh_placed_six_times
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheWinnebagosWheelsAreOneMeshPlacedSixTimes(t *testing.T) {
	made := mustMake(t, "winnebago", 1)
	most := 0
	for _, parts := range made.groupParts {
		most = max(most, parts)
	}
	if most != 7 {
		t.Errorf("the largest group has %d members, want the windows and "+
			"the windscreen, seven", most)
	}
	sixes := 0
	for _, parts := range made.groupParts {
		if parts == 6 {
			sixes++
		}
	}
	if sixes != 1 {
		t.Errorf("%d groups of six, want the one of wheels", sixes)
	}
}

// TestAWinnebagoNeedsASownSeed
//
//	tests: winnebagoRow.made
//	behaviour: a winnebago from an empty seed is refused with errGood
//	ft:id=manufacture.winnebago.a_winnebago_needs_a_sown_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAWinnebagoNeedsASownSeed(t *testing.T) {
	if _, err := (winnebagoRow{}).made(seed{}); !errors.Is(err, errGood) {
		t.Errorf("an unsown seed made a winnebago: %v", err)
	}
}

// TestAWinnebagoIsMadeAtEveryDetailLevel
//
//	tests: winnebagoRow.madeAt
//	behaviour: a winnebago is made at hull, clumps, quick and demo
//	ft:id=manufacture.winnebago.a_winnebago_is_made_at_every_detail_level
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAWinnebagoIsMadeAtEveryDetailLevel(t *testing.T) {
	for _, level := range []string{"hull", "clumps", "quick", "demo"} {
		if _, err := (winnebagoRow{}).madeAt(sow(1), level); err != nil {
			t.Errorf("%s: %v", level, err)
		}
	}
}

// TestAWinnebagoAtNoDetailLevelIsRefused
//
//	tests: winnebagoRow.madeAt
//	behaviour: a winnebago is refused at a detail level called bespoke
//	ft:id=manufacture.winnebago.a_winnebago_at_no_detail_level_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAWinnebagoAtNoDetailLevelIsRefused(t *testing.T) {
	if _, err := (winnebagoRow{}).madeAt(sow(1), "bespoke"); err == nil {
		t.Error("a winnebago was made at a level no data names")
	}
}
