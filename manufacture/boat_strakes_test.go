// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"
)

// TestWhatIsPaintedOnABowLiesOnIt
//
//	tests: boatHull.beside, boatHull.station
//	behaviour: a space beside the bow is on the hull and square to it: a hand's
//	breadth either way along it is still at the hull, never well inside it,
//	and the way out of it leads out and forward
//	ft:id=manufacture.boat_strakes.what_is_painted_on_a_bow_lies_on_it
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestWhatIsPaintedOnABowLiesOnIt(t *testing.T) {
	const seeds, hand, sunk, proud = 6, .1, .004, .03
	for _, name := range boatDesigns {
		for number := range uint64(seeds) {
			hull := newBoatHull(boatRead.Kinds[name], Sow(number+1), 0)
			for _, turn := range []float64{1, -1} {
				at := hull.bow * spaceHalf
				up := hull.sheer(at)
				along := hull.z(at) - hull.lean(at, up)
				side := hull.beside(turn, along, up)
				if got := hull.station(along, up); math.Abs(got-at) > 1e-5 {
					t.Errorf("%s: station %g is found at %g", name, at, got)
				}
				if out := side.Orientation.Z; out.X*turn <= 0 || out.Z >= 0 {
					t.Errorf("%s: the way out of the bow is %v", name, out)
				}
				for _, step := range []float64{-hand, hand} {
					p := side.Origin.Add(side.Orientation.X.Scale(step))
					over := p.X*turn - hull.skin(hull.station(p.Z, up), up)
					if over < -sunk || over > proud {
						t.Errorf("%s %d: %g m along it is %.3f m off the hull",
							name, number, step, over)
					}
				}
			}
		}
	}
}

// TestALineSetSquareToTheBoatSinksInTheBow
//
//	tests: boatHull.beside
//	behaviour: the same letters set along the middle line, and not along the
//	hull, would be sunk in it at their after end, which is why they are not
//	anti-test of: TestWhatIsPaintedOnABowLiesOnIt
//	ft:id=manufacture.boat_strakes.a_line_set_square_sinks_in_the_bow
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALineSetSquareToTheBoatSinksInTheBow(t *testing.T) {
	for _, name := range boatDesigns {
		hull := newBoatHull(boatRead.Kinds[name], Sow(1), 0)
		up := hull.sheer(boatNumberAt)
		along := hull.z(boatNumberAt) - hull.lean(boatNumberAt, up)
		out := hull.beside(1, along, up).Origin.X
		after := hull.skin(hull.station(along+boatNumberWide/2, up), up)
		if after-out < boatLetterDepth {
			t.Errorf("%s: the bow is flat where its number is", name)
		}
	}
}
