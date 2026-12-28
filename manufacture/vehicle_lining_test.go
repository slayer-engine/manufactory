// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// crownedTube is the plain tube with glass down each side of its middle, plate
// over the top of that, and a hole in the plate.
func crownedTube() vehiclePartSpec {
	spec := glassyTube(false)
	spec.Panes = []vehicleGlazed{
		{From: -1, To: 2, Sill: 30, Thick: .05, Bars: []float64{45},
			Crown: [][2]float64{{-1, 60}, {2, 60}}},
		{From: -.9, To: 2, Open: true, Crown: [][2]float64{{-.9, 76}, {2, 76}}},
	}
	return spec
}

// plateAt is how many faces of plate somebody looking square out of the tube
// sees at an angle round it.
func plateAt(t *testing.T, spec vehiclePartSpec, angle float64) int {
	t.Helper()
	look := vehiclePort{Name: "look", At: [2]float64{.4, angle}, Radius: .1}
	return throughPort(t, spec, platedTube(look).cutPorts()[0])
}

// TestCrownedGlassIsDownTheSides
//
//	tests: vehicleGlazed.holds, vehicleGlazed.spans, showcaseBuild.pane
//	behaviour: with a crown the plate is open at both sides and whole between
//	  the glass and the hole over it, and there are two panes and not one
//	ft:id=manufacture.vehicle_lining.crowned_glass_is_down_the_sides
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestCrownedGlassIsDownTheSides(t *testing.T) {
	spec := crownedTube()
	if err := spec.checkGlazed(); err != nil {
		t.Fatal(err)
	}
	for angle, plated := range map[float64]bool{4: true, 45: false, 68: true,
		90: false, 112: true, 135: false} {
		if met := plateAt(t, spec, angle); (met > 0) != plated {
			t.Errorf("%d faces of plate at %g degrees", met, angle)
		}
	}
	if clear, not := clearAndNot(t, spec); clear != 3 || not != 0 {
		t.Errorf("%d panes let light by and %d do not, want 3 and none",
			clear, not)
	}
}

// TestACrownThatDoesNotFitIsRefused
//
//	tests: vehiclePartSpec.checkGlazed, vehicleGlazed.crowned
//	behaviour: a crown at the sill, one out of order, a hole with no crown and
//	  a port in the hole are each refused
//	anti-test of: TestCrownedGlassIsDownTheSides
//	ft:id=manufacture.vehicle_lining.a_crown_that_does_not_fit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestACrownThatDoesNotFitIsRefused(t *testing.T) {
	for why, spoil := range map[string]func(*vehiclePartSpec){
		"a crown at the sill": func(spec *vehiclePartSpec) {
			spec.Panes[0].Crown[0][1] = 31
		},
		"a crown out of order": func(spec *vehiclePartSpec) {
			spec.Panes[0].Crown[1][0] = -2
		},
		"a hole with no crown": func(spec *vehiclePartSpec) {
			spec.Panes[1].Crown = nil
		},
		"a port in the hole": func(spec *vehiclePartSpec) {
			spec.Ports[0].At = [2]float64{.5, 88}
		},
	} {
		spec := crownedTube()
		spoil(&spec)
		if spec.checkGlazed() == nil {
			t.Errorf("%s was let through", why)
		}
	}
}

// testLining is one part of the inside of a plain fin, eight metres long.
func testLining(part string) vehiclePartSpec {
	return vehiclePartSpec{Name: "lining", Shape: "sail-lining",
		Lining: &vehicleLining{Part: part, From: -1, To: 2, Foot: .2, Top: 2.6,
			Sections: [][4]float64{{0, -3, 8, 3}, {1.5, -2.8, 7.6, 2.6},
				{3, -2.5, 7, 2.2}},
			Round: [2]float64{-4, 4.6},
			Inset: .1, Deep: .03, Hole: [3]float64{.2, 1, .4}}}
}

// TestAWallInASailStandsOnTheHull
//
//	tests: vehicleLining.stands, vehicleLining.side, vehicleLining.across
//	behaviour: no wall hangs down through the hull it stands on, and with no
//	  hull given it goes down to its foot
//	ft:id=manufacture.vehicle_lining.a_wall_stands_on_the_hull
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAWallInASailStandsOnTheHull(t *testing.T) {
	for _, part := range []string{"side", "fore", "aft"} {
		spec := testLining(part)
		round := spec.Lining.Round
		under := func() float64 {
			most := math.Inf(-1)
			for _, one := range spec.lining().surface {
				for _, at := range one {
					hull := round[0] + math.Sqrt(round[1]*round[1]-at.X*at.X)
					most = max(most, hull-at.Y)
				}
			}
			return most
		}
		if deep := under(); deep > .02 {
			t.Errorf("the %s wall hangs %.3f m through the hull", part, deep)
		}
		spec.Lining.Round = [2]float64{}
		if deep := under(); deep < .05 {
			t.Errorf("with no hull the %s wall still stands %.3f m under it",
				part, deep)
		}
	}
}

// TestAPortLimbIsInTheMirror
//
//	tests: vehiclePart.limb, vehiclePart.handed
//	behaviour: the port one of a pair of limbs is at the same places to port,
//	  inside its own box, and holds what the other does
//	ft:id=manufacture.vehicle_lining.a_port_limb_is_in_the_mirror
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAPortLimbIsInTheMirror(t *testing.T) {
	spec := vehiclePartSpec{Shape: "limb", Limb: [][5]float64{
		{2, 1, -1, .04, .03}, {2.3, 1.2, 0, .05, .03}, {2.1, 1.5, 1, .04, .03}}}
	box, err := spec.checkLimb()
	if err != nil {
		t.Fatal(err)
	}
	port := vehiclePart{spec: spec, hand: -1}
	starboard := vehiclePart{spec: spec, hand: 1}
	box = port.handed(box)
	for _, one := range port.limb().surface {
		for _, at := range one {
			if at.X > 0 || at.X < box.Min.X || at.X > box.Max.X {
				t.Fatalf("a corner of the port limb is at %v", at)
			}
		}
	}
	held := geometry.Volume(port.limb().surface)
	if other := geometry.Volume(starboard.limb().surface); held <= 0 ||
		math.Abs(held-other) > other*.01 { // its faces are cut the other way
		t.Errorf("the port one holds %g and the other %g", held, other)
	}
	if spec.Limb[0][0] != 2 {
		t.Error("drawing the port one moved the other")
	}
}

// TestALiningIsInsideItsSail
//
//	tests: vehicleLining.half, vehiclePartSpec.lining, vehiclePartSpec.checkLining
//	behaviour: every corner of all four parts is in from the sail's skin and in
//	  the part's own box, each part is a solid, and the hatch's hole is open
//	ft:id=manufacture.vehicle_lining.a_lining_is_inside_its_sail
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestALiningIsInsideItsSail(t *testing.T) {
	for _, part := range []string{"side", "fore", "aft", "deck"} {
		spec := testLining(part)
		box, err := spec.checkLining()
		if err != nil {
			t.Fatal(err)
		}
		skin, made := *spec.Lining, spec.lining()
		skin.Inset = 0
		for _, one := range made.surface {
			for _, at := range one {
				if math.Abs(at.X) > skin.half(at.Y, at.Z) ||
					at.X < box.Min.X-1e-9 || at.X > box.Max.X+1e-9 ||
					at.Z < box.Min.Z-1e-9 || at.Z > box.Max.Z+1e-9 {
					t.Fatalf("%s: a corner at %v is outside", part, at)
				}
				if part == "deck" && math.Hypot(at.X-.2, at.Z-1) < .4-1e-9 {
					t.Fatalf("the deck is in its own hatch at %v", at)
				}
			}
		}
		if held := geometry.Volume(made.surface); held <= 0 {
			t.Errorf("%s holds %g", part, held)
		}
		if !closedSkin(made.surface) {
			t.Errorf("%s has an open edge, or one run twice", part)
		}
	}
}

// TestALiningThatDoesNotFitIsRefused
//
//	tests: vehiclePartSpec.checkLining, vehicleLining.sound
//	behaviour: a lining longer than its sail, sections out of order, a hatch
//	  through a wall and a part with no such name are each refused
//	anti-test of: TestALiningIsInsideItsSail
//	ft:id=manufacture.vehicle_lining.a_lining_that_does_not_fit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestALiningThatDoesNotFitIsRefused(t *testing.T) {
	for why, spoil := range map[string]func(*vehicleLining){
		"longer than its sail": func(made *vehicleLining) { made.From = -3.5 },
		"out of order": func(made *vehicleLining) {
			made.Sections[1][0] = 4
		},
		"a hatch in a wall": func(made *vehicleLining) { made.Hole[0] = 1.2 },
		"no such part":      func(made *vehicleLining) { made.Part = "roof" },
	} {
		spec := testLining("deck")
		spoil(spec.Lining)
		if _, err := spec.checkLining(); err == nil {
			t.Errorf("%s was let through", why)
		}
	}
}

// testRib is a T of iron on a round of five metres, as far round as an arc.
func testRib(arc *[2]float64) vehiclePartSpec {
	return vehiclePartSpec{Name: "rib", Shape: "turned", Arc: arc,
		Outline: [][2]float64{{5.32, -.035}, {5.17, -.035}, {5.17, -.075},
			{5.145, -.075}, {5.145, .075}, {5.17, .075}, {5.17, .035},
			{5.32, .035}}}
}

// TestAnArcIsPartOfATurn
//
//	tests: vehiclePartSpec.turned, shell.arcEnds, vehiclePartSpec.checkArc
//	behaviour: a quarter of a turn is a closed solid that holds a quarter of
//	  what the whole does, and none of it is outside its angles
//	ft:id=manufacture.vehicle_lining.an_arc_is_part_of_a_turn
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAnArcIsPartOfATurn(t *testing.T) {
	spec := testRib(&[2]float64{-100, -10})
	if _, err := spec.checkTurned(); err != nil {
		t.Fatal(err)
	}
	made := spec.turned()
	if !closedSkin(made.surface) {
		t.Error("the arc is open somewhere")
	}
	for _, one := range made.surface {
		for _, at := range one {
			turn := math.Atan2(at.Z, at.X) / maths.Degree
			if turn < -100-1e-6 || turn > -10+1e-6 {
				t.Fatalf("a corner is at %g degrees", turn)
			}
		}
	}
	held := geometry.Volume(made.surface)
	whole := geometry.Volume(testRib(nil).turned().surface)
	if math.Abs(held-whole/4) > whole*1e-9 {
		t.Errorf("a quarter holds %g of %g", held, whole)
	}
}

// TestAnArcThatIsNoPartOfATurnIsRefused
//
//	tests: vehiclePartSpec.checkArc
//	behaviour: an arc written backwards, one of nothing and one of a whole turn
//	  are refused, and a whole ring has corners outside a quarter's angles
//	anti-test of: TestAnArcIsPartOfATurn
//	ft:id=manufacture.vehicle_lining.an_arc_that_is_none
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAnArcThatIsNoPartOfATurnIsRefused(t *testing.T) {
	for _, arc := range [][2]float64{{-10, -100}, {20, 20}, {0, 360}} {
		if _, err := testRib(&arc).checkTurned(); err == nil {
			t.Errorf("an arc of %v was let through", arc)
		}
	}
	outside := false
	for _, one := range testRib(nil).turned().surface {
		outside = outside || one[0].X < -1 && one[0].Z > 1
	}
	if !outside {
		t.Error("a whole ring is not whole")
	}
}
