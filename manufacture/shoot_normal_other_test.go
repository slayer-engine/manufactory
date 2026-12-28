//go:build !darwin || !arm64

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestShootNormalUsesStandardUnitVector
//
//	tests: shootNormal
//	behaviour: standard foliage normals keep the direction of a nonzero vector and leave zero alone
//	ft:id=manufacture.shoot_normal.standard_unit_vector
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestShootNormalUsesStandardUnitVector(t *testing.T) {
	for _, from := range []maths.Vec{{}, maths.V(-3, 4, 0), maths.V(.125, -.625, .5)} {
		if got, want := shootNormal(from), from.Unit(); got != want {
			t.Errorf("normal of %v is %v, want %v", from, got, want)
		}
	}
}
