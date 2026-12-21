//go:build slow

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// TestMosasaurVoxelSculptOmitsSeparatePaddleSurface
//
//	tests: newSkinMaker, MosasaurSkin
//	behaviour: voxel sculpt omits separate paddle pieces and covers both pectoral tips
//	added: 2026-12-20
//
//	ft:id=manufacture.mosasaur_sculpt.mosasaur_voxel_sculpt_omits_separate_paddle_surface
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic;short-gated;build-tags:slow
//	ft:objective=none
func TestMosasaurVoxelSculptOmitsSeparatePaddleSurface(t *testing.T) {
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
	if testing.Short() {
		return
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
