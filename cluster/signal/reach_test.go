// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package signal_test

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/cluster/signal"
)

// What the reach tests read, each picked by the cluster work,
// 2026-12-14, unless it says it is defined.
const (
	// reachScale and reachOffset are the scale and offset of a map.
	// Picked: two and three, so a map of one is five and one of nought
	// signal is three, which is not nought.
	reachScale  = 2.0
	reachOffset = 3.0

	// reachSource is the value of the signal a map reads. Picked: one.
	// Worked by hand: 1 * 2 + 3 = 5.
	reachSource = 1.0
	reachMapped = 5.0

	// reachAmplitude is the amplitude of the far wobbles. Picked: one.
	reachAmplitude = 1.0

	// reachSeed is the seed of the far wobbles. Picked: any will do.
	reachSeed = 7

	// farHz puts one second past the greatest period number a wobble
	// counts to. Picked: 1e19 periods a second against a greatest of 2^62,
	// about 4.6e18.
	farHz = 1e19

	// nearHz puts a second well inside what a wobble counts. Picked: 1e9
	// periods a second, so one second and two are different periods.
	nearHz = 1e9

	// reachSecond and reachLater are the times asked of the wobbles.
	// Picked: a second and two, different periods when Hz is near.
	reachSecond = time.Second
	reachLater  = 2 * time.Second

	// capTau and capStep are a lag's time to settle and its step. Picked:
	// a second and a millisecond, so a stretch of over a thousand seconds
	// is over the million steps a lag takes at most.
	capTau  = time.Second
	capStep = time.Millisecond

	// capRate is how fast the source ramp rises, per second. Defined: the
	// ramp goes from nought to its top in as many seconds as its top.
	capRate = 1.0

	// capTop and capOver are the ramp's top value and its time to climb.
	// Picked: 4000 in 4000 seconds, a rate of one a second, longer than
	// any stretch asked.
	capTop  = 4000.0
	capOver = 4000 * time.Second

	// capLong is a stretch of two thousand seconds, two million steps of a
	// millisecond, over the cap. capShort is five hundred seconds, half a
	// million steps, within it. Picked.
	capLong  = 2000 * time.Second
	capShort = 500 * time.Second

	// capTolerance is how far the lagged value may be from the one worked
	// out. Worked by hand: a ramp of rate r seen through a lag of Tau
	// settles to r * Tau behind it, less up to r * step over 2 for taking
	// steps, and a capped stretch of 2000 s has steps of 2 ms, so 1 ms
	// is r * step over 2. Picked: 2.5 ms, over that and the rounding.
	capTolerance = 0.0025
)

// TestAMapWithNoSignalIsNoughtNotItsOffset
//
//	tests: Map.At
//	behaviour: a map with no signal is nought at any time, though its offset is not
//	added: 2026-12-15
//
//	ft:id=cluster.signal.reach.a_map_with_no_signal_is_nought_not_its_offset
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMapWithNoSignalIsNoughtNotItsOffset(test *testing.T) {
	// Worked by hand: the documentation says nought. Scale 2 and offset 3
	// would make 3 of a signal of nought, so nought is not the formula.
	expectAt(test, "map", signal.Map{Scale: reachScale, Offset: reachOffset},
		reachSecond, 0)
}

// TestAMapWithASignalIsItsValueScaledAndMoved
//
//	tests: Map.At
//	behaviour: a map of a signal of one, scaled by two and moved by three, is five
//	anti-test of: TestAMapWithNoSignalIsNoughtNotItsOffset
//	added: 2026-12-15
//
//	ft:id=cluster.signal.reach.a_map_with_a_signal_is_its_value_scaled_and_moved
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMapWithASignalIsItsValueScaledAndMoved(test *testing.T) {
	// Worked by hand: 1 * 2 + 3 = 5.
	expectAt(test, "map", signal.Map{Of: signal.Const(reachSource),
		Scale: reachScale, Offset: reachOffset}, reachSecond, reachMapped)
}

// TestAWobbleAtATimeBeyondTheGreatestPeriodIsFlatAtTheEdge
//
//	tests: Wobble.At
//	behaviour: past the periods a wobble counts, any two times on a side give the same value
//	added: 2026-12-15
//
//	ft:id=cluster.signal.reach.a_wobble_at_a_time_beyond_the_greatest_period_is_flat_at_the_edge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWobbleAtATimeBeyondTheGreatestPeriodIsFlatAtTheEdge(
	test *testing.T) {
	// Worked by hand: the documentation says such a time is put at the
	// edge, along nought, so a time further out on the same side is at the
	// same place, and the value is that of one seeded number: it stays
	// within the amplitude.
	wobble := signal.Wobble{Amplitude: reachAmplitude, Hz: farHz,
		Seed: reachSeed}
	for _, side := range []time.Duration{1, -1} {
		first := wobble.At(side * reachSecond)
		second := wobble.At(side * reachLater)
		if first != second {
			test.Errorf("side %d: values %v and %v, want the same", side,
				first, second)
		}
		if math.Abs(first) > reachAmplitude {
			test.Errorf("side %d: value %v is past the amplitude", side,
				first)
		}
	}
}

// TestAWobbleWithinTheGreatestPeriodChangesFromOneSecondToTwo
//
//	tests: Wobble.At
//	behaviour: inside the periods a wobble counts, a second and two seconds on give different values
//	anti-test of: TestAWobbleAtATimeBeyondTheGreatestPeriodIsFlatAtTheEdge
//	added: 2026-12-15
//
//	ft:id=cluster.signal.reach.a_wobble_within_the_greatest_period_changes_from_one_second_to_two
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWobbleWithinTheGreatestPeriodChangesFromOneSecondToTwo(
	test *testing.T) {
	// Worked by hand: at a billion periods a second the two times are
	// a billion periods apart, each with its own seeded number, so the
	// values differ unless the hash gave the same number twice.
	wobble := signal.Wobble{Amplitude: reachAmplitude, Hz: nearHz,
		Seed: reachSeed}
	if first, second := wobble.At(reachSecond), wobble.At(reachLater); first == second {
		test.Errorf("values %v and %v, want them to differ", first, second)
	}
}

// capRamp is the ramp the lag stretches follow: rising one a second from
// nought at the start, for longer than any stretch asked.
func capRamp() signal.Ramp {
	return signal.Ramp{From: 0, To: capTop, Start: 0, Over: capOver}
}

// TestALagOverMoreThanAMillionStepsStillTrailsByTau
//
//	tests: Lag.At
//	behaviour: over two million steps taken as a million equal ones, a ramp is trailed by about Tau
//	added: 2026-12-15
//
//	ft:id=cluster.signal.reach.a_lag_over_more_than_a_million_steps_still_trails_by_tau
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALagOverMoreThanAMillionStepsStillTrailsByTau(test *testing.T) {
	// Worked by hand: after many Tau a ramp of rate r is trailed by
	// r * Tau, here 1 * 1 = 1, so at 2000 s the lag is at 1999.
	lag := signal.Lag{Of: capRamp(), Tau: capTau, Start: 0, Step: capStep}
	want := capRate*capLong.Seconds() - capRate*capTau.Seconds()
	if got := lag.At(capLong); !within(got, want, capTolerance) {
		test.Errorf("lag at %v is %v, want %v", capLong, got, want)
	}
}

// TestALagOverFewerThanAMillionStepsTrailsByTauToo
//
//	tests: Lag.At
//	behaviour: over half a million steps a ramp is trailed by about Tau, as over more
//	anti-test of: TestALagOverMoreThanAMillionStepsStillTrailsByTau
//	added: 2026-12-15
//
//	ft:id=cluster.signal.reach.a_lag_over_fewer_than_a_million_steps_trails_by_tau_too
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALagOverFewerThanAMillionStepsTrailsByTauToo(test *testing.T) {
	// Worked by hand: the same, 500 - 1 = 499, with every step the one
	// asked for and none shortened to fit.
	lag := signal.Lag{Of: capRamp(), Tau: capTau, Start: 0, Step: capStep}
	want := capRate*capShort.Seconds() - capRate*capTau.Seconds()
	if got := lag.At(capShort); !within(got, want, capTolerance) {
		test.Errorf("lag at %v is %v, want %v", capShort, got, want)
	}
}
