// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import (
	"testing"
)

// groundParts are the parts of a tower's ground floor.
var groundParts = []string{"plinth", "shop glass", "revolving drum",
	"revolving leaf", "swing door", "canopy", "canopy rod", "roller door",
	"roller slat", "loading frame", "bollard", "shop sign", "awning", "shelf"}

// TestEveryDemoSkinHasAGroundFloorOfItsOwnAndTheQuickLevelHasNone
//
//	tests: NewTower, Tower.Design
//	behaviour: on each skin the parts of the ground floor appear only in the demo drawing, never in the quick
//	ft:id=manufacture.towerground.every_demo_skin_has_a_ground_floor_of_its_own_and_the_quick_level_has_none
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestEveryDemoSkinHasAGroundFloorOfItsOwnAndTheQuickLevelHasNone(
	t *testing.T) {
	for skin := range detailSkins {
		pins := plainPins(skin)
		pins.Style = stylePunched
		quickTower := towerOf(t, 3, 0, pins)
		quick := counts(drawnTower(t, quickTower, "quick", 0))
		demoTower := towerOf(t, 3, 0, pins)
		demo := counts(drawnTower(t, demoTower, "demo", 0))
		for _, name := range groundParts {
			if quick[name] != 0 || demo[name] == 0 {
				t.Errorf("%s: %d %q at quick, %d at demo", skin, quick[name],
					name, demo[name])
			}
		}
	}
}

// TestNoSkinIsDressedOverTheGroundFloorButItsPiersRunDownBesideIt
//
//	tests: NewTower, Tower.Design
//	behaviour: on a granite tower no apron, lintel or sill dips below ground, and a pier starts at it
//	ft:id=manufacture.towerground.no_skin_is_dressed_over_the_ground_floor_but_its_piers_run_down_beside_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestNoSkinIsDressedOverTheGroundFloorButItsPiersRunDownBesideIt(
	t *testing.T) {
	pins := plainPins(skinGranite)
	pins.Style = stylePunched
	drawn := drawnTower(t, towerOf(t, 3, 0, pins), "demo", 0)
	storey := towerNumber(t, "storey-height")
	for _, name := range []string{"apron", "lintel", "sill"} {
		for _, one := range named(drawn, name) {
			if low, _ := boundsOf([]Rendered{one}); low.Y < -tolerance &&
				low.Y < storey {
				t.Errorf("a %s stands in the ground storey at %v", name,
					low.Y)
			}
		}
	}
	low, _ := boundsOf(named(drawn, "pier")[:1])
	if low.Y > tolerance {
		t.Errorf("a pier starts at %v, not on the ground", low.Y)
	}
}

// TestOnlyOneFaceInFourHasTheWayInAndOnlyOneTheLoadingBay
//
//	tests: NewTower, Tower.Design
//	behaviour: a demo tower has exactly one revolving drum, one canopy and one roller door
//	ft:id=manufacture.towerground.only_one_face_in_four_has_the_way_in_and_only_one_the_loading_bay
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestOnlyOneFaceInFourHasTheWayInAndOnlyOneTheLoadingBay(t *testing.T) {
	pins := plainPins(skinConcrete)
	demoTower := towerOf(t, 3, 0, pins)
	counted := counts(drawnTower(t, demoTower, "demo", 0))
	if counted["revolving drum"] != 1 || counted["canopy"] != 1 ||
		counted["roller door"] != 1 {
		t.Errorf("one way in and one loading door, not %d, %d and %d",
			counted["revolving drum"], counted["canopy"],
			counted["roller door"])
	}
}

// TestBollardsStandOutInFrontOfTheFaceAndNoneStandsInsideIt
//
//	tests: NewTower, Tower.Design
//	behaviour: bollards stand on the ground to their set height, out in front of the faces
//	ft:id=manufacture.towerground.bollards_stand_out_in_front_of_the_face_and_none_stands_inside_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestBollardsStandOutInFrontOfTheFaceAndNoneStandsInsideIt(t *testing.T) {
	pins := plainPins(skinCurtain)
	drawn := drawnTower(t, towerOf(t, 3, 0, pins), "demo", 0)
	posts := named(drawn, "bollard")
	if len(posts) == 0 {
		t.Fatal("no bollards")
	}
	out := towerNumber(t, "bollard-out")
	quickTower := towerOf(t, 3, 0, pins)
	_, quickHigh := boundsOf(drawnTower(t, quickTower, "quick",
		0))
	for _, one := range posts {
		low, high := boundsOf([]Rendered{one})
		if low.Y < -tolerance || high.Y > towerNumber(t, "bollard-height")+
			tolerance {
			t.Errorf("a bollard stands from %v to %v", low.Y, high.Y)
		}
		// bollards stand before every face, the west and north ones at
		// negative coordinates, so how far out one is is by its distance
		// from the middle, either way
		reach := max(high.X, -low.X, high.Z, -low.Z)
		if reach < out-tolerance && reach < quickHigh.X-tolerance {
			t.Errorf("a bollard at %v is not out in front of the face", reach)
		}
	}
}
