// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package geometry

import (
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

func ballField(p maths.Vec) float64 { return p.Len() - .5 }

func stay(p maths.Vec) maths.Vec { return p }

// TestASharedFieldMeshIsTheSameMesh: how many hands sample the field does
// not show in the mesh.
//
//	tests: FieldMeshShared, FieldMeshGrid
//	behaviour: the shared mesh has the same vertices and faces as the plain one
//	ft:id=manufacture.geometry.shared_field_same_mesh
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic;race-safe
//	ft:objective=none
//	added: 2026-12-21
func TestASharedFieldMeshIsTheSameMesh(t *testing.T) {
	plain, err := FieldMeshGrid(ballField, stay, 40, 20, 24)
	if err != nil {
		t.Fatal(err)
	}
	shared, err := FieldMeshShared(ballField, stay, 40, 20, 24)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(plain.Vertices, shared.Vertices) || !slices.Equal(plain.Faces, shared.Faces) {
		t.Error("the shared mesh is another mesh")
	}
}

// TestASharedFieldWithNoSurfaceIsRefused: an empty field is an error
// however many hands sample it.
//
//	tests: FieldMeshShared
//	behaviour: a field with no zero gives an error and no mesh
//	anti-test of: TestASharedFieldMeshIsTheSameMesh
//	ft:id=manufacture.geometry.shared_field_empty
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestASharedFieldWithNoSurfaceIsRefused(t *testing.T) {
	if made, err := FieldMeshShared(func(maths.Vec) float64 { return 1 }, stay, 8, 8, 8); err == nil {
		t.Errorf("nothing was meshed into %d faces", len(made.Faces))
	}
}

// TestFieldPresetsUseTheirPublishedGrids
//
//	tests: FieldMesh, FieldMeshFine, FieldMeshGrid
//	behaviour: coarse and fine sphere meshes match the vertices and faces of their documented grids
//	ft:id=manufacture.geometry.field_presets_use_their_published_grids
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestFieldPresetsUseTheirPublishedGrids(t *testing.T) {
	for _, grid := range [][3]int{{70, 38, 44}, {112, 64, 80}} {
		build := FieldMesh
		if grid[0] == 112 {
			build = FieldMeshFine
		}
		got, err := build(ballField, stay)
		if err != nil {
			t.Fatal(err)
		}
		want, err := FieldMeshGrid(ballField, stay, grid[0], grid[1], grid[2])
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Faces) == 0 || !slices.Equal(got.Vertices, want.Vertices) || !slices.Equal(got.Faces, want.Faces) {
			t.Errorf("sphere differs from grid %v", grid)
		}
	}
}
