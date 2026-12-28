// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import (
	"math"
	"testing"
)

// TestTheGroundStoreyIsTallerAndTheFloorsAboveItStandOnIt
//
//	tests: facade.heightOf, facade.floorAt
//	behaviour: with 1 extra, a 10 high house has floors at 0, 4 and 7
//	ft:id=manufacture.facadeground.the_ground_storey_is_taller_and_the_floors_above_it_stand_on_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheGroundStoreyIsTallerAndTheFloorsAboveItStandOnIt(t *testing.T) {
	facade := facade{Height: 10, Ground: 1,
		Storeys: make([][]facadeOpening, 3)}
	if got := facade.heightOf(0); math.Abs(got-4) > tolerance {
		t.Errorf("the ground storey is %v, not 4", got)
	}
	for index, want := range []float64{0, 4, 7} {
		if got := facade.floorAt(index); math.Abs(got-want) > tolerance {
			t.Errorf("floor %d is at %v, not %v", index, got, want)
		}
	}
	var sum float64
	for index := range facade.Storeys {
		sum += facade.heightOf(index)
	}
	if math.Abs(sum-facade.Height) > tolerance {
		t.Errorf("the storeys add up to %v, not %v", sum, facade.Height)
	}
}

// TestAtTheDemoLevelAHouseIsTallerByTheGroundStoreysExtra
//
//	tests: drawer.fixed
//	behaviour: a demo row stands at least the ground storey's extra above the quick one
//	ft:id=manufacture.facadeground.at_the_demo_level_a_house_is_taller_by_the_ground_storeys_extra
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAtTheDemoLevelAHouseIsTallerByTheGroundStoreysExtra(t *testing.T) {
	extra := drawerOf(t, "portofino", 1).fixed("ground-extra")
	quick := highest(terraceAt(t, "portofino", 3, "quick"))
	demo := highest(terraceAt(t, "portofino", 3, "demo"))
	if demo < quick+extra-tolerance {
		t.Errorf("a row is %v high at the demo level and %v at quick, the "+
			"extra is %v", demo, quick, extra)
	}
}

// TestTheGroundFloorHasAPlinthShopfrontsArchedDoorsAndSteps
//
//	tests: terraceAtDetail, Design.Rendered
//	behaviour: demo ground floors have plinths, spandrels, stoops, steps and wide shop lights
//	ft:id=manufacture.facadeground.the_ground_floor_has_a_plinth_shopfronts_arched_doors_and_steps
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheGroundFloorHasAPlinthShopfrontsArchedDoorsAndSteps(t *testing.T) {
	found := map[string]int{}
	wide := 0
	for _, culture := range []string{"portofino", "groningen", "midwest"} {
		for seed := range Seed(detailSeeds) {
			for _, one := range terraceAt(t, culture, seed, "demo") {
				found[one.Mesh.Name]++
				if one.Mesh.Name == "light" {
					low, high := reach(one)
					wide += btoi(high.X-low.X > 0.8)
				}
				if !closed(one.Mesh) {
					t.Fatalf("%s seed %d: %s is not closed", culture, seed,
						one.Mesh.Name)
				}
			}
		}
	}
	for _, part := range []string{"plinth", "spandrel", "stoop", "step"} {
		if found[part] == 0 {
			t.Errorf("no %s", part)
		}
	}
	if wide == 0 {
		t.Error("no shopfront: no light of a window is wider than 0.8 m")
	}
}

// TestBelowTheDemoLevelThereIsNoPlinthOrArchOrStoop
//
//	tests: terraceAtDetail, Design.Rendered
//	behaviour: a hull or quick terrace has no plinth, spandrel or stoop
//	ft:id=manufacture.facadeground.below_the_demo_level_there_is_no_plinth_or_arch_or_stoop
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestBelowTheDemoLevelThereIsNoPlinthOrArchOrStoop(t *testing.T) {
	for _, level := range []Detail{"hull", "quick"} {
		drawn := terraceAt(t, "portofino", 3, level)
		for _, part := range []string{"plinth", "spandrel", "stoop"} {
			if got := len(named(drawn, part)); got != 0 {
				t.Errorf("%d %s at %s", got, part, level)
			}
		}
	}
}
