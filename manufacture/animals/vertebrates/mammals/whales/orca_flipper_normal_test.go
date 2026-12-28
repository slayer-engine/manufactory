// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package whales

import (
	"math"
	"runtime"
	"testing"
)

// The cross product's X terms nearly cancel. The chosen evaluation retains
// the original binding even if an unrelated package initializer changes how
// the compiler fuses arithmetic.
//
//	tests: maths.Vec.Cross
//	behaviour: on Apple silicon the flipper normal's tiny x is bit for bit as recorded
//	ft:id=manufacture.orca_flipper_normal.orca_flipper_normal_retains_binding_precision
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-24
func TestOrcaFlipperNormalRetainsBindingPrecision(t *testing.T) {
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		t.Skip("precision witness was captured on Darwin/ARM64")
	}
	const original = 1.053477413162646e-17
	if math.Float64bits(orcaFlipperNormal.X) != math.Float64bits(original) {
		t.Fatalf("flipper normal X changed: %.17g", orcaFlipperNormal.X)
	}
}
