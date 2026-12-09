package manufacture

import (
	"math"
	"testing"

	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/mesh"
	"github.com/janearc/slayer/kernel/scene/shape"
)

func TestMosasaurHeadHasRoomForTheMarginalDentition(t *testing.T) {
	if span := skinSkullTip - skinHingeX; span < 1.10 {
		t.Errorf("snout is %.3f m ahead of hinge, want at least 1.10 m", span)
	}
	if width := 2 * skinBlend(skinSkullKeys, 4.50)[skinKeyHalf]; width < .32 {
		t.Errorf("middle of the upper jaw is %.3f m wide, want at least .32 m", width)
	}
}

func TestMosasaurEyesAreSingleSurfacesBehindTheLids(t *testing.T) {
	maker, err := newSkinMaker(MosasaurSkinPose{}, MosasaurSkinOptions{Skeleton: true})
	if err != nil {
		t.Fatal(err)
	}
	eyes := maker.eyes(maths.Local())
	if len(eyes) != 2 {
		t.Fatalf("eye surfaces = %d, want one per orbit", len(eyes))
	}
	for _, eye := range eyes {
		if eye.Material.Texture == nil {
			t.Error("iris and pupil must share the eye surface")
		}
	}
}

func TestMosasaurHeadCoversMarginalCrownsAtClosure(t *testing.T) {
	shut := visibleMosasaurCrowns(t, 0)
	open := visibleMosasaurCrowns(t, .40)
	if open < 80 {
		t.Fatalf("open jaw presents %d crown samples, want at least 80", open)
	}
	if shut != 0 {
		t.Errorf("shut jaw presents %d crown samples, open presents %d", shut, open)
	}
	t.Logf("side projection: %d shut and %d open crown samples", shut, open)
}

func TestMosasaurHeadKeepsToothRowsClearThroughGape(t *testing.T) {
	for _, gape := range []float64{0, .06, .12, .24, .40, .65} {
		maker, err := newSkinMaker(MosasaurSkinPose{Gape: gape}, MosasaurSkinOptions{Skeleton: true})
		if err != nil {
			t.Fatal(err)
		}
		hinge := maths.V(skinHingeX, skinHingeY, 0)
		if slip := maker.head(hinge).Sub(maker.jaw(hinge)).Len(); slip > 1e-9 {
			t.Errorf("hinge moved %.6f m at gape %.2f rad", slip, gape)
		}
		upper, err := skinTeeth(true).mesh(maker.head, true, false)
		if err != nil {
			t.Fatal(err)
		}
		lower, err := skinTeeth(false).mesh(maker.jaw, true, false)
		if err != nil {
			t.Fatal(err)
		}
		clearance := min(mosasaurCrownClearance(upper, lower), mosasaurCrownClearance(lower, upper))
		if clearance < -.001 {
			t.Errorf("opposing crowns overlap at gape %.2f rad by %.1f mm", gape, -1000*clearance)
		}
		t.Logf("gape %.2f rad: sampled tooth-to-tooth clearance %.1f mm", gape, 1000*clearance)
	}
}

func mosasaurCrownClearance(from, to *mesh.Mesh) float64 {
	clearance := math.Inf(1)
	for i, point := range from.Points() {
		if i%3 == 0 {
			clearance = min(clearance, to.Distance(point))
		}
	}
	return clearance
}

func visibleMosasaurCrowns(t *testing.T, gape float64) int {
	t.Helper()
	pose := MosasaurSkinPose{Gape: gape}
	options := MosasaurSkinOptions{Skeleton: true, VoxelSculpt: true}
	parts, err := MosasaurSkin(pose, options, maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for x := 4.10; x <= 5.12; x += .01 {
		for y := -.54; y <= .04; y += .01 {
			ray := maths.NewRay(maths.V(x, y, -2), maths.ZAxis)
			near, tooth := 4., false
			for _, part := range parts {
				hitter, ok := part.Shape.(shape.Hitter)
				if !ok {
					continue
				}
				if along, hit := hitter.Hit(ray, 0, near); hit {
					near = along
					tooth = part.Material == skinToothMaterial || part.Material == skinLowerToothMaterial
				}
			}
			if tooth {
				count++
			}
		}
	}
	return count
}
