// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package signal_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/cluster/signal"
)

// The lag the lag tests use. Picked by the cluster work, 2026-12-14: a
// Tau of one second and a Step of a tenth of it (a hundred milliseconds)
// make the share of each step 1 - e^-0.1 and put ten steps in a Tau; a
// Start of two seconds is neither nought nor the start of the scene, so
// a lag that took its start from the scene would show.
const (
	lagStart = 2 * time.Second
	lagTau   = time.Second
	lagStep  = 100 * time.Millisecond
)

// stepSource is a source that is nought and steps to one a tick after the
// lag starts.
//
// Picked by the cluster work, 2026-12-14: at the lag's own Start the lag
// equals the source, and a ramp with no Over reads as its To at its Start,
// so a source that stepped exactly at the lag's Start would start the lag
// at one and the lag would never move.
//
// A tick later the lag starts at nought, and every step's end, being at
// least a Step on, sees the source at one.
func stepSource() signal.Ramp {
	return signal.Ramp{From: 0, To: 1, Start: lagStart + time.Nanosecond}
}

// stepLag is a lag of stepSource with the given Tau and Step.
func stepLag(tau, step time.Duration) signal.Lag {
	return signal.Lag{Of: stepSource(), Tau: tau, Start: lagStart,
		Step: step}
}

// The numbers worked by hand for the lag of a step. Each is
// 1 - exp(-x), with x the number of steps times Step over Tau, to
// sixteen figures. Picked by the cluster work, 2026-12-14: x of 0.1,
// 0.25, 0.5, 0.9, 1, 1.1, 2 and 3 give a spread from near nought to near
// one that includes the exact 1 - 1/e of one Tau.
const (
	shareOfOneStep      = 0.0951625819640405 // 1 - e^-0.1
	shareOfAQuarter     = 0.2211992169285951 // 1 - e^-0.25
	shareOfAHalf        = 0.3934693402873666 // 1 - e^-0.5
	shareOfNineTenths   = 0.5934303402594009 // 1 - e^-0.9
	shareOfOneTau       = 0.6321205588285577 // 1 - e^-1, that is 1 - 1/e
	shareOfElevenTenths = 0.6671289163019205 // 1 - e^-1.1
	shareOfTwoTaus      = 0.8646647167633873 // 1 - e^-2
	shareOfThreeTaus    = 0.950212931632136  // 1 - e^-3
	shareOfFourTenths   = 0.3296799539643607 // 1 - e^-0.4
)

// TestBeforeItsStartALagEqualsItsSource
//
//	tests: Lag.At
//	behaviour: before its Start, and at it, a lag is exactly the other signal
//	added: 2026-12-14
//
//	ft:id=cluster.signal.lag.before_its_start_a_lag_equals_its_source
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestBeforeItsStartALagEqualsItsSource(test *testing.T) {
	// Worked: the source is 3 + 6*t/10s on 0..10s and 3 before it. The
	// lag starts at 4s.
	//   -2s: before the source starts, 3
	//   1s:  3 + 6*0.1 = 3.6
	//   3s:  3 + 6*0.3 = 4.8
	//   4s:  3 + 6*0.4 = 5.4 (Start itself: no step taken, so the source)
	source := signal.Ramp{From: 3, To: 9, Over: 10 * time.Second}
	lag := signal.Lag{Of: source, Tau: lagTau, Start: 4 * time.Second}
	expectAt(test, "lag", lag, -2*time.Second, 3)
	expectAt(test, "lag", lag, 1*time.Second, 3.6)
	expectAt(test, "lag", lag, 3*time.Second, 4.8)
	expectAt(test, "lag", lag, 4*time.Second, 5.4)
}

// TestAfterItsStartALagDoesNotJumpToItsSource
//
//	tests: Lag.At
//	behaviour: one Step after its Start a lag has covered only a tenth's share of the way
//	anti-test of: TestBeforeItsStartALagEqualsItsSource
//	added: 2026-12-14
//
//	ft:id=cluster.signal.lag.after_its_start_a_lag_does_not_jump_to_its_source
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAfterItsStartALagDoesNotJumpToItsSource(test *testing.T) {
	// Worked: the source is 1 a Step after Start. The lag has taken one
	// step toward 1 from 0, by 1 - e^-0.1 = 0.0951625819640405, so it is
	// that, not 1 as the source is.
	lag := stepLag(lagTau, lagStep)
	got := lag.At(lagStart + lagStep)
	expectAt(test, "lag", lag, lagStart+lagStep, shareOfOneStep)
	if got == stepSource().At(lagStart+lagStep) {
		test.Errorf("lag equals its source a Step after Start")
	}
}

// TestAfterExactlyOneTauAStepSourceIsAtOneLessOneOverE
//
//	tests: Lag.At
//	behaviour: after one Tau a lag of a step from nought to one is at 1 - 1/e, whatever the Step
//	added: 2026-12-14
//
//	ft:id=cluster.signal.lag.after_exactly_one_tau_a_step_source_is_at_one_less_one_over_e
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAfterExactlyOneTauAStepSourceIsAtOneLessOneOverE(test *testing.T) {
	// Worked: each step moves the lag toward 1 by the share 1 - e^(-Step
	// over Tau), leaving e^(-Step over Tau) of the gap. After n steps
	// the gap is e^(-n*Step over Tau) of 1. One Tau is n*Step = Tau, so
	// the gap is e^-1 and the lag is 1 - 1/e = 0.6321205588285577,
	// whichever Step, so long as Step divides Tau (here 50ms, 100ms,
	// 250ms, 500ms and Tau itself: 20, 10, 4, 2 and 1 steps).
	for _, step := range []time.Duration{50 * time.Millisecond, lagStep,
		250 * time.Millisecond, 500 * time.Millisecond, lagTau} {
		expectAt(test, "lag at one Tau", stepLag(lagTau, step),
			lagStart+lagTau, shareOfOneTau)
	}
}

// TestAStepShortOrLongOfOneTauIsNotOneLessOneOverE
//
//	tests: Lag.At
//	behaviour: a Step before and a Step after one Tau the lag is at 1 - e^-0.9 and 1 - e^-1.1
//	anti-test of: TestAfterExactlyOneTauAStepSourceIsAtOneLessOneOverE
//	added: 2026-12-14
//
//	ft:id=cluster.signal.lag.a_step_short_or_long_of_one_tau_is_not_one_less_one_over_e
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAStepShortOrLongOfOneTauIsNotOneLessOneOverE(test *testing.T) {
	// Worked: nine steps of a tenth of Tau leave a gap of e^-0.9, so the
	// lag is 1 - e^-0.9 = 0.5934303402594009. Eleven leave e^-1.1 and
	// give 1 - e^-1.1 = 0.6671289163019205. Neither is 0.6321205588285577.
	lag := stepLag(lagTau, lagStep)
	expectAt(test, "lag", lag, lagStart+lagTau-lagStep, shareOfNineTenths)
	expectAt(test, "lag", lag, lagStart+lagTau+lagStep, shareOfElevenTenths)
}

// TestAfterKStepsTheLagIsOneLessExpOfMinusKStepOverTau
//
//	tests: Lag.At
//	behaviour: after k whole steps a lag of a step is at 1 - exp(-k*Step/Tau)
//	added: 2026-12-14
//
//	ft:id=cluster.signal.lag.after_k_steps_the_lag_is_one_less_exp_of_minus_k_step_over_tau
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAfterKStepsTheLagIsOneLessExpOfMinusKStepOverTau(test *testing.T) {
	// Worked: Tau is 1s and Step 100ms, so k*Step/Tau = k/10, and the
	// lag is 1 - e^(-k/10).
	//   k=1:  1 - e^-0.1 = 0.0951625819640405
	//   k=5:  1 - e^-0.5 = 0.3934693402873666
	//   k=20: 1 - e^-2   = 0.8646647167633873
	//   k=30: 1 - e^-3   = 0.950212931632136
	// The tolerance is floating point only, as each step is exact.
	lag := stepLag(lagTau, lagStep)
	expectAt(test, "lag", lag, lagStart+1*lagStep, shareOfOneStep)
	expectAt(test, "lag", lag, lagStart+5*lagStep, shareOfAHalf)
	expectAt(test, "lag", lag, lagStart+20*lagStep, shareOfTwoTaus)
	expectAt(test, "lag", lag, lagStart+30*lagStep, shareOfThreeTaus)
}

// TestALargerStepTakesALargerShareToTheSameCurve
//
//	tests: Lag.At
//	behaviour: with a Step of a quarter Tau each step's share is 1 - e^-0.25, on the same curve
//	anti-test of: TestAfterKStepsTheLagIsOneLessExpOfMinusKStepOverTau
//	added: 2026-12-14
//
//	ft:id=cluster.signal.lag.a_larger_step_takes_a_larger_share_to_the_same_curve
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALargerStepTakesALargerShareToTheSameCurve(test *testing.T) {
	// Worked: Step 250ms over Tau 1s is 0.25, so after k steps the lag is
	// 1 - e^(-k/4).
	//   k=1: 1 - e^-0.25 = 0.2211992169285951
	//   k=4: 1 - e^-1    = 0.6321205588285577 (as ten tenths do)
	//   k=8: 1 - e^-2    = 0.8646647167633873
	lag := stepLag(lagTau, 250*time.Millisecond)
	expectAt(test, "lag", lag, lagStart+250*time.Millisecond, shareOfAQuarter)
	expectAt(test, "lag", lag, lagStart+time.Second, shareOfOneTau)
	expectAt(test, "lag", lag, lagStart+2*time.Second, shareOfTwoTaus)
}

// lateSource is a source that is nought and steps to one a quarter of a
// second after the lag starts. Picked by the cluster work, 2026-12-14:
// the quarter falls between the ends of the first default step (200ms
// for a Tau of two seconds) and the second, so a lag that stepped by a
// different Step would meet the step in a different place.
func lateSource() signal.Ramp {
	return signal.Ramp{From: 0, To: 1, Start: lagStart + 250*time.Millisecond}
}

// TestANoughtStepIsATenthOfTau
//
//	tests: Lag.At
//	behaviour: a lag with no Step steps by a tenth of Tau
//	added: 2026-12-14
//
//	ft:id=cluster.signal.lag.a_nought_step_is_a_tenth_of_tau
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANoughtStepIsATenthOfTau(test *testing.T) {
	// Worked: Tau is 2s, so the default Step is 200ms, each step's share
	// is 1 - e^(-0.2/2) = 1 - e^-0.1.
	//   200ms: one step toward the source (1 a tick on): 0.0951625819640405.
	//   2s:    ten steps, 1 - e^-1 = 0.6321205588285577.
	// With the late source, which is 0 at 200ms and 1 from 250ms, at 1s
	// the steps end at 200, 400, 600, 800 and 1000ms; the first moves
	// toward 0 and stays 0, the other four go toward 1:
	// 1 - e^-0.4 = 0.3296799539643607.
	const tau = 2 * time.Second // picked, 2026-12-14: a tenth is 200ms
	step := stepLag(tau, 0)
	expectAt(test, "lag", step, lagStart+200*time.Millisecond,
		shareOfOneStep)
	expectAt(test, "lag", step, lagStart+tau, shareOfOneTau)
	late := signal.Lag{Of: lateSource(), Tau: tau, Start: lagStart}
	expectAt(test, "late lag", late, lagStart+time.Second, shareOfFourTenths)
}

// TestAGivenStepIsUsedInPlaceOfTheDefault
//
//	tests: Lag.At
//	behaviour: a lag with a Step of its own steps by that, so meets a late step differently
//	anti-test of: TestANoughtStepIsATenthOfTau
//	added: 2026-12-14
//
//	ft:id=cluster.signal.lag.a_given_step_is_used_in_place_of_the_default
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAGivenStepIsUsedInPlaceOfTheDefault(test *testing.T) {
	// Worked: Tau 2s, Step 500ms, share 1 - e^-0.25 each. With the late
	// source (1 from 250ms) the steps at 500ms and 1000ms both go toward
	// 1, so at 1s the lag is 1 - e^-0.5 = 0.3934693402873666, not the
	// 0.3296799539643607 of the default Step.
	late := signal.Lag{Of: lateSource(), Tau: 2 * time.Second,
		Start: lagStart, Step: 500 * time.Millisecond}
	expectAt(test, "lag", late, lagStart+time.Second, shareOfAHalf)
}

// followedConstant is the value the constant lag follows. Picked by the
// cluster work, 2026-12-14: neither nought nor a value a step share
// could land on by chance.
const followedConstant = 4.25

// TestALagFollowsAConstantSourceExactly
//
//	tests: Lag.At
//	behaviour: a lag of a constant is that constant at every time, before and after Start
//	added: 2026-12-14
//
//	ft:id=cluster.signal.lag.a_lag_follows_a_constant_source_exactly
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALagFollowsAConstantSourceExactly(test *testing.T) {
	// Worked: the lag starts at the constant, and each step moves it
	// toward the same constant, by a share of the gap, which is nought.
	// So it stays 4.25, at times that are and are not whole steps on.
	lag := signal.Lag{Of: signal.Const(followedConstant), Tau: lagTau,
		Start: lagStart, Step: lagStep}
	deflt := signal.Lag{Of: signal.Const(followedConstant), Tau: lagTau,
		Start: lagStart}
	for _, at := range []time.Duration{-time.Second, lagStart,
		lagStart + time.Nanosecond, lagStart + 50*time.Millisecond,
		lagStart + lagTau, 10 * time.Second, time.Minute} {
		expectAt(test, "lag", lag, at, followedConstant)
		expectAt(test, "default lag", deflt, at, followedConstant)
	}
}

// handTolerance is how far the lag of a ramp may be from the value worked
// for it below. Picked by the cluster work, 2026-12-14: the working is
// carried to five figures, so a ten-thousandth leaves for rounding there.
const handTolerance = 1e-4

// TestALagOfARisingRampTrailsBehindIt
//
//	tests: Lag.At
//	behaviour: a lag of a ramp up 1 a second is 0.9444 behind it five seconds in
//	anti-test of: TestALagFollowsAConstantSourceExactly
//	added: 2026-12-14
//
//	ft:id=cluster.signal.lag.a_lag_of_a_rising_ramp_trails_behind_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALagOfARisingRampTrailsBehindIt(test *testing.T) {
	// Worked: the source is t in seconds on 0..10s. Tau 1s, Step 0.1s, so
	// each step's gap factor is q = e^-0.1 = 0.9048374180359595 and the
	// source rises h = 0.1 each step. The gap e between source and lag
	// after a step is q times (the gap before + h), starting from 0, so
	// e_k = q*h/(1-q) * (1 - q^k).
	//
	// Here q*h/(1-q) = 0.0904837418 / 0.0951625820 = 0.950833, and at 5s
	// k = 50, q^50 = e^-5 = 0.006738, so e = 0.950833 * 0.993262 = 0.944426.
	//
	// The lag is 5 - 0.944426 = 4.055574: behind the source, which is 5,
	// and not 5.
	source := signal.Ramp{From: 0, To: 10, Over: 10 * time.Second}
	lag := signal.Lag{Of: source, Tau: lagTau, Step: lagStep}
	got := lag.At(5 * time.Second)
	if !within(got, 4.055574, handTolerance) {
		test.Errorf("lag at 5s is %v, not 4.055574", got)
	}
	if near(got, source.At(5*time.Second)) {
		test.Errorf("lag at 5s equals its source")
	}
}

// TestALagWithASignalAndTauAboveNoughtIsAccepted
//
//	tests: Lag.Validate
//	behaviour: a lag with a signal, a Tau above nought and a Step of nought or more validates
//	added: 2026-12-14
//
//	ft:id=cluster.signal.lag.a_lag_with_a_signal_and_tau_above_nought_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALagWithASignalAndTauAboveNoughtIsAccepted(test *testing.T) {
	// Worked: each case has a signal, a Tau above nought (a nanosecond is
	// the least) and a Step not below nought (nought is the default).
	of := signal.Const(1)
	cases := map[string]signal.Lag{
		"a plain lag": {Of: of, Tau: lagTau, Start: lagStart,
			Step: lagStep},
		"no Step":           {Of: of, Tau: lagTau},
		"the least Tau":     {Of: of, Tau: time.Nanosecond},
		"a Step over Tau":   {Of: of, Tau: lagTau, Step: time.Hour},
		"a Start before":    {Of: of, Tau: lagTau, Start: -time.Hour},
		"a signal of a lag": {Of: stepLag(lagTau, 0), Tau: lagTau},
	}
	for name, lag := range cases {
		expectAccepted(test, name, lag.Validate())
	}
}

// TestALagWithNoSignalOrNoTauOrABelowNoughtStepIsRefused
//
//	tests: Lag.Validate
//	behaviour: a lag with no signal, a Tau of nought or less, or a negative Step is refused
//	anti-test of: TestALagWithASignalAndTauAboveNoughtIsAccepted
//	added: 2026-12-14
//
//	ft:id=cluster.signal.lag.a_lag_with_no_signal_or_no_tau_or_a_below_nought_step_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALagWithNoSignalOrNoTauOrABelowNoughtStepIsRefused(
	test *testing.T) {
	// Worked: each case undoes one thing the accepted test allows. A Tau
	// of nought is the nearest bad above the least Tau of a nanosecond,
	// and a Step of -1ns the nearest below the default of nought.
	of := signal.Const(1)
	cases := []struct {
		name  string
		lag   signal.Lag
		field string
	}{
		{"no signal", signal.Lag{Tau: lagTau}, ""},
		{"Tau nought", signal.Lag{Of: of}, "Tau"},
		{"Tau one tick below nought", signal.Lag{Of: of,
			Tau: -time.Nanosecond}, "Tau"},
		{"Tau well below nought", signal.Lag{Of: of, Tau: -time.Hour}, "Tau"},
		{"Step one tick below nought", signal.Lag{Of: of, Tau: lagTau,
			Step: -time.Nanosecond}, "Step"},
		{"Step well below nought", signal.Lag{Of: of, Tau: lagTau,
			Step: -time.Hour}, "Step"},
	}
	for _, each := range cases {
		expectRefused(test, each.name, each.lag.Validate(), each.field)
	}
}

// invalidLags are lags that do not validate, each otherwise following a
// constant of 4.25, so that a lag that answered anyway would not give
// nought. Picked by the cluster work, 2026-12-14: one for each way to be
// invalid.
var invalidLags = []signal.Lag{
	{Of: signal.Const(followedConstant), Tau: 0, Start: lagStart},
	{Of: signal.Const(followedConstant), Tau: -lagTau, Start: lagStart},
	{Of: signal.Const(followedConstant), Tau: lagTau, Start: lagStart,
		Step: -lagStep},
	{Tau: lagTau, Start: lagStart},
}

// TestAnInvalidLagIsNoughtAtEveryTime
//
//	tests: Lag.At
//	behaviour: a lag that does not validate answers nought at every time
//	added: 2026-12-14
//
//	ft:id=cluster.signal.lag.an_invalid_lag_is_nought_at_every_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInvalidLagIsNoughtAtEveryTime(test *testing.T) {
	// Worked: the doc says an invalid lag is nought at every time, before
	// its Start, at it and after, so every answer is 0 and not 4.25.
	for i, lag := range invalidLags {
		for _, at := range []time.Duration{-time.Second, lagStart,
			lagStart + lagStep, lagStart + lagTau, time.Minute} {
			expectAt(test, fmt.Sprintf("invalid lag %d", i), lag, at, 0)
		}
	}
}

// TestALagOneStepFromInvalidIsNotNought
//
//	tests: Lag.At
//	behaviour: a lag of 4.25 with a Tau above nought and a Step of nought or more gives 4.25
//	anti-test of: TestAnInvalidLagIsNoughtAtEveryTime
//	added: 2026-12-14
//
//	ft:id=cluster.signal.lag.a_lag_one_step_from_invalid_is_not_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALagOneStepFromInvalidIsNotNought(test *testing.T) {
	// Worked: the invalid lags above made valid: Tau one second, not
	// nought or below, and Step nought or a tenth, not below nought. The
	// lag of a constant 4.25 is 4.25, which is not nought.
	of := signal.Const(followedConstant)
	for _, step := range []time.Duration{0, lagStep} {
		lag := signal.Lag{Of: of, Tau: lagTau, Start: lagStart, Step: step}
		for _, at := range []time.Duration{-time.Second, lagStart,
			lagStart + lagStep, lagStart + lagTau, time.Minute} {
			expectAt(test, "valid lag", lag, at, followedConstant)
		}
	}
}
