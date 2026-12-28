// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// hullOf is a plain hull ten long whose first section has the half width
// given, and whose last is as wide as its middle.
func hullOf(tip float64) vehiclePartSpec {
	return vehiclePartSpec{Shape: "body", Sections: [][]float64{
		{0, tip, -tip, tip}, {3, 2, -2, 2}, {10, 2, -2, 2}}}
}

// ringWide is the half width of a sheet's ring.
func ringWide(ring []maths.Vec) float64 {
	most := 0.0
	for _, p := range ring {
		most = max(most, p.X)
	}
	return most
}

// TestASmallEndRoundsOverAndALargeOneDoesNot
//
//	tests: vehiclePartSpec.roundEnds, bodySheet
//	behaviour: a tip closes in its own length; a cut end stays full size
//	ft:id=manufacture.vehicle.a_small_end_rounds_over
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestASmallEndRoundsOverAndALargeOneDoesNot(t *testing.T) {
	made := bodySheet(hullOf(.5))
	first, last := made.rings[0], made.rings[len(made.rings)-1]
	if wide := ringWide(first); wide > .02 {
		t.Errorf("the tip is still %v wide", wide)
	}
	if wide := ringWide(last); wide != 2 {
		t.Errorf("the cut end is %v wide, want 2", wide)
	}
	if first[0].Z != 0 || last[0].Z != 10 {
		t.Errorf("the hull runs %v to %v", first[0].Z, last[0].Z)
	}
}

// TestEndsSaidAreEndsMade
//
//	tests: vehiclePartSpec.roundEnds, bodySheet
//	behaviour: ends turns the unasked choice round, both ways
//	anti-test of: TestASmallEndRoundsOverAndALargeOneDoesNot
//	ft:id=manufacture.vehicle.ends_said_are_ends_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestEndsSaidAreEndsMade(t *testing.T) {
	spec := hullOf(.5)
	spec.Ends = []string{endFlat, endRound}
	made := bodySheet(spec)
	if wide := ringWide(made.rings[0]); wide != .5 {
		t.Errorf("a tip asked to be flat is %v wide, want 0.5", wide)
	}
	if wide := ringWide(made.rings[len(made.rings)-1]); wide > .1 {
		t.Errorf("a cut end asked to be round is %v wide", wide)
	}
}

// TestASectionOnABadBodyIsRefused
//
//	tests: vehiclePartSpec.checkSection
//	behaviour: what cannot be built is refused, and what can is not
//	ft:id=manufacture.vehicle.a_bad_section_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestASectionOnABadBodyIsRefused(t *testing.T) {
	number := func(n float64) *float64 { return &n }
	cross := func(all ...vehicleCross) vehiclePartSpec {
		spec := hullOf(.5)
		spec.CrossSection = all
		return spec
	}
	foil := cross(vehicleCross{})
	foil.Shape = "foil"
	oneEnd := hullOf(.5)
	oneEnd.Ends = []string{endRound}
	for want, spec := range map[string]vehiclePartSpec{
		"in order":   cross(vehicleCross{At: 1}, vehicleCross{At: 1}),
		"at: 3":      cross(vehicleCross{At: 3}),
		"an edge":    cross(vehicleCross{Top: number(.5)}),
		"waist":      cross(vehicleCross{Waist: number(1)}),
		"for a body": foil,
		"two of":     oneEnd,
	} {
		if err := spec.checkSection(false); err == nil ||
			!strings.Contains(err.Error(), want) {
			t.Errorf("want a refusal saying %q, got %v", want, err)
		}
	}
	if err := cross(vehicleCross{}).checkSection(true); err == nil {
		t.Error("a faceted body took a cross-section")
	}
	good := cross(vehicleCross{Top: number(6)}, vehicleCross{At: 2})
	if err := good.checkSection(false); err != nil {
		t.Error(err)
	}
}
