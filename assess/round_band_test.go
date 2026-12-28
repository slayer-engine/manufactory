// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
)

// disc is a prism of so many sides, one in radius, this thick and shaded
// flat, in the box that judged gives it.
func disc(sides int, thick float64) assess.RoundPart {
	part := prism(sides)
	for i, face := range part.Faces {
		for k, p := range face {
			part.Faces[i][k] = maths.V(p.X, p.Y, p.Z*thick/4)
		}
	}
	return part
}

// TestTheEdgeOfAThinPaneIsNotFaceted
//
//	tests: RoundnessCriterion
//	behaviour: the flat-shaded edge of a disc of 77 sides, 3 mm thick, is a line and not flats
//	ft:id=assess.round.the_edge_of_a_thin_pane_is_not_faceted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheEdgeOfAThinPaneIsNotFaceted(test *testing.T) {
	if found := judged(test, disc(77, .003)); len(found) > 0 {
		test.Errorf("a thin pane: %+v", found)
	}
}

// TestFlatsWideEnoughToSeeAreStillNamed
//
//	tests: RoundnessCriterion
//	behaviour: a thick disc and a thin one with only 24 sides are both still reported as faceted
//	anti-test of: TestTheEdgeOfAThinPaneIsNotFaceted
//	ft:id=assess.round.flats_wide_enough_to_see_are_still_named
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestFlatsWideEnoughToSeeAreStillNamed(test *testing.T) {
	only(test, assess.CodePartFaceted, judged(test, disc(77, .5)))
	only(test, assess.CodePartFaceted, judged(test, disc(24, .003)))
}

// filleted is a shell four metres long, 1.6 wide and 1 high, whose long
// edges are eased by so many flat strips, each this wide.
func filleted(strips int, wide float64) assess.RoundPart {
	const half, high, long = .8, .5, 4
	turn := math.Pi / 2 / float64(strips)
	radius := wide / (2 * math.Sin(turn/2))
	var section [][2]float64
	for quarter := range 4 {
		start := float64(quarter) * math.Pi / 2
		x := math.Copysign(half-radius, math.Cos(start+math.Pi/4))
		y := math.Copysign(high-radius, math.Sin(start+math.Pi/4))
		for i := range strips + 1 {
			s, c := math.Sincos(start + float64(i)*turn)
			section = append(section, [2]float64{x + radius*c, y + radius*s})
		}
	}
	part := assess.RoundPart{Axis: maths.ZAxis}
	for i, from := range section {
		to := section[(i+1)%len(section)]
		a, b := maths.V(from[0], from[1], 0), maths.V(to[0], to[1], 0)
		c, d := maths.V(to[0], to[1], long), maths.V(from[0], from[1], long)
		part.Faces = append(part.Faces, [3]maths.Vec{a, b, c},
			[3]maths.Vec{a, c, d})
	}
	return part
}

// TestAWingsEdgeInStripsIsStillNamed
//
//	tests: RoundnessCriterion
//	behaviour: eased edges and fine rails whose strips are wide for their turn are still reported as faceted
//	anti-test of: TestTheEdgeOfAThinPaneIsNotFaceted
//	ft:id=assess.round.a_wings_edge_in_strips_is_still_named
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAWingsEdgeInStripsIsStillNamed(test *testing.T) {
	const strips = 11
	only(test, assess.CodePartFaceted, judged(test, filleted(strips, .03)))
	only(test, assess.CodePartFaceted, judged(test, filleted(12, .003)))
}
