// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// TestMosasaurHeadHasRoomForTheMarginalDentition
//
//	tests: skinBlend
//	behaviour: the snout runs 1.10 m past the hinge, and the upper jaw is .32 m wide at its middle
//	ft:id=manufacture.mosasaur_head.mosasaur_head_has_room_for_the_marginal_dentition
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurHeadHasRoomForTheMarginalDentition(t *testing.T) {
	if span := skinSkullTip - skinHingeX; span < 1.10 {
		t.Errorf("snout is %.3f m ahead of hinge, want at least 1.10 m", span)
	}
	if width := 2 * skinBlend(skinSkullKeys, 4.50)[skinKeyHalf]; width < .32 {
		t.Errorf("middle of the upper jaw is %.3f m wide, want at least .32 m", width)
	}
}

// TestMosasaurEyesAreSingleSurfacesBehindTheLids
//
//	tests: newSkinMaker, skinMaker.eyes
//	behaviour: there is one textured eye surface per orbit, two in all
//	ft:id=manufacture.mosasaur_head.mosasaur_eyes_are_single_surfaces_behind_the_lids
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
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

// TestMosasaurHeadOpenJawMovesAnteriorTip
//
//	tests: newSkinMaker
//	behaviour: positive gape rotates the anterior jaw tip away from the closed position
//	anti-test of: TestMosasaurHeadCoversMarginalCrownsAtClosure
//	added: 2026-12-20
//
//	ft:id=manufacture.mosasaur_head.mosasaur_head_open_jaw_moves_anterior_tip
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestMosasaurHeadOpenJawMovesAnteriorTip(t *testing.T) {
	shut, err := newSkinMaker(MosasaurSkinPose{Gape: 0}, MosasaurSkinOptions{Skeleton: true})
	if err != nil {
		t.Fatal(err)
	}
	open, err := newSkinMaker(MosasaurSkinPose{Gape: .40}, MosasaurSkinOptions{Skeleton: true})
	if err != nil {
		t.Fatal(err)
	}
	tip := maths.V(skinSkullTip, 0, 0)
	if shut.jaw(tip).Sub(open.jaw(tip)).Len() < 0.05 {
		t.Fatal("opening jaw did not displace anterior tip")
	}
}

// TestMosasaurHeadKeepsToothRowsClearThroughGape
//
//	tests: newSkinMaker, skinSolid.mesh, skinTeeth
//	behaviour: from shut to 0.65 rad the hinge holds and opposing crowns overlap by 1 mm at most
//	ft:id=manufacture.mosasaur_head.mosasaur_head_keeps_tooth_rows_clear_through_gape
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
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
