// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"context"
	"maps"
	"math"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/manufacture/machines/vehicles/watercraft/sailing"
	"gopkg.in/yaml.v3"
)

// boatFile is a file with a sailboat in it, made of one line of flow yaml, and
// any lines after it.
func boatFile(sailboat, more string) string {
	return "version: 1\nname: example\nsailboat: " + sailboat + "\n" + more
}

// boatSpec reads a file of a sailboat that must be read.
func boatSpec(t *testing.T, text string) vehicleSpec {
	t.Helper()
	spec, err := readVehicleSpec("example.yaml", []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return spec
}

// boatPart is a part of a file by its name, and how many have that name.
func boatPart(spec vehicleSpec, name string) (vehiclePartSpec, int) {
	var found vehiclePartSpec
	count := 0
	for _, part := range spec.Parts {
		if part.Name == name {
			found = part
			count++
		}
	}
	return found, count
}

// TestTheShortestFileMakesAWholeYacht
//
//	tests: vehicleSpec.built, boatyard.build
//	behaviour: a class and nothing else is a boat with a hull, a deck, a
//	rudder, a wheel, a mast and sails, which leans, steers and has four poses
//	ft:id=manufacture.vehicle_sailboat.the_shortest_file_makes_a_yacht
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheShortestFileMakesAWholeYacht(t *testing.T) {
	spec := boatSpec(t, massess.SailboatExample)
	for _, name := range []string{"hull", "hull/deck", "hull/rudder",
		"helm/rim", "cockpit/sole", "mast", "boom", "sail/main", "sail/jib",
		"sail/staysail", "rig/backstay", "winch/jib", "sheet/main"} {
		if _, count := boatPart(spec, name); count != 1 {
			t.Errorf("%d parts are called %q", count, name)
		}
	}
	if spec.Root != boatRoot || spec.Class != "j" {
		t.Errorf("root %q, class %q", spec.Root, spec.Class)
	}
	for _, name := range []string{boatRoot, boatRudder, boatWheel, boatBoom} {
		if spec.Mounts[name].Joint == nil {
			t.Errorf("%q does not turn", name)
		}
	}
	want := []string{"bare-poles", "sailing", "spinnaker"}
	if poses := slices.Sorted(maps.Keys(spec.Poses)); !slices.Equal(poses,
		want) || spec.BasePose != boatUpright {
		t.Errorf("poses %v and %q, want %v", poses, spec.BasePose, want)
	}
}

// TestSheIsTheSameHoweverSheStands
//
//	tests: boatyard.standing, changed
//	behaviour: whichever pose a boat stands in by herself, each of her poses
//	asked for by name has the same parts, turned the same way
//	ft:id=manufacture.vehicle_sailboat.she_is_the_same_however_she_stands
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestSheIsTheSameHoweverSheStands(t *testing.T) {
	poses := []string{"bare-poles", "sailing", "spinnaker", "upright"}
	first := map[string]map[string]vehiclePartSpec{}
	leans := map[string]float64{}
	for _, base := range poses {
		spec := boatSpec(t, boatFile("{class: j, pose: "+base+"}", ""))
		for _, pose := range poses {
			asked := pose
			if pose == base {
				asked = "" // the file's own
			}
			made, err := spec.posed(asked, "")
			if err != nil {
				t.Fatalf("%s from %s: %v", pose, base, err)
			}
			parts := map[string]vehiclePartSpec{}
			for _, part := range made.Parts {
				parts[part.Name] = part
			}
			if first[pose] == nil {
				first[pose], leans[pose] = parts, made.Turns[boatRoot]
			}
			if !reflect.DeepEqual(parts, first[pose]) ||
				made.Turns[boatRoot] != leans[pose] {
				t.Errorf("%s is not the same from %s", pose, base)
			}
		}
	}
	if len(first["spinnaker"]) == len(first["upright"]) || leans["sailing"] < 5 {
		t.Error("her poses are all one")
	}
}

// TestASailboatThatCannotBeIsRefused
//
//	tests: boatyard.build, boatyard.rigged, sloopPlan.triangles
//	behaviour: what a sailboat cannot be is refused in words that say which
//	word or number it is, and what would do
//	anti-test of: TestTheShortestFileMakesAWholeYacht
//	ft:id=manufacture.vehicle_sailboat.what_cannot_be_is_refused
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASailboatThatCannotBeIsRefused(t *testing.T) {
	for _, one := range []struct{ boat, more, want string }{
		{"{}", "", "class"},
		{"{class: q}", "", "class"},
		{"{class: j, beam: 12}", "", "8.2"},
		{"{class: j, deck: grass}", "", "teak"},
		{"{class: j, hull: {finish: tin}}", "", "carbon"},
		{"{class: j, pose: flying}", "", "flying"},
		{"{class: j, rig: {kind: kite}}", "", "sloop"},
		{"{class: j, rig: {height: 90}}", "", "56"},
		{"{class: j, rig: {sails: paper}}", "", "cotton"},
		{"{class: j, rig: {flap: 0.3}}", "", "kind: wing"},
		{"{class: j, rig: {kind: wing, spinnaker: 900}}", "", "spinnaker"},
		{"{class: j, rig: {kind: wing, sails: cotton}}", "", "sloop"},
		{"{class: j, rig: {height: 30, area: 900}}", "", "a height of"},
		{"{class: j, rig: {kind: wing, height: 25, area: 700}}", "",
			"an area of"},
		{"{class: j}", "class: j\n", "inside it"},
		{"{class: j, tack: left}", "", "starboard"},
		{"{class: j}", "tacks: {written: port, across: [sail]}\n",
			"take out tacks"},
		{"{class: j}", "drop: [propeller]\n", "propeller"},
	} {
		_, err := ReadVehicleProfile("example.yaml",
			[]byte(boatFile(one.boat, one.more)))
		if err == nil || !strings.Contains(err.Error(), one.want) {
			t.Errorf("%s %swants %q in its refusal: %v", one.boat, one.more,
				one.want, err)
		}
	}
}

// TestAnAuthorsOwnPartsStandOverHers
//
//	tests: boatyard.under, boatyard.dropped
//	behaviour: a part that is dropped is gone, one of the same name takes the
//	place of hers, and a new one is added
//	ft:id=manufacture.vehicle_sailboat.an_authors_parts_stand_over_hers
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAnAuthorsOwnPartsStandOverHers(t *testing.T) {
	spec := boatSpec(t, massess.SailboatOwnExample)
	if _, count := boatPart(spec, "helm/binnacle"); count != 0 {
		t.Error("she still has the binnacle that was dropped")
	}
	lid, count := boatPart(spec, "hatch/fore-lid")
	if count != 1 || lid.Finish != "painted-boards" {
		t.Errorf("%d lids, the first in %q", count, lid.Finish)
	}
	if _, count := boatPart(spec, "ensign-staff"); count != 1 {
		t.Error("the staff was not added")
	}
	if _, err := ReadVehicleProfile("example.yaml",
		[]byte(massess.SailboatOwnExample)); err != nil {
		t.Error(err)
	}
}

// TestDropIsForASailboat
//
//	tests: vehicleSpec.built
//	behaviour: a file with no sailboat may drop nothing, and is told why
//	anti-test of: TestAnAuthorsOwnPartsStandOverHers
//	ft:id=manufacture.vehicle_sailboat.drop_is_for_a_sailboat
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestDropIsForASailboat(t *testing.T) {
	_, err := readVehicleSpec("example.yaml", []byte("version: 1\nname: "+
		"example\ndrop: [post]\nparts:\n  - {name: post, shape: box, "+
		"size: [1,1,1]}\n"))
	if err == nil || !strings.Contains(err.Error(), "sailboat") {
		t.Errorf("a box dropped its post: %v", err)
	}
}

// TestWhatIsOnDeckGoesWithHer
//
//	tests: boatyard.on, sailing.Hull.Place
//	behaviour: on boats of every size the mast, the hatches, the winches and
//	the feet of the stays stand within her deck, on it, and in the same order
//	ft:id=manufacture.vehicle_sailboat.what_is_on_deck_goes_with_her
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestWhatIsOnDeckGoesWithHer(t *testing.T) {
	names := []string{"skylight-fore/coaming", "mast", "companion/coaming",
		"skylight-aft/coaming", "winch/jib", "rig/chainplate-side"}
	for _, boat := range []string{"{class: j}",
		"{class: j, length: 43, beam: 5.6, sheer: 1.4}",
		"{class: j, length: 30, waterline: 25, beam: 8, freeboard: 1.8}"} {
		var asked sailing.Boat
		if err := yaml.Unmarshal([]byte(boat), &asked); err != nil {
			t.Fatal(err)
		}
		lines, err := sailing.Draw(asked)
		if err != nil {
			t.Fatal(err)
		}
		spec := boatSpec(t, boatFile(boat, ""))
		before := math.Inf(-1)
		for _, name := range names[:4] {
			part, _ := boatPart(spec, name)
			if part.At[2] <= before {
				t.Errorf("%s: %s is out of order", boat, name)
			}
			before = part.At[2]
		}
		for _, name := range names {
			part, _ := boatPart(spec, name)
			deck := lines.Sheer(part.At[2])
			if over := part.At[1] - deck; over < -.1 || over > .3 {
				t.Errorf("%s: %s is %.2f m over the deck", boat, name, over)
			}
			if math.Abs(part.At[0]) > lines.Deck(part.At[2]) {
				t.Errorf("%s: %s is over the side", boat, name)
			}
		}
	}
}

// TestASailAreaNobodySaidFitsHer
//
//	tests: boatyard.rigged, boatyard.room
//	behaviour: short boats and long, under low rigs and tall, are built with
//	no area said, whether they have sails or a wing
//	ft:id=manufacture.vehicle_sailboat.an_area_nobody_said_fits_her
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASailAreaNobodySaidFitsHer(t *testing.T) {
	for _, hull := range []string{"length: 30, waterline: 25",
		"length: 28, waterline: 27.5, bow: plumb, stern: plumb",
		"length: 43"} {
		for _, rig := range []string{"kind: sloop", "kind: wing",
			"kind: sloop, height: 34", "kind: sloop, height: 56",
			"kind: wing, height: 27", "kind: wing, height: 60, taper: 0.9"} {
			boatSpec(t, boatFile("{class: j, "+hull+", rig: {"+rig+"}}", ""))
		}
	}
}

// TestAnAreaThatWasSaidIsNotChanged
//
//	tests: boatyard.rigged, sloopPlan.triangles
//	behaviour: an author's own area that has no room is refused, not made less
//	anti-test of: TestASailAreaNobodySaidFitsHer
//	ft:id=manufacture.vehicle_sailboat.an_area_that_was_said_is_not_changed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAnAreaThatWasSaidIsNotChanged(t *testing.T) {
	for _, kind := range []string{"sloop", "wing"} {
		_, err := readVehicleSpec("example.yaml", []byte(boatFile(
			"{class: j, length: 30, waterline: 25, rig: {kind: "+kind+
				", height: 34, area: 690}}", "")))
		if err == nil || !strings.Contains(err.Error(), "area") {
			t.Errorf("690 square metres of %s on a short boat: %v", kind, err)
		}
	}
}

// TestABareHullHasNothingOnIt
//
//	tests: boatyard.build
//	behaviour: bare leaves the hull alone, with nothing on it to steer or sail
//	anti-test of: TestWhatIsOnDeckGoesWithHer
//	ft:id=manufacture.vehicle_sailboat.a_bare_hull_has_nothing_on_it
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABareHullHasNothingOnIt(t *testing.T) {
	spec := boatSpec(t, boatFile("{class: j, bare: true}", ""))
	if len(spec.Parts) != 1 || spec.Parts[0].Name != boatSkin {
		t.Errorf("a bare hull has %d parts", len(spec.Parts))
	}
}

// TestNothingOfHersFloatsOrIsLost
//
//	tests: vehicleSailboat, AssessVehicle
//	behaviour: assess finds no part of a sloop or of a winged boat buried, in
//	the air, or cut into flats
//	ft:id=manufacture.vehicle_sailboat.nothing_of_hers_floats
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestNothingOfHersFloatsOrIsLost(t *testing.T) {
	t.Parallel()
	for _, boat := range []string{"{class: j}",
		"{class: j, deck: carbon, rig: {kind: wing}}"} {
		row, err := ReadVehicleProfile("example.yaml",
			[]byte(boatFile(boat, "")))
		if err != nil {
			t.Fatal(err)
		}
		for _, one := range found(t, row, massess.CodePartBuried,
			massess.CodePartFloating, massess.CodePartFaceted) {
			t.Errorf("%s: %s", boat, one.Message)
		}
	}
}

// TestWhatSheCameToIsSaid
//
//	tests: boatyard.says, CoachVehicle
//	behaviour: the table and the coach say her depth, her weight and what she
//	rates, and the coach offers numbers she has not said
//	ft:id=manufacture.vehicle_sailboat.what_she_came_to_is_said
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestWhatSheCameToIsSaid(t *testing.T) {
	t.Parallel()
	text := []byte(boatFile("{class: j, length: 40}", ""))
	row, err := ReadVehicleProfile("example.yaml", text)
	if err != nil {
		t.Fatal(err)
	}
	table, err := VehicleStations(row)
	if err != nil {
		t.Fatal(err)
	}
	told, err := CoachVehicle(context.Background(), "example.yaml", text)
	if err != nil {
		t.Fatal(err)
	}
	for who, said := range map[string]string{"the table": table.String(),
		"the coach": told} {
		for _, want := range []string{"145 tonnes", "she rates"} {
			if !strings.Contains(said, want) {
				t.Errorf("%s does not say %q:\n%s", who, want, said)
			}
		}
	}
	if !strings.Contains(told, "  waterline: 25.4") ||
		strings.Contains(told, "  length: ") {
		t.Errorf("the coach offers the wrong numbers:\n%s", told)
	}
}

// TestTheCoachSaysWhyABoatCannotBe
//
//	tests: coachSailboat
//	behaviour: a number out of range is told to the author with one that
//	would do, and nothing of cars is said
//	anti-test of: TestWhatSheCameToIsSaid
//	ft:id=manufacture.vehicle_sailboat.the_coach_says_why_not
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheCoachSaysWhyABoatCannotBe(t *testing.T) {
	told, err := CoachVehicle(context.Background(), "example.yaml",
		[]byte(boatFile("{class: j, beam: 20}", "")))
	if err != nil || !strings.Contains(told, "8.2") ||
		strings.Contains(told, "wheel") {
		t.Errorf("the coach says %q, %v", told, err)
	}
}

// TestTheSchemaTakesWhatTheReaderTakes
//
//	tests: jsonschema.Schema.Validate, sailing.Classes
//	behaviour: the schema takes sailboats, wings, a plain deck and a leant
//	stern as the reader does, knows every class there is, and refuses a word
//	that is no sailor's
//	ft:id=manufacture.vehicle_sailboat.the_schema_takes_what_the_reader_takes
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheSchemaTakesWhatTheReaderTakes(t *testing.T) {
	schema, err := jsonschema.NewCompiler().Compile(
		filepath.Join("vehicles", "vehicle.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]bool{massess.SailboatExample: true,
		massess.SailboatOwnExample: true, massess.WingExample: true,
		boatFile("{class: j, stations: 4}", ""):  false,
		boatFile("{length: 40}", ""):             false,
		"version: 1\nname: example\n":            false,
		"version: 1\nname: example\nparts: []\n": false}
	classes, err := sailing.Classes()
	if err != nil {
		t.Fatal(err)
	}
	for name, class := range classes {
		for kind := range class.Rigs {
			files[boatFile("{class: "+name+", rig: {kind: "+kind+"}}", "")] = true
		}
	}
	const deck = "version: 1\nname: example\nclass: j\nparts:\n" +
		"  - {name: deck, shape: laid-deck, finish: carbon, laid: {part: " +
		"hull, rail: edge, ends: [0,9], camber: 0, lift: 0, plain: true"
	files[deck+"}}\n"] = true
	files[deck+", plank: 0.06}}\n"] = false
	for text, right := range files {
		var doc any
		if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
			t.Fatal(err)
		}
		if err := schema.Validate(doc); (err == nil) != right {
			t.Errorf("want it taken %v: %v\n%.200s", right, err, text)
		}
	}
}

// TestATransomLeans
//
//	tests: vehiclePartSpec.skin
//	behaviour: the top of a counter's end is further aft than its foot, and
//	the bow is where it was
//	ft:id=manufacture.vehicle_sailboat.a_transom_leans
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestATransomLeans(t *testing.T) {
	hull := boatSpec(t, boatFile("{class: j, bare: true}", "")).Parts[0]
	upright := hull
	upright.Rake = nil
	leant, plain := hull.skin().rings, upright.skin().rings
	end := leant[len(leant)-1]
	head, foot := end[0], end[0]
	for _, p := range end {
		if p.Y > head.Y {
			head = p
		}
		if p.Y < foot.Y {
			foot = p
		}
	}
	if head.Z <= foot.Z {
		t.Errorf("her head ends at %.2f and her foot at %.2f", head.Z, foot.Z)
	}
	if !slices.Equal(leant[0], plain[0]) {
		t.Error("her bow moved")
	}
}

// TestALeanThatCannotBeIsRefused
//
//	tests: vehiclePartSpec.checkRake
//	behaviour: a box has no end to lean, and no end lies flat
//	anti-test of: TestATransomLeans
//	ft:id=manufacture.vehicle_sailboat.a_lean_that_cannot_be_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALeanThatCannotBeIsRefused(t *testing.T) {
	hull := boatSpec(t, boatFile("{class: j, bare: true}", "")).Parts[0]
	for _, rake := range []vehicleRake{{Stern: 85, Over: 2},
		{Stern: 30, Over: 0}, {Stern: 30, Over: 90}} {
		hull.Rake = &rake
		if hull.checkRake() == nil {
			t.Errorf("%+v was taken", rake)
		}
	}
	box := vehiclePartSpec{Shape: "box", Rake: &vehicleRake{Stern: 30, Over: 1}}
	if box.checkRake() == nil {
		t.Error("a box leant")
	}
}

// TestAPlainDeckHasNoPlanks
//
//	tests: laidPlan.check
//	behaviour: a plain deck that says how wide its planks are, or a planked
//	one that does not, is refused
//	anti-test of: TestTheSchemaTakesWhatTheReaderTakes
//	ft:id=manufacture.vehicle_sailboat.a_plain_deck_has_no_planks
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAPlainDeckHasNoPlanks(t *testing.T) {
	for plain, more := range map[string]string{"true": ", plank: 0.06",
		"false": ""} {
		_, err := ReadVehicleProfile("example.yaml", []byte(boatFile(
			"{class: j, rig: {kind: none}}", `parts:
  - {name: hull/deck, shape: laid-deck, finish: body, laid: {part: hull, rail: deck-edge, ends: [-19,19], camber: 0.1, lift: 0.01, plain: `+plain+more+"}}\n")))
		if err == nil || !strings.Contains(err.Error(), "plank") {
			t.Errorf("plain %s%s: %v", plain, more, err)
		}
	}
}
