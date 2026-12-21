//go:build slow

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// TestNativeMaturityCountsSharedLooks
//
//	tests: Maturity.measure
//	behaviour: shared native material pointers are counted once in Maturity.Looks
//	ft:id=manufacture.maturity.shared_looks
//	ft:role=correctness
//	ft:inputs=inline;seeded-rng:17(non-short)
//	ft:constraints=deterministic;build-tags:slow
//	ft:objective=none
//	added: 2026-12-20
func TestNativeMaturityCountsSharedLooks(t *testing.T) {
	if testing.Short() {
		tri, err := shape.NewMesh([]maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0)}, [][3]int{{0, 1, 2}}, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		shared := &thing.Material{Name: "shared"}
		other := &thing.Material{Name: "other"}
		made := good{native: []thing.Thing{
			{Shape: tri, Material: shared},
			{Shape: tri, Material: shared},
			{Shape: tri, Material: other},
		}}
		var record Maturity
		record.measure(made)
		if record.Looks != 2 || record.Parts != 3 {
			t.Fatalf("got looks=%d parts=%d, want looks=2 parts=3", record.Looks, record.Parts)
		}
		return
	}
	for _, tc := range []struct {
		name  string
		looks int
	}{
		// the walrus: the hide, and each side's head parts each with a
		// material of its own
		{"bay-seal", 3}, {"walrus-fresh-5", 9},
		{"orca-clean-05", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			row, err := referenceNativeKind(tc.name)
			if err != nil {
				t.Fatal(err)
			}
			made, err := MakeWithComplexity(row, Sow(17), "quick")
			if err != nil {
				t.Fatal(err)
			}
			var record Maturity
			record.measure(made)
			if record.Looks != tc.looks {
				t.Fatalf("looks = %d; want %d distinct native materials", record.Looks, tc.looks)
			}
			if record.Parts != len(made.native) {
				t.Fatalf("parts = %d, expected %d", record.Parts, len(made.native))
			}
		})
	}
}
