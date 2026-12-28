// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import (
	"strings"
	"testing"
)

// roofParts are what stands on a demo tower's roof, where a writer goes.
var roofParts = []string{"roof", "parapet", "water tank", "tank lid",
	"tank leg", "tank hoop", "billboard back", "billboard face", "catwalk",
	"billboard post"}

// TestADemoRoofHasItsParapetTankAndBillboardAndAQuickRoofNone
//
//	tests: NewTower, Tower.Design
//	behaviour: only the demo roof has the roof parts, with one tank on four legs and its set hoops
//	ft:id=manufacture.towerroof.a_demo_roof_has_its_parapet_tank_and_billboard_and_a_quick_roof_none
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestADemoRoofHasItsParapetTankAndBillboardAndAQuickRoofNone(
	t *testing.T) {
	pins := plainPins(skinConcrete)
	quickTower := towerOf(t, 3, 0, pins)
	quick := counts(drawnTower(t, quickTower, "quick", 0))
	demoTower := towerOf(t, 3, 0, pins)
	demo := counts(drawnTower(t, demoTower, "demo", 0))
	for _, name := range roofParts {
		if quick[name] != 0 || demo[name] == 0 {
			t.Errorf("%d %q at quick, %d at demo", quick[name], name,
				demo[name])
		}
	}
	if demo["water tank"] != 1 || demo["tank leg"] != 4 ||
		demo["tank hoop"] != int(towerNumber(t, "tank-hoops")) {
		t.Errorf("a tank of %d, on %d legs with %d hoops",
			demo["water tank"], demo["tank leg"], demo["tank hoop"])
	}
}

// TestASpireCarriesNoTankOrBillboardButItsRoofHasAParapet
//
//	tests: NewTower, Tower.Design
//	behaviour: a tower with a spire has a parapet but no water tank and no billboard
//	ft:id=manufacture.towerroof.a_spire_carries_no_tank_or_billboard_but_its_roof_has_a_parapet
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestASpireCarriesNoTankOrBillboardButItsRoofHasAParapet(
	t *testing.T) {
	pins := plainPins(skinConcrete)
	pins.Spire = &yes
	demoTower := towerOf(t, 3, 0, pins)
	demo := counts(drawnTower(t, demoTower, "demo", 0))
	if demo["water tank"] != 0 || demo["billboard back"] != 0 ||
		demo["parapet"] == 0 {
		t.Errorf("a spire's roof held %d tanks, %d billboards and %d "+
			"parapets", demo["water tank"], demo["billboard back"],
			demo["parapet"])
	}
}

// TestTheParapetStandsOnTheRoofInsideTheFaces
//
//	tests: Tower.height
//	behaviour: the parapet stands on the roof slab, no higher than its height, within the roof's plan
//	ft:id=manufacture.towerroof.the_parapet_stands_on_the_roof_inside_the_faces
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheParapetStandsOnTheRoofInsideTheFaces(t *testing.T) {
	pins := plainPins(skinConcrete)
	tower := towerOf(t, 3, 0, pins)
	drawn := drawnTower(t, tower, "demo", 0)
	// The faces a parapet is flush with are the roof's own plan, the one
	// it stands on: the demo faces stand a little proud of the hull's, so
	// the hull's box is not where they end.
	roof := named(drawn, "roof")
	if len(roof) == 0 {
		t.Fatal("no roof")
	}
	inner, outer := boundsOf(roof)
	foot := tower.height(0) + towerNumber(t, "roof-slab")
	for _, one := range named(drawn, "parapet") {
		low, high := boundsOf([]Rendered{one})
		if low.Y < foot-tolerance || high.Y > foot+
			towerNumber(t, "parapet-height")+tolerance {
			t.Errorf("a parapet stands from %v to %v, not on the roof at %v",
				low.Y, high.Y, foot)
		}
		if high.X > outer.X+tolerance || high.Z > outer.Z+tolerance ||
			low.X < inner.X-tolerance || low.Z < inner.Z-tolerance {
			t.Errorf("a parapet reaches %v to %v past the roof at %v to %v",
				low, high, inner, outer)
		}
	}
}

// TestOnlyAMirrorOrGraniteLobbyIsPolished
//
//	tests: NewTower, Tower.Design
//	behaviour: the lobby plinth is polished on mirror and granite skins, not on concrete or curtain
//	ft:id=manufacture.towerroof.only_a_mirror_or_granite_lobby_is_polished
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestOnlyAMirrorOrGraniteLobbyIsPolished(t *testing.T) {
	for _, skin := range []Skin{skinMirror, skinGranite, skinConcrete,
		skinCurtain} {
		pins := plainPins(skin)
		pins.Style = stylePunched
		drawn := drawnTower(t, towerOf(t, 3, 0, pins), "demo", 0)
		plinths := named(drawn, "plinth")
		if len(plinths) == 0 {
			t.Fatalf("%s: no plinth", skin)
		}
		polished := strings.Contains(plinths[0].Material.Name, "polished")
		if want := skin == skinMirror || skin == skinGranite; polished != want {
			t.Errorf("%s: the lobby's plinth is %q", skin,
				plinths[0].Material.Name)
		}
	}
}

// TestOnlyADarkShopHasItsShutterDown
//
//	tests: NewTower, Tower.Design
//	behaviour: a demo tower shutters some but not all of its shop bays, and a quick one none
//	ft:id=manufacture.towerroof.only_a_dark_shop_has_its_shutter_down
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestOnlyADarkShopHasItsShutterDown(t *testing.T) {
	pins := plainPins(skinConcrete)
	quickTower := towerOf(t, 3, 0, pins)
	quick := counts(drawnTower(t, quickTower, "quick", 0))
	demoTower := towerOf(t, 3, 0, pins)
	demo := counts(drawnTower(t, demoTower, "demo", 0))
	if quick["shutter"] != 0 {
		t.Errorf("%d shutters at quick", quick["shutter"])
	}
	if demo["shutter"] == 0 || demo["shutter"] >= demo["shop glass"] {
		t.Errorf("%d shutters over %d bays of shop glass", demo["shutter"],
			demo["shop glass"])
	}
}
