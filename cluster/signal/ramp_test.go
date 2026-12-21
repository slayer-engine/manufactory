// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package signal_test

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/cluster/signal"
)

// The ramp the ramp tests use runs from 10 to 30 over eight seconds,
// beginning at four. Picked by the cluster work, 2026-12-14: the values
// are far from nought and from one another, the run is long enough to
// work quarters by hand, and 20 over 8 is a slope of 2.5 a second, which
// binary floating point holds exactly.
const (
	rampFrom  = 10.0
	rampTo    = 30.0
	rampStart = 4 * time.Second
	rampOver  = 8 * time.Second
)

// theRamp is the ramp above.
func theRamp() signal.Ramp {
	return signal.Ramp{From: rampFrom, To: rampTo, Start: rampStart,
		Over: rampOver}
}

// aMoment is a short time to look just beside a corner of a ramp. Picked
// by the cluster work, 2026-12-14: a millisecond is a thousandth of a
// second, so beside a corner the line has moved a slope times 0.001, a
// size far above the tolerance and far below a step.
const aMoment = time.Millisecond

// TestARampHoldsFromUntilItStarts
//
//	tests: Ramp.At
//	behaviour: a ramp is its From value at times up to and including its Start
//	added: 2026-12-14
//
//	ft:id=cluster.signal.ramp.a_ramp_holds_from_until_it_starts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARampHoldsFromUntilItStarts(test *testing.T) {
	// Worked: until Start the value is From, 10. At Start the line has
	// gone no way along, so it is still 10.
	ramp := theRamp()
	for _, at := range []time.Duration{0, time.Second, rampStart - aMoment,
		rampStart} {
		expectAt(test, "ramp", ramp, at, rampFrom)
	}
}

// TestARampHasLeftFromOnceItHasStarted
//
//	tests: Ramp.At
//	behaviour: just after its Start a ramp has moved off From along the line
//	anti-test of: TestARampHoldsFromUntilItStarts
//	added: 2026-12-14
//
//	ft:id=cluster.signal.ramp.a_ramp_has_left_from_once_it_has_started
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARampHasLeftFromOnceItHasStarted(test *testing.T) {
	// Worked: the line is 10 + 20*(t-4s)/8s. A millisecond after Start
	// that is 10 + 20*0.001/8 = 10 + 0.0025 = 10.0025. A second after
	// Start it is 10 + 20*1/8 = 10 + 2.5 = 12.5.
	ramp := theRamp()
	expectAt(test, "ramp", ramp, rampStart+aMoment, 10.0025)
	expectAt(test, "ramp", ramp, rampStart+time.Second, 12.5)
	if ramp.At(rampStart+aMoment) == rampFrom {
		test.Errorf("ramp is still held at From just after Start")
	}
}

// TestARampIsToFromTheEndOfItsRunOn
//
//	tests: Ramp.At
//	behaviour: a ramp is its To value from Start plus Over, and for ever after
//	added: 2026-12-14
//
//	ft:id=cluster.signal.ramp.a_ramp_is_to_from_the_end_of_its_run_on
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARampIsToFromTheEndOfItsRunOn(test *testing.T) {
	// Worked: Start+Over = 4s + 8s = 12s. From then the value is To, 30.
	ramp := theRamp()
	for _, at := range []time.Duration{rampStart + rampOver,
		rampStart + rampOver + aMoment, 100 * time.Second,
		1000 * time.Hour} {
		expectAt(test, "ramp", ramp, at, rampTo)
	}
}

// TestARampHasNotReachedToJustBeforeTheEnd
//
//	tests: Ramp.At
//	behaviour: just before Start plus Over a ramp is short of To by the line's slope
//	anti-test of: TestARampIsToFromTheEndOfItsRunOn
//	added: 2026-12-14
//
//	ft:id=cluster.signal.ramp.a_ramp_has_not_reached_to_just_before_the_end
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARampHasNotReachedToJustBeforeTheEnd(test *testing.T) {
	// Worked: a millisecond before 12s the line is 10 + 20*(7.999/8) =
	// 30 - 20*0.001/8 = 30 - 0.0025 = 29.9975, and not 30.
	ramp := theRamp()
	expectAt(test, "ramp", ramp, rampStart+rampOver-aMoment, 29.9975)
	if ramp.At(rampStart+rampOver-aMoment) == rampTo {
		test.Errorf("ramp has reached To before the end of its run")
	}
}

// TestARampRunsStraightBetweenItsEnds
//
//	tests: Ramp.At
//	behaviour: between Start and Start plus Over a ramp rises in a straight line
//	added: 2026-12-14
//
//	ft:id=cluster.signal.ramp.a_ramp_runs_straight_between_its_ends
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARampRunsStraightBetweenItsEnds(test *testing.T) {
	// Worked: value = 10 + 20*(t-4s)/8s.
	//   6s:  fraction 2/8 = 0.25, 10 + 20*0.25 = 15
	//   8s:  fraction 4/8 = 0.5,  10 + 20*0.5  = 20 (the midpoint)
	//   10s: fraction 6/8 = 0.75, 10 + 20*0.75 = 25
	ramp := theRamp()
	expectAt(test, "ramp", ramp, 6*time.Second, 15)
	expectAt(test, "ramp", ramp, 8*time.Second, 20)
	expectAt(test, "ramp", ramp, 10*time.Second, 25)
}

// TestAFallingRampRunsDownTheLineFromFromToTo
//
//	tests: Ramp.At
//	behaviour: a ramp whose To is below its From falls along the straight line
//	anti-test of: TestARampRunsStraightBetweenItsEnds
//	added: 2026-12-14
//
//	ft:id=cluster.signal.ramp.a_falling_ramp_runs_down_the_line_from_from_to_to
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFallingRampRunsDownTheLineFromFromToTo(test *testing.T) {
	// Worked: from 30 to 10 over the same run, value = 30 - 20*frac.
	//   6s:  30 - 20*0.25 = 25
	//   8s:  30 - 20*0.5  = 20
	//   10s: 30 - 20*0.75 = 15
	// The line is not the rising one: 25 and 15 swap places with it.
	ramp := signal.Ramp{From: rampTo, To: rampFrom, Start: rampStart,
		Over: rampOver}
	expectAt(test, "falling ramp", ramp, 6*time.Second, 25)
	expectAt(test, "falling ramp", ramp, 8*time.Second, 20)
	expectAt(test, "falling ramp", ramp, 10*time.Second, 15)
}

// stepStart is when the stepping ramp steps. Picked by the cluster work,
// 2026-12-14: three seconds, so there is room before it and after.
const stepStart = 3 * time.Second

// Values of the stepping ramp. Picked by the cluster work, 2026-12-14:
// two apart values with distinct digits so a mix-up shows.
const (
	stepFrom = 2.0
	stepTo   = 7.0
)

// TestARampWithNoOverStepsAtItsStart
//
//	tests: Ramp.At
//	behaviour: a ramp with no Over is From until Start and To from Start on
//	added: 2026-12-14
//
//	ft:id=cluster.signal.ramp.a_ramp_with_no_over_steps_at_its_start
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARampWithNoOverStepsAtItsStart(test *testing.T) {
	// Worked: Over is nought, so there is no line, only the step. One
	// tick before 3s it is From, 2. At 3s it is To, 7, and stays so.
	ramp := signal.Ramp{From: stepFrom, To: stepTo, Start: stepStart}
	expectAt(test, "step", ramp, 0, stepFrom)
	expectAt(test, "step", ramp, stepStart-time.Nanosecond, stepFrom)
	expectAt(test, "step", ramp, stepStart, stepTo)
	expectAt(test, "step", ramp, stepStart+time.Nanosecond, stepTo)
	expectAt(test, "step", ramp, 100*time.Second, stepTo)
}

// TestARampWithSomeOverDoesNotStepAtItsStart
//
//	tests: Ramp.At
//	behaviour: a ramp with an Over is still From at Start and part-way at half its Over
//	anti-test of: TestARampWithNoOverStepsAtItsStart
//	added: 2026-12-14
//
//	ft:id=cluster.signal.ramp.a_ramp_with_some_over_does_not_step_at_its_start
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARampWithSomeOverDoesNotStepAtItsStart(test *testing.T) {
	// Worked: with Over of 2s the line is 2 + 5*(t-3s)/2s. At 3s that is
	// 2. A second later (3s + half of Over) it is 2 + 5*0.5 = 4.5.
	const over = 2 * time.Second // picked, 2026-12-14: half of it is a second
	ramp := signal.Ramp{From: stepFrom, To: stepTo, Start: stepStart,
		Over: over}
	expectAt(test, "ramp", ramp, stepStart, stepFrom)
	expectAt(test, "ramp", ramp, stepStart+over/2, 4.5)
	expectAt(test, "ramp", ramp, stepStart+over, stepTo)
}

// The ramp that begins before the scene does. Picked by the cluster
// work, 2026-12-14: it begins at minus six seconds and runs four, so it
// ends at minus two, and the scene's start (nought) is after its end.
const (
	earlyFrom  = 1.0
	earlyTo    = 5.0
	earlyStart = -6 * time.Second
	earlyOver  = 4 * time.Second
)

// earlyRamp is the ramp above.
func earlyRamp() signal.Ramp {
	return signal.Ramp{From: earlyFrom, To: earlyTo, Start: earlyStart,
		Over: earlyOver}
}

// TestARampBeginningBeforeTheSceneRunsAlongItsLine
//
//	tests: Ramp.At
//	behaviour: a ramp that starts at a negative time is on its line at negative times
//	added: 2026-12-14
//
//	ft:id=cluster.signal.ramp.a_ramp_beginning_before_the_scene_runs_along_its_line
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARampBeginningBeforeTheSceneRunsAlongItsLine(test *testing.T) {
	// Worked: value = 1 + 4*(t+6s)/4s.
	//   -5s: fraction 1/4, 1 + 4*0.25 = 2
	//   -4s: fraction 2/4, 1 + 4*0.5  = 3
	//   -2s: fraction 4/4, 1 + 4*1    = 5 (the end), and at 0 it is 5.
	ramp := earlyRamp()
	expectAt(test, "early ramp", ramp, -5*time.Second, 2)
	expectAt(test, "early ramp", ramp, -4*time.Second, 3)
	expectAt(test, "early ramp", ramp, -2*time.Second, earlyTo)
	expectAt(test, "early ramp", ramp, 0, earlyTo)
}

// TestARampBeginningBeforeTheSceneIsFromBeforeItsStart
//
//	tests: Ramp.At
//	behaviour: before a negative Start a ramp is From, not To as nought would give
//	anti-test of: TestARampBeginningBeforeTheSceneRunsAlongItsLine
//	added: 2026-12-14
//
//	ft:id=cluster.signal.ramp.a_ramp_beginning_before_the_scene_is_from_before_its_start
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARampBeginningBeforeTheSceneIsFromBeforeItsStart(test *testing.T) {
	// Worked: before -6s the value is From, 1. A reader that put negative
	// times at nought would answer 5 (the value at nought) there.
	ramp := earlyRamp()
	for _, at := range []time.Duration{-1000 * time.Hour,
		-10 * time.Second, earlyStart - time.Nanosecond, earlyStart} {
		expectAt(test, "early ramp", ramp, at, earlyFrom)
	}
}

// TestARampWithFiniteValuesAndAnOverNotBelowNoughtIsAccepted
//
//	tests: Ramp.Validate
//	behaviour: finite values with an Over of nought or more validate, whatever the Start
//	added: 2026-12-14
//
//	ft:id=cluster.signal.ramp.a_ramp_with_finite_values_and_an_over_not_below_nought_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARampWithFiniteValuesAndAnOverNotBelowNoughtIsAccepted(
	test *testing.T) {
	// Worked: each case below has two finite values and an Over that is
	// not below nought (the least allowed is nought itself).
	cases := map[string]signal.Ramp{
		"a plain ramp": theRamp(),
		"a step, Over nought": {From: stepFrom, To: stepTo,
			Start: stepStart},
		"a start before the scene": earlyRamp(),
		"negative values":          {From: -5, To: -1, Over: time.Second},
		"equal values":             {From: 3, To: 3, Over: time.Second},
		"the least Over":           {From: 1, To: 2, Over: time.Nanosecond},
		"the largest value": {From: math.MaxFloat64,
			To: -math.MaxFloat64},
	}
	for name, ramp := range cases {
		expectAccepted(test, name, ramp.Validate())
	}
}

// TestARampWithANonFiniteValueOrAnOverBelowNoughtIsRefused
//
//	tests: Ramp.Validate
//	behaviour: each non-finite value, and an Over one tick below nought, is refused
//	anti-test of: TestARampWithFiniteValuesAndAnOverNotBelowNoughtIsAccepted
//	added: 2026-12-14
//
//	ft:id=cluster.signal.ramp.a_ramp_with_a_non_finite_value_or_an_over_below_nought_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARampWithANonFiniteValueOrAnOverBelowNoughtIsRefused(
	test *testing.T) {
	// Worked: NaN and both infinities are not finite. An Over of -1ns is
	// the nearest below the nought the accepted test allows.
	cases := []struct {
		name  string
		ramp  signal.Ramp
		field string
	}{
		{"From NaN", signal.Ramp{From: math.NaN(), To: 1}, "From"},
		{"From +Inf", signal.Ramp{From: math.Inf(1), To: 1}, "From"},
		{"From -Inf", signal.Ramp{From: math.Inf(-1), To: 1}, "From"},
		{"To NaN", signal.Ramp{From: 1, To: math.NaN()}, ""},
		{"To +Inf", signal.Ramp{From: 1, To: math.Inf(1)}, ""},
		{"To -Inf", signal.Ramp{From: 1, To: math.Inf(-1)}, ""},
		{"Over one tick below nought", signal.Ramp{From: 1, To: 2,
			Over: -time.Nanosecond}, "Over"},
		{"Over well below nought", signal.Ramp{From: 1, To: 2,
			Over: -time.Hour}, "Over"},
	}
	for _, each := range cases {
		expectRefused(test, each.name, each.ramp.Validate(), each.field)
	}
}
