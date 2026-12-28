// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"errors"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/cities"
	"github.com/slayer-engine/scrith/scene/thing"
)

// drawnBox is a box as package cities draws one, with a material.
func drawnBox(t *testing.T, size float64, look *thing.Material) cities.Rendered {
	t.Helper()
	mesh, err := cities.Box{Width: size, Height: size, Depth: size}.Mesh("quick")
	if err != nil {
		t.Fatal(err)
	}
	return cities.Rendered{Mesh: mesh, Material: look}
}

// TestTheYurtKindIsOneGroupOfMeshesForEachOfFourMaterials
//
//	tests: good.slots, good.Bounds
//	behaviour: a yurt made from seed 1 has 4 materials, standing at least 2.7 m high and 3 m out in x
//	ft:id=manufacture.yurt.the_yurt_kind_is_one_group_of_meshes_for_each_of_four_materials
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheYurtKindIsOneGroupOfMeshesForEachOfFourMaterials(t *testing.T) {
	made := mustMake(t, "yurt", 1)
	if got := len(made.slots()); got != 4 {
		t.Errorf("%d materials, want cover, frame, door and crown", got)
	}
	reach := made.Bounds().Max
	if reach.Y < 2.7 || reach.X < 3 {
		t.Errorf("the yurt reaches only %v", reach)
	}
}

// TestAYurtNeedsASownSeed
//
//	tests: yurtRow.made
//	behaviour: a yurt from an empty seed is refused with errGood
//	ft:id=manufacture.yurt.a_yurt_needs_a_sown_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAYurtNeedsASownSeed(t *testing.T) {
	if _, err := (yurtRow{}).made(seed{}); !errors.Is(err, errGood) {
		t.Errorf("an unsown seed made a yurt: %v", err)
	}
}

// TestMeshesThatCompareEqualAreShared
//
//	tests: sharedMeshes.of
//	behaviour: two equal boxes intern to one mesh, and a different box to another
//	ft:id=manufacture.yurt.meshes_that_compare_equal_are_shared
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestMeshesThatCompareEqualAreShared(t *testing.T) {
	var meshes sharedMeshes
	one, err := meshes.of(drawnBox(t, 1, nil).Mesh)
	if err != nil {
		t.Fatal(err)
	}
	same, _ := meshes.of(drawnBox(t, 1, nil).Mesh)
	other, _ := meshes.of(drawnBox(t, 2, nil).Mesh)
	if one != same {
		t.Error("two equal meshes were made twice")
	}
	if one == other {
		t.Error("two different meshes were made one")
	}
}

// TestEqualMeshesOfOneMaterialAreOneSlotOfTwoMembers
//
//	tests: plain, goodOfRendered, good.slots
//	behaviour: two equal drawings of one material become one slot with two members
//	ft:id=manufacture.yurt.equal_meshes_of_one_material_are_one_slot_of_two_members
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestEqualMeshesOfOneMaterialAreOneSlotOfTwoMembers(t *testing.T) {
	look := plain("felt", .5, .5, .5)
	made, err := goodOfRendered([]cities.Rendered{drawnBox(t, 1, look),
		drawnBox(t, 1, look)})
	if err != nil {
		t.Fatal(err)
	}
	if len(made.slots()) != 1 || made.groupParts[0] != 2 {
		slots := len(made.slots())
		t.Errorf("%d slots, %d members", slots, made.groupParts[0])
	}
}

// TestAnythingDrawnWithoutAMaterialIsRefused
//
//	tests: goodOfRendered
//	behaviour: a drawing with no material is refused with errLook
//	ft:id=manufacture.yurt.anything_drawn_without_a_material_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAnythingDrawnWithoutAMaterialIsRefused(t *testing.T) {
	if _, err := goodOfRendered([]cities.Rendered{drawnBox(t, 1, nil)}); !errors.Is(err, errLook) {
		t.Errorf("a drawing with no material was made: %v", err)
	}
}
