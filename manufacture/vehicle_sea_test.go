// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"fmt"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// seaScrew is a screw a metre in radius. Picked 2026-12-22.
func seaScrew(pitch, wear float64) vehiclePartSpec {
	return vehiclePartSpec{Shape: "screw", Size: [3]float64{1, .2, .5}, Count: 5, Seed: 3,
		Screw: &vehicleScrewSpec{Pitch: pitch, Area: .65, Wear: wear}}
}

// advance is how far along the shaft a blade's leading edge climbs in one
// turn, read from the skin half way out.
func advance(spec vehiclePartSpec) float64 {
	points, _ := screwPoints(spec, 0)
	edge := points[screwOut/2*2*screwAcross]
	return edge.Z / math.Atan2(edge.Y, edge.X) * fullTurn
}

// TestAScrewClimbsItsPitchInATurn
//
//	tests: screwPoints
//	behaviour: a blade's edge climbs the pitch ratio times the diameter in one turn
//	ft:id=manufacture.vehicle.a_screw_climbs_its_pitch_in_a_turn
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAScrewClimbsItsPitchInATurn(t *testing.T) {
	if climb := advance(seaScrew(.8, 0)); math.Abs(climb-1.6) > 1e-6 {
		t.Fatalf("it climbs %g m in a turn, want 1.6", climb)
	}
}

// TestAFlatterScrewClimbsLess
//
//	tests: screwPoints
//	behaviour: half the pitch ratio climbs half as far
//	anti-test of: TestAScrewClimbsItsPitchInATurn
//	ft:id=manufacture.vehicle.a_flatter_screw_climbs_less
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAFlatterScrewClimbsLess(t *testing.T) {
	if climb := advance(seaScrew(.4, 0)); math.Abs(climb-.8) > 1e-6 {
		t.Fatalf("it climbs %g m in a turn, want .8", climb)
	}
}

// openEdges counts the edges of a skin that do not lie between two faces wound
// opposite ways.
func openEdges(faces [][3]int) int {
	edges := map[[2]int]int{}
	for _, f := range faces {
		for i := range 3 {
			a, b := f[i], f[(i+1)%3]
			if a < b {
				edges[[2]int{a, b}]++
			} else {
				edges[[2]int{b, a}]--
			}
		}
	}
	open := 0
	for _, balance := range edges {
		if balance != 0 {
			open++
		}
	}
	return open
}

// TestABladeIsAClosedSkin
//
//	tests: screwSkin
//	behaviour: every edge of a worn blade lies between two faces
//	ft:id=manufacture.vehicle.a_blade_is_a_closed_skin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestABladeIsAClosedSkin(t *testing.T) {
	for blade := range 5 {
		if _, faces := screwPoints(seaScrew(.8, 1), blade); openEdges(faces) != 0 {
			t.Errorf("blade %d has %d open edges", blade, openEdges(faces))
		}
	}
}

// TestAMissingFaceLeavesABladeOpen
//
//	tests: screwSkin
//	behaviour: the same count sees the three edges of a face taken out
//	anti-test of: TestABladeIsAClosedSkin
//	ft:id=manufacture.vehicle.a_missing_face_leaves_a_blade_open
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAMissingFaceLeavesABladeOpen(t *testing.T) {
	_, faces := screwPoints(seaScrew(.8, 1), 0)
	if open := openEdges(faces[1:]); open != 3 {
		t.Fatalf("%d open edges, want 3", open)
	}
}

// TestTheYearsNickABlade
//
//	tests: screwWear
//	behaviour: a worn blade has lost some of its leading edge somewhere
//	ft:id=manufacture.vehicle.the_years_nick_a_blade
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheYearsNickABlade(t *testing.T) {
	most := 0.0
	for i := range 200 {
		gone, _ := screwWear(seaScrew(.8, 1), 2, float64(i)/200)
		most = max(most, gone)
	}
	if most < .02 || most > .6 {
		t.Fatalf("the deepest nick is %g of the chord, want .02 to .6", most)
	}
}

// TestANewBladeIsWhole
//
//	tests: screwWear
//	behaviour: a blade with no wear has lost nothing and is not bent
//	anti-test of: TestTheYearsNickABlade
//	ft:id=manufacture.vehicle.a_new_blade_is_whole
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestANewBladeIsWhole(t *testing.T) {
	for i := range 200 {
		if gone, bent := screwWear(seaScrew(.8, 0), 2, float64(i)/200); gone != 0 || bent != 0 {
			t.Fatalf("at %d of 200, %g is gone and %g bent", i, gone, bent)
		}
	}
}

// fixture reads a vehicle of one part.
func fixture(part string) error {
	_, err := ReadVehicleProfile("fixture.yaml", fmt.Appendf(nil, "version: 1\nname: fixture\nparts:\n  - {name: part, %s}\n", part))
	return err
}

// Lines of one part each, for the two tests below.
const (
	hullPart = "shape: plated-hull, sections: [[0,2,-2,2],[9,2,-2,2]]"
	boxPart  = "shape: box, size: [1,1,1]"
)

// TestImpossibleAgeIsRefused
//
//	tests: vehiclePartSpec.checkWorn
//	behaviour: wear over one, a scar on a box, a ten-bladed screw and a boss as wide as its tips are refused
//	ft:id=manufacture.vehicle.impossible_age_is_refused
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestImpossibleAgeIsRefused(t *testing.T) {
	for name, part := range map[string]string{
		"wear of two":  boxPart + ", worn: {wear: 2}",
		"scarred box":  boxPart + ", worn: {wear: 1, scar: {from: [1,0], to: [4,20], wide: .1, deep: .1}}",
		"ten blades":   "shape: screw, size: [1,.2,.5], count: 10, screw: {pitch-ratio: .8, area-ratio: .6}",
		"boss too big": "shape: screw, size: [1,1,.5], count: 5, screw: {pitch-ratio: .8, area-ratio: .6}",
	} {
		if fixture(part) == nil {
			t.Errorf("%s was allowed", name)
		}
	}
}

// TestPossibleAgeIsAllowed
//
//	tests: vehiclePartSpec.checkWorn
//	behaviour: full wear, a scar on a plated hull and a five-bladed screw are read
//	anti-test of: TestImpossibleAgeIsRefused
//	ft:id=manufacture.vehicle.possible_age_is_allowed
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestPossibleAgeIsAllowed(t *testing.T) {
	for name, part := range map[string]string{
		"worn box":     boxPart + ", worn: {wear: 1}",
		"scarred hull": hullPart + ", worn: {wear: 1, scar: {from: [1,0], to: [4,20], wide: .1, deep: .1}}",
		"five blades":  "shape: screw, size: [1,.2,.5], count: 5, screw: {pitch-ratio: .8, area-ratio: .6}",
	} {
		if err := fixture(part); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// gouge runs from bow to stern along a hull's starboard side.
var gouge = vehicleScar{From: [2]float64{0, 0}, To: [2]float64{10, 0}, Wide: .3, Deep: .1}

// TestAScarRunsBetweenItsEnds
//
//	tests: vehicleScar.off
//	behaviour: half way along, the scar passes within a quarter of a radian of its line
//	ft:id=manufacture.vehicle.a_scar_runs_between_its_ends
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAScarRunsBetweenItsEnds(t *testing.T) {
	nearest := math.Inf(1)
	for i := -25; i <= 25; i++ {
		off, _ := gouge.off(5, float64(i)/100, 2, 1)
		nearest = min(nearest, off)
	}
	if nearest > .1 {
		t.Fatalf("the nearest place is %g half widths from the scar", nearest)
	}
}

// TestAScarStopsAtItsEnds
//
//	tests: vehicleScar.off
//	behaviour: past either end there is no scar at all
//	anti-test of: TestAScarRunsBetweenItsEnds
//	ft:id=manufacture.vehicle.a_scar_stops_at_its_ends
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAScarStopsAtItsEnds(t *testing.T) {
	for _, z := range []float64{-1, 11} {
		if off, inside := gouge.off(z, 0, 2, 1); !math.IsInf(off, 1) || inside != 0 {
			t.Errorf("at %g the scar is %g away and %g deep", z, off, inside)
		}
	}
}

// arm draws an arm that reaches out along X and gives its skin's points.
func arm(wrist maths.Vec) []maths.Vec {
	looks := armLooks{&meshBatch{}, &meshBatch{}, &meshBatch{}, &meshBatch{}}
	looks.canadarm(maths.Vec{}, maths.V(6, 5, 0), wrist, maths.V(1, -.2, 0), 4)
	var all []maths.Vec
	for _, batch := range []*meshBatch{looks.blanket, looks.housing, looks.dark, looks.lens} {
		all = append(all, batch.verts...)
	}
	return all
}

// closest is how near a skin comes to a place.
func closest(points []maths.Vec, at maths.Vec) float64 {
	least := math.Inf(1)
	for _, p := range points {
		least = min(least, p.Sub(at).Len())
	}
	return least
}

// TestAnArmReachesItsWrist
//
//	tests: armLooks.canadarm
//	behaviour: an arm grown past true size still has its wrist joint where it was asked
//	ft:id=manufacture.vehicle.an_arm_reaches_its_wrist
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnArmReachesItsWrist(t *testing.T) {
	wrist := maths.V(13, 3, 0)
	if off := closest(arm(wrist), wrist); off > armBig*.45 {
		t.Fatalf("the skin comes within %g m of the wrist, want a joint's radius", off)
	}
}

// TestAnArmLeavesAnotherPlaceEmpty
//
//	tests: armLooks.canadarm
//	behaviour: sent elsewhere, the arm is nowhere near that wrist
//	anti-test of: TestAnArmReachesItsWrist
//	ft:id=manufacture.vehicle.an_arm_leaves_another_place_empty
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnArmLeavesAnotherPlaceEmpty(t *testing.T) {
	if off := closest(arm(maths.V(10, 12, 0)), maths.V(13, 3, 0)); off < 3 {
		t.Fatalf("the skin comes within %g m of a place it was not sent", off)
	}
}
