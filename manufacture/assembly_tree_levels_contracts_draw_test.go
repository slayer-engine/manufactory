//go:build draw

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import "testing"

// TestRecursiveTreeLevelsChangeTheActualFoliageGeometry
//
//	tests: MakeWithComplexity, Complexities
//	behaviour: redwood and sequoia gain faces from hull to clumps to quick to demo detail
//	ft:id=manufacture.assembly_tree_levels_contracts_draw.recursive_tree_levels_change_the_actual_foliage_geometry
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestRecursiveTreeLevelsChangeTheActualFoliageGeometry(t *testing.T) {
	for _, name := range []string{"coast-redwood", "giant-sequoia"} {
		row, err := testKind(name)
		if err != nil {
			t.Fatal(err)
		}
		counts := map[string]int{}
		for _, detail := range Complexities() {
			made, err := MakeWithComplexity(row, Sow(5), detail)
			if err != nil {
				t.Fatal(err)
			}
			counts[detail] = made.faces()
			if detail == "hull" {
				if len(made.groups) != 0 {
					t.Fatal("hull retained detailed foliage instances")
				}
			} else if len(made.groups) == 0 {
				t.Fatal("recursive tree lost its foliage instances")
			}
		}
		if !(counts["hull"] < counts["clumps"] && counts["clumps"] < counts["quick"] && counts["quick"] < counts["demo"]) {
			t.Fatalf("%s levels do not change geometry: %v", name, counts)
		}
	}
}
