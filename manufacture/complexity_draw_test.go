//go:build draw

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"reflect"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestComplexityKeepsTheSpecimenExtentAndQuickGeometry
//
//	tests: MakeWithComplexity, Make
//	behaviour: every level of a conifer has one extent, and quick is the very mesh that Make gives
//	ft:id=manufacture.complexity_draw.complexity_keeps_the_specimen_extent_and_quick_geometry
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestComplexityKeepsTheSpecimenExtentAndQuickGeometry(t *testing.T) {
	for _, name := range []string{"spruce", "norway", "coast-redwood", "giant-sequoia", "coast-redwood-shoot", "giant-sequoia-shoot"} {
		row, err := testKind(name)
		if err != nil {
			t.Fatal(err)
		}
		for number := range uint64(6) {
			original, err := Make(row, Sow(number))
			if err != nil {
				t.Fatal(err)
			}
			for _, detail := range Complexities() {
				made, err := MakeWithComplexity(row, Sow(number), detail)
				if err != nil {
					t.Fatal(err)
				}
				if made.Bounds() != original.Bounds() {
					t.Errorf("%s seed %d %s changed extent", name, number, detail)
				}
				if detail == "quick" && (!reflect.DeepEqual(made.skins(), original.skins()) || !reflect.DeepEqual(made.groups, original.groups)) {
					t.Error("quick changed the existing mesh")
				}
				if _, err := made.Things(maths.Subspace{}); err != nil {
					t.Fatalf("%s seed %d %s: %v", name, number, detail, err)
				}
			}
		}
	}
}
