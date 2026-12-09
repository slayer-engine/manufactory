package manufacture

import (
	"math"
	"testing"

	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/mesh"
	"github.com/janearc/slayer/kernel/scene/thing"
)

func TestMosasaurVoxelSculptJoinsTheHeadAndBody(t *testing.T) {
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

func TestMosasaurVoxelSculptRefusesAnIsolatedPart(t *testing.T) {
	options := MosasaurSkinOptions{Part: MosasaurSkinHead, VoxelSculpt: true}
	if _, err := MosasaurSkin(MosasaurSkinPose{}, options, maths.Subspace{}); err == nil {
		t.Fatal("expected a refusal when asking for a part of the fused exterior")
	}
}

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

func TestMosasaurVoxelSculptCarriesJoinedPaddles(t *testing.T) {
	pose := MosasaurSkinPose{Phase: .45, Amplitude: .4, Stroke: MosasaurPectoralStroke}
	options := MosasaurSkinOptions{Skeleton: true, VoxelSculpt: true}
	maker, err := newSkinMaker(pose, options)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range maker.pieces() {
		if part.material == skinPaddleMaterial {
			t.Fatal("separate paddle surface overlaps the joined sculpt")
		}
	}
	animal, err := MosasaurSkin(pose, options, maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	sculpt := animal[0].Shape.(*mesh.Mesh)
	box := sculpt.Bounds()
	if !sculpt.Closed() || box.Min.Z > -1.3 || box.Max.Z < 1.3 {
		t.Fatalf("joined skin does not carry both pectoral tips: %+v", box)
	}
}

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
