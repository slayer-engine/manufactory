// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// TestPreparedPlacementKeepsGeometryAndMaterials
//
//	tests: prepared
//	behaviour: a prepared object places with the same geometry and materials every time, its array kept private
//	ft:id=manufacture.prepared.prepared_placement_keeps_geometry_and_materials
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-18
func TestPreparedPlacementKeepsGeometryAndMaterials(t *testing.T) {
	kind, err := KindNamed("spitzer")
	if err != nil {
		t.Fatal(err)
	}
	made, err := MakeWithComplexity(kind, Sow(1), "quick")
	if err != nil {
		t.Fatal(err)
	}
	ready, err := made.Prepare()
	if err != nil {
		t.Fatal(err)
	}
	at := maths.NewSubspace(maths.V(10, 20, 30), maths.About(maths.YAxis, .7), 3)
	got, err := ready.Things(at)
	if err != nil {
		t.Fatal(err)
	}
	want, err := made.Things(at)
	if err != nil {
		t.Fatal(err)
	}
	first, err := ready.Things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) || len(got) != len(first) {
		t.Fatal("lost material groups")
	}
	for i := range got {
		if got[i].Shape != first[i].Shape || got[i].Material != want[i].Material || got[i].At(0) != want[i].At(0) {
			t.Fatal("placement rebuilt geometry or changed appearance", i)
		}
		if got[i].Shape.Bounds() != want[i].Shape.Bounds() {
			t.Fatal("geometry changed", i)
		}
	}
	profile := ready.Resources()
	if !profile.RetainLocalGeometry || !profile.IndependentPlacement || !profile.NeedsNativeMeasurement || !profile.SharedMaterials || !profile.NeedsFrameStateSnapshot || profile.Geometry.StoredFaces == 0 {
		t.Fatal("incorrect pipeline facts", profile)
	}
	got[0].Shape = nil
	if again, _ := ready.Things(at); again[0].Shape == nil {
		t.Fatal("caller changed retained placement array")
	}
	misplaced := maths.NewSubspace(maths.Vec{}, maths.Identity, math.NaN())
	if _, err := ready.Things(misplaced); err == nil {
		t.Fatal("invalid placement admitted")
	}
}

// TestPreparedPlacementPreservesNativeAttachments
//
//	tests: good.Prepare, prepared.Things, good.Things
//	behaviour: prepared placement preserves shared geometry, material identity, and offset mounts
//	added: 2026-12-20
//
//	ft:id=manufacture.prepared.prepared_placement_preserves_native_attachments
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic;short-gated
//	ft:objective=none
func TestPreparedPlacementPreservesNativeAttachments(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		tri, err := shape.NewMesh([]maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0)}, [][3]int{{0, 1, 2}}, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		mat := &thing.Material{Name: "test-mat"}
		offset := maths.NewSubspace(maths.V(1.5, 0.25, -0.5), maths.Identity, 1)
		made := good{native: []thing.Thing{
			{Shape: tri, Material: mat, Motion: thing.Still(maths.Local())},
			{Shape: tri, Material: mat, Motion: thing.Still(offset)},
		}}
		ready, err := made.Prepare()
		if err != nil {
			t.Fatal(err)
		}
		at := maths.NewSubspace(maths.V(4, 5, 6), maths.About(maths.YAxis, .7), 1.3)
		got, err := ready.Things(at)
		if err != nil {
			t.Fatal(err)
		}
		want, err := made.Things(at)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 2 || got[0].Shape != want[0].Shape || got[1].Material != want[1].Material || got[1].At(0) != want[1].At(0) {
			t.Fatal("prepared placement altered shared geometry, material, or offset mount")
		}
		return
	}
	for _, name := range []string{"bay-seal", "walrus-fresh-5", "orca-clean-05"} {
		t.Run(name, func(t *testing.T) {
			row, err := referenceNativeKind(name)
			if err != nil {
				t.Fatal(err)
			}
			made, err := MakeWithComplexity(row, Sow(17), "quick")
			if err != nil {
				t.Fatal(err)
			}
			ready, err := made.Prepare()
			if err != nil {
				t.Fatal(err)
			}
			first, err := ready.Things(maths.Local())
			if err != nil {
				t.Fatal(err)
			}
			for _, at := range []maths.Subspace{
				maths.NewSubspace(maths.V(4, 5, 6), maths.About(maths.YAxis, .7), 1.3),
				maths.NewSubspace(maths.V(-2, 3, 4), maths.About(maths.XAxis, -.4), .8),
				maths.Local(),
			} {
				got, err := ready.Things(at)
				if err != nil {
					t.Fatal(err)
				}
				want, err := made.Things(at)
				if err != nil {
					t.Fatal(err)
				}
				if len(got) != len(want) || len(got) != len(first) {
					t.Fatal("part count changed")
				}
				for i := range got {
					if got[i].Shape != first[i].Shape || got[i].Material != want[i].Material || got[i].At(0) != want[i].At(0) {
						t.Fatalf("part %d: prepared placement or shared geometry differs", i)
					}
				}
			}
			if len(first) > 1 && first[1].At(0).Origin == (maths.Vec{}) {
				t.Fatal("test did not exercise offset attachments")
			}
		})
	}
}

// TestPreparedPlacementRefusesDifferentTransform
//
//	tests: good.Prepare, prepared.Things
//	behaviour: placing a prepared fixture at two distinct transforms yields distinct origins
//	anti-test of: TestPreparedPlacementPreservesNativeAttachments
//	added: 2026-12-20
//
//	ft:id=manufacture.prepared.prepared_placement_refuses_different_transform
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestPreparedPlacementRefusesDifferentTransform(t *testing.T) {
	tri, err := shape.NewMesh([]maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0)}, [][3]int{{0, 1, 2}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	made := good{native: []thing.Thing{{Shape: tri, Material: &thing.Material{Name: "m"}, Motion: thing.Still(maths.Local())}}}
	ready, err := made.Prepare()
	if err != nil {
		t.Fatal(err)
	}
	a, err := ready.Things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	b, err := ready.Things(maths.NewSubspace(maths.V(2, 0, 0), maths.Identity, 1))
	if err != nil {
		t.Fatal(err)
	}
	if a[0].At(0).Origin == b[0].At(0).Origin {
		t.Fatal("distinct placement transforms produced identical origin")
	}
}
