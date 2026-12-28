// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// TestNativeMaturityCountsDistinctLooksSeparately
//
//	tests: Maturity.measure
//	behaviour: distinct native material pointers are each counted separately in Maturity.Looks
//	anti-test of: TestNativeMaturityCountsSharedLooks
//	ft:id=manufacture.maturity.distinct_looks
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestNativeMaturityCountsDistinctLooksSeparately(t *testing.T) {
	tri, err := shape.NewMesh([]maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0)}, [][3]int{{0, 1, 2}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	made := good{native: []thing.Thing{
		{Shape: tri, Material: &thing.Material{Name: "a"}},
		{Shape: tri, Material: &thing.Material{Name: "b"}},
		{Shape: tri, Material: &thing.Material{Name: "c"}},
	}}
	var record Maturity
	record.measure(made)
	if record.Looks != 3 || record.Parts != 3 {
		t.Fatalf("got looks=%d parts=%d, want looks=3 parts=3", record.Looks, record.Parts)
	}
}

// TestNativeFaceCountUsesStoredGroupGeometry
//
//	tests: good.faces
//	behaviour: a mesh group placed three times counts its shared face once, giving 2 with a lone mesh
//	ft:id=manufacture.native_accounting.native_face_count_uses_stored_group_geometry
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestNativeFaceCountUsesStoredGroupGeometry(t *testing.T) {
	triangle, err := mesh.New([]maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0)}, [][3]int{{0, 1, 2}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	second := maths.NewSubspace(maths.V(2, 0, 0), maths.Identity, 1)
	third := maths.NewSubspace(maths.V(4, 0, 0), maths.Identity, 1)
	group, err := shape.NewMeshGroup([]shape.MeshMember{
		{Mesh: triangle},
		{Mesh: triangle, Space: second},
		{Mesh: triangle, Space: third},
	})
	if err != nil {
		t.Fatal(err)
	}
	skin, err := shape.NewMesh([]maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0)}, [][3]int{{0, 1, 2}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	made := good{native: []thing.Thing{{Shape: group}, {Shape: skin}}}
	if group.FaceCount() != 3 || group.StoredFaces() != 1 {
		t.Fatal("fixture does not share a prototype")
	}
	if made.faces() != 2 {
		t.Fatalf("counted %d faces, want 2 stored faces", made.faces())
	}
}

// TestNativeBoundsWithoutExtentFollowLocalAndParentPlacement
//
//	tests: good.Bounds, good.placed, gather
//	behaviour: bounds follow each piece's placement and the parent's, and placing leaves the original unmoved
//	ft:id=manufacture.native_accounting.native_bounds_without_extent_follow_local_and_parent_placement
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestNativeBoundsWithoutExtentFollowLocalAndParentPlacement(t *testing.T) {
	near := maths.NewSubspace(maths.V(2, 0, 0), maths.Identity, 1)
	far := maths.NewSubspace(maths.V(-2, 1, 0), maths.Identity, 2)
	made := good{native: []thing.Thing{
		{Shape: shape.Sphere{Radius: 1}, Motion: thing.Still(near)},
		{Shape: shape.Sphere{Radius: .5}, Motion: thing.Still(far)},
	}}
	want := maths.Box{Min: maths.V(-3, -1, -1), Max: maths.V(3, 2, 1)}
	if got := made.Bounds(); got != want {
		t.Fatalf("bounds = %+v; want %+v", got, want)
	}
	at := maths.NewSubspace(maths.V(10, 0, 0), maths.Identity, 1)
	moved, err := made.placed(at)
	if err != nil {
		t.Fatal(err)
	}
	expected := maths.Box{Min: maths.V(7, -1, -1), Max: maths.V(13, 2, 1)}
	if got := moved.Bounds(); got != expected {
		t.Fatalf("moved bounds = %+v; want %+v", got, expected)
	}
	if got := made.Bounds(); got != want {
		t.Fatalf("placement mutated original bounds: %+v", got)
	}
	both, err := gather(made, moved)
	if err != nil {
		t.Fatal(err)
	}
	expected.Max.X = 13
	expected.Min.X = -3
	if got := both.Bounds(); got != expected {
		t.Fatalf("gathered bounds = %+v; want %+v", got, expected)
	}
}

// TestNativeUnboundedShapeRemainsConservativelyUnbounded
//
//	tests: good.Bounds
//	behaviour: an object holding a tilted infinite plane is bounded by everywhere
//	ft:id=manufacture.native_accounting.native_unbounded_shape_remains_conservatively_unbounded
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestNativeUnboundedShapeRemainsConservativelyUnbounded(t *testing.T) {
	tilted := maths.NewSubspace(maths.V(1, 2, 3), maths.About(maths.XAxis, .4), 1)
	made := good{native: []thing.Thing{{Shape: shape.Plane{}, Motion: thing.Still(tilted)}}}
	if got := made.Bounds(); got != maths.Everywhere() {
		t.Fatalf("unbounded shape yielded %+v", got)
	}
}
