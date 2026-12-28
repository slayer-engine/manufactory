// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package geometry

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// ball is the signed distance to a ball of radius one about the middle.
func ball(p maths.Vec) float64 { return p.Len() - 1 }

// TestIsosurfaceHoldsABall cuts a ball and finds every edge shared by two
// faces running it opposite ways, and the ball's volume held, faced out.
//
//	tests: Isosurface, Volume
//	behaviour: isosurface is a closed skin holding what the field holds
//	ft:id=manufacture.geometry.isosurface.holds_a_ball
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestIsosurfaceHoldsABall(t *testing.T) {
	skin := Isosurface[[3]maths.Vec](ball, maths.V(-1.3, -1.3, -1.3),
		maths.V(1.3, 1.3, 1.3), .1)
	edges := map[[2]maths.Vec]int{}
	for _, f := range skin {
		for k := range f {
			edges[[2]maths.Vec{f[k], f[(k+1)%3]}]++
		}
	}
	for edge, n := range edges {
		if n != 1 || edges[[2]maths.Vec{edge[1], edge[0]}] != 1 {
			t.Fatalf("the edge %v is torn", edge)
		}
	}
	round := 4 * math.Pi / 3
	if held := Volume(skin); math.Abs(held-round) > .02*round {
		t.Fatalf("the ball holds %g, not %g", held, round)
	}
}

// anti-test of TestIsosurfaceHoldsABall
//
//	tests: Isosurface
//	behaviour: a field with nothing inside gives no skin
//	ft:id=manufacture.geometry.isosurface.empty_field_has_no_skin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestIsosurfaceOfNothingIsEmpty(t *testing.T) {
	outside := func(maths.Vec) float64 { return 1 }
	skin := Isosurface[[3]maths.Vec](outside, maths.V(-1, -1, -1),
		maths.V(1, 1, 1), .1)
	if len(skin) != 0 {
		t.Fatalf("nothing was cut into %d faces", len(skin))
	}
}
