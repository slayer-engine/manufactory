package solid_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// crumb is the skin of a lattice of small balls that all but touch, on cells
// nearly as big as they are, where a skin meets itself in many places.
func crumb() [][3]int {
	const apart, round, grain = .02, .0104, .0061
	_, faces := solid.Contour(func(x, y float64) solid.Column {
		return func(z float64) float64 {
			off := func(at float64) float64 { return at - apart*math.Round(min(max(at/apart, 0), 4)) }
			return math.Sqrt(off(x)*off(x)+off(y)*off(y)+off(z)*off(z)) - round
		}
	}, maths.NewBox(maths.V(-.03, -.03, -.03), maths.V(.11, .11, .11)), grain)
	return faces
}

// wrong is how many sides of some triangles are not shared by two, each
// going its own way along it.
func wrong(faces [][3]int) int {
	sides := map[[2]int]int{}
	for _, face := range faces {
		for k := range face {
			sides[[2]int{face[k], face[(k+1)%3]}]++
		}
	}
	found := 0
	for side, count := range sides {
		if count != 1 || sides[[2]int{side[1], side[0]}] != 1 {
			found++
		}
	}
	return found
}

// TestASkinThatMeetsItselfIsWhole
//
//	tests: Contour
//	behaviour: balls that all but touch come out with every side shared by just two triangles
//	added: 2026-12-24
func TestASkinThatMeetsItselfIsWhole(test *testing.T) {
	faces := crumb()
	if bad := wrong(faces); len(faces) == 0 || bad > 0 {
		test.Errorf("of %d triangles %d sides are open or shared by too many", len(faces), bad)
	}
}

// TestASkinWithATriangleOutIsNotWhole
//
//	tests: Contour
//	behaviour: the same skin with one triangle taken out has three open sides
//	anti-test of: TestASkinThatMeetsItselfIsWhole
//	added: 2026-12-24
func TestASkinWithATriangleOutIsNotWhole(test *testing.T) {
	if bad := wrong(crumb()[1:]); bad != 3 {
		test.Errorf("%d sides are found open, not 3", bad)
	}
}
