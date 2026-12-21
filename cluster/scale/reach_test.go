// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package scale_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/cluster/scale"
)

// What the reach tests read, each picked by the cluster work,
// 2026-12-14, unless it says it is defined.
const (
	// reachBelowMost is a value on the stopped scale a hundredth of a
	// range below Most, on the second piece. Picked: its place, worked by
	// hand on the piece from (25, -45) to (100, 135), whose slope is
	// 180 / 75 = 2.4 degrees a unit, is 135 - 2.4 = 132.6.
	reachBelowMost      = 99.0
	reachPlaceBelowMost = 132.6

	// lastStopAt is where the stopped scale's last stop falls. Defined:
	// it is stoppedEnd, the place the scale is made with for Most.
	lastStopAt = 135.0

	// aboveMiddle is a value of the tachometer a quarter of its range
	// past the middle. Picked: 6000 over 8000 is a share of 0.75.
	aboveMiddle   = 6000.0
	shareAbove    = 0.75
	middleOfRange = 4000.0
	shareMiddle   = 0.5

	// roundedMost, roundedStep and roundedTravel are a scale whose third
	// step of a tenth, 3 * 0.1, is 0.30000000000000004 in binary, a hair
	// past Most. Picked: so Ticks must put the last major on Most itself.
	// The travel of 30 degrees puts a value at a hundred times itself.
	roundedMost   = 0.3
	roundedStep   = 0.1
	roundedTravel = 30.0

	// shortMost, shortStepSize and shortTravel are a scale whose step
	// does not reach Most. Picked: three steps of 0.3 are 0.9, a tenth
	// short of Most at one, so the last major is not moved to Most.
	shortMost     = 1.0
	shortStepSize = 0.3
	shortTravel   = 100.0

	// lastShortValue is where the last major tick of the short scale
	// falls. Defined: three steps of 0.3 make 0.9.
	lastShortValue = 0.9

	// roundedMajors is how many major ticks the rounded scale has.
	// Defined: 0, 0.1, 0.2 and 0.3, four.
	roundedMajors = 4

	// shortMajors is how many major ticks the short scale has. Defined:
	// 0, 0.3, 0.6 and 0.9, four.
	shortMajors = 4

	// exactTolerance is how far a tick may be from the value worked out,
	// in the check that it is not moved. Picked: 1e-12, far above the
	// rounding of one product and far below the tenth that Most is off.
	exactTolerance = 1e-12
)

// TestAValueThatIsNoNumberOnAnUnevenScaleFallsAtTheLastStop
//
//	tests: Scale.At
//	behaviour: on stops, a value that is no number falls at the last stop's place
//	added: 2026-12-15
//
//	ft:id=cluster.scale.reach.a_value_that_is_no_number_on_an_uneven_scale_falls_at_the_last_stop
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAValueThatIsNoNumberOnAnUnevenScaleFallsAtTheLastStop(
	t *testing.T) {
	// Worked by hand: no number is past no piece, as it is not at or below
	// any stop's value, so it falls where the last stop does, 135.
	if got := stopped().At(math.NaN()); !near(got, lastStopAt,
		angleTolerance) {
		t.Errorf("At(NaN) = %v, want %v", got, lastStopAt)
	}
}

// TestAValueJustBelowMostOnAnUnevenScaleFallsOnItsPiece
//
//	tests: Scale.At
//	behaviour: on stops, a value just below Most falls on its piece, short of the last stop's place
//	anti-test of: TestAValueThatIsNoNumberOnAnUnevenScaleFallsAtTheLastStop
//	added: 2026-12-15
//
//	ft:id=cluster.scale.reach.a_value_just_below_most_on_an_uneven_scale_falls_on_its_piece
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAValueJustBelowMostOnAnUnevenScaleFallsOnItsPiece(t *testing.T) {
	// Worked by hand: -45 + 2.4 * (99 - 25) = -45 + 177.6 = 132.6.
	if got := stopped().At(reachBelowMost); !near(got, reachPlaceBelowMost,
		angleTolerance) {
		t.Errorf("At(%v) = %v, want %v", reachBelowMost, got, reachPlaceBelowMost)
	}
}

// TestAScaleThatDoesNotValidateHasNoShare
//
//	tests: Scale.Share
//	behaviour: a scale that does not validate has a share of nought, whatever the value
//	added: 2026-12-15
//
//	ft:id=cluster.scale.reach.a_scale_that_does_not_validate_has_no_share
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAScaleThatDoesNotValidateHasNoShare(t *testing.T) {
	for name, s := range invalidScales {
		for _, value := range invalidValues {
			if got := s.Share(value); got != 0 {
				t.Errorf("%s: Share(%v) = %v, want nought", name, value, got)
			}
		}
	}
}

// TestAScaleThatValidatesHasAShareOfItsValues
//
//	tests: Scale.Share
//	behaviour: the tachometer, which validates, has shares of a half at 4000 and three quarters at 6000
//	anti-test of: TestAScaleThatDoesNotValidateHasNoShare
//	added: 2026-12-15
//
//	ft:id=cluster.scale.reach.a_scale_that_validates_has_a_share_of_its_values
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAScaleThatValidatesHasAShareOfItsValues(t *testing.T) {
	// Worked by hand: v / 8000, so 4000 is 0.5 and 6000 is 0.75.
	checkShare(t, "tachometer", tachometer(), []share{
		{middleOfRange, shareMiddle}, {aboveMiddle, shareAbove},
	})
}

// TestAMajorStepThatRoundsPastMostGivesTheLastTickAtMostItself
//
//	tests: Scale.Ticks
//	behaviour: a last step a hair past Most through rounding gives a last major tick of Most exactly
//	added: 2026-12-15
//
//	ft:id=cluster.scale.reach.a_major_step_that_rounds_past_most_gives_the_last_tick_at_most_itself
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMajorStepThatRoundsPastMostGivesTheLastTickAtMostItself(
	t *testing.T) {
	// Worked by hand: four majors, at 0, 0.1, 0.2 and 0.3. The last is 3
	// steps of a tenth, 0.30000000000000004, which is moved to Most, 0.3.
	got := scale.Scale{Most: roundedMost, Travel: roundedTravel,
		Major: roundedStep, Minor: 1}.Ticks()
	if len(got) != roundedMajors {
		t.Fatalf("%d ticks, want %d: %+v", len(got), roundedMajors, got)
	}
	if last := got[len(got)-1]; last.Value != roundedMost {
		t.Errorf("last tick at %v, want exactly %v", last.Value,
			roundedMost)
	}
}

// TestAMajorStepThatFallsShortOfMostLeavesTheLastTickWhereItFalls
//
//	tests: Scale.Ticks
//	behaviour: a last step a tenth short of Most is a last major tick of 0.9, not moved to Most
//	anti-test of: TestAMajorStepThatRoundsPastMostGivesTheLastTickAtMostItself
//	added: 2026-12-15
//
//	ft:id=cluster.scale.reach.a_major_step_that_falls_short_of_most_leaves_the_last_tick_where_it_falls
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMajorStepThatFallsShortOfMostLeavesTheLastTickWhereItFalls(
	t *testing.T) {
	// Worked by hand: majors at 0, 0.3, 0.6 and 0.9; 0.9 is a tenth below
	// Most, so it is not moved to Most.
	got := scale.Scale{Most: shortMost, Travel: shortTravel,
		Major: shortStepSize, Minor: 1}.Ticks()
	if len(got) != shortMajors {
		t.Fatalf("%d ticks, want %d: %+v", len(got), shortMajors, got)
	}
	if last := got[len(got)-1]; !near(last.Value, lastShortValue,
		exactTolerance) {
		t.Errorf("last tick at %v, want %v", last.Value, lastShortValue)
	}
}
