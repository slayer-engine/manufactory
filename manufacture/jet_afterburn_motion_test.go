// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

// These tests are written against the doc comment of Afterburn and the
// plume work's reading of it: the Speed and Turbulence an Afterburn gives
// are the plume's, a Speed of nought is the picked rate in knot lengths,
// a Turbulence of nil is the picked one and a pointer to nought is none,
// the gas is slower at less throttle, the halo is drawn brighter, and
// each engine of an aircraft has a Seed of its own. Each has an anti-test
// that shows the same from the other side.

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/scene/medium"
	"github.com/slayer-engine/scrith/scene/thing"
)

const (
	// afterburnTestKnotRate is the carry rate of the gas in knot lengths
	// a second when Speed is nought. Picked by the plume work,
	// 2026-12-16: 9.6, which is .4 of a knot a frame at twenty-four
	// frames a second, between a quarter and a half. The plume's Speed
	// is twice this times a knot's length, the gas being carried at half
	// of Speed.
	afterburnTestKnotRate = 9.6
	// afterburnTestKnot is a knot's length in the plume's sizes: its
	// step across, a half, times its stretch, three and a half. Picked
	// by the plume work, 2026-12-16 and defined by medium.Afterburner.
	afterburnTestKnot = .5 * 3.5
	// afterburnTestTurbulence is how deep the knots cut when Turbulence
	// is nil. Picked by the plume work, 2026-12-16: one.
	afterburnTestTurbulence = 1.0
	// afterburnTestSheath is how many times brighter the halo is drawn
	// than the old halo. Picked by the plume work, 2026-12-16: three.
	afterburnTestSheath = 3.0
	// afterburnTestGiven is a Speed an afterburn gives. Picked by the
	// plume work, 2026-12-16: forty metres a second.
	afterburnTestGiven = 40.0
	// afterburnTestGivenTurbulence is a Turbulence an afterburn gives.
	// Picked by the plume work, 2026-12-16: .2, under the picked one.
	afterburnTestGivenTurbulence = .2
	// afterburnTestMostSpeed is the largest Speed that check accepts.
	// Defined by the comment of check: three thousand metres a second.
	afterburnTestMostSpeed = 3000.0
	// afterburnTestMostTurbulence is the largest Turbulence that check
	// accepts. Defined by the comment of check: one.
	afterburnTestMostTurbulence = 1.0
)

// ptr is a pointer to a number, for the Turbulence of an Afterburn.
func ptr(value float64) *float64 { return &value }

// plumesOf is the afterburner media among the volumes, in order.
func plumesOf(t *testing.T, volumes []thing.Volume) []medium.Afterburner {
	t.Helper()
	var plumes []medium.Afterburner
	for _, volume := range volumes {
		plumes = append(plumes, plumeOf(t, volume))
	}
	return plumes
}

// pickedSpeed is the Speed a plume has when none is given, worked from
// its radii: twice the knot rate times its knot's length, which is its
// size, the root of its radii's product, times afterburnTestKnot.
func pickedSpeed(plume medium.Afterburner) float64 {
	return 2 * afterburnTestKnotRate * afterburnTestKnot *
		math.Sqrt(plume.RadiusX*plume.RadiusZ)
}

// TestAFullThrottleAfterburnMovesByTheDefaultSpeedAndTurbulence
//
//	tests: JetDisplayAfterburn
//	behaviour: a throttle of one with no Speed or Turbulence gives the picked knot rate and Turbulence
//	added: 2026-12-16
//
//	ft:id=manufacture.jet_afterburn_motion.a_full_throttle_afterburn_moves_by_the_default_speed_and_turbulence
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFullThrottleAfterburnMovesByTheDefaultSpeedAndTurbulence(
	t *testing.T) {
	for _, name := range []string{"f135", A12DisplayKind, WS110DisplayKind} {
		for index, plume := range plumesOf(t, afterburnVolumes(t, name,
			Afterburn{Throttle: 1})) {
			if !afterburnNear(plume.Speed, pickedSpeed(plume)) ||
				!afterburnNear(plume.Turbulence, afterburnTestTurbulence) {
				t.Errorf("%s plume %d has Speed %v, Turbulence %v", name, index,
					plume.Speed, plume.Turbulence)
			}
		}
	}
}

// TestAnAfterburnWithItsOwnSpeedAndTurbulenceKeepsThem
//
//	tests: JetDisplayAfterburn
//	behaviour: a Speed and a Turbulence given are the plume's, and not the picked ones
//	anti-test of: TestAFullThrottleAfterburnMovesByTheDefaultSpeedAndTurbulence
//	added: 2026-12-16
//
//	ft:id=manufacture.jet_afterburn_motion.an_afterburn_with_its_own_speed_and_turbulence_keeps_them
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAfterburnWithItsOwnSpeedAndTurbulenceKeepsThem(t *testing.T) {
	for index, plume := range plumesOf(t, afterburnVolumes(t, "f135",
		Afterburn{Throttle: 1, Speed: afterburnTestGiven,
			Turbulence: ptr(afterburnTestGivenTurbulence)})) {
		if !afterburnNear(plume.Speed, afterburnTestGiven) ||
			!afterburnNear(plume.Turbulence, afterburnTestGivenTurbulence) {
			t.Errorf("plume %d has Speed %v, Turbulence %v", index,
				plume.Speed, plume.Turbulence)
		}
	}
}

// TestATurbulenceOfNoughtIsSteadyGas
//
//	tests: JetDisplayAfterburn
//	behaviour: a pointer to nought as Turbulence gives plumes with Turbulence nought, not the picked one
//	added: 2026-12-16
//
//	ft:id=manufacture.jet_afterburn_motion.a_turbulence_of_nought_is_steady_gas
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATurbulenceOfNoughtIsSteadyGas(t *testing.T) {
	for index, plume := range plumesOf(t, afterburnVolumes(t, "f135",
		Afterburn{Throttle: 1, Turbulence: ptr(0)})) {
		if plume.Turbulence != 0 || plume.Speed <= 0 {
			t.Errorf("plume %d has Turbulence %v, Speed %v", index,
				plume.Turbulence, plume.Speed)
		}
	}
}

// TestANilTurbulenceIsNotNought
//
//	tests: JetDisplayAfterburn
//	behaviour: a nil Turbulence gives the picked one, one, and not nought
//	anti-test of: TestATurbulenceOfNoughtIsSteadyGas
//	added: 2026-12-16
//
//	ft:id=manufacture.jet_afterburn_motion.a_nil_turbulence_is_not_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANilTurbulenceIsNotNought(t *testing.T) {
	for index, plume := range plumesOf(t, afterburnVolumes(t, "f135",
		Afterburn{Throttle: 1})) {
		if plume.Turbulence != afterburnTestTurbulence {
			t.Errorf("plume %d has Turbulence %v", index, plume.Turbulence)
		}
	}
}

// TestLessThrottleGivesSlowerGas
//
//	tests: JetDisplayAfterburn
//	behaviour: half throttle gives half the speed, the picked one and a given one alike
//	added: 2026-12-16
//
//	ft:id=manufacture.jet_afterburn_motion.less_throttle_gives_slower_gas
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestLessThrottleGivesSlowerGas(t *testing.T) {
	for _, speed := range []float64{0, afterburnTestGiven} {
		for index, plume := range plumesOf(t, afterburnVolumes(t, "f135",
			Afterburn{Throttle: afterburnTestHalf, Speed: speed})) {
			want := afterburnTestHalf * pickedSpeed(plume)
			if speed > 0 {
				want = afterburnTestHalf * speed
			}
			if !afterburnNear(plume.Speed, want) {
				t.Errorf("Speed %v: plume %d moves at %v, want %v", speed,
					index, plume.Speed, want)
			}
		}
	}
}

// TestFullThrottleLeavesTheSpeedWhole
//
//	tests: JetDisplayAfterburn
//	behaviour: a throttle of one leaves the speed as given, and a throttle of nought gives no plume
//	anti-test of: TestLessThrottleGivesSlowerGas
//	added: 2026-12-16
//
//	ft:id=manufacture.jet_afterburn_motion.full_throttle_leaves_the_speed_whole
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFullThrottleLeavesTheSpeedWhole(t *testing.T) {
	for index, plume := range plumesOf(t, afterburnVolumes(t, "f135",
		Afterburn{Throttle: 1, Speed: afterburnTestGiven})) {
		if !afterburnNear(plume.Speed, afterburnTestGiven) {
			t.Errorf("plume %d moves at %v, want %v", index, plume.Speed,
				afterburnTestGiven)
		}
	}
	if got := afterburnVolumes(t, "f135",
		Afterburn{Speed: afterburnTestGiven}); len(got) != 0 {
		t.Errorf("an unlit afterburn with a Speed has %d volumes", len(got))
	}
}

// TestTheHaloIsDrawnThreeTimesAsBrightAsItWas
//
//	tests: JetDisplayAfterburn
//	behaviour: the halo's glow is three times the old halo's, at throttle one
//	added: 2026-12-16
//
//	ft:id=manufacture.jet_afterburn_motion.the_halo_is_drawn_three_times_as_bright_as_it_was
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheHaloIsDrawnThreeTimesAsBrightAsItWas(t *testing.T) {
	got := afterburnVolumes(t, "f135", Afterburn{Throttle: 1})
	if !glowNear(got[0].Material.Glow, oldHaloGlow.Scale(afterburnTestSheath)) {
		t.Errorf("the halo glows %v", got[0].Material.Glow)
	}
}

// TestTheCoreIsDrawnAsBrightAsItWas
//
//	tests: JetDisplayAfterburn
//	behaviour: the core's glow is the old core's, at throttle one, and not raised with the halo's
//	anti-test of: TestTheHaloIsDrawnThreeTimesAsBrightAsItWas
//	added: 2026-12-16
//
//	ft:id=manufacture.jet_afterburn_motion.the_core_is_drawn_as_bright_as_it_was
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheCoreIsDrawnAsBrightAsItWas(t *testing.T) {
	got := afterburnVolumes(t, "f135", Afterburn{Throttle: 1})
	if !glowNear(got[1].Material.Glow, oldCoreGlow) {
		t.Errorf("the core glows %v", got[1].Material.Glow)
	}
}

// TestEachEngineOfAnAircraftHasASeedOfItsOwn
//
//	tests: JetDisplayAfterburn
//	behaviour: the A-12's two engines and the WS-110's four have different plume Seeds, and so move apart
//	added: 2026-12-16
//
//	ft:id=manufacture.jet_afterburn_motion.each_engine_of_an_aircraft_has_a_seed_of_its_own
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEachEngineOfAnAircraftHasASeedOfItsOwn(t *testing.T) {
	for name, engines := range map[string]int{A12DisplayKind: 2,
		WS110DisplayKind: 4} {
		plumes := plumesOf(t, afterburnVolumes(t, name, Afterburn{Throttle: 1}))
		if len(plumes) != 2*engines {
			t.Fatalf("%s has %d plumes, want %d", name, len(plumes), 2*engines)
		}
		seen := map[uint64]int{}
		for engine := range engines {
			seen[plumes[2*engine].Seed]++
		}
		if len(seen) != engines {
			t.Errorf("%s: %d engines have %d different seeds", name, engines,
				len(seen))
		}
	}
}

// TestAnEnginesHaloAndCoreShareASeedAndARebuildRepeatsIt
//
//	tests: JetDisplayAfterburn
//	behaviour: one engine's halo and core have the same Seed, and the same display again has the same Seeds
//	anti-test of: TestEachEngineOfAnAircraftHasASeedOfItsOwn
//	added: 2026-12-16
//
//	ft:id=manufacture.jet_afterburn_motion.an_engines_halo_and_core_share_a_seed_and_a_rebuild_repeats_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnEnginesHaloAndCoreShareASeedAndARebuildRepeatsIt(t *testing.T) {
	burn := Afterburn{Throttle: 1}
	first := plumesOf(t, afterburnVolumes(t, A12DisplayKind, burn))
	second := plumesOf(t, afterburnVolumes(t, A12DisplayKind, burn))
	for index := range first {
		if first[index].Seed != second[index].Seed {
			t.Errorf("plume %d had Seed %d, then %d", index, first[index].Seed,
				second[index].Seed)
		}
	}
	for engine := range 2 {
		if first[2*engine].Seed != first[2*engine+1].Seed {
			t.Errorf("engine %d: halo Seed %d, core Seed %d", engine,
				first[2*engine].Seed, first[2*engine+1].Seed)
		}
	}
}

// TestASpeedOrTurbulenceOutOfRangeIsRefused
//
//	tests: Afterburn.check
//	behaviour: a Speed or Turbulence that is negative, past its most, or not finite is refused by name
//	added: 2026-12-16
//
//	ft:id=manufacture.jet_afterburn_motion.a_speed_or_turbulence_out_of_range_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASpeedOrTurbulenceOutOfRangeIsRefused(t *testing.T) {
	for _, bad := range []float64{-1, math.NaN(), math.Inf(1)} {
		if !refusedFor(Afterburn{Throttle: 1, Speed: bad}, "Speed", bad) ||
			!refusedFor(Afterburn{Throttle: 1, Turbulence: ptr(bad)},
				"Turbulence", bad) {
			t.Errorf("a value of %v was not refused by name", bad)
		}
	}
	if !refusedFor(Afterburn{Speed: afterburnTestMostSpeed * 2}, "Speed",
		afterburnTestMostSpeed*2) || !refusedFor(Afterburn{
		Turbulence: ptr(afterburnTestMostTurbulence * 2)}, "Turbulence",
		afterburnTestMostTurbulence*2) {
		t.Error("a Speed or Turbulence past its most was not refused")
	}
}

// TestASpeedAndTurbulenceAtTheirMostAreAccepted
//
//	tests: Afterburn.check
//	behaviour: a Speed of three thousand and a Turbulence of one, and noughts, are accepted
//	anti-test of: TestASpeedOrTurbulenceOutOfRangeIsRefused
//	added: 2026-12-16
//
//	ft:id=manufacture.jet_afterburn_motion.a_speed_and_turbulence_at_their_most_are_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASpeedAndTurbulenceAtTheirMostAreAccepted(t *testing.T) {
	for _, burn := range []Afterburn{{}, {Throttle: 1, Turbulence: ptr(0)},
		{Throttle: 1, Speed: afterburnTestMostSpeed,
			Turbulence: ptr(afterburnTestMostTurbulence)}} {
		if err := burn.check(); err != nil {
			t.Errorf("%+v was refused: %v", burn, err)
		}
	}
}
