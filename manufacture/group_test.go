// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// TestPlacementAndGatherRetainGroupedGeometry
//
//	tests: surface.meshed, good.placed, gather, good.Things
//	behaviour: a mesh group placed and gathered with itself stays two groups that rays hit where set
//	ft:id=manufacture.group.placement_and_gather_retain_grouped_geometry
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestPlacementAndGatherRetainGroupedGeometry(t *testing.T) {
	triangle, err := (surface{{maths.V(-1, -1, 0), maths.V(1, -1, 0), maths.V(0, 1, 0)}}).meshed()
	if err != nil {
		t.Fatal(err)
	}
	group, err := shape.NewMeshGroup([]shape.MeshMember{{Mesh: triangle}})
	if err != nil {
		t.Fatal(err)
	}
	original := good{groups: map[slot]*shape.MeshGroup{body: group}, dressed: looks{body: bark}}
	space := maths.Subspace{Origin: maths.V(8, 3, -2), Orientation: maths.About(maths.YAxis, .4), Scale: 2}
	moved, err := original.placed(space)
	if err != nil {
		t.Fatal(err)
	}
	together, err := gather(original, moved)
	if err != nil {
		t.Fatal(err)
	}
	things, err := together.Things(maths.Subspace{})
	if err != nil {
		t.Fatal(err)
	}
	if len(things) != 2 {
		t.Fatalf("lost grouped material: %d things", len(things))
	}
	for i, placement := range []maths.Subspace{{}, space} {
		solid, ok := things[i].Shape.(*shape.MeshGroup)
		if !ok || solid.StoredFaces() != 1 {
			t.Fatal("group was expanded or dropped")
		}
		point := placement.Out(maths.V(0, 0, 0))
		normal := placement.Orientation.Out(maths.ZAxis)
		ray := maths.Ray{At: point.Add(normal.Scale(2)), Dir: normal.Neg()}
		distance, hit := solid.Hit(ray, 0, 10)
		if !hit || !(math.Abs(distance-2) <= 1e-10) {
			t.Fatalf("placement %d: hit %v, distance %g", i, hit, distance)
		}
	}
}
