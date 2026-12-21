// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

// These tests are written against the specification in
// jet_afterburn.go alone, before any body exists. Where it leaves a
// choice the reading is this.
//
// An afterburn is checked whether it is lit or not, so a bad one is an
// error even with a Throttle of nought. A lit afterburn on a view that is
// not the complete display is refused with the old sentence. The
// "least throttle" is a small lit one, a thousandth. The plain jet
// display's old reach was 14 radii, so a Reach of nought is 7 diameters
// there; the J58 and the A-12 keep 15 radii, and the WS-110 its 12.5
// metres.

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/medium"
	"github.com/slayer-engine/scrith/scene/thing"
)

const (
	// afterburnTestNear is how near two lengths must agree. Picked by
	// the cockpit work, 2026-12-15: products of a few decimal fractions,
	// to rounding.
	afterburnTestNear = 1e-9
	// afterburnTestExit is the exit radius the plume tests use. Picked
	// by the cockpit work, 2026-12-15: two metres, so a diameter is four
	// and every length below is worked by hand.
	afterburnTestExit = 2.0
	// afterburnTestLeast is a throttle just lit. Picked by the cockpit
	// work, 2026-12-15: a thousandth, above nought and far below a
	// quarter.
	afterburnTestLeast = 1e-3
	// afterburnTestHalf is half throttle. Defined.
	afterburnTestHalf = .5
	// afterburnTestNearFull is a throttle just under full. Picked by the
	// cockpit work, 2026-12-15: nine tenths, whose share is exact enough
	// to work by hand.
	afterburnTestNearFull = .9
	// afterburnTestThird is a throttle of three tenths. Picked by the
	// cockpit work, 2026-12-15: its share of a plume of five cells is
	// two and three eighths, which rounds to two and not to one.
	afterburnTestThird = .3
	// afterburnTestReach is a Reach in diameters. Picked by the cockpit
	// work, 2026-12-15: four, short of the picked seven and a half.
	afterburnTestReach = 4.0
	// afterburnTestCells is a Cells count. Picked by the cockpit work,
	// 2026-12-15: eight, more than the picked five.
	afterburnTestCells = 8
	// afterburnTestGlow is a Glow. Picked by the cockpit work,
	// 2026-12-15: three, a scene exposed for night.
	afterburnTestGlow = 3.0
	// afterburnTestLong is a Reach in diameters longer than any default.
	// Picked by the cockpit work, 2026-12-15: ten.
	afterburnTestLong = 10.0
	// afterburnTestShort is a Reach in diameters shorter than any
	// default. Picked by the cockpit work, 2026-12-15: three.
	afterburnTestShort = 3.0
	// afterburnTestSeed is the seed the displays are made from. Picked
	// by the cockpit work, 2026-12-15: five, as the neighbouring tests.
	afterburnTestSeed = 5
	// afterburnTestMostReach is the longest Reach that is accepted, in
	// diameters. Defined by the comment of check: sixty.
	afterburnTestMostReach = 60.0
	// afterburnTestMostCells is the most Cells that are accepted.
	// Defined by the comment of check: twenty-four.
	afterburnTestMostCells = 24
	// afterburnTestMostGlow is the largest Glow that is accepted.
	// Defined by the comment of check: a thousand.
	afterburnTestMostGlow = 1000.0
)

// The old picture's numbers, worked from the display as it was drawn
// when the plume was only on or off.
const (
	// oldJetRadii is the reach of a plain jet display's plume, in radii
	// of its nozzle: fourteen. Defined by the old code.
	oldJetRadii = 14.0
	// oldJ58Radii is the reach of the J58's plume in radii: fifteen.
	// Defined by the old code.
	oldJ58Radii = 15.0
	// oldCells is the cells of the old core: five. Defined by the old
	// code.
	oldCells = 5
	// oldCore is the old core's share of the length: .83. Defined by the
	// old code.
	oldCore = .83
	// oldWS110Reach is the WS-110's plume in metres. Defined by the old
	// code.
	oldWS110Reach = 12.5
	// oldWS110Exit is the WS-110's outlet radius in metres. Defined by
	// the old code.
	oldWS110Exit = .67
	// oldWS110Phase is the step in phase between the WS-110's plumes.
	// Defined by the old code.
	oldWS110Phase = 1.7
	// oldA12Phase is the A-12 plume's phase, times the side. Defined by
	// the old code.
	oldA12Phase = 1.3
	// oldHaloName and oldCoreName are the old materials' names.
	oldHaloName = "exhaust halo"
	oldCoreName = "shock cells"
)

var (
	// oldHaloGlow is the old halo's glow. Defined by the old code.
	oldHaloGlow = maths.RGB(2.4, .50, .16)
	// oldCoreGlow is the old core's glow. Defined by the old code.
	oldCoreGlow = maths.RGB(4.1, 2.6, 4.6)
)

// afterburnNear is whether two lengths agree to the tolerance.
func afterburnNear(got, want float64) bool {
	return math.Abs(got-want) <= afterburnTestNear
}

// afterburnVolumes makes the named display with the afterburn and
// returns its volumes.
func afterburnVolumes(t *testing.T, name string,
	burn Afterburn) []thing.Volume {
	t.Helper()
	row, err := JetDisplayAfterburn(name, "", burn)
	if err != nil {
		t.Fatal(err)
	}
	made, err := MakeWithComplexity(row, Sow(afterburnTestSeed), "quick")
	if err != nil {
		t.Fatal(err)
	}
	return made.LocalVolumes()
}

// plumeOf is the afterburner medium of a volume.
func plumeOf(t *testing.T, volume thing.Volume) medium.Afterburner {
	t.Helper()
	plume, ok := volume.Medium.(medium.Afterburner)
	if !ok {
		t.Fatalf("a volume is a %T, not an afterburner", volume.Medium)
	}
	return plume
}

// refusedFor is whether the afterburn is refused with the package's
// sentence, naming the field and the value.
func refusedFor(burn Afterburn, field string, value any) bool {
	err := burn.check()
	return err != nil && errors.Is(err, errAfterburn) &&
		strings.Contains(err.Error(), field) &&
		strings.Contains(err.Error(), fmt.Sprint(value))
}

// glowNear is whether two lights agree to the tolerance.
func glowNear(got, want maths.Light) bool {
	return afterburnNear(got.R, want.R) && afterburnNear(got.G, want.G) &&
		afterburnNear(got.B, want.B)
}

// oldPlumeFault is empty when the pair of volumes from at is the old
// picture of one outlet, worked from its radii, reach and phase, and
// otherwise says what differs: bounds, materials, cells or phase.
func oldPlumeFault(t *testing.T, volumes []thing.Volume, at int,
	radiusX, radiusZ, reach, phase float64) string {
	t.Helper()
	if len(volumes) < at+2 {
		return fmt.Sprintf("only %d volumes", len(volumes))
	}
	halo := medium.Afterburner{RadiusX: radiusX, RadiusZ: radiusZ,
		Length: reach, Phase: phase}
	core := halo
	core.Core, core.Cells, core.Length = true, oldCells, oldCore*reach
	for index, want := range []medium.Afterburner{halo, core} {
		got := plumeOf(t, volumes[at+index])
		// A plume that moves has bounds wide by its sway, which is
		// the plume's and not the old picture's: the old picture is the
		// radii, length, cells and phase, so the Speed is the plume's.
		want.Speed = got.Speed
		lo, hi := got.Bounds(), want.Bounds()
		if !afterburnNear(lo.Min.X, hi.Min.X) ||
			!afterburnNear(lo.Max.X, hi.Max.X) ||
			!afterburnNear(lo.Max.Y, hi.Max.Y) ||
			!afterburnNear(lo.Max.Z, hi.Max.Z) ||
			!afterburnNear(lo.Min.Z, hi.Min.Z) {
			return fmt.Sprintf("bounds %+v, want %+v", lo, hi)
		}
		if got.Cells != want.Cells || got.Core != want.Core ||
			!afterburnNear(got.Phase, want.Phase) {
			return fmt.Sprintf("plume %+v, want %+v", got, want)
		}
	}
	halos, cores := volumes[at].Material, volumes[at+1].Material
	if halos.Name != oldHaloName || !glowNear(halos.Glow, oldHaloGlow.Scale(afterburnTestSheath)) ||
		cores.Name != oldCoreName || !glowNear(cores.Glow, oldCoreGlow) {
		return fmt.Sprintf("materials %+v and %+v", *halos, *cores)
	}
	return ""
}

// TestAnAfterburnThrottleAboveNoughtIsLit
//
//	tests: Afterburn.lit
//	behaviour: a throttle just above nought, and one of full, are lit
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.an_afterburn_throttle_above_nought_is_lit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAfterburnThrottleAboveNoughtIsLit(t *testing.T) {
	// Defined by lit's comment: lit is a throttle above nought.
	for _, throttle := range []float64{afterburnTestLeast, 1} {
		if !(Afterburn{Throttle: throttle}).lit() {
			t.Errorf("a throttle of %v is not lit", throttle)
		}
	}
}

// TestAnAfterburnThrottleOfNoughtOrBelowIsNotLit
//
//	tests: Afterburn.lit
//	behaviour: the zero afterburn, a throttle of nought and a negative one are not lit
//	anti-test of: TestAnAfterburnThrottleAboveNoughtIsLit
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.an_afterburn_throttle_of_nought_or_below_is_not_lit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAfterburnThrottleOfNoughtOrBelowIsNotLit(t *testing.T) {
	// Defined by lit's comment: nought is out, and so is anything
	// under it.
	if (Afterburn{}).lit() || (Afterburn{Throttle: 0}).lit() ||
		(Afterburn{Throttle: -afterburnTestLeast}).lit() {
		t.Error("an afterburn at nought or below is lit")
	}
	// The other fields do not light it.
	if (Afterburn{Reach: afterburnTestReach, Cells: afterburnTestCells,
		Glow: afterburnTestGlow}).lit() {
		t.Error("an afterburn with no throttle is lit by its other fields")
	}
}

// TestAnAfterburnThrottleFromNoughtToOneIsAccepted
//
//	tests: Afterburn.check
//	behaviour: throttles of nought and one, the ends of its range, are accepted
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.an_afterburn_throttle_from_nought_to_one_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAfterburnThrottleFromNoughtToOneIsAccepted(t *testing.T) {
	for _, throttle := range []float64{0, 1} {
		if err := (Afterburn{Throttle: throttle}).check(); err != nil {
			t.Errorf("a throttle of %v is refused: %v", throttle, err)
		}
	}
}

// TestAnAfterburnThrottleJustOutsideNoughtToOneIsRefused
//
//	tests: Afterburn.check
//	behaviour: a throttle the least step over one or under nought is refused naming it
//	anti-test of: TestAnAfterburnThrottleFromNoughtToOneIsAccepted
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.an_afterburn_throttle_just_outside_nought_to_one_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAfterburnThrottleJustOutsideNoughtToOneIsRefused(t *testing.T) {
	// The nearest floats outside the range, by Nextafter.
	for _, throttle := range []float64{math.Nextafter(1, 2),
		math.Nextafter(0, -1)} {
		if !refusedFor(Afterburn{Throttle: throttle}, "Throttle", throttle) {
			t.Errorf("a throttle of %v is not refused as it should be",
				throttle)
		}
	}
}

// TestAnAfterburnReachFromNoughtToSixtyIsAccepted
//
//	tests: Afterburn.check
//	behaviour: reaches of nought and sixty diameters, the ends of its range, are accepted
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.an_afterburn_reach_from_nought_to_sixty_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAfterburnReachFromNoughtToSixtyIsAccepted(t *testing.T) {
	for _, reach := range []float64{0, afterburnTestMostReach} {
		if err := (Afterburn{Throttle: 1, Reach: reach}).check(); err != nil {
			t.Errorf("a reach of %v is refused: %v", reach, err)
		}
	}
}

// TestAnAfterburnReachJustOutsideNoughtToSixtyIsRefused
//
//	tests: Afterburn.check
//	behaviour: a reach the least step over sixty or under nought is refused naming it
//	anti-test of: TestAnAfterburnReachFromNoughtToSixtyIsAccepted
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.an_afterburn_reach_just_outside_nought_to_sixty_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAfterburnReachJustOutsideNoughtToSixtyIsRefused(t *testing.T) {
	for _, reach := range []float64{
		math.Nextafter(afterburnTestMostReach, afterburnTestMostReach+1),
		math.Nextafter(0, -1)} {
		if !refusedFor(Afterburn{Throttle: 1, Reach: reach}, "Reach", reach) {
			t.Errorf("a reach of %v is not refused as it should be", reach)
		}
	}
}

// TestAfterburnCellsFromNoughtToTwentyFourAreAccepted
//
//	tests: Afterburn.check
//	behaviour: cells of nought and twenty-four, the ends of their range, are accepted
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.afterburn_cells_from_nought_to_twenty_four_are_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAfterburnCellsFromNoughtToTwentyFourAreAccepted(t *testing.T) {
	for _, cells := range []int{0, afterburnTestMostCells} {
		if err := (Afterburn{Throttle: 1, Cells: cells}).check(); err != nil {
			t.Errorf("%d cells are refused: %v", cells, err)
		}
	}
}

// TestAfterburnCellsOneOutsideNoughtToTwentyFourAreRefused
//
//	tests: Afterburn.check
//	behaviour: twenty-five cells, and minus one, are refused naming the count
//	anti-test of: TestAfterburnCellsFromNoughtToTwentyFourAreAccepted
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.afterburn_cells_one_outside_nought_to_twenty_four_are_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAfterburnCellsOneOutsideNoughtToTwentyFourAreRefused(t *testing.T) {
	for _, cells := range []int{afterburnTestMostCells + 1, -1} {
		if !refusedFor(Afterburn{Throttle: 1, Cells: cells}, "Cells", cells) {
			t.Errorf("%d cells are not refused as they should be", cells)
		}
	}
}

// TestAnAfterburnGlowFromNoughtToAThousandIsAccepted
//
//	tests: Afterburn.check
//	behaviour: glows of nought and a thousand, the ends of its range, are accepted
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.an_afterburn_glow_from_nought_to_a_thousand_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAfterburnGlowFromNoughtToAThousandIsAccepted(t *testing.T) {
	for _, glow := range []float64{0, afterburnTestMostGlow} {
		if err := (Afterburn{Throttle: 1, Glow: glow}).check(); err != nil {
			t.Errorf("a glow of %v is refused: %v", glow, err)
		}
	}
}

// TestAnAfterburnGlowJustOutsideNoughtToAThousandIsRefused
//
//	tests: Afterburn.check
//	behaviour: a glow the least step over a thousand or under nought is refused naming it
//	anti-test of: TestAnAfterburnGlowFromNoughtToAThousandIsAccepted
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.an_afterburn_glow_just_outside_nought_to_a_thousand_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAfterburnGlowJustOutsideNoughtToAThousandIsRefused(t *testing.T) {
	for _, glow := range []float64{
		math.Nextafter(afterburnTestMostGlow, afterburnTestMostGlow+1),
		math.Nextafter(0, -1)} {
		if !refusedFor(Afterburn{Throttle: 1, Glow: glow}, "Glow", glow) {
			t.Errorf("a glow of %v is not refused as it should be", glow)
		}
	}
}

// TestTheLargestFiniteAfterburnNumbersInRangeAreAccepted
//
//	tests: Afterburn.check
//	behaviour: the floats just inside each range's top end are finite and accepted
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.the_largest_finite_afterburn_numbers_in_range_are_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheLargestFiniteAfterburnNumbersInRangeAreAccepted(t *testing.T) {
	burn := Afterburn{
		Throttle: math.Nextafter(1, 0),
		Reach:    math.Nextafter(afterburnTestMostReach, 0),
		Glow:     math.Nextafter(afterburnTestMostGlow, 0),
	}
	if err := burn.check(); err != nil {
		t.Errorf("an afterburn just inside every range is refused: %v", err)
	}
}

// TestAnAfterburnNumberThatIsNotFiniteIsRefusedInEachField
//
//	tests: Afterburn.check
//	behaviour: not-a-number and infinity in the Throttle, Reach and Glow are refused naming them
//	anti-test of: TestTheLargestFiniteAfterburnNumbersInRangeAreAccepted
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.an_afterburn_number_that_is_not_finite_is_refused_in_each_field
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAfterburnNumberThatIsNotFiniteIsRefusedInEachField(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	for _, burn := range []struct {
		field string
		value float64
		burn  Afterburn
	}{
		{"Throttle", nan, Afterburn{Throttle: nan}},
		{"Throttle", -inf, Afterburn{Throttle: -inf}},
		{"Reach", nan, Afterburn{Throttle: 1, Reach: nan}},
		{"Reach", inf, Afterburn{Throttle: 1, Reach: inf}},
		{"Glow", nan, Afterburn{Throttle: 1, Glow: nan}},
		{"Glow", inf, Afterburn{Throttle: 1, Glow: inf}},
	} {
		if !refusedFor(burn.burn, burn.field, burn.value) {
			t.Errorf("a %s of %v is not refused as it should be",
				burn.field, burn.value)
		}
	}
}

// TestAnAfterburnPlumeAtFullThrottleHasTheWholePickedLengthCellsAndGlow
//
//	tests: Afterburn.plume
//	behaviour: at full throttle a plume is 7.5 diameters long, five cells, its core .83 of that
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.an_afterburn_plume_at_full_throttle_has_the_whole_picked_length_cells_and_glow
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAfterburnPlumeAtFullThrottleHasTheWholePickedLengthCellsAndGlow(
	t *testing.T) {
	reach, core, cells, glow := (Afterburn{Throttle: 1}).plume(
		afterburnTestExit)
	// A diameter is 2 * 2 = 4 m, so the plume is 7.5 * 4 = 30 m, its
	// core .83 * 30 = 24.9 m, its cells the picked 5, and its glow 1,
	// the picked glow left alone, times the throttle of 1.
	const wantReach, wantCore, wantCells, wantGlow = 30.0, 24.9, 5, 1.0
	if !afterburnNear(reach, wantReach) || !afterburnNear(core, wantCore) ||
		cells != wantCells || !afterburnNear(glow, wantGlow) {
		t.Errorf("got %v, %v, %d, %v; want %v, %v, %d, %v", reach, core,
			cells, glow, wantReach, wantCore, wantCells, wantGlow)
	}
}

// TestAnAfterburnPlumeJustUnderFullThrottleIsShorterAndDimmer
//
//	tests: Afterburn.plume
//	behaviour: at nine tenths a plume is 27.75 m of a 30 m one and its glow .9
//	anti-test of: TestAnAfterburnPlumeAtFullThrottleHasTheWholePickedLengthCellsAndGlow
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.an_afterburn_plume_just_under_full_throttle_is_shorter_and_dimmer
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAfterburnPlumeJustUnderFullThrottleIsShorterAndDimmer(t *testing.T) {
	reach, core, cells, glow := (Afterburn{Throttle: afterburnTestNearFull}).
		plume(afterburnTestExit)
	// The share is .25 + .75 * .9 = .925, so the length is 30 * .925 =
	// 27.75 m, the core .83 * 27.75 = 23.0325 m, the cells 5 * .925 =
	// 4.625 which rounds to 5, and the glow 1 * .9 = .9.
	const wantReach, wantCore, wantCells, wantGlow = 27.75, 23.0325, 5, .9
	if !afterburnNear(reach, wantReach) || !afterburnNear(core, wantCore) ||
		cells != wantCells || !afterburnNear(glow, wantGlow) {
		t.Errorf("got %v, %v, %d, %v; want %v, %v, %d, %v", reach, core,
			cells, glow, wantReach, wantCore, wantCells, wantGlow)
	}
}

// TestAnAfterburnPlumeAtHalfThrottleIsThreeEighthsShorterWithThreeCells
//
//	tests: Afterburn.plume
//	behaviour: at half throttle a plume is .625 of its length, three cells and half the glow
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.an_afterburn_plume_at_half_throttle_is_three_eighths_shorter_with_three_cells
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAfterburnPlumeAtHalfThrottleIsThreeEighthsShorterWithThreeCells(
	t *testing.T) {
	reach, core, cells, glow := (Afterburn{Throttle: afterburnTestHalf}).
		plume(afterburnTestExit)
	// The share is .25 + .75 * .5 = .625, so the length is 30 * .625 =
	// 18.75 m, the core .83 * 18.75 = 15.5625 m, the cells 5 * .625 =
	// 3.125 which rounds to 3, and the glow 1 * .5 = .5.
	const wantReach, wantCore, wantCells, wantGlow = 18.75, 15.5625, 3, .5
	if !afterburnNear(reach, wantReach) || !afterburnNear(core, wantCore) ||
		cells != wantCells || !afterburnNear(glow, wantGlow) {
		t.Errorf("got %v, %v, %d, %v; want %v, %v, %d, %v", reach, core,
			cells, glow, wantReach, wantCore, wantCells, wantGlow)
	}
}

// TestAnAfterburnPlumeAtHalfThrottleTakesTheReachCellsAndGlowGiven
//
//	tests: Afterburn.plume
//	behaviour: the given Reach, Cells and Glow replace the picked ones, at half throttle
//	anti-test of: TestAnAfterburnPlumeAtHalfThrottleIsThreeEighthsShorterWithThreeCells
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.an_afterburn_plume_at_half_throttle_takes_the_reach_cells_and_glow_given
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAfterburnPlumeAtHalfThrottleTakesTheReachCellsAndGlowGiven(t *testing.T) {
	burn := Afterburn{Throttle: afterburnTestHalf, Reach: afterburnTestReach,
		Cells: afterburnTestCells, Glow: afterburnTestGlow}
	reach, core, cells, glow := burn.plume(afterburnTestExit)
	// A diameter is 4 m, so the full length is 4 * 4 = 16 m and the
	// share .625 makes 10 m, the core .83 * 10 = 8.3 m, the cells 8 *
	// .625 = 5 exactly, and the glow 3 * .5 = 1.5.
	const wantReach, wantCore, wantCells, wantGlow = 10.0, 8.3, 5, 1.5
	if !afterburnNear(reach, wantReach) || !afterburnNear(core, wantCore) ||
		cells != wantCells || !afterburnNear(glow, wantGlow) {
		t.Errorf("got %v, %v, %d, %v; want %v, %v, %d, %v", reach, core,
			cells, glow, wantReach, wantCore, wantCells, wantGlow)
	}
}

// TestAnAfterburnPlumeAtTheLeastThrottleKeepsAQuarterAndOneCell
//
//	tests: Afterburn.plume
//	behaviour: at a thousandth throttle a plume keeps a quarter of its length and one cell
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.an_afterburn_plume_at_the_least_throttle_keeps_a_quarter_and_one_cell
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAfterburnPlumeAtTheLeastThrottleKeepsAQuarterAndOneCell(t *testing.T) {
	reach, core, cells, glow := (Afterburn{Throttle: afterburnTestLeast}).
		plume(afterburnTestExit)
	// The share is .25 + .75 * .001 = .25075, so the length is 30 *
	// .25075 = 7.5225 m, the core .83 * 7.5225 = 6.243675 m, the cells
	// 5 * .25075 = 1.25375 which rounds to 1, and the glow .001.
	const wantReach, wantCore, wantCells, wantGlow = 7.5225, 6.243675, 1, .001
	if !afterburnNear(reach, wantReach) || !afterburnNear(core, wantCore) ||
		cells != wantCells || !afterburnNear(glow, wantGlow) {
		t.Errorf("got %v, %v, %d, %v; want %v, %v, %d, %v", reach, core,
			cells, glow, wantReach, wantCore, wantCells, wantGlow)
	}
	// One cell asked for: .25075 of one rounds to nought, but there are
	// never fewer than one.
	_, _, one, _ := (Afterburn{Throttle: afterburnTestLeast, Cells: 1}).
		plume(afterburnTestExit)
	if one != 1 {
		t.Errorf("a plume of one cell at the least throttle has %d", one)
	}
}

// TestAnAfterburnPlumeAtThreeTenthsThrottleKeepsTwoCells
//
//	tests: Afterburn.plume
//	behaviour: at three tenths a plume keeps 14.25 m of 30 and two cells, not one
//	anti-test of: TestAnAfterburnPlumeAtTheLeastThrottleKeepsAQuarterAndOneCell
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.an_afterburn_plume_at_three_tenths_throttle_keeps_two_cells
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAfterburnPlumeAtThreeTenthsThrottleKeepsTwoCells(t *testing.T) {
	reach, core, cells, glow := (Afterburn{Throttle: afterburnTestThird}).
		plume(afterburnTestExit)
	// The share is .25 + .75 * .3 = .475, so the length is 30 * .475 =
	// 14.25 m, the core .83 * 14.25 = 11.8275 m, the cells 5 * .475 =
	// 2.375 which rounds to 2, and the glow .3.
	const wantReach, wantCore, wantCells, wantGlow = 14.25, 11.8275, 2, .3
	if !afterburnNear(reach, wantReach) || !afterburnNear(core, wantCore) ||
		cells != wantCells || !afterburnNear(glow, wantGlow) {
		t.Errorf("got %v, %v, %d, %v; want %v, %v, %d, %v", reach, core,
			cells, glow, wantReach, wantCore, wantCells, wantGlow)
	}
}

// TestAnUnlitAfterburnHasNoPlumeWhateverElseItGives
//
//	tests: Afterburn.plume
//	behaviour: a throttle of nought gives noughts however long, many and bright it is asked
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.an_unlit_afterburn_has_no_plume_whatever_else_it_gives
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnUnlitAfterburnHasNoPlumeWhateverElseItGives(t *testing.T) {
	burn := Afterburn{Throttle: 0, Reach: afterburnTestReach,
		Cells: afterburnTestCells, Glow: afterburnTestGlow}
	reach, core, cells, glow := burn.plume(afterburnTestExit)
	if reach != 0 || core != 0 || cells != 0 || glow != 0 {
		t.Errorf("an unlit afterburn has a plume of %v, %v, %d, %v",
			reach, core, cells, glow)
	}
}

// TestTheSameAfterburnJustLitHasAPlume
//
//	tests: Afterburn.plume
//	behaviour: the same Reach, Cells and Glow at a thousandth throttle give a plume
//	anti-test of: TestAnUnlitAfterburnHasNoPlumeWhateverElseItGives
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.the_same_afterburn_just_lit_has_a_plume
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameAfterburnJustLitHasAPlume(t *testing.T) {
	burn := Afterburn{Throttle: afterburnTestLeast, Reach: afterburnTestReach,
		Cells: afterburnTestCells, Glow: afterburnTestGlow}
	reach, core, cells, glow := burn.plume(afterburnTestExit)
	// The full length is 4 * 4 = 16 m, the share .25075, so 4.012 m,
	// the core .83 * 4.012 = 3.32996 m, the cells 8 * .25075 = 2.006
	// which rounds to 2, and the glow 3 * .001 = .003.
	const wantReach, wantCore, wantCells, wantGlow = 4.012, 3.32996, 2, .003
	if !afterburnNear(reach, wantReach) || !afterburnNear(core, wantCore) ||
		cells != wantCells || !afterburnNear(glow, wantGlow) {
		t.Errorf("got %v, %v, %d, %v; want %v, %v, %d, %v", reach, core,
			cells, glow, wantReach, wantCore, wantCells, wantGlow)
	}
}

// TestAnUnlitAfterburnGivesADisplayWithNoPlumes
//
//	tests: JetDisplayAfterburn
//	behaviour: the zero afterburn gives a jet display with no volumes
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.an_unlit_afterburn_gives_a_display_with_no_plumes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnUnlitAfterburnGivesADisplayWithNoPlumes(t *testing.T) {
	if got := afterburnVolumes(t, "f135", Afterburn{}); len(got) != 0 {
		t.Errorf("an unlit jet display has %d volumes", len(got))
	}
}

// TestALitAfterburnGivesAHaloAndACorePerJetDisplay
//
//	tests: JetDisplayAfterburn
//	behaviour: a throttle just lit gives a jet display two volumes, its halo and its core
//	anti-test of: TestAnUnlitAfterburnGivesADisplayWithNoPlumes
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.a_lit_afterburn_gives_a_halo_and_a_core_per_jet_display
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALitAfterburnGivesAHaloAndACorePerJetDisplay(t *testing.T) {
	got := afterburnVolumes(t, "f135", Afterburn{Throttle: afterburnTestLeast})
	if len(got) != 2 {
		t.Fatalf("a lit jet display has %d volumes, want its two", len(got))
	}
	if plumeOf(t, got[0]).Core || !plumeOf(t, got[1]).Core {
		t.Error("the volumes are not a halo and then a core")
	}
}

// TestAFullThrottleJetDisplayDrawsTheOldPlumeOfFourteenRadii
//
//	tests: JetDisplayAfterburn
//	behaviour: a throttle of one gives the F135 the old bounds, cells and materials
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.a_full_throttle_jet_display_draws_the_old_plume_of_fourteen_radii
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFullThrottleJetDisplayDrawsTheOldPlumeOfFourteenRadii(
	t *testing.T) {
	got := afterburnVolumes(t, "f135", Afterburn{Throttle: 1})
	// The F135's radius is .73, its throat .67 * .73 and its nozzle's
	// exit .87 of that, the old display's radius for the plume; the old
	// reach was 14 of them.
	exit := .67 * .73 * .87
	if fault := oldPlumeFault(t, got, 0, exit, exit, oldJetRadii*exit,
		0); fault != "" {
		t.Error(fault)
	}
}

// TestAThrottleJustUnderOneJetDisplayIsNotTheOldPlume
//
//	tests: JetDisplayAfterburn
//	behaviour: at nine tenths the F135 plume differs from the old picture
//	anti-test of: TestAFullThrottleJetDisplayDrawsTheOldPlumeOfFourteenRadii
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.a_throttle_just_under_one_jet_display_is_not_the_old_plume
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAThrottleJustUnderOneJetDisplayIsNotTheOldPlume(t *testing.T) {
	got := afterburnVolumes(t, "f135", Afterburn{Throttle: afterburnTestNearFull})
	exit := .67 * .73 * .87
	if oldPlumeFault(t, got, 0, exit, exit, oldJetRadii*exit, 0) == "" {
		t.Error("a throttle under one draws the old plume")
	}
}

// TestTheJ58DisplayDrawsTheOldPlumeOfFifteenRadii
//
//	tests: J58Component
//	behaviour: the lit J58 nozzle has the old bounds, five cells and materials
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.the_j58_display_draws_the_old_plume_of_fifteen_radii
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheJ58DisplayDrawsTheOldPlumeOfFifteenRadii(t *testing.T) {
	row, err := J58Component("lit-nozzle", J58BypassSpec{
		DiameterM: .13, EnvelopeM: 1.58})
	if err != nil {
		t.Fatal(err)
	}
	made, err := MakeWithComplexity(row, Sow(afterburnTestSeed), "quick")
	if err != nil {
		t.Fatal(err)
	}
	// The old plume was 15 radii of the nozzle's exit, from its frame,
	// at a phase of nought.
	exit := j58Read.Nozzle.Exit
	if fault := oldPlumeFault(t, made.LocalVolumes(), 0, exit, exit,
		oldJ58Radii*exit, 0); fault != "" {
		t.Error(fault)
	}
}

// TestTheJ58DisplayIsNotTheJetDisplaysFourteenRadii
//
//	tests: J58Component
//	behaviour: the lit J58 nozzle is longer than 14 radii, not the plain jet's reach
//	anti-test of: TestTheJ58DisplayDrawsTheOldPlumeOfFifteenRadii
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.the_j58_display_is_not_the_jet_displays_fourteen_radii
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheJ58DisplayIsNotTheJetDisplaysFourteenRadii(t *testing.T) {
	row, err := J58Component("lit-nozzle", J58BypassSpec{
		DiameterM: .13, EnvelopeM: 1.58})
	if err != nil {
		t.Fatal(err)
	}
	made, err := MakeWithComplexity(row, Sow(afterburnTestSeed), "quick")
	if err != nil {
		t.Fatal(err)
	}
	exit := j58Read.Nozzle.Exit
	if oldPlumeFault(t, made.LocalVolumes(), 0, exit, exit,
		oldJetRadii*exit, 0) == "" {
		t.Error("the J58 plume is the plain jet's fourteen radii")
	}
}

// TestTheA12DrawsTheOldPlumeAtBothOutlets
//
//	tests: JetDisplayEffect
//	behaviour: the lit A-12 has the J58's old bounds and materials, at phases of minus and plus 1.3
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.the_a12_draws_the_old_plume_at_both_outlets
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheA12DrawsTheOldPlumeAtBothOutlets(t *testing.T) {
	row, err := JetDisplayEffect(A12DisplayKind, "", true)
	if err != nil {
		t.Fatal(err)
	}
	made, err := MakeWithComplexity(row, Sow(afterburnTestSeed), "quick")
	if err != nil {
		t.Fatal(err)
	}
	got := made.LocalVolumes()
	if len(got) != 4 {
		t.Fatalf("the A-12 has %d volumes, want 4", len(got))
	}
	// 15 radii of the J58's exit at each outlet, the phase 1.3 times
	// the side, the left side (-1) first.
	exit := j58Read.Nozzle.Exit
	for index, side := range []float64{-1, 1} {
		if fault := oldPlumeFault(t, got, 2*index, exit, exit,
			oldJ58Radii*exit, oldA12Phase*side); fault != "" {
			t.Errorf("outlet %v: %s", side, fault)
		}
	}
}

// TestTheA12IsNotDrawnWithThePlainJetsPlume
//
//	tests: JetDisplayEffect
//	behaviour: the lit A-12 is not the plain jet's 14 radii and its outlets differ in phase
//	anti-test of: TestTheA12DrawsTheOldPlumeAtBothOutlets
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.the_a12_is_not_drawn_with_the_plain_jets_plume
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheA12IsNotDrawnWithThePlainJetsPlume(t *testing.T) {
	row, err := JetDisplayEffect(A12DisplayKind, "", true)
	if err != nil {
		t.Fatal(err)
	}
	made, err := MakeWithComplexity(row, Sow(afterburnTestSeed), "quick")
	if err != nil {
		t.Fatal(err)
	}
	got := made.LocalVolumes()
	exit := j58Read.Nozzle.Exit
	if oldPlumeFault(t, got, 0, exit, exit, oldJetRadii*exit,
		-oldA12Phase) == "" {
		t.Error("the A-12 plume is fourteen radii")
	}
	if oldPlumeFault(t, got, 0, exit, exit, oldJ58Radii*exit,
		oldA12Phase) == "" {
		t.Error("the left outlet has the right outlet's phase")
	}
}

// TestTheWS110DrawsTheOldPlumeAtEachOfItsFourOutlets
//
//	tests: JetDisplayAfterburn
//	behaviour: a throttle of one gives the WS-110 its old 12.5 m plumes, phases 1.7 apart
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.the_ws110_draws_the_old_plume_at_each_of_its_four_outlets
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheWS110DrawsTheOldPlumeAtEachOfItsFourOutlets(t *testing.T) {
	got := afterburnVolumes(t, WS110DisplayKind, Afterburn{Throttle: 1})
	if len(got) != 8 {
		t.Fatalf("the WS-110 has %d volumes, want 8", len(got))
	}
	for index := range 4 {
		if fault := oldPlumeFault(t, got, 2*index, oldWS110Exit, oldWS110Exit,
			oldWS110Reach, float64(index)*oldWS110Phase); fault != "" {
			t.Errorf("outlet %d: %s", index, fault)
		}
	}
}

// TestAHalfThrottleWS110PlumeIsNotTheOldPicture
//
//	tests: JetDisplayAfterburn
//	behaviour: at half throttle the WS-110 plumes differ from the old picture
//	anti-test of: TestTheWS110DrawsTheOldPlumeAtEachOfItsFourOutlets
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.a_half_throttle_ws110_plume_is_not_the_old_picture
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHalfThrottleWS110PlumeIsNotTheOldPicture(t *testing.T) {
	got := afterburnVolumes(t, WS110DisplayKind,
		Afterburn{Throttle: afterburnTestHalf})
	if oldPlumeFault(t, got, 0, oldWS110Exit, oldWS110Exit, oldWS110Reach,
		0) == "" {
		t.Error("a half throttle draws the old plume")
	}
}

// TestALargerAfterburnReachMakesALongerPlume
//
//	tests: JetDisplayAfterburn
//	behaviour: a Reach of ten diameters gives the F135 a plume of twenty radii
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.a_larger_afterburn_reach_makes_a_longer_plume
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALargerAfterburnReachMakesALongerPlume(t *testing.T) {
	got := afterburnVolumes(t, "f135",
		Afterburn{Throttle: 1, Reach: afterburnTestLong})
	// Ten diameters are twenty radii of the exit.
	exit := .67 * .73 * .87
	if plume := plumeOf(t, got[0]); !afterburnNear(plume.Length,
		2*afterburnTestLong*exit) || plume.Length <= oldJetRadii*exit {
		t.Errorf("the halo is %v long, want %v", plume.Length,
			2*afterburnTestLong*exit)
	}
}

// TestASmallerAfterburnReachMakesAShorterPlume
//
//	tests: JetDisplayAfterburn
//	behaviour: a Reach of three diameters gives the F135 a plume of six radii, short of the old
//	anti-test of: TestALargerAfterburnReachMakesALongerPlume
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.a_smaller_afterburn_reach_makes_a_shorter_plume
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASmallerAfterburnReachMakesAShorterPlume(t *testing.T) {
	got := afterburnVolumes(t, "f135",
		Afterburn{Throttle: 1, Reach: afterburnTestShort})
	exit := .67 * .73 * .87
	// Three diameters are six radii.
	if plume := plumeOf(t, got[0]); !afterburnNear(plume.Length,
		2*afterburnTestShort*exit) || plume.Length >= oldJetRadii*exit {
		t.Errorf("the halo is %v long, want %v", plume.Length,
			2*afterburnTestShort*exit)
	}
}

// TestAfterburnHalfThrottleShowsFewerCellsAndAShorterPlume
//
//	tests: JetDisplayAfterburn
//	behaviour: at half throttle the F135 core has three cells and .625 of the old length
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.afterburn_half_throttle_shows_fewer_cells_and_a_shorter_plume
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAfterburnHalfThrottleShowsFewerCellsAndAShorterPlume(t *testing.T) {
	got := afterburnVolumes(t, "f135", Afterburn{Throttle: afterburnTestHalf})
	exit := .67 * .73 * .87
	// The old length 14 * exit times the share .625; the cells 5 * .625
	// = 3.125 rounded; the glow halved.
	const wantCells, share = 3, .625
	halo, core := plumeOf(t, got[0]), plumeOf(t, got[1])
	if core.Cells != wantCells ||
		!afterburnNear(halo.Length, oldJetRadii*exit*share) ||
		!afterburnNear(core.Length, oldCore*oldJetRadii*exit*share) {
		t.Errorf("half throttle gave %d cells, %v and %v long", core.Cells,
			halo.Length, core.Length)
	}
	if !glowNear(got[0].Material.Glow, oldHaloGlow.Scale(afterburnTestSheath*afterburnTestHalf)) ||
		!glowNear(got[1].Material.Glow, oldCoreGlow.Scale(afterburnTestHalf)) {
		t.Error("half throttle did not halve the glow")
	}
}

// TestAfterburnNearFullThrottleKeepsTheFiveCells
//
//	tests: JetDisplayAfterburn
//	behaviour: at nine tenths the F135 core still has five cells, where half has three
//	anti-test of: TestAfterburnHalfThrottleShowsFewerCellsAndAShorterPlume
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.afterburn_near_full_throttle_keeps_the_five_cells
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAfterburnNearFullThrottleKeepsTheFiveCells(t *testing.T) {
	got := afterburnVolumes(t, "f135", Afterburn{Throttle: afterburnTestNearFull})
	// 5 * .925 = 4.625 rounds to 5.
	if cells := plumeOf(t, got[1]).Cells; cells != oldCells {
		t.Errorf("nine tenths throttle has %d cells, want %d", cells, oldCells)
	}
}

// TestALitAfterburnOnAViewIsRefused
//
//	tests: JetDisplayAfterburn
//	behaviour: burners lit on the case view are refused as needing a complete display
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.a_lit_afterburn_on_a_view_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALitAfterburnOnAViewIsRefused(t *testing.T) {
	for name, view := range map[string]string{
		"f135": jetCase, A12DisplayKind: "cutaway"} {
		_, err := JetDisplayAfterburn(name, view,
			Afterburn{Throttle: afterburnTestLeast})
		if err == nil || !strings.Contains(err.Error(), "complete display") {
			t.Errorf("%s with lit burners on a view gave %v", name, err)
		}
	}
}

// TestAnUnlitAfterburnOnAViewIsAccepted
//
//	tests: JetDisplayAfterburn
//	behaviour: the zero afterburn on the case view, or the A-12's cutaway, is accepted
//	anti-test of: TestALitAfterburnOnAViewIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.an_unlit_afterburn_on_a_view_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnUnlitAfterburnOnAViewIsAccepted(t *testing.T) {
	if _, err := JetDisplayAfterburn("f135", jetCase, Afterburn{}); err != nil {
		t.Errorf("an unlit afterburn on the case view: %v", err)
	}
	if _, err := JetDisplayAfterburn(A12DisplayKind, "cutaway",
		Afterburn{}); err != nil {
		t.Errorf("an unlit afterburn on the cutaway: %v", err)
	}
}

// TestAnAfterburnThatDoesNotCheckIsAnErrorForEveryKind
//
//	tests: JetDisplayAfterburn
//	behaviour: a Reach over sixty is refused for a jet, the A-12 and the WS-110, lit or not
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.an_afterburn_that_does_not_check_is_an_error_for_every_kind
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAfterburnThatDoesNotCheckIsAnErrorForEveryKind(t *testing.T) {
	bad := math.Nextafter(afterburnTestMostReach, afterburnTestMostReach+1)
	for _, name := range []string{"f135", A12DisplayKind, WS110DisplayKind} {
		for _, throttle := range []float64{0, 1} {
			_, err := JetDisplayAfterburn(name, "",
				Afterburn{Throttle: throttle, Reach: bad})
			if err == nil || !errors.Is(err, errAfterburn) {
				t.Errorf("%s at throttle %v with a reach of %v gave %v",
					name, throttle, bad, err)
			}
		}
	}
}

// TestAnAfterburnAtTheEdgeOfEveryRangeIsAcceptedForEveryKind
//
//	tests: JetDisplayAfterburn
//	behaviour: a Reach of sixty, the nearest good one, is accepted for a jet, the A-12 and the WS-110
//	anti-test of: TestAnAfterburnThatDoesNotCheckIsAnErrorForEveryKind
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.an_afterburn_at_the_edge_of_every_range_is_accepted_for_every_kind
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAfterburnAtTheEdgeOfEveryRangeIsAcceptedForEveryKind(
	t *testing.T) {
	for _, name := range []string{"f135", A12DisplayKind, WS110DisplayKind} {
		for _, throttle := range []float64{0, 1} {
			_, err := JetDisplayAfterburn(name, "", Afterburn{
				Throttle: throttle, Reach: afterburnTestMostReach})
			if err != nil {
				t.Errorf("%s at throttle %v: %v", name, throttle, err)
			}
		}
	}
}

// TestTheA12CarriesTheSameAfterburnAtBothOutlets
//
//	tests: JetDisplayAfterburn
//	behaviour: the A-12 at half throttle, a reach, cells and glow has the same plume at each outlet
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.the_a12_carries_the_same_afterburn_at_both_outlets
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheA12CarriesTheSameAfterburnAtBothOutlets(t *testing.T) {
	got := afterburnVolumes(t, A12DisplayKind, Afterburn{
		Throttle: afterburnTestHalf, Reach: afterburnTestReach,
		Cells: afterburnTestCells, Glow: afterburnTestGlow})
	if len(got) != 4 {
		t.Fatalf("the A-12 has %d volumes, want 4", len(got))
	}
	// A diameter is 2 * exit; the full length is 4 diameters, the share
	// .625 makes 2.5 diameters, the core .83 of that, the cells 8 *
	// .625 = 5, and the glow 3 * .5 = 1.5 times the picked glows.
	exit := j58Read.Nozzle.Exit
	const share, wantGlow = .625, afterburnTestGlow * afterburnTestHalf
	wantLength := afterburnTestReach * 2 * exit * share
	for outlet := range 2 {
		halo, core := plumeOf(t, got[2*outlet]), plumeOf(t, got[2*outlet+1])
		if !afterburnNear(halo.Length, wantLength) ||
			!afterburnNear(core.Length, oldCore*wantLength) ||
			core.Cells != 5 ||
			!glowNear(got[2*outlet].Material.Glow, oldHaloGlow.Scale(afterburnTestSheath*wantGlow)) ||
			!glowNear(got[2*outlet+1].Material.Glow,
				oldCoreGlow.Scale(wantGlow)) {
			t.Errorf("outlet %d: halo %v, core %v and %d cells", outlet,
				halo.Length, core.Length, core.Cells)
		}
	}
}

// TestAnUnlitA12HasNoPlumeAtEitherOutlet
//
//	tests: JetDisplayAfterburn
//	behaviour: the A-12 with the zero afterburn has no volumes at either outlet
//	anti-test of: TestTheA12CarriesTheSameAfterburnAtBothOutlets
//	added: 2026-12-15
//
//	ft:id=manufacture.jet_afterburn.an_unlit_a12_has_no_plume_at_either_outlet
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnUnlitA12HasNoPlumeAtEitherOutlet(t *testing.T) {
	if got := afterburnVolumes(t, A12DisplayKind, Afterburn{}); len(got) != 0 {
		t.Errorf("an unlit A-12 has %d volumes", len(got))
	}
}
