// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import (
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// fastenerParts are the parts fasteners are, by the names they are drawn
// under.
var fastenerParts = []string{"post bolt", "anchor plate", "anchor bolt"}

// fastenedSkins are the skins that have posts and bands to fasten to,
// and the skins that have posts only.
var (
	fastenedSkins = []Skin{skinCurtain, skinMirror, skinConcrete,
		skinVaporwave}
	postsOnly = []Skin{skinGranite}
	unfixed   = []Skin{skinGothic, skinCantilever, skinStainless}
)

// coarseFrom is a leveller that draws a thing at the demo level only if
// it reaches across at least so many metres, and at the quick level if
// it does not.
func coarseFrom(least float64) Leveller {
	return func(_ maths.Subspace, extent float64) Detail {
		if extent >= least {
			return demoLevel
		}
		return quickLevel
	}
}

// levelledTower is a tower of a skin drawn by a leveller, in a design
// made for the demo level.
func levelledTower(t *testing.T, skin Skin, leveller Leveller) []Rendered {
	t.Helper()
	design, err := towerOf(t, 3, 0, plainPins(skin)).Design(demoLevel, 0)
	if err != nil {
		t.Fatal(err)
	}
	drawn, err := design.Levelled(Pass{Leveller: leveller,
		Finest: demoLevel}, standingAt(maths.Vec{}))
	if err != nil {
		t.Fatal(err)
	}
	return drawn
}

// TestADemoTowerOfASkinWithPostsAndBandsHasBoltsDownItsPostsAndPlates
//
//	tests: NewTower, Tower.Design
//	behaviour: skins with posts and bands get every fastener part at the demo level and none at quick
//	ft:id=manufacture.towerfasten.a_demo_tower_of_a_skin_with_posts_and_bands_has_bolts_down_its_posts_and_plates
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestADemoTowerOfASkinWithPostsAndBandsHasBoltsDownItsPostsAndPlates(
	t *testing.T) {
	for _, skin := range fastenedSkins {
		quickTower := towerOf(t, 3, 0, plainPins(skin))
		quick := counts(drawnTower(t, quickTower,
			"quick", 0))
		demoTower := towerOf(t, 3, 0, plainPins(skin))
		demo := counts(drawnTower(t, demoTower,
			"demo", 0))
		for _, name := range fastenerParts {
			if quick[name] != 0 {
				t.Errorf("%s: %d %q at the quick level", skin, quick[name],
					name)
			}
			if demo[name] == 0 {
				t.Errorf("%s: no %q at the demo level", skin, name)
			}
		}
	}
}

// TestAGraniteWallHasBoltsDownItsPiersAndNoAnchorPlates
//
//	tests: NewTower, Tower.Design
//	behaviour: a punched wall of a posts-only skin has post bolts but no anchor plates or anchor bolts
//	ft:id=manufacture.towerfasten.a_granite_wall_has_bolts_down_its_piers_and_no_anchor_plates
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAGraniteWallHasBoltsDownItsPiersAndNoAnchorPlates(t *testing.T) {
	for _, skin := range postsOnly {
		// Piers are what a punched wall has; a ribbon wall has bands of
		// stone and glass and no piers to bolt (fixingOf), and the seed
		// would otherwise draw either.
		pins := plainPins(skin)
		pins.Style = stylePunched
		demoTower := towerOf(t, 3, 0, pins)
		demo := counts(drawnTower(t, demoTower, "demo", 0))
		if demo["post bolt"] == 0 {
			t.Errorf("%s: no post bolts at the demo level", skin)
		}
		if demo["anchor plate"] != 0 || demo["anchor bolt"] != 0 {
			t.Errorf("%s: %d anchor plates and %d anchor bolts, on a wall "+
				"whose bands are not known", skin, demo["anchor plate"],
				demo["anchor bolt"])
		}
	}
}

// TestASkinWithNoKnownPostsOrBandsHasNoFasteners
//
//	tests: NewTower, Tower.Design
//	behaviour: a skin with no known posts or bands has no fastener part even at the demo level
//	ft:id=manufacture.towerfasten.a_skin_with_no_known_posts_or_bands_has_no_fasteners
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestASkinWithNoKnownPostsOrBandsHasNoFasteners(t *testing.T) {
	for _, skin := range unfixed {
		demoTower := towerOf(t, 3, 0, plainPins(skin))
		demo := counts(drawnTower(t, demoTower,
			"demo", 0))
		for _, name := range fastenerParts {
			if demo[name] != 0 {
				t.Errorf("%s: %d %q", skin, demo[name], name)
			}
		}
	}
}

// TestEveryAnchorPlateHasFourBoltsAndEveryPostTwoPerStoreyAtLeast
//
//	tests: NewTower, Tower.Design
//	behaviour: there are four anchor bolts to each plate and an even number of post bolts
//	ft:id=manufacture.towerfasten.every_anchor_plate_has_four_bolts_and_every_post_two_per_storey_at_least
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestEveryAnchorPlateHasFourBoltsAndEveryPostTwoPerStoreyAtLeast(
	t *testing.T) {
	for _, skin := range fastenedSkins {
		demoTower := towerOf(t, 3, 0, plainPins(skin))
		demo := counts(drawnTower(t, demoTower,
			"demo", 0))
		if demo["anchor bolt"] != 4*demo["anchor plate"] {
			t.Errorf("%s: %d anchor bolts on %d plates", skin,
				demo["anchor bolt"], demo["anchor plate"])
		}
		if demo["post bolt"]%2 != 0 {
			t.Errorf("%s: %d post bolts, which go two to a storey", skin,
				demo["post bolt"])
		}
	}
}

// TestFastenersAreSteelSoTheWorldRustsThem
//
//	tests: NewTower, Tower.Design
//	behaviour: every fastener on a demo curtain wall tower is of a steel material
//	ft:id=manufacture.towerfasten.fasteners_are_steel_so_the_world_rusts_them
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestFastenersAreSteelSoTheWorldRustsThem(t *testing.T) {
	tower := towerOf(t, 3, 0, plainPins(skinCurtain))
	drawn := drawnTower(t, tower, "demo", 0)
	for _, name := range fastenerParts {
		for _, one := range named(drawn, name) {
			if !strings.Contains(one.Material.Name, "steel") {
				t.Errorf("a %s is %q", name, one.Material.Name)
			}
		}
	}
}

// TestNoFastenerStandsOnTheGroundFloorOrBelowIt
//
//	tests: Tower.baseHeight, Tower.storeyHeight
//	behaviour: every fastener sits wholly above the ground storey
//	ft:id=manufacture.towerfasten.no_fastener_stands_on_the_ground_floor_or_below_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestNoFastenerStandsOnTheGroundFloorOrBelowIt(t *testing.T) {
	tower := towerOf(t, 3, 0, plainPins(skinCurtain))
	drawn := drawnTower(t, tower, "demo", 0)
	ground := tower.baseHeight() + tower.storeyHeight()
	for _, name := range fastenerParts {
		for _, one := range named(drawn, name) {
			low, _ := boundsOf([]Rendered{one})
			if low.Y < ground-tolerance {
				t.Errorf("a %s at %v, under %v, the top of the ground floor",
					name, low.Y, ground)
			}
		}
	}
}

// TestFastenersAreLeftToTheTilesTheLevellerGivesTheDemoLevel
//
//	tests: NewTower, Tower.Design, Design.Levelled
//	behaviour: tiles levelled at quick get no fasteners, and tiles levelled at demo do
//	ft:id=manufacture.towerfasten.fasteners_are_left_to_the_tiles_the_leveller_gives_the_demo_level
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestFastenersAreLeftToTheTilesTheLevellerGivesTheDemoLevel(
	t *testing.T) {
	const bandsOnly, everyTile = 20.0, 2.0
	farLevel := coarseFrom(bandsOnly)
	far := counts(levelledTower(t, skinCurtain, farLevel))
	nearLevel := coarseFrom(everyTile)
	near := counts(levelledTower(t, skinCurtain, nearLevel))
	for _, name := range fastenerParts {
		if far[name] != 0 {
			t.Errorf("%d %q in tiles the leveller left at quick", far[name],
				name)
		}
		if near[name] == 0 {
			t.Errorf("no %q in tiles the leveller drew at demo", name)
		}
	}
	if far["transom"] == 0 {
		t.Error("a band at the demo level has no part-by-part wall drawn")
	}
}

// TestADemoDesignDrawnAtQuickHasAWallAtTheRecessAndAQuickDesignHasNone
//
//	tests: Tower.Design, Design.Levelled, standingAt
//	behaviour: a demo design drawn at quick has more wall parts than drawn at demo, or than a quick design
//	ft:id=manufacture.towerfasten.a_demo_design_drawn_at_quick_has_a_wall_at_the_recess_and_a_quick_design_has_none
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestADemoDesignDrawnAtQuickHasAWallAtTheRecessAndAQuickDesignHasNone(
	t *testing.T) {
	everything := coarseFrom(1e9)
	quick, err := towerOf(t, 3, 0, plainPins(skinCurtain)).Design(quickLevel,
		0)
	if err != nil {
		t.Fatal(err)
	}
	made, err := quick.Levelled(Pass{Leveller: everything,
		Finest: quickLevel}, standingAt(maths.Vec{}))
	if err != nil {
		t.Fatal(err)
	}
	inDemo := levelledTower(t, skinCurtain, everything)
	demoTower := towerOf(t, 3, 0, plainPins(skinCurtain))
	demo := drawnTower(t, demoTower, "demo", 0)
	walls := func(drawn []Rendered) int {
		found := counts(drawn)
		return found["glass"] + found["body"]
	}
	if walls(inDemo) <= walls(demo) {
		t.Errorf("%d walls at the quick level in a demo design, and %d at "+
			"the demo level: no wall at the recess behind the glass",
			walls(inDemo), walls(demo))
	}
	if walls(made) >= walls(inDemo) {
		t.Errorf("%d walls in a quick design, %d in a demo design drawn "+
			"at quick: a quick design needs no more", walls(made),
			walls(inDemo))
	}
}
