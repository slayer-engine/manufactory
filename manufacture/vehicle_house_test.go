// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// testHouse is a house on a hull that narrows aft, with an opening in its roof
// and a door in its after end.
func testHouse() vehiclePartSpec {
	return vehiclePartSpec{Shape: "deckhouse", House: &vehicleHouse{
		Sections: [][4]float64{{0, 2, 7, .3}, {6, 2, 7, .3}},
		Round:    [][2]float64{{-10, 5}, {2, 5}, {12, 4}}, Thick: .05, Lap: .1,
		Roof: &[3]float64{1, 5, 1.5},
		Fore: &vehicleHouseEnd{},
		Aft:  &vehicleHouseEnd{Door: &[3]float64{1.4, 5.2, 6.6}}}}
}

// testFairing is what runs on aft from the house, down to the hull.
func testFairing() vehiclePartSpec {
	return vehiclePartSpec{Shape: "deckhouse", House: &vehicleHouse{
		Sections: [][4]float64{{6, 2, 7, .3}, {8, 1.4, 5.6, .3}, {10, .5, 4.4, .2}},
		Round:    [][2]float64{{-10, 5}, {2, 5}, {12, 4}}, Thick: .05, Lap: .1}}
}

// edgesLeft is how many edges of a skin are not met by just one running the
// other way: light would show there, or two plates be one.
func edgesLeft(skin surface) int {
	type edge [2]maths.Vec
	met := map[edge]int{}
	near := func(v maths.Vec) maths.Vec {
		round := func(x float64) float64 { return math.Round(x*1e6) / 1e6 }
		return maths.V(round(v.X), round(v.Y), round(v.Z))
	}
	for _, one := range skin {
		for k := range one {
			a, b := near(one[k]), near(one[(k+1)%3])
			met[edge{a, b}]++
		}
	}
	left := 0
	for one, count := range met {
		if count != 1 || met[edge{one[1], one[0]}] != 1 {
			left++
		}
	}
	return left
}

// TestADeckhouseStandsOnItsHull
//
//	tests: vehiclePartSpec.house, vehiclePartSpec.checkHouse
//	behaviour: all round, its foot is its lap under the hull's plate and no
//	  further; it is closed, it is shaded the way it faces, it stays in its
//	  box, and there is no plate in its roof's opening or its door
//	ft:id=manufacture.vehicle_house.a_deckhouse_stands_on_its_hull
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestADeckhouseStandsOnItsHull(t *testing.T) {
	for name, spec := range map[string]vehiclePartSpec{
		"house": testHouse(), "fairing": testFairing()} {
		box, err := spec.checkHouse()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		made := spec.house()
		if left := edgesLeft(made.surface); left > 0 {
			t.Errorf("%s has %d open edges", name, left)
		}
		if geometry.Volume(made.surface) <= 0 {
			t.Errorf("%s is inside out", name)
		}
		for i, one := range made.surface {
			for k, p := range one {
				if p.X < box.Min.X-1e-9 || p.X > box.Max.X+1e-9 ||
					p.Y < box.Min.Y-.06 || p.Y > box.Max.Y+1e-9 {
					t.Fatalf("%s has a place %v outside its box", name, p)
				}
				sunk := spec.House.radius(p.Z) - math.Hypot(p.X, p.Y)
				if sunk > spec.House.Lap+.05 {
					t.Fatalf("%s goes %.3f m into the hull at %v", name, sunk, p)
				}
				if made.corners[i][k].Dot(one.normal()) < .7 {
					t.Fatalf("%s is shaded the wrong way at %v", name, p)
				}
			}
		}
	}
	made := testHouse().house()
	for _, open := range []maths.Box{
		maths.NewBox(maths.V(-1.45, 6.9, 1.05), maths.V(1.45, 7.1, 4.95)),
		maths.NewBox(maths.V(-1.35, 5.25, 5.9), maths.V(1.35, 6.55, 6.1))} {
		for _, one := range made.surface {
			middle := one[0].Add(one[1]).Add(one[2]).Scale(1.0 / 3)
			if middle.X > open.Min.X && middle.X < open.Max.X &&
				middle.Y > open.Min.Y && middle.Y < open.Max.Y &&
				middle.Z > open.Min.Z && middle.Z < open.Max.Z {
				t.Fatalf("there is plate at %v, in an opening", middle)
			}
		}
	}
}

// TestTwoDeckhousesThatMeetAreFlush
//
//	tests: vehicleHouse.place
//	behaviour: a fairing that starts where a house ends, with the same section,
//	  has its skin at the very same places there
//	ft:id=manufacture.vehicle_house.two_deckhouses_that_meet_are_flush
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTwoDeckhousesThatMeetAreFlush(t *testing.T) {
	house, fairing := testHouse().House, testFairing().House
	house.Roof = nil
	for j := range houseLast + 1 {
		one, _ := house.place(6, j)
		other, _ := fairing.place(6, j)
		if step := one.Sub(other).Len(); step > 1e-12 {
			t.Errorf("a step of %g m at place %d", step, j)
		}
	}
}

// TestADeckhouseThatDoesNotFitIsRefused
//
//	tests: vehiclePartSpec.checkHouse, vehicleHouse.sound
//	behaviour: a house wider than its hull, sections out of order, a shoulder
//	  thinner than the plate, a roof opening past the flat, and a door through
//	  the hull are each refused
//	anti-test of: TestADeckhouseStandsOnItsHull
//	ft:id=manufacture.vehicle_house.a_deckhouse_that_does_not_fit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestADeckhouseThatDoesNotFitIsRefused(t *testing.T) {
	for why, spoil := range map[string]func(*vehicleHouse){
		"wider than its hull":     func(h *vehicleHouse) { h.Sections[0][1] = 5.1 },
		"sections out of order":   func(h *vehicleHouse) { h.Sections[1][0] = -1 },
		"a shoulder under .05":    func(h *vehicleHouse) { h.Sections[0][3] = .04 },
		"a roof past the flat":    func(h *vehicleHouse) { h.Roof[2] = 1.8 },
		"a roof past the end":     func(h *vehicleHouse) { h.Roof[1] = 6 },
		"a door through the hull": func(h *vehicleHouse) { h.Aft.Door[1] = 4.2 },
		"no round":                func(h *vehicleHouse) { h.Round = nil },
	} {
		spec := testHouse()
		spoil(spec.House)
		if _, err := spec.checkHouse(); err == nil {
			t.Errorf("%s was let through", why)
		}
	}
}

// TestAFlaredDeckhouseRunsDownIntoItsHull
//
//	tests: vehicleHouse.flare, vehicleHouse.place
//	behaviour: with a flare its foot comes to the hull within thirty degrees of
//	  lying along it, its skin is closed, and its sides stand as high up as
//	  before; with none the foot meets the hull at more than fifty
//	ft:id=manufacture.vehicle_house.flared
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAFlaredDeckhouseRunsDownIntoItsHull(t *testing.T) {
	// how far the skin at its foot leans from the hull there, in degrees
	leans := func(made vehicleHouse) float64 {
		from, to := made.span()
		worst := 0.0
		for _, z := range made.stations(from, to) {
			foot, out := made.place(z, 0)
			round := maths.V(foot.X, foot.Y, 0).Unit()
			worst = max(worst, math.Acos(min(1, out.Dot(round)))/maths.Degree)
		}
		return worst
	}
	bare := testHouse()
	bare.House.Lap = 0
	if lean := leans(*bare.House); lean < 50 {
		t.Errorf("with no flare the foot leans %.0f degrees from the hull", lean)
	}
	flared := testHouse()
	from, to := flared.House.span()
	flared.House.Flare = [][2]float64{{from, 2}, {to, 1.5}}
	if lean := leans(*flared.House); lean > 30 {
		t.Errorf("the flared foot leans %.0f degrees from the hull", lean)
	}
	if left := edgesLeft(flared.house().surface); left != 0 {
		t.Errorf("%d edges of the flared skin are open", left)
	}
	middle := (from + to) / 2
	a, b := bare.House.at(middle), flared.House.at(middle)
	if a.wide != b.wide || a.top != b.top || b.foot >= b.top-b.shoulder {
		t.Errorf("the flare changed the side: %+v, %+v", a, b)
	}
	flared.House.Flare = flared.House.Flare[:1]
	if flared.House.sound() {
		t.Error("a flare given at one place only was let through")
	}
}
