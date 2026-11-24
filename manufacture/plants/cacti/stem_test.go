package cacti

import (
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
)

func TestStemEmitsClosedStraightAndBentColumns(t *testing.T) {
	for _, bend := range []float64{0, 1} {
		s := Stem{Run: 2, Radius: 1, Bend: bend, Ribs: 4, Curve: 2, Cap: 2}
		var triangles, quads int
		var first [3]maths.Vec
		s.Skin(4, func(a, b, c maths.Vec) {
			if triangles == 0 {
				first = [3]maths.Vec{a, b, c}
			}
			triangles++
		}, func(a, b, c, d maths.Vec) { quads++ })
		if first[0] != (maths.Vec{}) || math.Abs(first[1].Z+1) > 1e-12 ||
			(bend == 0 && first[2] != maths.V(1, 0, 0)) ||
			(bend != 0 && first[2] != maths.V(0, -1, 0)) {
			t.Fatalf("base winding: %+v", first)
		}
		want := 8
		if bend != 0 {
			want += 8
		}
		if triangles != 8 || quads != want {
			t.Fatalf("bend %v: triangles %d quads %d", bend, triangles, quads)
		}
	}
}

func TestStemBoundsIncludeSpines(t *testing.T) {
	s := Stem{Run: 2, Radius: 1, Bend: 1}
	box := s.Bounds(.2)
	if box.Min != maths.V(-1.2, -1.2, -1.2) || box.Max != maths.V(2.2, 4.2, 1.2) {
		t.Fatalf("bounds: %+v", box)
	}
}
