// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/larder"
	"github.com/slayer-engine/scrith/maths"
)

// shelfOf is a file with one row of jars on nothing.
func shelfOf(t *testing.T, row string) (vehicleProfile, error) {
	t.Helper()
	spec, err := readVehicleSpec("shelf.yaml", []byte(
		"version: 1\nname: shelf\nparts:\n  - {name: jars, shape: vessel, "+
			"vessel: {form: jar, holds: cherries, sides: 24}, "+row+"}\n"))
	if err != nil {
		t.Fatal(err)
	}
	return spec.compile()
}

// TestRowsRepeatARepeat
//
//	tests: vehiclePartSpec.strides,vehiclePartSpec.copies
//	behaviour: three along and two up are six, each in its own place, the
//	repeat's step first
//	ft:id=manufacture.vehicle_larder.rows_repeat_a_repeat
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestRowsRepeatARepeat(t *testing.T) {
	made, err := shelfOf(t, "repeat: 3, step: [0.1,0,0], "+
		"rows: [{count: 2, step: [0,0.2,0]}]")
	if err != nil {
		t.Fatal(err)
	}
	if len(made.parts) != 6 {
		t.Fatalf("%d jars, not six", len(made.parts))
	}
	for i, want := range []maths.Vec{{}, {X: .1}, {X: .2}, {Y: .2},
		{X: .1, Y: .2}, {X: .2, Y: .2}} {
		if at := made.parts[i].frame.Origin; !at.Near(want, 1e-9) {
			t.Errorf("jar %d is at %v, not %v", i, at, want)
		}
	}
}

// TestAStowedRowIsNotAllAlike
//
//	tests: vehicleStowed.put
//	behaviour: jars stowed are turned, pushed back and filled each its own
//	way, within what the row says, and the one that is gone is not there
//	ft:id=manufacture.vehicle_larder.a_stowed_row_is_not_all_alike
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAStowedRowIsNotAllAlike(t *testing.T) {
	const turn, back = 20, .03
	made, err := shelfOf(t, "repeat: 6, step: [0.1,0,0], turn-deg: [0,90,0], "+
		"stowed: {turn-deg: 20, back: 0.03, full: [0.86,0.4], gone: [2]}")
	if err != nil {
		t.Fatal(err)
	}
	if len(made.parts) != 5 {
		t.Fatalf("%d jars, not five", len(made.parts))
	}
	ways, fulls := map[float64]bool{}, map[float64]bool{}
	for _, part := range made.parts {
		front := part.frame.Orientation.Out(maths.V(0, 0, 1))
		off := math.Atan2(-front.Z, front.X) / maths.Degree
		if math.Abs(off) > turn {
			t.Errorf("a jar is turned %.1f degrees", off)
		}
		// its back is along minus x here
		step := math.Remainder(part.frame.Origin.X, .1)
		if step > 1e-9 || step < -back-1e-9 {
			t.Errorf("a jar is %.3f in front", step)
		}
		ways[off], fulls[part.spec.Vessel.Full] = true, true
	}
	if len(ways) != 5 || len(fulls) != 2 {
		t.Errorf("%d ways to face and %d fillings", len(ways), len(fulls))
	}
}

// TestARowThatIsNotStowedIsAllAlike
//
//	tests: vehicleProfile.add
//	behaviour: without stowed every jar faces one way, and stowed on a thing
//	that does not repeat, or is a box, is refused
//	anti-test of: TestAStowedRowIsNotAllAlike
//	ft:id=manufacture.vehicle_larder.a_row_not_stowed_is_all_alike
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestARowThatIsNotStowedIsAllAlike(t *testing.T) {
	made, err := shelfOf(t, "repeat: 4, step: [0.1,0,0]")
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range made.parts {
		way := part.frame.Orientation.Out(maths.V(0, 0, 1))
		if !way.Near(maths.V(0, 0, 1), 1e-12) {
			t.Errorf("a jar faces %v", way)
		}
	}
	if _, err := shelfOf(t, "stowed: {turn-deg: 5}"); err == nil {
		t.Error("one jar was stowed as a row")
	}
}

// TestRowsShareWhatIsAlike
//
//	tests: larderStore, larder.Ware.Alike
//	behaviour: two rows of one jar, with other labels and cloths, share all of
//	their glass, fruit and paper, and two rows of one tin all of its skins;
//	another tin and another fruit share nothing with them
//	ft:id=manufacture.vehicle_larder.rows_share_what_is_alike
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=what differs is checked to be apart, here
//	added: 2026-12-23
func TestRowsShareWhatIsAlike(t *testing.T) {
	const paper = "from: 0.020, to: 0.060, wide-deg: 91}"
	jar := func(name, holds, words, red string) string {
		return "  - {name: " + name + ", shape: vessel, repeat: 2, step: " +
			"[0.1,0,0], stowed: {turn-deg: 9}, vessel: {form: jar, holds: " +
			holds + ", sides: 24, cap: {colour: [" + red + ",0.1,0.1]}, " +
			"label: {art: hers, picture: cherry, words: [" + words + "], " +
			paper + "}}\n"
	}
	tin := func(name, sort string) string {
		return "  - {name: " + name + ", shape: ware, repeat: 2, step: " +
			"[0.1,0,0], ware: {form: " + sort + "-tin, top: {art: " + sort +
			"-lid}, side: {art: " + sort + "-side}}}\n"
	}
	spec, err := readVehicleSpec("rows.yaml", []byte("version: 1\nname: rows"+
		"\nparts:\n"+jar("one", "cherries", "kersen, june", "0.5")+
		jar("two", "cherries", "cherries, may", "0.2")+
		jar("other", "damsons", "damsons, may", "0.2")+
		tin("tins", "sardine")+tin("more", "sardine")+tin("trout", "trout")))
	if err != nil {
		t.Fatal(err)
	}
	row, err := spec.compile()
	if err != nil {
		t.Fatal(err)
	}
	made, err := row.madeAt(Sow(1), "quick")
	if err != nil {
		t.Fatal(err)
	}
	skins := map[string]map[any]bool{}
	for _, one := range made.native {
		name := one.Material.Name
		if strings.HasPrefix(name, "label") {
			name = strings.SplitN(name, "/", 2)[0]
		}
		if skins[name] == nil {
			skins[name] = map[any]bool{}
		}
		skins[name][one.Shape] = true
	}
	for name, most := range map[string]int{"clear bottle glass": 1,
		"gingham": 2, "cherries": 1, "cherries ball 0": 2, "label hers": 1,
		"damsons ball 0": 2, "tinplate": 2, "label sardine-lid": 1} {
		if got := len(skins[name]); got != most {
			t.Errorf("%s is %d skins, not %d", name, got, most)
		}
	}
	for shape := range skins["damsons ball 0"] {
		if skins["cherries ball 0"][shape] {
			t.Error("a damson is a cherry")
		}
	}
}

// TestJarsAlikeAreMadeOnce
//
//	tests: vehiclePartSpec.vessel, blownVessel.turned
//	behaviour: six jars of two sorts are two jars' skins, shared, and no two
//	of them have the same side of it to the front
//	ft:id=manufacture.vehicle_larder.jars_alike_are_made_once
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=the two sorts are checked to differ, here
//	added: 2026-12-23
func TestJarsAlikeAreMadeOnce(t *testing.T) {
	row, err := shelfOf(t, "repeat: 6, step: [0.1,0,0], "+
		"stowed: {turn-deg: 9, sorts: 2}")
	if err != nil {
		t.Fatal(err)
	}
	made, err := row.madeAt(Sow(1), "quick")
	if err != nil {
		t.Fatal(err)
	}
	skins, jars, ways := map[any]bool{}, 0, map[int]bool{}
	for _, one := range made.native {
		if strings.HasPrefix(one.Material.Name, "cherries ball") {
			skins[one.Shape], jars = true, jars+1
			front := one.At(0).Orientation.Out(maths.V(0, 0, 1))
			ways[int(math.Atan2(front.X, front.Z)/maths.Degree)] = true
		}
	}
	if jars != 6 || len(skins) != 2 || len(ways) != jars {
		t.Errorf("%d jars of cherries are %d skins, %d ways round", jars,
			len(skins), len(ways))
	}
}

// TestABottleLiesInItsCradle
//
//	tests: vehiclePartSpec.cradled, vesselForm.chocks
//	behaviour: for every bottle, the glass at each chock is the size the
//	chock is cut to, and all of it is inside the box it gives
//	ft:id=manufacture.vehicle_larder.a_bottle_lies_in_its_cradle
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABottleLiesInItsCradle(t *testing.T) {
	for _, name := range []string{"claret", "burgundy", "champagne",
		"half-litre"} {
		spec := testVessel(name, "red-wine")
		spec.Shape, spec.Cradle = "cradle", &larder.Cradle{Foot: .058}
		spec.Vessel.Lying = true
		box, err := spec.checkStowage()
		if err != nil {
			t.Fatal(err)
		}
		form, _, _, err := spec.Vessel.read()
		if err != nil {
			t.Fatal(err)
		}
		for _, one := range form.chocks() {
			if got := form.out(one.Along); math.Abs(got-one.Radius) > 1e-9 {
				t.Errorf("%s: %.4f in a chock of %.4f", name, got, one.Radius)
			}
		}
		b := &showcaseBuild{}
		if err := spec.stowage(b); err != nil {
			t.Fatal(err)
		}
		for _, one := range b.object.native {
			skin := transformed(one.Shape.Bounds(), one.Motion.At(0))
			if skin.Min.Y < box.Min.Y-1e-6 || skin.Max.Z > box.Max.Z ||
				skin.Min.Z < -.001 {
				t.Errorf("%s: %s runs %v, out of %v", name,
					one.Material.Name, skin, box)
			}
		}
	}
}

// TestAStandingBottleHasNoCradle
//
//	tests: vehiclePartSpec.checkStowage
//	behaviour: a bottle that is not lying, a foot inside it, and a shape with
//	no block of its own are refused, and the error says what is wanted
//	anti-test of: TestABottleLiesInItsCradle
//	ft:id=manufacture.vehicle_larder.a_standing_bottle_has_no_cradle
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAStandingBottleHasNoCradle(t *testing.T) {
	spec := testVessel("claret", "red-wine")
	spec.Shape, spec.Cradle = "cradle", &larder.Cradle{Foot: .058}
	low := spec
	laid := *spec.Vessel
	laid.Lying = true
	low.Vessel, low.Cradle = &laid, &larder.Cradle{Foot: .02}
	for says, one := range map[string]vehiclePartSpec{"lying: true": spec,
		"under the bottle": low, "wants its own rope": {Shape: "rope"}} {
		_, err := one.checkStowage()
		if err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%v, which does not say %q", err, says)
		}
	}
}

// TestEveryJarInTheHoldHasALabel
//
//	tests: builtinSpec, vehicleSpec.compile
//	behaviour: the larder, the cellar and the shelf of samples compile, and
//	every jar and corked bottle in them has a label
//	ft:id=manufacture.vehicle_larder.every_jar_in_the_hold_has_a_label
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=a label with nothing on it is refused in larder's tests
//	added: 2026-12-23
func TestEveryJarInTheHoldHasALabel(t *testing.T) {
	for _, name := range []string{"architeuthis-hold-stores",
		"architeuthis-preserves", "architeuthis-hold-wine-cradled"} {
		spec, err := builtinSpec(name)
		if err != nil {
			t.Fatal(err)
		}
		row, err := spec.compile()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		jars := 0
		for _, part := range row.parts {
			vessel := part.spec.Vessel
			if vessel == nil || vessel.Form == "swing-top" {
				continue
			}
			jars++
			if vessel.Label == nil {
				t.Errorf("%s: %s has no label", name, part.spec.Name)
			}
		}
		t.Logf("%s: %d parts, %d of them glass with a label", name,
			len(row.parts), jars)
	}
}
