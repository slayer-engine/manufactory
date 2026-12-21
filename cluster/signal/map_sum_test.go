// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package signal_test

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/cluster/signal"
)

// The numbers the map tests use. Picked by the cluster work, 2026-12-14:
// a scale of 2 and an offset of 4 give different answers if taken in the
// other order, and the bounds of 0 and 8 sit where a clamp done before
// the scale, or before the offset, would give yet different answers.
const (
	mapScale  = 2.0
	mapOffset = 4.0
	mapLeast  = 0.0
	mapMost   = 8.0
)

// theMap is a map of a constant with the numbers above, clamped or not.
func theMap(of float64, clamp bool) signal.Map {
	return signal.Map{Of: signal.Const(of), Scale: mapScale,
		Offset: mapOffset, Least: mapLeast, Most: mapMost, Clamp: clamp}
}

// TestAMapScalesThenMovesTheValue
//
//	tests: Map.At
//	behaviour: a map gives the value times the scale, plus the offset, in that order
//	added: 2026-12-14
//
//	ft:id=cluster.signal.map_sum.a_map_scales_then_moves_the_value
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMapScalesThenMovesTheValue(test *testing.T) {
	// Worked: value*2 + 4, not (value+4)*2.
	//   3:  3*2 + 4  = 10   (the other order: 7*2 = 14)
	//   -1: -1*2 + 4 = 2    (the other order: 3*2 = 6)
	expectAt(test, "map", theMap(3, false), 0, 10)
	expectAt(test, "map", theMap(-1, false), 0, 2)
}

// TestAMapWithTheScaleAndOffsetSwappedGivesAnotherValue
//
//	tests: Map.At
//	behaviour: with scale 4 and offset 2 the same value maps to another number
//	anti-test of: TestAMapScalesThenMovesTheValue
//	added: 2026-12-14
//
//	ft:id=cluster.signal.map_sum.a_map_with_the_scale_and_offset_swapped_gives_another_value
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMapWithTheScaleAndOffsetSwappedGivesAnotherValue(test *testing.T) {
	// Worked: value*4 + 2.
	//   3: 3*4 + 2 = 14   (the other order: (3+2)*4 = 20)
	// and 14 is not the 10 of scale 2, offset 4.
	swapped := signal.Map{Of: signal.Const(3), Scale: mapOffset,
		Offset: mapScale}
	expectAt(test, "swapped map", swapped, 0, 14)
}

// TestAMapClampsAfterScalingAndMoving
//
//	tests: Map.At
//	behaviour: with Clamp set a map is held between Least and Most after scale and offset
//	added: 2026-12-14
//
//	ft:id=cluster.signal.map_sum.a_map_clamps_after_scaling_and_moving
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMapClampsAfterScalingAndMoving(test *testing.T) {
	// Worked: value*2 + 4, then held to [0, 8].
	//   3:  10 is above 8, so 8   (clamp first: 3 stays, then 10)
	//   -3: -2 is below 0, so 0   (clamp first: 0, then 4)
	//   1:  6 is inside, so 6
	//   2:  8 is on the bound, so 8
	//   -2: 0 is on the bound, so 0
	expectAt(test, "high", theMap(3, true), 0, 8)
	expectAt(test, "low", theMap(-3, true), 0, 0)
	expectAt(test, "inside", theMap(1, true), 0, 6)
	expectAt(test, "on Most", theMap(2, true), 0, 8)
	expectAt(test, "on Least", theMap(-2, true), 0, 0)
}

// TestAMapNotAskedToClampLeavesTheValuePastItsBounds
//
//	tests: Map.At
//	behaviour: with Clamp not set a map ignores Least and Most
//	anti-test of: TestAMapClampsAfterScalingAndMoving
//	added: 2026-12-14
//
//	ft:id=cluster.signal.map_sum.a_map_not_asked_to_clamp_leaves_the_value_past_its_bounds
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMapNotAskedToClampLeavesTheValuePastItsBounds(test *testing.T) {
	// Worked: the same inputs as the clamping test, bounds still given:
	//   3:  3*2 + 4  = 10
	//   -3: -3*2 + 4 = -2
	expectAt(test, "high", theMap(3, false), 0, 10)
	expectAt(test, "low", theMap(-3, false), 0, -2)
}

// TestAMapAsksItsSignalAtTheTimeItIsAsked
//
//	tests: Map.At
//	behaviour: a map of a changing signal follows it through the scale and offset
//	added: 2026-12-14
//
//	ft:id=cluster.signal.map_sum.a_map_asks_its_signal_at_the_time_it_is_asked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMapAsksItsSignalAtTheTimeItIsAsked(test *testing.T) {
	// Worked: the ramp is 0 to 10 over 10s from 0, so it is t in seconds.
	// The map is -1*value + 5.
	//   0s:  -0 + 5  = 5
	//   5s:  -5 + 5  = 0
	//   10s: -10 + 5 = -5
	ramp := signal.Ramp{From: 0, To: 10, Over: 10 * time.Second}
	mapped := signal.Map{Of: ramp, Scale: -1, Offset: 5}
	expectAt(test, "map of ramp", mapped, 0, 5)
	expectAt(test, "map of ramp", mapped, 5*time.Second, 0)
	expectAt(test, "map of ramp", mapped, 10*time.Second, -5)
}

// TestAMapOfAConstantDoesNotChangeWithTime
//
//	tests: Map.At
//	behaviour: a map of a constant is one value at every time
//	anti-test of: TestAMapAsksItsSignalAtTheTimeItIsAsked
//	added: 2026-12-14
//
//	ft:id=cluster.signal.map_sum.a_map_of_a_constant_does_not_change_with_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMapOfAConstantDoesNotChangeWithTime(test *testing.T) {
	// Worked: -1*3 + 5 = 2 whatever the time asked.
	mapped := signal.Map{Of: signal.Const(3), Scale: -1, Offset: 5}
	for _, at := range constantTimes {
		expectAt(test, "map of constant", mapped, at, 2)
	}
}

// TestAMapOfASignalWithFiniteNumbersIsAccepted
//
//	tests: Map.Validate
//	behaviour: a signal with finite scale and offset validates, and bounds matter only when clamping
//	added: 2026-12-14
//
//	ft:id=cluster.signal.map_sum.a_map_of_a_signal_with_finite_numbers_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMapOfASignalWithFiniteNumbersIsAccepted(test *testing.T) {
	// Worked: every case has a signal and a finite scale and offset. The
	// bounds are only looked at when Clamp is set: so not-clamping
	// accepts NaN bounds and Least above Most, and clamping accepts
	// Least equal to Most, which holds the value to one number.
	nan := math.NaN()
	of := signal.Const(1)
	cases := map[string]signal.Map{
		"plain":                    {Of: of, Scale: 2, Offset: 4},
		"zero scale":               {Of: of, Scale: 0, Offset: 4},
		"negative scale":           {Of: of, Scale: -2, Offset: -4},
		"clamped":                  theMap(1, true),
		"not clamping, NaN bounds": {Of: of, Scale: 1, Least: nan, Most: nan},
		"not clamping, Least over": {Of: of, Scale: 1, Least: 1, Most: 0},
		"clamping, equal bounds": {Of: of, Scale: 1, Least: 3, Most: 3,
			Clamp: true},
	}
	for name, mapped := range cases {
		expectAccepted(test, name, mapped.Validate())
	}
}

// TestAMapWithNoSignalOrBadNumbersIsRefused
//
//	tests: Map.Validate
//	behaviour: no signal, a non-finite scale or offset, or bad bounds when clamping are refused
//	anti-test of: TestAMapOfASignalWithFiniteNumbersIsAccepted
//	added: 2026-12-14
//
//	ft:id=cluster.signal.map_sum.a_map_with_no_signal_or_bad_numbers_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMapWithNoSignalOrBadNumbersIsRefused(test *testing.T) {
	// Worked: each case undoes one thing the accepted test allows: no
	// signal, NaN or infinity in the scale or offset, and, with Clamp
	// set, a NaN or infinite bound or Least above Most (1 over 0).
	of := signal.Const(1)
	nan, inf := math.NaN(), math.Inf(1)
	clamped := func(least, most float64) signal.Map {
		return signal.Map{Of: of, Scale: 1, Least: least, Most: most,
			Clamp: true}
	}
	cases := []struct {
		name   string
		mapped signal.Map
		field  string
	}{
		{"no signal", signal.Map{Scale: 1}, ""},
		{"Scale NaN", signal.Map{Of: of, Scale: nan}, "Scale"},
		{"Scale +Inf", signal.Map{Of: of, Scale: inf}, "Scale"},
		{"Scale -Inf", signal.Map{Of: of, Scale: -inf}, "Scale"},
		{"Offset NaN", signal.Map{Of: of, Scale: 1, Offset: nan}, "Offset"},
		{"Offset +Inf", signal.Map{Of: of, Scale: 1, Offset: inf}, "Offset"},
		{"Offset -Inf", signal.Map{Of: of, Scale: 1, Offset: -inf}, "Offset"},
		{"Least NaN", clamped(nan, 1), "Least"},
		{"Least -Inf", clamped(-inf, 1), "Least"},
		{"Least +Inf", clamped(inf, inf), ""},
		{"Most NaN", clamped(0, nan), "Most"},
		{"Most +Inf", clamped(0, inf), "Most"},
		{"Least over Most", clamped(1, 0), ""},
	}
	for _, each := range cases {
		expectRefused(test, each.name, each.mapped.Validate(), each.field)
	}
}

// The members of the sums the sum tests use. Picked by the cluster work,
// 2026-12-14: 1.5, 2 and a ramp of 0 to 10 over ten seconds are easy to
// add by hand, and none is nought.
const (
	sumFirst  = 1.5
	sumSecond = 2.0
)

// TestASumAddsItsSignals
//
//	tests: Sum.At
//	behaviour: a sum is its members' values added, at the time asked
//	added: 2026-12-14
//
//	ft:id=cluster.signal.map_sum.a_sum_adds_its_signals
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASumAddsItsSignals(test *testing.T) {
	// Worked: the ramp is t in seconds on 0..10s, so
	//   0s:  1.5 + 2 + 0  = 3.5
	//   5s:  1.5 + 2 + 5  = 8.5
	//   10s: 1.5 + 2 + 10 = 13.5
	sum := signal.Sum{signal.Const(sumFirst), signal.Const(sumSecond),
		signal.Ramp{From: 0, To: 10, Over: 10 * time.Second}}
	expectAt(test, "sum", sum, 0, 3.5)
	expectAt(test, "sum", sum, 5*time.Second, 8.5)
	expectAt(test, "sum", sum, 10*time.Second, 13.5)
}

// TestASumTakesNegativeMembersAwayAndIsNotTheirLargest
//
//	tests: Sum.At
//	behaviour: negative members subtract from a sum, which is not a maximum or an average
//	anti-test of: TestASumAddsItsSignals
//	added: 2026-12-14
//
//	ft:id=cluster.signal.map_sum.a_sum_takes_negative_members_away_and_is_not_their_largest
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASumTakesNegativeMembersAwayAndIsNotTheirLargest(test *testing.T) {
	// Worked: 4 + -1 = 3 (a maximum would say 4, an average 1.5).
	// -4 + -1 = -5 (a magnitude would say 5). One member, 7, is 7.
	expectAt(test, "sum", signal.Sum{signal.Const(4), signal.Const(-1)}, 0, 3)
	expectAt(test, "sum", signal.Sum{signal.Const(-4), signal.Const(-1)}, 0,
		-5)
	expectAt(test, "sum", signal.Sum{signal.Const(7)}, 0, 7)
}

// TestANilMemberOfASumAddsNought
//
//	tests: Sum.At
//	behaviour: a nil member of a sum adds nought, wherever it stands
//	added: 2026-12-14
//
//	ft:id=cluster.signal.map_sum.a_nil_member_of_a_sum_adds_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANilMemberOfASumAddsNought(test *testing.T) {
	// Worked: 2 + nought + 3 = 5. A sum of only nil members is 0.
	expectAt(test, "sum", signal.Sum{signal.Const(2), nil, signal.Const(3)},
		0, 5)
	expectAt(test, "sum", signal.Sum{nil, nil}, time.Second, 0)
	expectAt(test, "sum", signal.Sum{nil}, 0, 0)
}

// TestTheMembersAroundANilMemberAreStillAdded
//
//	tests: Sum.At
//	behaviour: members before and after a nil member still add their own values
//	anti-test of: TestANilMemberOfASumAddsNought
//	added: 2026-12-14
//
//	ft:id=cluster.signal.map_sum.the_members_around_a_nil_member_are_still_added
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheMembersAroundANilMemberAreStillAdded(test *testing.T) {
	// Worked: nil, 7 gives 7. 7, nil gives 7. nil, 7, nil, -2 gives
	// 7 - 2 = 5. A member is not nought because a nil stands near it.
	expectAt(test, "nil first", signal.Sum{nil, signal.Const(7)}, 0, 7)
	expectAt(test, "nil last", signal.Sum{signal.Const(7), nil}, 0, 7)
	expectAt(test, "nil between", signal.Sum{nil, signal.Const(7), nil,
		signal.Const(-2)}, 0, 5)
}

// TestASumOfAtLeastOneSignalAndNoNilIsAccepted
//
//	tests: Sum.Validate
//	behaviour: a sum with one or more signals, none nil, validates
//	added: 2026-12-14
//
//	ft:id=cluster.signal.map_sum.a_sum_of_at_least_one_signal_and_no_nil_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASumOfAtLeastOneSignalAndNoNilIsAccepted(test *testing.T) {
	// Worked: the doc asks for at least one signal and none nil, which
	// both of these are.
	expectAccepted(test, "one signal", signal.Sum{signal.Const(1)}.Validate())
	expectAccepted(test, "three signals", signal.Sum{signal.Const(1),
		signal.Ramp{}, signal.Wobble{Amplitude: 1, Hz: 1}}.Validate())
}

// TestAnEmptySumOrOneWithANilMemberIsRefused
//
//	tests: Sum.Validate
//	behaviour: a sum with no signals, or any nil member, is refused
//	anti-test of: TestASumOfAtLeastOneSignalAndNoNilIsAccepted
//	added: 2026-12-14
//
//	ft:id=cluster.signal.map_sum.an_empty_sum_or_one_with_a_nil_member_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnEmptySumOrOneWithANilMemberIsRefused(test *testing.T) {
	// Worked: each case is an accepted sum with one thing undone: no
	// signals (nil and empty), or one signal replaced by nil, first, last
	// or alone.
	cases := map[string]signal.Sum{
		"nil sum":       nil,
		"empty sum":     {},
		"nil alone":     {nil},
		"nil first":     {nil, signal.Const(1)},
		"nil last":      {signal.Const(1), nil},
		"nil in middle": {signal.Const(1), nil, signal.Const(2)},
	}
	for name, sum := range cases {
		expectRefused(test, name, sum.Validate(), "")
	}
}
