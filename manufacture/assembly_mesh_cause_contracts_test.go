// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"errors"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
	"testing"
)

// TestPlacedObjectPreservesActualMeshConstructionCauses
//
//	tests: assembly_mesh_cause_contracts
//	behaviour: placed object preserves actual mesh construction causes
//	ft:id=manufacture.assembly_mesh_cause_contracts.placed_object_preserves_actual_mesh_construction_causes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestPlacedObjectPreservesActualMeshConstructionCauses(t *testing.T) {
	material := &thing.Material{Name: "control", Colour: maths.Grey(.5)}
	for _, surface := range []fixedSurface{nil, {{maths.Vec{}, maths.Vec{}, maths.Vec{}}}} {
		made := good{parts: []part{{of: body, shape: surface}}, dressed: looks{body: material}}
		if _, err := made.Things(maths.Subspace{}); !errors.Is(err, mesh.ErrMesh) {
			t.Fatalf("object lost empty/degenerate mesh cause: %v", err)
		}
	}
}
