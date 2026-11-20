package manufacture

import (
	"math"
	"testing"
)

// retailTower is a plain rectangular tower of a recipe with retail as given:
// nil for unpinned.
func retailTower(t *testing.T, retail *bool, shafts int) good {
	t.Helper()
	off := false
	row, err := Tower(TowerSpec{Plan: "rectangle", Skin: "concrete",
		Storeys: 8, Width: 36, Shafts: shafts, Taper: &off, Twist: &off,
		Setbacks: &off, Spire: &off, Retail: retail})
	if err != nil {
		t.Fatal(err)
	}
	made, err := MakeWithComplexity(row, Sow(21), "quick")
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// A tower with retail pinned on has shops at its foot: more lamps, and a
// reach past the plain tower by about the podium on some side.
func TestTowerWithRetailHasShops(t *testing.T) {
	on := true
	plain, shops := retailTower(t, nil, 0), retailTower(t, &on, 0)
	if len(shops.lights) <= len(plain.lights) {
		t.Errorf("%d lamps with retail, %d without", len(shops.lights),
			len(plain.lights))
	}
	before, after := plain.Bounds(), shops.Bounds()
	grown := after.Max.X - before.Max.X
	for _, more := range []float64{before.Min.X - after.Min.X,
		after.Max.Z - before.Max.Z, before.Min.Z - after.Min.Z} {
		grown = math.Max(grown, more)
	}
	if grown < retailBookRead.Grounds.Podium-retailEdgeSlack {
		t.Errorf("the shops reach %g m past the tower, want %g", grown,
			retailBookRead.Grounds.Podium)
	}
}

// Retail is off unless pinned on: a tower pinned off, or not pinned, is the
// same tower, faces and lamps.
func TestTowerRetailIsOffByDefault(t *testing.T) {
	off := false
	plain, pinned := retailTower(t, nil, 0), retailTower(t, &off, 0)
	if plain.faces() != pinned.faces() || len(plain.lights) != len(pinned.lights) {
		t.Error("a tower pinned off is not the tower that is not pinned")
	}
}

// A tower that stands on a base has no shops, as its foot is not the
// ground: pinning retail on changes nothing.
func TestTowerOnABaseTakesNoShops(t *testing.T) {
	on := true
	plain, pinned := retailTower(t, nil, 2), retailTower(t, &on, 2)
	if plain.faces() != pinned.faces() || len(plain.lights) != len(pinned.lights) {
		t.Error("a tower on a base was given shops")
	}
}

// The shops of a tower are the same for a seed.
func TestTowerRetailIsTheSameForASeed(t *testing.T) {
	on := true
	first, second := retailTower(t, &on, 0), retailTower(t, &on, 0)
	if first.faces() != second.faces() || len(first.lights) != len(second.lights) {
		t.Error("one seed made two different towers with shops")
	}
}

// A stretch of wall too short for a unit has no shops, and no error.
func TestRetailStripWantsRoom(t *testing.T) {
	_, found, err := retailStrip(Sow(1), 1, 1)
	if err != nil || found {
		t.Errorf("a strip of 1 m: found %v, error %v", found, err)
	}
	_, found, err = retailStrip(Sow(1), 1, 30)
	if err != nil || !found {
		t.Errorf("a strip of 30 m: found %v, error %v", found, err)
	}
}
