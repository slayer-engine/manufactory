//go:build slow

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// TestMosasaurHeadCoversMarginalCrownsAtClosure
//
//	tests: visibleMosasaurCrowns, newSkinMaker
//	behaviour: shut jaw conceals marginal tooth crowns while open jaw exposes them
//	added: 2026-12-20
//
//	ft:id=manufacture.mosasaur_head.mosasaur_head_covers_marginal_crowns_at_closure
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic;short-gated;build-tags:slow
//	ft:objective=none
func TestMosasaurHeadCoversMarginalCrownsAtClosure(t *testing.T) {
	if testing.Short() {
		shut, err := newSkinMaker(MosasaurSkinPose{Gape: 0}, MosasaurSkinOptions{Skeleton: true})
		if err != nil {
			t.Fatal(err)
		}
		open, err := newSkinMaker(MosasaurSkinPose{Gape: .40}, MosasaurSkinOptions{Skeleton: true})
		if err != nil {
			t.Fatal(err)
		}
		hinge := maths.V(skinHingeX, skinHingeY, 0)
		if shut.jaw(hinge).Sub(open.jaw(hinge)).Len() > 1e-9 {
			t.Fatal("jaw hinge shifted between shut and open poses")
		}
		return
	}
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
