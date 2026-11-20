package manufacture

import (
	"errors"
	"math"
	"testing"

	"github.com/janearc/celestial/measure"
	"github.com/janearc/slayer/maths"
)

// signNames are the three kinds that are one sign.
var signNames = []string{"sign-roof", "sign-screen", "sign-blade"}

// signedSeeds is how many seeds the tower sign tests look at.
const signedSeeds = 8

func TestEachSignKindIsMadeAtEveryDetailAndLightsItsSurroundings(t *testing.T) {
	for _, name := range signNames {
		row, err := kindNamed(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, detail := range Complexities() {
			made, err := MakeWithComplexity(row, sow(2), detail)
			if err != nil {
				t.Errorf("%s at %s: %v", name, detail, err)
				continue
			}
			if len(made.slots()) == 0 || len(made.lights) == 0 {
				t.Errorf("%s at %s has %d materials and %d lights", name,
					detail, len(made.slots()), len(made.lights))
			}
		}
	}
}

func TestTheLightsOfASignHaveTheColourOfItsGlassAndNoHeat(t *testing.T) {
	for _, name := range signNames {
		made := mustMake(t, name, 5)
		for _, one := range made.lights {
			colour, luminance, tinted := one.made.Tint()
			if !tinted || !(luminance > 0) || colour == (maths.Light{}) {
				t.Errorf("%s: a light of %v, %v, %v", name, colour,
					luminance, tinted)
			}
			if _, _, relative := one.made.Relative(); relative {
				t.Errorf("%s: a tinted light claims a black body's heat",
					name)
			}
			first, last := one.made.bands().Span()
			if last < first || math.IsNaN(one.made.strength()) {
				t.Errorf("%s: a light with no spectrum", name)
			}
		}
	}
}

func TestAHeatLampIsStillABlackBodyAndATintedOneIsNot(t *testing.T) {
	warm, err := newRelativeLight(measure.Kelvin(2700), 10)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, tinted := warm.Tint(); tinted {
		t.Error("a light of a heat is tinted")
	}
	if _, _, relative := warm.Relative(); !relative {
		t.Error("a light of a heat is not in the kit's relative light")
	}
	if _, err := newTintedLight(maths.Light{}, 10); err == nil {
		t.Error("a tinted light of no colour was made")
	}
	if _, err := newTintedLight(maths.RGB(1, 0, 0), 0); err == nil {
		t.Error("a tinted light of no luminance was made")
	}
}

func TestASignNeedsASownSeed(t *testing.T) {
	for _, row := range signRows() {
		if _, err := row.made(seed{}); !errors.Is(err, errGood) {
			t.Errorf("an unsown seed made a sign: %v", err)
		}
	}
}

// towerLights is how many lights a tower of a seed has, with its recipe's
// signs pinned on, off, or left alone.
func towerLights(t *testing.T, number uint64, signs *bool) int {
	t.Helper()
	row, err := Tower(TowerSpec{Irregularity: 0.3, Signs: signs})
	if err != nil {
		t.Fatal(err)
	}
	made, err := makeOf(row, sow(number))
	if err != nil {
		t.Fatalf("tower from seed %d: %v", number, err)
	}
	return len(made.lights)
}

func TestATowerCarriesSignsOnlyWhenItsRecipePinsThemOn(t *testing.T) {
	yes, no := true, false
	var added int
	for number := range uint64(signedSeeds) {
		plain := towerLights(t, number, nil)
		if off := towerLights(t, number, &no); off != plain {
			t.Errorf("seed %d: signs pinned off change %d lights to %d",
				number, plain, off)
		}
		added += towerLights(t, number, &yes) - plain
	}
	if added <= 0 {
		t.Errorf("signs pinned on added %d lights in %d towers", added,
			signedSeeds)
	}
}
