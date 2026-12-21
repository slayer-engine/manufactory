// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"strings"
	"testing"
)

// TestBurnRejectsOverflowInOnlyOneExtent
//
//	tests: assembly_extent_contracts
//	behaviour: burn rejects overflow in only one extent
//	ft:id=manufacture.assembly_extent_contracts.burn_rejects_overflow_in_only_one_extent
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestBurnRejectsOverflowInOnlyOneExtent(t *testing.T) {
	spec := burnerFixture()
	spec.Smoke = nil
	spec.Flame.Height = 1e155
	body, err := makeBurningField(spec, 1)
	if err != nil {
		t.Fatal(err)
	}
	bounds := body.Bounds()
	if math.IsInf(bounds.Min.Len(), 0) || !math.IsInf(bounds.Max.Len(), 1) {
		t.Fatal("fixture must overflow only its upper extent norm")
	}
	if _, err := Burn(spec); err == nil || !strings.Contains(err.Error(), "nonfinite fire extent") {
		t.Fatalf("single overflowing extent accepted: %v", err)
	}
}
