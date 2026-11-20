package manufacture

import (
	"errors"
	"strings"
	"testing"
)

// retailSeeds is how many seeds the frontage is checked over.
const retailSeeds = 60

// retailEdgeSlack is how far a placed corner may stand past a frontage's
// ends, in metres, over the bleed a unit's shell carries.
const retailEdgeSlack = 1e-9

// retailUnitWidth is the width of a named unit, in metres.
func retailUnitWidth(name string) float64 {
	wide, _ := retailBookRead.Units[name].size()
	return wide
}

// retailBroken is the data with one thing changed by change, read again.
func retailBroken(t *testing.T, change func(*retailBook)) error {
	t.Helper()
	book, err := readRetailBook(retailUnitsData)
	if err != nil {
		t.Fatal("the shipped data is not whole:", err)
	}
	change(&book)
	return book.check()
}

// The data read as shipped is whole, and has the units the brief asks
// for.
func TestRetailDataIsWhole(t *testing.T) {
	if retailBookError != nil {
		t.Fatal(retailBookError)
	}
	for _, name := range []string{"ramen", "dive", "shuttered", "vending",
		"konbini"} {
		if _, known := retailBookRead.Units[name]; !known {
			t.Errorf("no unit %q in the data", name)
		}
	}
}

// The kinds are in the table under their names.
func TestFrontageKindsAreRegistered(t *testing.T) {
	for _, name := range []string{"frontage", "frontage-ramen",
		"frontage-dive"} {
		if _, err := KindNamed(name); err != nil {
			t.Errorf("kind %s: %v", name, err)
		}
	}
}

// A run has as many units as the data says, and no two of a kind stand
// side by side, over many seeds.
func TestFrontageNeighboursDiffer(t *testing.T) {
	for number := range uint64(retailSeeds) {
		names, err := FrontageUnits(number)
		if err != nil {
			t.Fatal(err)
		}
		if len(names) != retailBookRead.Run.Units {
			t.Errorf("seed %d: %d units, want %d", number, len(names),
				retailBookRead.Run.Units)
		}
		for index := 1; index < len(names); index++ {
			if names[index] == names[index-1] {
				t.Errorf("seed %d: two %s side by side", number, names[index])
			}
		}
	}
}

// The same seed draws the same run, and the same faces.
func TestFrontageIsTheSameForASeed(t *testing.T) {
	first, err := frontageRow{}.madeAt(Sow(17), "demo")
	if err != nil {
		t.Fatal(err)
	}
	second, err := frontageRow{}.madeAt(Sow(17), "demo")
	if err != nil {
		t.Fatal(err)
	}
	if first.faces() != second.faces() || len(first.lights) != len(second.lights) {
		t.Error("one seed made two different frontages")
	}
}

// More detail is more faces: a lit opening, then its counter and door,
// then its stools and bowls.
func TestFrontageDetailGrows(t *testing.T) {
	rows := map[string]frontageRow{"frontage-ramen": {only: "ramen"},
		"frontage-dive": {only: "dive"}, "frontage": {}}
	for name, row := range rows {
		hull, errHull := row.madeAt(Sow(17), "hull")
		quick, errQuick := row.madeAt(Sow(17), "quick")
		demo, errDemo := row.madeAt(Sow(17), "demo")
		if err := errors.Join(errHull, errQuick, errDemo); err != nil {
			t.Fatal(name, err)
		}
		if !(hull.faces() < quick.faces() && quick.faces() < demo.faces()) {
			t.Errorf("%s: faces %d, %d, %d are not growing", name,
				hull.faces(), quick.faces(), demo.faces())
		}
	}
}

// Every unit that has a room throws light, so that the pavement is lit
// by what is inside.
func TestFrontageUnitsAreLit(t *testing.T) {
	for _, name := range retailBookRead.unitNames() {
		made, err := frontageRow{only: name}.madeAt(Sow(5), "demo")
		if err != nil {
			t.Fatal(name, err)
		}
		if len(made.lights) < 1 {
			t.Errorf("unit %s has no light", name)
		}
	}
}

// Nothing a unit draws, stickers and props included, stands past its own
// width: a prop never leans into its neighbour.
func TestFrontageUnitsStayInTheirBays(t *testing.T) {
	for _, name := range retailBookRead.unitNames() {
		wide := retailUnitWidth(name)
		for number := range uint64(retailSeeds) {
			builder, err := frontageRow{only: name}.built(Sow(number), "demo")
			if err != nil {
				t.Fatal(err)
			}
			for material, skin := range builder.skins {
				for _, one := range skin {
					for _, corner := range one {
						if corner.X < -retailBleed-retailEdgeSlack ||
							corner.X > wide+retailBleed+retailEdgeSlack {
							t.Fatalf("unit %s seed %d: %s at x %g, past %g",
								name, number, material, corner.X, wide)
						}
					}
				}
			}
		}
	}
}

// A sign slot lies in the unit it belongs to, and only a unit with a
// sign has one, in order along the front.
func TestFrontageSlotsLieInTheirUnits(t *testing.T) {
	for number := range uint64(retailSeeds) {
		names, err := FrontageUnits(number)
		if err != nil {
			t.Fatal(err)
		}
		slots, err := FrontageSlots(number)
		if err != nil {
			t.Fatal(err)
		}
		left, next := 0.0, 0
		for _, name := range names {
			wide := retailUnitWidth(name)
			if retailBookRead.Units[name].Sign != nil {
				if next >= len(slots) || slots[next].Unit != name {
					t.Fatalf("seed %d: no slot for %s", number, name)
				}
				slot := slots[next]
				start := slot.Place.Origin.X
				if !(slot.Width > 0 && slot.Height > 0 && start >= left &&
					start+slot.Width <= left+wide+retailEdgeSlack) {
					t.Errorf("seed %d: the %s slot is outside its unit",
						number, name)
				}
				next++
			}
			left += wide
		}
		if next != len(slots) {
			t.Errorf("seed %d: %d slots, %d signs", number, len(slots), next)
		}
	}
}

// A level that is not drawn is refused, and so is the clumps level the
// city has and a frontage does not.
func TestFrontageRefusesAnUnknownLevel(t *testing.T) {
	for _, detail := range []string{"clumps", "street", "demo "} {
		if _, err := (frontageRow{}).madeAt(Sow(1), detail); err == nil {
			t.Errorf("level %q was made", detail)
		}
	}
}

// A seed that was not sown makes nothing.
func TestFrontageRefusesAnUnsownSeed(t *testing.T) {
	if _, err := (frontageRow{}).madeAt(seed{}, "quick"); !errors.Is(err,
		errGood) {
		t.Errorf("an unsown seed: %v", err)
	}
}

// A unit type the data does not have is refused, and the refusal says
// which there are.
func TestFrontageRefusesAnUnknownUnit(t *testing.T) {
	_, err := frontageRow{only: "sushi"}.units(Sow(1))
	if err == nil || !strings.Contains(err.Error(), "ramen") {
		t.Errorf("an unknown unit: %v", err)
	}
}

// Data that does not hold together makes no frontage: a look nobody
// made, a part outside its bays, a light with no luminance, one type of
// unit, a run of none.
func TestRetailDataRefusesWhatIsBroken(t *testing.T) {
	breaks := map[string]func(*retailBook){
		"a wall of no look": func(book *retailBook) {
			unit := book.Units["ramen"]
			unit.Wall = "nothing"
			book.Units["ramen"] = unit
		},
		"a part past the bays": func(book *retailBook) {
			unit := book.Units["dive"]
			unit.Parts = append(unit.Parts, retailPart{Material: "wood",
				Box: []float64{0, 0, 0, 9, 1, 1}})
			book.Units["dive"] = unit
		},
		"a light of no luminance": func(book *retailBook) {
			unit := book.Units["konbini"]
			unit.Lights = []retailLight{{At: []float64{1, 1, -1}, Heat: 5000}}
			book.Units["konbini"] = unit
		},
		"one type of unit": func(book *retailBook) {
			book.Units = map[string]retailUnit{"ramen": book.Units["ramen"]}
		},
		"a run of none": func(book *retailBook) { book.Run.Units = 0 },
		"a prop nobody made": func(book *retailBook) {
			unit := book.Units["dive"]
			unit.Props = []retailPropUse{{Prop: "piano", X: []float64{0, 1},
				Z: []float64{1, 2}, Chance: 1}}
			book.Units["dive"] = unit
		},
	}
	for name, change := range breaks {
		if retailBroken(t, change) == nil {
			t.Errorf("data with %s was taken", name)
		}
	}
}

// Unknown words in the data are refused, not ignored.
func TestRetailDataRefusesAnUnknownField(t *testing.T) {
	raw := append([]byte("verandas: 3\n"), retailUnitsData...)
	if _, err := readRetailBook(raw); err == nil {
		t.Error("a field the data does not have was taken")
	}
}
