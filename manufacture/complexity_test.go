// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"
)

// TestCoarseTreesHaveFewerFacesAndDemoHasSeparateBlades
//
//	tests: Complexities, MakeWithComplexity, good.faces
//	behaviour: spruce faces rise from hull to clumps to quick, and demo keeps 1000 leaf faces or more
//	ft:id=manufacture.complexity.coarse_trees_have_fewer_faces_and_demo_has_separate_blades
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestCoarseTreesHaveFewerFacesAndDemoHasSeparateBlades(t *testing.T) {
	row, _ := testKind("spruce")
	counts, leafFaces := map[string]int{}, map[string]int{}
	for _, detail := range Complexities() {
		made, err := MakeWithComplexity(row, Sow(11), detail)
		if err != nil {
			t.Fatal(err)
		}
		counts[detail] = made.faces()
		if group := made.groups[leaf]; group != nil {
			leafFaces[detail] = group.StoredFaces()
		}
	}
	// Demo's separate blades live in its leaf prototypes: each blade is
	// faces of its own, so demo keeps more leaf faces than quick's
	// shared tetrahedra, and plenty of them.
	if leafFaces["demo"] <= leafFaces["quick"] || leafFaces["demo"] < 1000 {
		t.Errorf("demo has no separate blades: %d leaf faces to quick's %d",
			leafFaces["demo"], leafFaces["quick"])
	}
	if counts["hull"] >= counts["clumps"] || counts["clumps"] >= counts["quick"] {
		t.Errorf("coarse representations did not reduce faces: %v", counts)
	}
}

// TestComplexityRefusesUnknownLevelsAndUnsownSeeds
//
//	tests: MakeWithComplexity, Sow, Complexities
//	behaviour: the level needlez is refused, and so is an unsown seed at every level
//	ft:id=manufacture.complexity.complexity_refuses_unknown_levels_and_unsown_seeds
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestComplexityRefusesUnknownLevelsAndUnsownSeeds(t *testing.T) {
	row, _ := testKind("spruce")
	if _, err := MakeWithComplexity(row, Sow(1), "needlez"); err == nil {
		t.Error("accepted an unknown level")
	}
	for _, detail := range Complexities() {
		if _, err := MakeWithComplexity(row, seed{}, detail); err == nil {
			t.Errorf("%s accepted an unsown seed", detail)
		}
	}
}
