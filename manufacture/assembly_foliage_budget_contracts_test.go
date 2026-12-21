// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"github.com/janearc/celestial/measure"
	"testing"
)

// TestLegacyFoliageSpendsItsAuthoredBladeBudgetAcrossActualLeaves
//
//	tests: assembly_foliage_budget_contracts
//	behaviour: legacy foliage spends its authored blade budget across actual leaves
//	ft:id=manufacture.assembly_foliage_budget_contracts.legacy_foliage_spends_its_authored_blade_budget_across_actual_leaves
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestLegacyFoliageSpendsItsAuthoredBladeBudgetAcrossActualLeaves(t *testing.T) {
	axis, err := newTube(measure.Metres(1), measure.Metres(.1), measure.Metres(.02))
	if err != nil {
		t.Fatal(err)
	}
	for _, count := range []int{1, 2} {
		parts := make([]part, count)
		for i := range parts {
			parts[i] = part{of: leaf, shape: axis}
		}
		made := individualFoliage(good{parts: parts}, Sow(5), 1)
		blades, sprays := 0, 0
		for _, piece := range made.parts {
			if spray, ok := piece.shape.(foliageSpray); ok {
				blades += spray.count
				sprays++
			}
		}
		// 12000 is the picked preview budget, not a measured foliage density.
		if sprays != count || blades != 12000 {
			t.Fatalf("%d leaves got %d sprays and %d blades", count, sprays, blades)
		}
	}
}
