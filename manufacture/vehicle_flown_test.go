// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// smallKite is a symmetric spinnaker for a mast twelve metres high.
func smallKite() vehicleSail {
	return vehicleSail{Tack: [3]float64{3, 1.9, -1.9},
		Clew: [3]float64{-1.3, 1.9, -3.7}, Head: [3]float64{0, 9.5, -.25},
		Lee: "ahead", Cut: "cross", Panel: .6, Patch: .7,
		Cloth: [3]float64{.8, .8, .7},
		Flown: &vehicleFlown{Sort: "symmetric", Area: 42}}
}

// sprung is an asymmetric one, tacked to a sprit and blown to starboard.
func sprung() vehicleSail {
	sail := smallKite()
	sail.Tack, sail.Clew = [3]float64{0, .9, -4.6}, [3]float64{2.4, 1.9, 1.8}
	sail.Head, sail.Lee = [3]float64{0, 11.5, .1}, "starboard"
	sail.Cut = "radial"
	sail.Flown = &vehicleFlown{Sort: "asymmetric", Area: 66,
		Crown: &[3]float64{.02, .02, .02}}
	return sail
}

// filled is a spinnaker that must be good, flying.
func filled(t *testing.T, sail vehicleSail) flownShape {
	t.Helper()
	made, err := sail.flies()
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// TestASpinnakerIsHeldAtItsCornersAndHoldsItsCloth
//
//	tests: vehicleSail.flies, flownShape.at
//	behaviour: both sorts pass within 1 cm of their tack, clew and head, and
//	have the area they were given to one part in two hundred
//	ft:id=manufacture.vehicle_flown.a_spinnaker_holds_its_cloth
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASpinnakerIsHeldAtItsCornersAndHoldsItsCloth(t *testing.T) {
	for _, sail := range []vehicleSail{smallKite(), sprung()} {
		made := filled(t, sail)
		for _, one := range []struct {
			s, v float64
			want [3]float64
		}{{0, 0, sail.Tack}, {1, 0, sail.Clew}, {.5, 1, sail.Head}} {
			if off := made.at(one.s, one.v).Sub(vehicleVec(one.want)).Len(); off >
				.01 {
				t.Errorf("%s: the corner at %g, %g is %.4f m off",
					sail.Flown.Sort, one.s, one.v, off)
			}
		}
		if share := made.area() / sail.Flown.Area; math.Abs(share-1) > .005 {
			t.Errorf("%s: it holds %.4f of its cloth", sail.Flown.Sort, share)
		}
	}
}

// TestASpinnakerIsFullAndHasShoulders
//
//	tests: flownShape.level, flownShape.place
//	behaviour: a quarter of the way down it is over half its widest, it is
//	widest between the shoulders and the foot, and at every level its middle
//	is blown to leeward of its edges; an asymmetric one is deepest on the
//	luff's side
//	ft:id=manufacture.vehicle_flown.it_is_full_and_has_shoulders
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASpinnakerIsFullAndHasShoulders(t *testing.T) {
	made := filled(t, smallKite())
	wide, up := made.widest()
	if half := made.level(.25).half; half < wide.half/2 {
		t.Errorf("a quarter down it is %.2f of its widest", half/wide.half)
	}
	if up < .2 || up > .75 {
		t.Errorf("it is widest %.2f of the way up", up)
	}
	for v := .1; v < .95; v += .1 {
		luff, leech := made.at(0, v), made.at(1, v)
		line := luff.Add(leech.Sub(luff).Scale(.5))
		if out := made.at(.5, v).Sub(line).Dot(made.lee); out <= 0 {
			t.Errorf("at %.1f up its middle is %.2f m to windward", v, -out)
		}
	}
	other := filled(t, sprung())
	level := other.level(.5)
	fore := other.place(level, .5, -.3).Sub(level.middle).Dot(level.way)
	aft := other.place(level, .5, .3).Sub(level.middle).Dot(level.way)
	if -fore <= aft {
		t.Errorf("an asymmetric one is not deepest at its luff: %g, %g", fore,
			aft)
	}
}

// clothOf is the area of the cloth of a part that is laid once, without
// what is sewn over it, and of one side alone.
func clothOf(b *showcaseBuild) float64 {
	area := 0.0
	for _, one := range b.object.native {
		if strings.HasPrefix(one.Material.Name, "doubled") {
			continue
		}
		skin := one.Shape.(*mesh.Mesh)
		var faces massess.RoundPart
		roundFaces(&faces, skin, maths.Local())
		for _, face := range faces.Faces {
			area += face[1].Sub(face[0]).Cross(face[2].Sub(face[0])).Len() / 4
		}
	}
	return area
}

// TestASpinnakerIsSewnWhole
//
//	tests: vehiclePartSpec.flown, flownShape.sewn
//	behaviour: cross cut and radial, with neither gap nor overlap, the
//	cloths come to the area given to two parts in a hundred, less the strip
//	the holes are in, and all of it is inside the box
//	ft:id=manufacture.vehicle_flown.a_spinnaker_is_sewn_whole
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASpinnakerIsSewnWhole(t *testing.T) {
	holed := smallKite()
	flown := *holed.Flown
	flown.Holes = &flownHoles{Count: 6, Across: .2}
	holed.Flown = &flown
	for _, one := range []struct {
		name string
		sail vehicleSail
	}{{"cross", smallKite()}, {"radial", sprung()}, {"holes", holed}} {
		spec := vehiclePartSpec{Name: "kite", Shape: "sail", Sail: &one.sail}
		box, err := spec.checkSail()
		if err != nil {
			t.Fatal(err)
		}
		b := &showcaseBuild{}
		if err := spec.sail(b); err != nil {
			t.Fatal(err)
		}
		want := one.sail.Flown.Area
		if one.name == "holes" {
			made := filled(t, one.sail)
			want -= 2 * made.strip() * made.long()
		}
		if share := clothOf(b) / want; math.Abs(share-1) > .02 {
			t.Errorf("%s: its cloths are %.3f of the area", one.name, share)
		}
		for _, piece := range b.object.native {
			skin := piece.Shape.(*mesh.Mesh).Bounds()
			if enclosing(box, skin) != box {
				t.Errorf("%s: %s is at %v, outside %v", one.name,
					piece.Material.Name, skin, box)
			}
		}
	}
}

// sewnKite is the pieces of a spinnaker that must be good.
func sewnKite(t *testing.T, sail vehicleSail) *showcaseBuild {
	t.Helper()
	b := &showcaseBuild{}
	if err := (vehiclePartSpec{Shape: "sail", Sail: &sail}).sail(b); err != nil {
		t.Fatal(err)
	}
	return b
}

// TestASeamIsOfTheClothsItJoins
//
//	tests: flownPiles.sewnOver, flownShape.crownEnds
//	behaviour: on a red spinnaker with a black crown, cross cut, with holes
//	and radial, no red seam, tape or patch is over the crown's lower edge by
//	more than a lap, and no black one is under it
//	ft:id=manufacture.vehicle_flown.a_seam_is_of_the_cloths_it_joins
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASeamIsOfTheClothsItJoins(t *testing.T) {
	cross := smallKite()
	cross.Flown.Crown = &[3]float64{.02, .02, .02}
	holed := smallKite()
	holed.Flown.Crown = cross.Flown.Crown
	holed.Flown.Holes = &flownHoles{Count: 6, Across: .2}
	for name, sail := range map[string]vehicleSail{"cross": cross,
		"holes": holed, "radial": sprung()} {
		sail.Cloth = [3]float64{.6, .02, .02}
		high, low := math.Inf(-1), math.Inf(1) // of the cloths
		redHigh, blackLow := math.Inf(-1), math.Inf(1)
		for _, piece := range sewnKite(t, sail).object.native {
			box := piece.Shape.(*mesh.Mesh).Bounds()
			red := piece.Material.Colour.R > .1
			switch doubled := strings.HasPrefix(piece.Material.Name,
				"doubled"); {
			case doubled && red:
				redHigh = max(redHigh, box.Max.Y)
			case doubled:
				blackLow = min(blackLow, box.Min.Y)
			case red:
				high = max(high, box.Max.Y)
			default:
				low = min(low, box.Min.Y)
			}
		}
		if redHigh > high+flownSeam || blackLow < low-flownSeam {
			t.Errorf("%s: red cloth to %.2f with seams to %.2f, black from "+
				"%.2f with seams from %.2f", name, high, redHigh, low, blackLow)
		}
	}
}

// TestASpinnakerIsNearlyMatt
//
//	tests: vehiclePartSpec.flown, vehicleSail.sailLook
//	behaviour: none of its cloth has over half the gloss of cotton, and a
//	moulded sail keeps the gloss it had
//	ft:id=manufacture.vehicle_flown.a_spinnaker_is_nearly_matt
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASpinnakerIsNearlyMatt(t *testing.T) {
	for _, piece := range sewnKite(t, sprung()).object.native {
		if gloss := piece.Material.Gloss; gloss > .06 {
			t.Errorf("%s has a gloss of %g", piece.Material.Name, gloss)
		}
	}
	moulded := smallMain()
	moulded.Cut = "moulded"
	if gloss := sewnKite(t, moulded).object.native[0].Material.Gloss; gloss !=
		.2 {
		t.Errorf("a moulded sail has a gloss of %g", gloss)
	}
}

// TestASpinnakerThatCannotFlyIsRefused
//
//	tests: vehicleSail.flies
//	behaviour: an area its corners cannot hold is refused with the areas
//	they can, and so are an unknown sort, a mitre, slides, a crowd of holes
//	and a sail edge on to its lee side
//	anti-test of: TestASpinnakerIsHeldAtItsCornersAndHoldsItsCloth
//	ft:id=manufacture.vehicle_flown.one_that_cannot_fly_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASpinnakerThatCannotFlyIsRefused(t *testing.T) {
	for want, spoil := range map[string]func(*vehicleSail){
		"holds from":           func(sail *vehicleSail) { sail.Flown.Area = 900 },
		"symmetric or":         func(sail *vehicleSail) { sail.Flown.Sort = "kite" },
		"cross or radial":      func(sail *vehicleSail) { sail.Cut = "mitre" },
		"set on nothing":       func(sail *vehicleSail) { sail.Slides = .7 },
		"do not go":            func(sail *vehicleSail) { sail.Flown.Holes = &flownHoles{40, .3} },
		"edge on":              func(sail *vehicleSail) { sail.Lee = "" },
		"full is a share":      func(sail *vehicleSail) { sail.Flown.Full = .9 },
		"needs its area":       func(sail *vehicleSail) { sail.Flown.Area = 0 },
		"for a cross-cut spin": func(sail *vehicleSail) { sail.Cut, sail.Flown.Holes = "radial", &flownHoles{4, .2} },
	} {
		sail := smallKite()
		spoil(&sail)
		if _, err := sail.flies(); err == nil ||
			!strings.Contains(err.Error(), want) {
			t.Errorf("want a refusal saying %q, got %v", want, err)
		}
	}
}

// TestTheSpinnakerGuidesExampleFliesClear
//
//	tests: assess.SpinnakerExample, assess.SailCriterion, sailNotes
//	behaviour: what the guide teaches builds, nothing in it is buried,
//	floating, flat or gone through, and its table says what was chosen
//	ft:id=manufacture.vehicle_flown.the_guides_example_flies_clear
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheSpinnakerGuidesExampleFliesClear(t *testing.T) {
	row, err := ReadVehicleProfile("example.yaml",
		[]byte(massess.SpinnakerExample))
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range found(t, row, massess.CodePartBuried,
		massess.CodePartFloating, massess.CodeSailThrough,
		massess.CodeSailFull) {
		t.Error(one.Message)
	}
	table, err := VehicleStations(row)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(table.String(), "42 square metres. it chose: luff") {
		t.Errorf("the table does not say what was chosen:\n%s", table)
	}
}

// TestAStayThroughASailIsTold
//
//	tests: assess.SailCriterion, ReadVehicleProfile
//	behaviour: a thin forestay moved ahead goes through the spinnaker and is
//	named with it, and a sail given too little depth is told how much
//	anti-test of: TestTheSpinnakerGuidesExampleFliesClear
//	ft:id=manufacture.vehicle_flown.a_stay_through_a_sail_is_told
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAStayThroughASailIsTold(t *testing.T) {
	spoilt := strings.NewReplacer("[0,0.1,-3.4]", "[0,0.1,-6.4]",
		"area: 42", "area: 42, full: 0.15").Replace(massess.SpinnakerExample)
	row, err := ReadVehicleProfile("example.yaml", []byte(spoilt))
	if err != nil {
		t.Fatal(err)
	}
	through := found(t, row, massess.CodeSailThrough)
	if len(through) != 1 ||
		!strings.Contains(through[0].Message, "forestay goes through spinnaker") {
		t.Errorf("a stay through a sail: %v", through)
	}
	flat := found(t, row, massess.CodeSailFull)
	if len(flat) != 1 || !strings.Contains(flat[0].Hint, "full: 0.30") {
		t.Errorf("a flat spinnaker: %v", flat)
	}
}
