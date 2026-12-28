// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import (
	"strings"
	"testing"
)

// fineGreebleParts are what the cyberpunk layer adds at the demo level.
var fineGreebleParts = []string{"air conditioner", "fan grille", "duct",
	"hung cable", "bolted box", "conduit", "bolt head"}

// cyberPins are a plain curtain tower under the cyberpunk layer.
func cyberPins() Pins {
	pins := plainPins(skinCurtain)
	pins.Cyber = &yes
	return pins
}

// TestTheDemoCyberpunkLayerAddsFineGreeblesAndTheQuickOneNone
//
//	tests: NewTower, Tower.Design
//	behaviour: fine cyberpunk greebles appear at demo but not quick, with four bolt heads to a box
//	ft:id=manufacture.towercyberfine.the_demo_cyberpunk_layer_adds_fine_greebles_and_the_quick_one_none
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheDemoCyberpunkLayerAddsFineGreeblesAndTheQuickOneNone(
	t *testing.T) {
	quickTower := towerOf(t, 3, 0, cyberPins())
	quick := counts(drawnTower(t, quickTower, "quick", 0))
	demoTower := towerOf(t, 3, 0, cyberPins())
	demo := counts(drawnTower(t, demoTower, "demo", 0))
	for _, name := range fineGreebleParts {
		if quick[name] != 0 || demo[name] == 0 {
			t.Errorf("%d %q at quick, %d at demo", quick[name], name,
				demo[name])
		}
	}
	if demo["bolt head"] != 4*demo["bolted box"] {
		t.Errorf("%d bolt heads on %d bolted boxes", demo["bolt head"],
			demo["bolted box"])
	}
}

// TestATowerWithoutTheCyberpunkLayerHasNoFineGreebles
//
//	tests: NewTower, Tower.Design
//	behaviour: a plain curtain tower at the demo level has none of the fine greebles
//	ft:id=manufacture.towercyberfine.a_tower_without_the_cyberpunk_layer_has_no_fine_greebles
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestATowerWithoutTheCyberpunkLayerHasNoFineGreebles(t *testing.T) {
	demoTower := towerOf(t, 3, 0, plainPins(skinCurtain))
	demo := counts(drawnTower(t, demoTower,
		"demo", 0))
	for _, name := range fineGreebleParts {
		if demo[name] != 0 {
			t.Errorf("%d %q on a tower with no cyberpunk layer", demo[name],
				name)
		}
	}
}

// TestFineGreeblesAreSteelSoTheWorldRustsThem
//
//	tests: NewTower, Tower.Design
//	behaviour: air conditioners, ducts and bolted boxes are all of a steel material
//	ft:id=manufacture.towercyberfine.fine_greebles_are_steel_so_the_world_rusts_them
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestFineGreeblesAreSteelSoTheWorldRustsThem(t *testing.T) {
	demoTower := towerOf(t, 3, 0, cyberPins())
	drawn := drawnTower(t, demoTower, "demo", 0)
	for _, name := range []string{"air conditioner", "duct", "bolted box"} {
		for _, one := range named(drawn, name) {
			if !strings.Contains(one.Material.Name, "steel") {
				t.Errorf("a %s is %q", name, one.Material.Name)
			}
		}
	}
}

// TestEveryFineGreebleStaysOnItsFace
//
//	tests: NewTower, Tower.Design
//	behaviour: no fine greeble goes below the ground or above the top of the quick tower
//	ft:id=manufacture.towercyberfine.every_fine_greeble_stays_on_its_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestEveryFineGreebleStaysOnItsFace(t *testing.T) {
	quickTower := towerOf(t, 3, 0, cyberPins())
	_, outer := boundsOf(drawnTower(t, quickTower,
		"quick", 0))
	demoTower := towerOf(t, 3, 0, cyberPins())
	drawn := drawnTower(t, demoTower, "demo", 0)
	for _, name := range fineGreebleParts {
		for _, one := range named(drawn, name) {
			low, high := boundsOf([]Rendered{one})
			if low.Y < -tolerance || high.Y > outer.Y+tolerance {
				t.Errorf("a %s runs from %v to %v, off its face", name,
					low.Y, high.Y)
			}
		}
	}
}
