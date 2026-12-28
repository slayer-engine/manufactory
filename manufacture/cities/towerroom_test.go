// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import (
	"testing"
)

// useTower is a plain curtain wall tower of seed three, of one use, drawn
// at the demo level.
func useTower(t *testing.T, use Use) []Rendered {
	t.Helper()
	pins := plainPins(skinCurtain)
	pins.Use = use
	return drawnTower(t, towerOf(t, 3, 0, pins), "demo", 0)
}

// TestOfficeAndHomeBandsDifferAtNightBehindTheGlass
//
//	tests: NewTower, Tower.Design
//	behaviour: offices have desks and ceiling lights, homes couches and curtains, and both have lit walls
//	ft:id=manufacture.towerroom.office_and_home_bands_differ_at_night_behind_the_glass
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestOfficeAndHomeBandsDifferAtNightBehindTheGlass(t *testing.T) {
	offices, homes := counts(useTower(t, useOffice)),
		counts(useTower(t, useHome))
	for _, name := range []string{"ceiling light", "desk", "screen",
		"chair", "blind", "partition"} {
		if offices[name] == 0 || homes[name] != 0 {
			t.Errorf("%q: %d in offices, %d in homes", name, offices[name],
				homes[name])
		}
	}
	if offices["lit wall"] == 0 || homes["lit wall"] == 0 {
		t.Errorf("lit walls: %d in offices, %d in homes", offices["lit wall"],
			homes["lit wall"])
	}
	for _, name := range []string{"side wall", "room floor", "couch",
		"curtain"} {
		if homes[name] == 0 || offices[name] != 0 {
			t.Errorf("%q: %d in homes, %d in offices", name, homes[name],
				offices[name])
		}
	}
}

// An office has a back wall in front of the core, of the rooms' own
// colour, which its lamp lights; a home has its own side walls and none.
//
//	tests: NewTower, Tower.Design
//	behaviour: office floors have back walls and home floors have none
//	ft:id=manufacture.towerroom.an_office_has_a_back_wall_and_a_home_none
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-23
func TestAnOfficeHasABackWallAndAHomeNone(t *testing.T) {
	offices, homes := counts(useTower(t, useOffice)),
		counts(useTower(t, useHome))
	if offices["back wall"] == 0 || homes["back wall"] != 0 {
		t.Errorf("back walls: %d in offices, %d in homes",
			offices["back wall"], homes["back wall"])
	}
}

// Anti: an office's back wall glows with no light of its own; only the
// lit wall that stands in for it in an office with no lamp glows.
// anti-test of TestAnOfficeHasABackWallAndAHomeNone
//
//	tests: NewTower, Tower.Design
//	behaviour: no office back wall is of a glowing material
//	ft:id=manufacture.towerroom.an_offices_back_wall_does_not_glow
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-23
func TestAnOfficesBackWallDoesNotGlow(t *testing.T) {
	for _, wall := range named(useTower(t, useOffice), "back wall") {
		if wall.Material != nil && wall.Material.Glow.Luminance() > 0 {
			t.Fatalf("a back wall glows: %v", wall.Material.Glow)
		}
	}
}

// TestEveryLampOfARoomIsALightAndOnlyOnALitFloorOrHome
//
//	tests: UseNames
//	behaviour: each use has lamps that give light, and an office lamp is cooler in colour than a home's
//	ft:id=manufacture.towerroom.every_lamp_of_a_room_is_a_light_and_only_on_a_lit_floor_or_home
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestEveryLampOfARoomIsALightAndOnlyOnALitFloorOrHome(t *testing.T) {
	for _, use := range UseNames() {
		lamps := named(useTower(t, use), "lamp")
		if len(lamps) == 0 {
			t.Errorf("%s: no lamps", use)
		}
		for _, one := range lamps {
			if one.Lamp == nil || one.Lamp.Luminance <= 0 ||
				one.Lamp.Heat <= 0 {
				t.Errorf("%s: a lamp that is no light: %v", use, one.Lamp)
			}
		}
	}
	offices := named(useTower(t, useOffice), "lamp")
	homes := named(useTower(t, useHome), "lamp")
	if offices[0].Lamp.Heat <= homes[0].Lamp.Heat {
		t.Errorf("an office lamp is %vK and a home's %vK: wanted the office "+
			"cooler", offices[0].Lamp.Heat, homes[0].Lamp.Heat)
	}
}

// TestTheRoomsAreHollowBehindTheGlassOnlyAtTheDemoLevel
//
//	tests: NewTower, Tower.Design
//	behaviour: only the demo tower has floor slabs, and its body wall sits back inside the glass
//	ft:id=manufacture.towerroom.the_rooms_are_hollow_behind_the_glass_only_at_the_demo_level
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheRoomsAreHollowBehindTheGlassOnlyAtTheDemoLevel(t *testing.T) {
	pins := plainPins(skinCurtain)
	quick := drawnTower(t, towerOf(t, 3, 0, pins), "quick", 0)
	demo := drawnTower(t, towerOf(t, 3, 0, pins), "demo", 0)
	if len(named(quick, "floor slab")) != 0 ||
		len(named(demo, "floor slab")) == 0 {
		quickSlabs := len(named(quick, "floor slab"))
		demoSlabs := len(named(demo, "floor slab"))
		t.Errorf("floor slabs: %d at quick, %d at demo",
			quickSlabs, demoSlabs)
	}
	cavity := towerNumber(t, "room-cavity")
	low, high := boundsOf(named(quick, "glass"))
	bodyLow, bodyHigh := boundsOf(named(demo, "body"))
	if !(bodyHigh.X < high.X-cavity/2) || !(bodyLow.X > low.X+cavity/2) {
		t.Errorf("the core wall is %v to %v, the glass body %v to %v",
			bodyLow.X, bodyHigh.X, low.X, high.X)
	}
}

// TestTheRoomsOfANarrowSegmentAreNeverDeeperThanAShareOfItsPlan
//
//	tests: NewTower, Tower.Design
//	behaviour: on a tower 8 m wide the rooms leave a core wall no narrower than the depth share allows
//	ft:id=manufacture.towerroom.the_rooms_of_a_narrow_segment_are_never_deeper_than_a_share_of_its_plan
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheRoomsOfANarrowSegmentAreNeverDeeperThanAShareOfItsPlan(
	t *testing.T) {
	pins := plainPins(skinCurtain)
	pins.Width = 8
	drawn := drawnTower(t, towerOf(t, 3, 0, pins), "demo", 0)
	share := towerNumber(t, "room-cavity-share")
	bodyLow, bodyHigh := boundsOf(named(drawn, "body"))
	if bodyHigh.X-bodyLow.X < 8*(1-2*share)-1 {
		t.Errorf("an eight metre tower has a core wall %v across",
			bodyHigh.X-bodyLow.X)
	}
}
