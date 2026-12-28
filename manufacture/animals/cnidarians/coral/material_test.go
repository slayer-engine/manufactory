// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package coral

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestMaterialIsNamedAndMottledBySeed checks the look: its name, a texture,
// and the same seed gives the same colour at a point.
//
//	tests: Material
//	behaviour: coral material is named branching coral, and one seed gives one colour at a point
//	ft:id=manufacture.material.material_is_named_and_mottled_by_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-30
func TestMaterialIsNamedAndMottledBySeed(t *testing.T) {
	first, again := Material(7), Material(7)
	if first.Name != "branching coral" || first.Texture == nil {
		t.Fatalf("material %q has no texture or the wrong name", first.Name)
	}
	point := maths.V(.01, .02, .03)
	if first.Texture.At(point) != again.Texture.At(point) {
		t.Fatal("one seed gave two colours at one point")
	}
}

// TestMaterialSeedsDiffer is the anti-test: two seeds are not the same
// mottle at every probe.
//
//	tests: Material
//	behaviour: coral materials from seeds 1 and 2 differ somewhere over 64 points
//	ft:id=manufacture.material.material_seeds_differ
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-30
func TestMaterialSeedsDiffer(t *testing.T) {
	one, two := Material(1), Material(2)
	for step := 0; step < 64; step++ {
		point := maths.V(float64(step)*.013, float64(step)*.007, float64(step)*.011)
		if one.Texture.At(point) != two.Texture.At(point) {
			return
		}
	}
	t.Fatal("two seeds painted the same at sixty-four points")
}
