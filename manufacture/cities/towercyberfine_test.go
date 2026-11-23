package cities

import (
	"slices"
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

func TestTheDemoCyberpunkLayerAddsFineGreeblesAndTheQuickOneNone(
	t *testing.T) {
	quick := counts(drawnTower(t, towerOf(t, 3, 0, cyberPins()), "quick", 0))
	demo := counts(drawnTower(t, towerOf(t, 3, 0, cyberPins()), "demo", 0))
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

func TestATowerWithoutTheCyberpunkLayerHasNoFineGreebles(t *testing.T) {
	demo := counts(drawnTower(t, towerOf(t, 3, 0, plainPins(skinCurtain)),
		"demo", 0))
	for _, name := range fineGreebleParts {
		if demo[name] != 0 {
			t.Errorf("%d %q on a tower with no cyberpunk layer", demo[name],
				name)
		}
	}
}

func TestFineGreeblesAreSteelSoTheWorldRustsThem(t *testing.T) {
	drawn := drawnTower(t, towerOf(t, 3, 0, cyberPins()), "demo", 0)
	for _, name := range []string{"air conditioner", "duct", "bolted box"} {
		for _, one := range named(drawn, name) {
			if !strings.Contains(one.Material.Name, "steel") {
				t.Errorf("a %s is %q", name, one.Material.Name)
			}
		}
	}
}

func TestEveryFineGreebleStaysOnItsFace(t *testing.T) {
	drawn := drawnTower(t, towerOf(t, 3, 0, cyberPins()), "demo", 0)
	// The demo level is a tower of its own height, a ground floor deeper and
	// a storey taller than the quick level's: the faces are the demo
	// tower's, as the parts that are not these greebles reach.
	var body []Rendered
	for _, one := range drawn {
		if !slices.Contains(fineGreebleParts, one.Mesh.Name) {
			body = append(body, one)
		}
	}
	floor, outer := boundsOf(body)
	for _, name := range fineGreebleParts {
		for _, one := range named(drawn, name) {
			low, high := boundsOf([]Rendered{one})
			if low.Y < floor.Y-tolerance || high.Y > outer.Y+tolerance {
				t.Errorf("a %s runs from %v to %v, off its face", name,
					low.Y, high.Y)
			}
		}
	}
}
