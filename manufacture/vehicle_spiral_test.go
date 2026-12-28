// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// testStair is a stair of twenty-seven risers to a hatch, with a landing.
func testStair() vehiclePartSpec {
	return vehiclePartSpec{Name: "stair", Shape: "spiral-stair", Seed: 3,
		Spiral: &vehicleSpiral{Rise: 5.6, Risers: 27, Radius: .76, Newel: .06,
			FromDeg: 225, StepDeg: 22.5, Thick: .042, Rail: .92, Under: 5.6,
			Landing: 12}}
}

// spiralSteps are a stair's treads where they are, each as its corners.
func spiralSteps(t *testing.T, spec vehiclePartSpec) [][]maths.Vec {
	t.Helper()
	b := &showcaseBuild{}
	if err := spec.spiral(b); err != nil {
		t.Fatal(err)
	}
	if b.trouble != nil {
		t.Fatal(b.trouble)
	}
	var treads [][]maths.Vec
	for _, piece := range b.object.native {
		one, is := piece.Shape.(*mesh.Mesh)
		if !is {
			t.Fatalf("a tread is a %T", piece.Shape)
		}
		var corners []maths.Vec
		for _, at := range one.Points() {
			corners = append(corners, piece.Motion.At(0).Out(at))
		}
		treads = append(treads, corners)
	}
	return treads
}

// TestAStairGoesUpInEvenSteps
//
//	tests: vehiclePartSpec.spiral, vehicleSpiral.at, vehicleSpiral.tread
//	behaviour: there is one tread fewer than risers, each one riser over the
//	  last and a step further round, inside the stair's radius and its box
//	ft:id=manufacture.vehicle_spiral.a_stair_goes_up_in_even_steps
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAStairGoesUpInEvenSteps(t *testing.T) {
	spec := testStair()
	box, err := spec.checkSpiral()
	if err != nil {
		t.Fatal(err)
	}
	made := *spec.Spiral
	treads := spiralSteps(t, spec)
	if len(treads) != made.treads() {
		t.Fatalf("%d treads in %d risers", len(treads), made.Risers)
	}
	for k, corners := range treads {
		top, middle := math.Inf(-1), maths.Vec{}
		for _, at := range corners {
			top = max(top, at.Y)
			middle = middle.Add(at)
			if math.Hypot(at.X, at.Z) > made.Radius+1e-9 || at.Y < box.Min.Y ||
				at.Y > box.Max.Y {
				t.Fatalf("tread %d has a corner at %v", k+1, at)
			}
		}
		if want := made.Rise * float64(k+1) / 27; math.Abs(top-want) > 1e-9 {
			t.Errorf("tread %d is at %.4f m, want %.4f", k+1, top, want)
		}
		turn := math.Atan2(middle.X, middle.Z) / maths.Degree
		want := made.FromDeg + made.StepDeg*float64(k)
		if off := math.Remainder(turn-want, 360); math.Abs(off) > .01 {
			t.Errorf("tread %d lies at %.2f degrees, want %.2f", k+1, turn, want)
		}
	}
}

// TestARailStopsAtALandingAndADeck
//
//	tests: vehicleSpiral.railed
//	behaviour: there is a rail beside most treads, none at the landing and none
//	  through the deck, and with neither it goes the whole way
//	ft:id=manufacture.vehicle_spiral.a_rail_stops
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestARailStopsAtALandingAndADeck(t *testing.T) {
	made := *testStair().Spiral
	for tread, want := range map[float64]bool{1: true, 11: true, 12: false,
		13: true, 21: true, 24: false} {
		high, has := made.railed(tread)
		if has != want {
			t.Errorf("tread %g has a rail: %v, at %.2f m", tread, has, high)
		}
	}
	made.Landing, made.Under = 0, 0
	for tread := range made.treads() {
		if _, has := made.railed(float64(tread + 1)); !has {
			t.Errorf("tread %d has no rail", tread+1)
		}
	}
}

// TestAStairOneCannotClimbIsRefused
//
//	tests: vehiclePartSpec.checkSpiral, vehicleSpiral.sound
//	behaviour: a stair with no head room, treads thicker than a riser, a landing
//	  past the top, or a newel as thick as its treads are long is refused
//	anti-test of: TestAStairGoesUpInEvenSteps
//	ft:id=manufacture.vehicle_spiral.a_stair_one_cannot_climb
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAStairOneCannotClimbIsRefused(t *testing.T) {
	for why, spoil := range map[string]func(*vehicleSpiral){
		"no head room":   func(made *vehicleSpiral) { made.StepDeg = 40 },
		"thick treads":   func(made *vehicleSpiral) { made.Thick = .3 },
		"a high landing": func(made *vehicleSpiral) { made.Landing = 27 },
		"a stout newel":  func(made *vehicleSpiral) { made.Newel = .4 },
	} {
		spec := testStair()
		spoil(spec.Spiral)
		if _, err := spec.checkSpiral(); err == nil {
			t.Errorf("a stair with %s was let through", why)
		}
	}
}
