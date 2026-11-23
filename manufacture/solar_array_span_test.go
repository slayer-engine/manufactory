package manufacture

import (
	"math"
	"testing"
)

// edgeOf is the largest x of any surface in an assembly's parts.
func edgeOf(assembly *instrumentAssembly) float64 {
	edge := math.Inf(-1)
	for _, piece := range assembly.object.parts {
		for _, triangle := range piece.skin() {
			for _, corner := range triangle {
				edge = math.Max(edge, corner.X)
			}
		}
	}
	return edge
}

// TestAPulledInArrayEndsAtItsSpan checks the far edge of a small array.
// Its panels reach .1 m and run 2 by 1 m with a .05 m gap, so the end of the
// substrate is at .1 + 2.05 = 2.15 m. The margins of the cells are .04 m
// along the run and .035 m across it, the rail is .6 of the less, .021 m,
// and the frame stands proud by a tenth of that, .0021 m. The array as
// it is has its frame at 2.1521 m, and pulled in it ends at 2.15 m.
func TestAPulledInArrayEndsAtItsSpan(t *testing.T) {
	const span, proud = 2.15, .0021
	array := smallSolarArray()
	if got := edgeOf(laid(array)); math.Abs(got-(span+proud)) > solarTolerance {
		t.Errorf("the array ends at %v, want %v", got, span+proud)
	}
	pulled := array.pulledIn()
	if got := edgeOf(laid(pulled)); math.Abs(got-span) >
		solarTolerance {
		t.Errorf("the array pulled in ends at %v, want %v", got, span)
	}
}
