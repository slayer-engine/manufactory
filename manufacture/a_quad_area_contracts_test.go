// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestQuadAreaFloorKeepsItsExactGeometricEndpoint
//
//	tests: quad
//	behaviour: a rectangle of area at or under 1e-14 gets no faces, and one just above gets two
//	ft:id=manufacture.a_quad_area_contracts.quad_area_floor_keeps_its_exact_geometric_endpoint
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestQuadAreaFloorKeepsItsExactGeometricEndpoint(t *testing.T) {
	// A unit-height rectangle's triangle cross-product has magnitude
	// equal to its width. These are real positive-area inputs at either
	// side of the authored rejection floor; no constructor is replaced.
	const floor = 1e-14
	lower := math.Nextafter(math.Nextafter(floor, 0), 0)
	above := math.Nextafter(floor, math.Inf(1))
	higher := math.Nextafter(above, math.Inf(1))
	for _, test := range []struct {
		width float64
		faces int
	}{{lower, 0}, {floor, 0}, {higher, 2}} {
		skin := quad(nil, maths.V(0, 0, 0), maths.V(test.width, 0, 0),
			maths.V(test.width, 1, 0), maths.V(0, 1, 0))
		if len(skin) != test.faces {
			t.Fatalf("rectangle width %.17g: %d faces, want %d",
				test.width, len(skin), test.faces)
		}
	}
}
