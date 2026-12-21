// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package signal_test

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/cluster/signal"
)

// aWobble is a wobble with its period worked out by hand, so no test has
// to ask the code under test how long a period is.
type aWobble struct {
	wobble signal.Wobble

	// period is one over Hz, worked by hand.
	period time.Duration
}

// wobbles are the wobbles the wobble tests try. Picked by the cluster
// work, 2026-12-14: three amplitudes, three speeds and three seeds, so a
// fault tied to one of them shows. Their periods are one over Hz: a
// quarter second for 4 Hz, two seconds for a half Hz and fifty
// milliseconds for 20 Hz. Each period divides by a thousand to a whole
// number of nanoseconds, which the tests below need.
var wobbles = []aWobble{
	{signal.Wobble{Amplitude: 2.5, Hz: 4, Seed: 7},
		250 * time.Millisecond},
	{signal.Wobble{Amplitude: 10, Hz: 0.5, Seed: 99},
		2 * time.Second},
	{signal.Wobble{Amplitude: 0.75, Hz: 20, Seed: 123456789},
		50 * time.Millisecond},
}

// The times the wobble tests sample at. Picked by the cluster work,
// 2026-12-14: from three seconds before the scene to five after, every
// three milliseconds. Three milliseconds does not divide a period of 250
// or 50 milliseconds, so the samples fall at many different places in a
// period, and the span runs over many periods of the faster wobbles.
const (
	sampleFrom = -3 * time.Second
	sampleTo   = 5 * time.Second
	sampleStep = 3 * time.Millisecond
)

// The multiples of the period the wobble tests visit. Picked by the
// cluster work, 2026-12-14: fifty periods either side of nought is a
// hundred and one seeded numbers, so that a chance property of the
// seeded numbers (such as all being near nought) has a chance of well
// below one in a million million.
const (
	multiplesBefore = -50
	multiplesAfter  = 50
)

// smallStep is the small change in time the smoothness tests use. Picked
// by the cluster work, 2026-12-14: a millisecond is far shorter than any
// period above, so it is a small change, and it is long enough for the
// bound below to be many times the tolerance.
const smallStep = time.Millisecond

// slopeBound is the greatest slope of a wobble, in value per second. The
// working: between two seeded numbers a and b the value is a + (b-a)*s(x)
// with s(x) = 3x^2 - 2x^3 and x = (t - kP)/P in 0..1, so the slope in
// time is (b-a)*s'(x)/P with s'(x) = 6x - 6x^2. That is greatest at
// x = 1/2, where it is 6*0.5 - 6*0.25 = 1.5. The seeded numbers lie
// between minus and plus the amplitude, so |b-a| is at most 2*amplitude.
//
// The greatest slope is then 1.5 * 2 * amplitude / P = 3 * amplitude *
// Hz, since 1/P is Hz.
func slopeBound(wobble signal.Wobble) float64 {
	const (
		easeSlope = 1.5 // worked above: the greatest slope of smoothstep
		jump      = 2.0 // defined: from minus amplitude to plus amplitude
	)
	return easeSlope * jump * wobble.Amplitude * wobble.Hz
}

// eachSample calls do at every sample time.
func eachSample(do func(at time.Duration)) {
	for at := sampleFrom; at <= sampleTo; at += sampleStep {
		do(at)
	}
}

// TestAWobbleNeverStraysFurtherThanItsAmplitude
//
//	tests: Wobble.At
//	behaviour: at many times a wobble is never further from nought than its amplitude
//	added: 2026-12-14
//
//	ft:id=cluster.signal.wobble.a_wobble_never_strays_further_than_its_amplitude
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWobbleNeverStraysFurtherThanItsAmplitude(test *testing.T) {
	// Worked: every seeded number is within the amplitude of nought, and
	// the ease is a weighted mean of two of them with weights between 0
	// and 1 (smoothstep stays in 0..1), so the value is too.
	for _, each := range wobbles {
		bound := each.wobble.Amplitude + floatTolerance
		eachSample(func(at time.Duration) {
			if got := each.wobble.At(at); !(math.Abs(got) <= bound) {
				test.Errorf("%+v at %v is %v, beyond %v", each.wobble, at,
					got, each.wobble.Amplitude)
			}
		})
	}
}

// TestAWobbleDoesStrayFromNought
//
//	tests: Wobble.At
//	behaviour: over many periods a wobble gets further than half its amplitude from nought
//	anti-test of: TestAWobbleNeverStraysFurtherThanItsAmplitude
//	added: 2026-12-14
//
//	ft:id=cluster.signal.wobble.a_wobble_does_stray_from_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWobbleDoesStrayFromNought(test *testing.T) {
	// Worked: a hundred and one seeded numbers each lie between minus and
	// plus the amplitude. The chance that every one is within half the
	// amplitude of nought is (1/2)^101, about 4e-31, so for any seed
	// some value, at a multiple of the period, is beyond half.
	for _, seed := range []uint64{1, 2, 3, 4, 5, 6, 7, 8} {
		wobble := signal.Wobble{Amplitude: 2.5, Hz: 4, Seed: seed}
		const period = 250 * time.Millisecond // worked: one over 4 Hz
		furthest := 0.0
		for k := multiplesBefore; k <= multiplesAfter; k++ {
			furthest = math.Max(furthest,
				math.Abs(wobble.At(time.Duration(k)*period)))
		}
		if furthest <= wobble.Amplitude/2 {
			test.Errorf("seed %d never gets beyond half amplitude: %v",
				seed, furthest)
		}
	}
}

// TestTheSameSeedAndTimeGiveTheSameValue
//
//	tests: Wobble.At
//	behaviour: wobbles made alike, and one asked twice, give identical values at a time
//	added: 2026-12-14
//
//	ft:id=cluster.signal.wobble.the_same_seed_and_time_give_the_same_value
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameSeedAndTimeGiveTheSameValue(test *testing.T) {
	// Worked: the doc says a wobble is the same every time for the same
	// seed and time, so two equal wobbles, or one asked twice, agree to
	// the last bit, in any order of asking.
	for _, each := range wobbles {
		first := each.wobble
		second := signal.Wobble{Amplitude: each.wobble.Amplitude,
			Hz: each.wobble.Hz, Seed: each.wobble.Seed}
		eachSample(func(at time.Duration) {
			want := first.At(at)
			if got := second.At(at); got != want {
				test.Errorf("%+v at %v: %v then %v", first, at, want, got)
			}
			if again := first.At(at); again != want {
				test.Errorf("%+v at %v: %v then %v", first, at, want, again)
			}
		})
	}
}

// TestTwoSeedsGiveDifferentWobbles
//
//	tests: Wobble.At
//	behaviour: wobbles that differ only in seed differ at some time
//	anti-test of: TestTheSameSeedAndTimeGiveTheSameValue
//	added: 2026-12-14
//
//	ft:id=cluster.signal.wobble.two_seeds_give_different_wobbles
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoSeedsGiveDifferentWobbles(test *testing.T) {
	// Worked: the doc says two seeds give two wobbles, so each pair of
	// seeds below differs at one of the hundred and one multiples of the
	// period (a quarter second for 4 Hz).
	seeds := []uint64{1, 2, 3, 1 << 32, 1<<64 - 1}
	const period = 250 * time.Millisecond // worked: one over 4 Hz
	for i, one := range seeds {
		for _, other := range seeds[i+1:] {
			first := signal.Wobble{Amplitude: 2.5, Hz: 4, Seed: one}
			second := signal.Wobble{Amplitude: 2.5, Hz: 4, Seed: other}
			differs := false
			for k := multiplesBefore; k <= multiplesAfter; k++ {
				at := time.Duration(k) * period
				differs = differs || first.At(at) != second.At(at)
			}
			if !differs {
				test.Errorf("seeds %d and %d give the same wobble", one, other)
			}
		}
	}
}

// TestAWobbleChangesLittleInASmallTime
//
//	tests: Wobble.At
//	behaviour: over a millisecond a wobble moves no more than its greatest slope allows
//	added: 2026-12-14
//
//	ft:id=cluster.signal.wobble.a_wobble_changes_little_in_a_small_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWobbleChangesLittleInASmallTime(test *testing.T) {
	// Worked: see slopeBound. The slope is at most 1.5 * (2*amplitude) *
	// Hz, in value per second, so over a millisecond the change is at
	// most that times 0.001. For 2.5 at 4 Hz: 1.5*5*4 = 30 a second,
	// 0.03 in a millisecond. For 10 at 0.5 Hz: 1.5*20*0.5 = 15 a second,
	// 0.015. For 0.75 at 20 Hz: 1.5*1.5*20 = 45 a second, 0.045. The
	// pairs include ones that straddle a multiple of the period.
	for _, each := range wobbles {
		bound := slopeBound(each.wobble)*smallStep.Seconds() + floatTolerance
		check := func(from time.Duration) {
			change := math.Abs(each.wobble.At(from+smallStep) -
				each.wobble.At(from))
			if !(change <= bound) {
				test.Errorf("%+v moves %v from %v, beyond %v", each.wobble,
					change, from, bound)
			}
		}
		eachSample(check)
		for k := -8; k <= 8; k++ {
			check(time.Duration(k)*each.period - smallStep/2)
		}
	}
}

// TestAWobbleMovesFurtherThanASmallStepOverAWholePeriod
//
//	tests: Wobble.At
//	behaviour: over one period a wobble moves more than a millisecond's bound, never past 2 amplitudes
//	anti-test of: TestAWobbleChangesLittleInASmallTime
//	added: 2026-12-14
//
//	ft:id=cluster.signal.wobble.a_wobble_moves_further_than_a_small_step_over_a_whole_period
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWobbleMovesFurtherThanASmallStepOverAWholePeriod(
	test *testing.T) {
	// Worked: from one seeded number to the next the value moves by their
	// difference, at most 2*amplitude = 5 for amplitude 2.5. The bound
	// for a millisecond is 0.03 (see the smoothness test). Of a hundred
	// differences between numbers that lie in a span of 5, one is
	// beyond 0.03 except with a chance far below one in a million.
	const period = 250 * time.Millisecond // worked: one over 4 Hz
	wobble := signal.Wobble{Amplitude: 2.5, Hz: 4, Seed: 7}
	bound := slopeBound(wobble) * smallStep.Seconds()
	largest := 0.0
	for k := multiplesBefore; k < multiplesAfter; k++ {
		from := time.Duration(k) * period
		change := math.Abs(wobble.At(from+period) - wobble.At(from))
		if !(change <= 2*wobble.Amplitude+floatTolerance) {
			test.Errorf("moves %v over one period at %v", change, from)
		}
		largest = math.Max(largest, change)
	}
	if !(largest > bound) {
		test.Errorf("largest move over a period is %v, within %v", largest,
			bound)
	}
}

// nearShare is how far from a multiple of the period, as a share of the
// period, the multiple tests look. Picked by the cluster work,
// 2026-12-14: a thousandth is close enough for the ease, which is flat
// at its ends, to have moved by under a millionth of the jump, and far
// enough for a straight line instead to have moved by a thousandth.
const nearShare = 1.0 / 1000

// TestAtAMultipleOfThePeriodTheValueIsFlatAboutTheSeededNumber
//
//	tests: Wobble.At
//	behaviour: near a multiple of the period the value stays at the seeded number there
//	added: 2026-12-14
//
//	ft:id=cluster.signal.wobble.at_a_multiple_of_the_period_the_value_is_flat_about_the_seeded_number
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAtAMultipleOfThePeriodTheValueIsFlatAboutTheSeededNumber(
	test *testing.T) {
	// Worked: at a multiple the value is the seeded number, and the ease
	// s(x) = 3x^2 - 2x^3 is flat there. A thousandth of a period on
	// either side, x = 0.001 (or 1 - x for the way in), the value has
	// moved by (b-a)*s(0.001) where s(0.001) = 3e-6 - 2e-9, below 3e-6.
	//
	// With |b-a| at most 2*amplitude, the move is below 6*amplitude*1e-6:
	// 1.5e-5 for 2.5, 6e-5 for 10 and 4.5e-6 for 0.75. So the value just
	// before and just after a multiple are within twice that of each
	// other, and each is within that of the seeded number between them.
	for _, each := range wobbles {
		reach := each.period / 1000 // worked: a thousandth of a period
		bound := 2*each.wobble.Amplitude*3*nearShare*nearShare +
			floatTolerance
		for k := -6; k <= 20; k++ {
			at := time.Duration(k) * each.period
			seeded := each.wobble.At(at)
			before := each.wobble.At(at - reach)
			after := each.wobble.At(at + reach)
			if !within(before, seeded, bound) ||
				!within(after, seeded, bound) ||
				!within(before, after, 2*bound) {
				test.Errorf("%+v at multiple %d: %v, %v, %v, beyond %v",
					each.wobble, k, before, seeded, after, bound)
			}
		}
	}
}

// TestHalfWayBetweenMultiplesTheValueIsHalfWayBetweenTheSeededNumbers
//
//	tests: Wobble.At
//	behaviour: half a period after a multiple the value is the mean of the two numbers around it
//	anti-test of: TestAtAMultipleOfThePeriodTheValueIsFlatAboutTheSeededNumber
//	added: 2026-12-14
//
//	ft:id=cluster.signal.wobble.half_way_between_multiples_the_value_is_half_way_between_the_seeded_numbers
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestHalfWayBetweenMultiplesTheValueIsHalfWayBetweenTheSeededNumbers(
	test *testing.T) {
	// Worked: s(1/2) = 3/4 - 2/8 = 1/2, so half a period on from a
	// multiple the value is a + (b-a)/2 = (a+b)/2, the mean of the
	// seeded numbers at that multiple and the next. A wobble that held
	// each number until the next multiple would be at the first number,
	// not at the mean, half way through.
	for _, each := range wobbles {
		for k := -6; k <= 20; k++ {
			at := time.Duration(k) * each.period
			start := each.wobble.At(at)
			end := each.wobble.At(at + each.period)
			middle := each.wobble.At(at + each.period/2)
			if !near(middle, (start+end)/2) {
				test.Errorf("%+v at half past multiple %d: %v, not mean of "+
					"%v and %v", each.wobble, k, middle, start, end)
			}
		}
	}
}

// TestAWobbleWithAFiniteAmplitudeAndHzAboveNoughtIsAccepted
//
//	tests: Wobble.Validate
//	behaviour: a finite amplitude of nought or more and a finite Hz above nought validate
//	added: 2026-12-14
//
//	ft:id=cluster.signal.wobble.a_wobble_with_a_finite_amplitude_and_hz_above_nought_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWobbleWithAFiniteAmplitudeAndHzAboveNoughtIsAccepted(
	test *testing.T) {
	// Worked: each case has a finite amplitude not below nought (nought
	// itself is allowed) and a finite Hz above nought, however small or
	// large, whatever the seed.
	cases := map[string]signal.Wobble{
		"a plain wobble":    wobbles[0].wobble,
		"amplitude nought":  {Amplitude: 0, Hz: 4},
		"a very small Hz":   {Amplitude: 1, Hz: 1e-9, Seed: 3},
		"a very large Hz":   {Amplitude: 1, Hz: 1e9, Seed: 1<<64 - 1},
		"a very large size": {Amplitude: math.MaxFloat64, Hz: math.MaxFloat64},
	}
	for name, wobble := range cases {
		expectAccepted(test, name, wobble.Validate())
	}
}

// TestAWobbleWithABadAmplitudeOrHzIsRefused
//
//	tests: Wobble.Validate
//	behaviour: a negative or non-finite amplitude, and an Hz of nought or less or non-finite, are refused
//	anti-test of: TestAWobbleWithAFiniteAmplitudeAndHzAboveNoughtIsAccepted
//	added: 2026-12-14
//
//	ft:id=cluster.signal.wobble.a_wobble_with_a_bad_amplitude_or_hz_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWobbleWithABadAmplitudeOrHzIsRefused(test *testing.T) {
	// Worked: each case undoes one thing the accepted test allows. An
	// Hz of exactly nought is the nearest bad one above, and a negative
	// amplitude the nearest below an amplitude of nought.
	nan, inf := math.NaN(), math.Inf(1)
	cases := []struct {
		name   string
		wobble signal.Wobble
		field  string
	}{
		{"amplitude below nought", signal.Wobble{Amplitude: -1e-9, Hz: 4},
			"Amplitude"},
		{"amplitude NaN", signal.Wobble{Amplitude: nan, Hz: 4}, "Amplitude"},
		{"amplitude +Inf", signal.Wobble{Amplitude: inf, Hz: 4}, "Amplitude"},
		{"amplitude -Inf", signal.Wobble{Amplitude: -inf, Hz: 4},
			"Amplitude"},
		{"Hz nought", signal.Wobble{Amplitude: 1, Hz: 0}, "Hz"},
		{"Hz below nought", signal.Wobble{Amplitude: 1, Hz: -4}, "Hz"},
		{"Hz NaN", signal.Wobble{Amplitude: 1, Hz: nan}, "Hz"},
		{"Hz +Inf", signal.Wobble{Amplitude: 1, Hz: inf}, "Hz"},
		{"Hz -Inf", signal.Wobble{Amplitude: 1, Hz: -inf}, "Hz"},
	}
	for _, each := range cases {
		expectRefused(test, each.name, each.wobble.Validate(), each.field)
	}
}

// invalidWobbles are wobbles that do not validate, each otherwise like a
// wobble that would flutter. Picked by the cluster work, 2026-12-14: one
// for each way to be invalid, with the same seed, so that a wobble that
// answered anyway would answer something other than nought.
var invalidWobbles = []signal.Wobble{
	{Amplitude: -2.5, Hz: 4, Seed: 7},
	{Amplitude: math.NaN(), Hz: 4, Seed: 7},
	{Amplitude: math.Inf(1), Hz: 4, Seed: 7},
	{Amplitude: 2.5, Hz: 0, Seed: 7},
	{Amplitude: 2.5, Hz: -4, Seed: 7},
	{Amplitude: 2.5, Hz: math.NaN(), Seed: 7},
	{Amplitude: 2.5, Hz: math.Inf(1), Seed: 7},
}

// TestAnInvalidWobbleIsNoughtAtEveryTime
//
//	tests: Wobble.At
//	behaviour: a wobble that does not validate answers nought at every time
//	added: 2026-12-14
//
//	ft:id=cluster.signal.wobble.an_invalid_wobble_is_nought_at_every_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInvalidWobbleIsNoughtAtEveryTime(test *testing.T) {
	// Worked: the doc says an invalid wobble is nought at every time, so
	// each answer is 0, not a number and not not-a-number.
	for _, wobble := range invalidWobbles {
		eachSample(func(at time.Duration) {
			if got := wobble.At(at); got != 0 {
				test.Errorf("%+v at %v is %v, not nought", wobble, at, got)
			}
		})
	}
}

// TestAValidWobbleLikeAnInvalidOneIsNotNoughtEverywhere
//
//	tests: Wobble.At
//	behaviour: valid wobbles near the invalid ones are not nought at every multiple of their period
//	anti-test of: TestAnInvalidWobbleIsNoughtAtEveryTime
//	added: 2026-12-14
//
//	ft:id=cluster.signal.wobble.a_valid_wobble_like_an_invalid_one_is_not_nought_everywhere
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAValidWobbleLikeAnInvalidOneIsNotNoughtEverywhere(
	test *testing.T) {
	// Worked: a valid wobble has hundreds of seeded numbers; for none to
	// be nought is a chance of nil in practice. It is enough that some
	// value, at a multiple of its period, is not nought.
	for _, each := range wobbles {
		some := false
		for k := multiplesBefore; k <= multiplesAfter; k++ {
			some = some || each.wobble.At(time.Duration(k)*each.period) != 0
		}
		if !some {
			test.Errorf("%+v is nought at every multiple", each.wobble)
		}
	}
	valid := signal.Wobble{Amplitude: 2.5, Hz: 4, Seed: 7}
	expectAccepted(test, "the valid neighbour", valid.Validate())
}
