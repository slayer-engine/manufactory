// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// TestMosasaurVoxelSculptJoinsTheHeadAndBody
//
//	tests: MosasaurSkin
//	behaviour: the voxel sculpt is one closed mesh for skull and body, spanning snout to tail with rest points
//	ft:id=manufacture.mosasaur_sculpt.mosasaur_voxel_sculpt_joins_the_head_and_body
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurVoxelSculptJoinsTheHeadAndBody(t *testing.T) {
	t.Parallel()
	pose := MosasaurSkinPose{Phase: 1, Amplitude: .4, Gape: .41}
	at := maths.NewSubspace(maths.V(0, 0, 0), maths.About(maths.Up, 0), 1)
	stock, err := MosasaurSkin(pose, MosasaurSkinOptions{Skeleton: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	sculpt, err := MosasaurSkin(pose, MosasaurSkinOptions{Skeleton: true, VoxelSculpt: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(sculpt), len(stock)-1; got != want {
		t.Fatalf("sculpt pieces = %d, want %d with skull and body combined", got, want)
	}
	skin, ok := sculpt[0].Shape.(*mesh.Mesh)
	if !ok || !skin.Closed() {
		t.Fatalf("sculpt exterior must be a closed posed mesh, got %T", sculpt[0].Shape)
	}
	bounds := skin.Bounds()
	if math.Abs(bounds.Max.X-skinSkullTip) > .02 || bounds.Min.X > -5.5 {
		t.Fatalf("sculpt exterior does not span the rest landmarks: %+v", bounds)
	}
	ray := maths.NewRay(maths.V(3.89, .08, 1), maths.V(0, 0, -1))
	hit, ok := skin.Meet(ray, 0, 2)
	if !ok {
		t.Fatal("forebody transition has no surface")
	}
	rest, ok := skin.RestPointAt(hit)
	if !ok || rest.Sub(ray.Point(hit.Along())).Len() > 1e-6 {
		t.Fatalf("rigid forward geometry loses its rest point: %+v, %t", rest, ok)
	}
	assertMosasaurSculptKeepsJaw(t, stock, sculpt)
	t.Logf("sculpt rest contour has %d faces", skin.FaceCount())
}

func assertMosasaurSculptKeepsJaw(t *testing.T, stock, sculpt []thing.Thing) {
	t.Helper()
	jaw := func(things []thing.Thing) *mesh.Mesh {
		for _, part := range things {
			if part.Material == skinJawMaterial {
				return part.Shape.(*mesh.Mesh)
			}
		}
		t.Fatal("separate mandible is missing")
		return nil
	}
	base, changed := jaw(stock).Points(), jaw(sculpt).Points()
	if len(changed) != len(base) {
		t.Fatalf("mandible point count changed from %d to %d", len(base), len(changed))
	}
	for index, point := range base {
		if changed[index] != point {
			t.Fatalf("mandible point %d changed under the same pose", index)
		}
	}
}

// TestMosasaurVoxelSculptRefusesAnIsolatedPart
//
//	tests: MosasaurSkin
//	behaviour: asking for only the head of a fused voxel sculpt is refused
//	ft:id=manufacture.mosasaur_sculpt.mosasaur_voxel_sculpt_refuses_an_isolated_part
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurVoxelSculptRefusesAnIsolatedPart(t *testing.T) {
	options := MosasaurSkinOptions{Part: MosasaurSkinHead, VoxelSculpt: true}
	if _, err := MosasaurSkin(MosasaurSkinPose{}, options, maths.Subspace{}); err == nil {
		t.Fatal("expected a refusal when asking for a part of the fused exterior")
	}
}

// TestMosasaurVoxelSculptDoesNotBuildACollar
//
//	tests: skinBodyLoft, skinSkullLoft, skinLoft.sculptDistance, sculptSkinDistance
//	behaviour: where neck meets skull the sculpted surface lies between the two profiles, not outside them
//	ft:id=manufacture.mosasaur_sculpt.mosasaur_voxel_sculpt_does_not_build_a_collar
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurVoxelSculptDoesNotBuildACollar(t *testing.T) {
	body := skinBodyLoft(skinBodyFront, skinBodyBack, skinBodyStep, 0, [2]float64{.05, .08})
	skull := skinSkullLoft()
	for _, lateral := range []float64{.15, -.15} {
		point := maths.V(3.94, .065, lateral)
		neck := body.sculptDistance(point, sculptShoulder)
		head := skull.sculptDistance(point, sculptCranium)
		joined := sculptSkinDistance(point, body, skull)
		if joined < min(neck, head) || joined > max(neck, head) {
			t.Errorf("join moved outside the two profiles at %v: %g is outside [%g, %g]",
				point, joined, min(neck, head), max(neck, head))
		}
	}
}

// TestMosasaurNonSculptKeepsSeparatePaddleSurface
//
//	tests: newSkinMaker
//	behaviour: disabling VoxelSculpt retains the separate paddle surface piece
//	anti-test of: TestMosasaurVoxelSculptOmitsSeparatePaddleSurface
//	added: 2026-12-20
//
//	ft:id=manufacture.mosasaur_sculpt.mosasaur_non_sculpt_keeps_separate_paddle_surface
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestMosasaurNonSculptKeepsSeparatePaddleSurface(t *testing.T) {
	pose := MosasaurSkinPose{Phase: .45, Amplitude: .4, Stroke: MosasaurPectoralStroke}
	maker, err := newSkinMaker(pose, MosasaurSkinOptions{Skeleton: true, VoxelSculpt: false})
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range maker.pieces() {
		if part.material == skinPaddleMaterial {
			return
		}
	}
	t.Fatal("non-sculpt skin maker omitted separate paddle surface")
}

// TestMosasaurLipNormalFollowsTheWarp
//
//	tests: skinLipNormal
//	behaviour: under a shear the lip's normal tilts with the sheared surface
//	ft:id=manufacture.mosasaur_sculpt.mosasaur_lip_normal_follows_the_warp
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurLipNormalFollowsTheWarp(t *testing.T) {
	point := maths.V(4.64, -.041, .12)
	shear := func(p maths.Vec) maths.Vec {
		return maths.V(p.X, p.Y+.35*(p.X-point.X), p.Z)
	}
	got := skinLipNormal(point, maths.Up, shear)
	want := maths.V(-.35, 1, 0).Unit()
	if got.Sub(want).Len() > 1e-9 {
		t.Errorf("normal on the sheared lip = %+v, want %+v", got, want)
	}
}
