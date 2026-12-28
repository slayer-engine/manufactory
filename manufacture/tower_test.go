// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"errors"
	"testing"
)

// TestTheTowerKindIsAPlainBlockOfGlassGridAndPlantWithoutARecipe
//
//	tests: good.slots, good.Bounds
//	behaviour: a plain tower has 4 or more materials, stands on the ground and reaches 100 m
//	ft:id=manufacture.tower.the_tower_kind_is_a_plain_block_of_glass_grid_and_plant_without_a_recipe
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheTowerKindIsAPlainBlockOfGlassGridAndPlantWithoutARecipe(t *testing.T) {
	made := mustMake(t, "tower", 1)
	if got := len(made.slots()); got < 4 {
		t.Errorf("%d materials, want glass, grid, plant and podium or "+
			"crown at least", got)
	}
	if bounds := made.Bounds(); bounds.Min.Y < -epsilon || bounds.Max.Y < 100 {
		t.Errorf("a plain tower spans %v to %v up", bounds.Min.Y,
			bounds.Max.Y)
	}
}

// TestATowerNeedsASownSeed
//
//	tests: towerRow.made
//	behaviour: a tower from an empty seed is refused with errGood
//	ft:id=manufacture.tower.a_tower_needs_a_sown_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestATowerNeedsASownSeed(t *testing.T) {
	if _, err := (towerRow{}).made(seed{}); !errors.Is(err, errGood) {
		t.Errorf("an unsown seed made a tower: %v", err)
	}
}

// TestATowerRecipeKeepsItsPinsAndRefusesThoseItCannot
//
//	tests: Tower, makeOf
//	behaviour: a pinned star tower is made, and excess irregularity or shafts or a dome plan is refused
//	ft:id=manufacture.tower.a_tower_recipe_keeps_its_pins_and_refuses_those_it_cannot
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestATowerRecipeKeepsItsPinsAndRefusesThoseItCannot(t *testing.T) {
	yes := true
	row, err := Tower(TowerSpec{Irregularity: 1, Plan: "star", Shafts: 2,
		Span: "skybridge", Setbacks: &yes})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := makeOf(row, sow(3)); err != nil {
		t.Errorf("a pinned tower was not made: %v", err)
	}
	for name, spec := range map[string]TowerSpec{
		"irregularity over one": {Irregularity: 2},
		"unknown plan":          {Plan: "dome"},
		"too many shafts":       {Shafts: 99},
	} {
		if _, err := Tower(spec); err == nil {
			t.Errorf("%s: a recipe was accepted", name)
		}
	}
}

// TestATowerOfDrawnIrregularityDiffersFromSeedToSeed
//
//	tests: Tower, makeOf, sow, good.Bounds
//	behaviour: 12 towers of drawn irregularity have at least 3 different heights
//	ft:id=manufacture.tower.a_tower_of_drawn_irregularity_differs_from_seed_to_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestATowerOfDrawnIrregularityDiffersFromSeedToSeed(t *testing.T) {
	row, err := Tower(TowerSpec{Drawn: true})
	if err != nil {
		t.Fatal(err)
	}
	heights := map[float64]bool{}
	for number := range uint64(12) {
		made, err := makeOf(row, sow(number))
		if err != nil {
			t.Fatal(err)
		}
		heights[made.Bounds().Max.Y] = true
	}
	if len(heights) < 3 {
		t.Errorf("twelve towers of drawn irregularity had %d heights",
			len(heights))
	}
}
