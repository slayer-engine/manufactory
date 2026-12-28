// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"testing"
)

// TestGatherRetainsPrescribedPhysicalExtentBeyondItsDisplayHull
//
//	tests: gather, good.Bounds, good.Things
//	behaviour: gathered goods keep the larger physical box and their material, not just the drawn hull
//	ft:id=manufacture.assembly_gather_extent_contracts.gather_retains_prescribed_physical_extent_beyond_its_display_hull
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestGatherRetainsPrescribedPhysicalExtentBeyondItsDisplayHull(t *testing.T) {
	display := maths.Box{Min: maths.V(-1, 0, -1), Max: maths.V(1, 2, 1)}
	physical := maths.Box{Min: maths.V(-2, -1, -2), Max: maths.V(2, 3, 2)}
	material := &thing.Material{Name: "coarse hull", Colour: maths.RGB(.2, .4, .6)}
	one := good{parts: []part{{of: body, shape: crownShape{display}}}, dressed: looks{body: material}, extent: &physical}
	// A coarse representation can retain the larger specimen's physical box.
	// Gathering one or several such members must retain that separate extent.
	for _, members := range [][]good{{one}, {one, one}} {
		combined, err := gather(members...)
		if err != nil {
			t.Fatal(err)
		}
		if combined.Bounds() != physical {
			t.Fatalf("gather lost prescribed extent: %v want %v", combined.Bounds(), physical)
		}
		things, err := combined.Things(maths.Subspace{})
		if err != nil {
			t.Fatal(err)
		}
		if len(things) != len(members) {
			t.Fatal("gather lost a represented material")
		}
		for _, thing := range things {
			if thing.Material != material {
				t.Fatal("gather changed its member's material")
			}
		}
	}
}
