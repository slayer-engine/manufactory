//go:build slow

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// extentSeeds are the seeds each kind is checked over.
const extentSeeds = 4

// TestAnExtentHoldsEverythingTheKindMakes
//
//	tests: extentOf, makeOf, holds
//	behaviour: each shore kind's declared extent holds the bounds of what it generates
//	added: 2026-12-20
//
//	ft:id=manufacture.extent.an_extent_holds_everything_the_kind_makes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic;short-gated;build-tags:slow
//	ft:objective=none
func TestAnExtentHoldsEverythingTheKindMakes(t *testing.T) {
	if testing.Short() {
		outer := maths.NewBox(maths.V(-2, -1, -2), maths.V(2, 4, 2))
		inner := maths.NewBox(maths.V(-1, 0, -1), maths.V(1, 2, 1))
		if !holds(outer, inner) {
			t.Fatalf("extent %+v should hold %+v", outer, inner)
		}
		return
	}
	for _, name := range shoreKinds {
		row, err := testKind(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for number := range uint64(extentSeeds) {
			from := sow(number)
			box, err := extentOf(row, from)
			if err != nil {
				t.Fatalf("%s, seed %d: %v", name, number, err)
			}
			made, err := makeOf(row, from)
			if err != nil {
				t.Fatalf("%s, seed %d: %v", name, number, err)
			}
			if !holds(box, made.Bounds()) {
				t.Errorf("%s, seed %d: the extent %+v is smaller than "+
					"what is made, %+v", name, number, box, made.Bounds())
			}
		}
	}
}
