// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"
)

// TestABowOpensFromTheStem
//
//	tests: boatHull.plan
//	behaviour: a hull has no width at the stem and little just behind it,
//	widens all the way along the bow as an ellipse does, and has its whole
//	beam where the bow ends
//	ft:id=manufacture.boat_hull.a_bow_opens_from_the_stem
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABowOpensFromTheStem(t *testing.T) {
	const steps, near, close = 50, .15, 1e-9
	for _, bow := range []float64{.2, .35, .5} {
		hull := boatHull{bow: bow, transom: .6}
		if wide := hull.plan(0); wide > close {
			t.Errorf("a bow of %g is %g of its beam at the stem", bow, wide)
		}
		if wide := hull.plan(bow / 100); wide > near {
			t.Errorf("a bow of %g is %g of its beam just behind it", bow, wide)
		}
		before := 0.0
		for step := 1; step <= steps; step++ {
			share := float64(step) / steps
			wide := hull.plan(bow * share)
			if wide <= before {
				t.Errorf("a bow of %g narrows at %g of it", bow, share)
			}
			if want := math.Sqrt(1 - (1-share)*(1-share)); math.Abs(
				wide-want) > close {
				t.Errorf("a bow of %g is %g wide at %g of it, want %g", bow,
					wide, share, want)
			}
			before = wide
		}
		if math.Abs(hull.plan(bow)-1) > close {
			t.Errorf("a bow of %g ends %g wide", bow, hull.plan(bow))
		}
	}
}

// TestNoBoatIsCutOffSquare
//
//	tests: newBoatHull, boatHull.halfAt, boatHull.upperRing
//	behaviour: no design's hull, from any seed, has a flat wall for a bow: the
//	section at the stem is a line, and a twentieth of the way along the deck
//	is well short of its widest
//	anti-test of: TestABowOpensFromTheStem
//	ft:id=manufacture.boat_hull.no_boat_is_cut_off_square
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestNoBoatIsCutOffSquare(t *testing.T) {
	const seeds, along, most, line = 12, .05, .8, 1e-9
	for _, name := range boatDesigns {
		for number := range uint64(seeds) {
			hull := newBoatHull(boatRead.Kinds[name], Sow(number+1), 0)
			for _, p := range hull.upperRing(0) {
				if math.Abs(p.X) > line {
					t.Fatalf("%s %d is %.2f m wide at the stem", name, number,
						2*math.Abs(p.X))
				}
			}
			wide := hull.halfAt((along - .5) * hull.length)
			widest := hull.halfAt((hull.bow - .5) * hull.length)
			if wide > most*widest {
				t.Errorf("%s %d is %.2f of its beam at a twentieth", name,
					number, wide/widest)
			}
		}
	}
}
