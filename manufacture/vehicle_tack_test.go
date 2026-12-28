// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
	"gopkg.in/yaml.v3"
)

// tackFile is a small boat written on starboard tack: a sail on a boom, its
// sheet, a pole that points out, a pair of blocks, and a flag that is no part of
// how she sails.
const tackFile = `version: 1
name: dinghy
paint: [0.1,0.1,0.1]
trim: [0.1,0.1,0.1]
root: ship
turns: {ship: 10, boom: -20}
base-pose: sailing
tacks: {written: starboard, across: [sail, sheet, pole]}
poses:
  other: {tack: port}
  same: {tack: starboard}
mounts:
  ship: {joint: {axis: [0,0,1], least: -40, most: 40, slide: {axis: [0,1,0], least: -1, most: 1, rest: 0.2}}}
  boom: {at: [0,1,0], joint: {axis: [0,1,0], least: -85, most: 85}}
  trim-tab: {at: [0,0,2], joint: {axis: [1,0,0], least: -10, most: 10, rest: 4}}
  board: {at: [1,0,0], mirror: true, joint: {slide: {axis: [0,1,0], least: 0, most: 1}}}
slides: {port/board: 0.6}
parts:
  - {name: hull, shape: box, size: [1,0.5,4]}
  - {name: flag, shape: box, at: [0.4,1,2], size: [0.1,0.1,0.1]}
  - {name: tab, shape: box, mount: trim-tab, size: [0.4,0.1,0.1]}
  - {name: boom, shape: box, mount: boom, at: [0,0,1], size: [0.1,0.1,2]}
  - {name: board, shape: box, mount: board, mirror: true, size: [0.05,1,0.4]}
  - {name: sheet/main, shape: beam, radius: 0.01, points: [[-0.68,1,1.9],[-0.3,0.3,1.9]]}
  - {name: sheet/block, shape: box, mirror: true, at: [0.3,0.3,1.9], size: [0.05,0.05,0.05]}
  - {name: pole, shape: box, at: [0.8,1,-1], turn-deg: [5,70,3], size: [0.05,0.05,1.5]}
  - name: sail/main
    shape: sail
    seed: 1
    sail:
      tack: [0,1.1,0]
      clew: [-0.68,1.1,1.9]
      head: [0,5,0]
      lee: port
      draft: [0.03,0.1,0.06]
      cut: cross
      cloth: [0.8,0.8,0.7]
      marks: [{words: "K4", at: [0.4,0.4], high: 0.4, colour: [0.1,0.1,0.1]}]
`

// tackedIn is the small boat in a pose, with each old line changed for a new one.
func tackedIn(t *testing.T, pose string, change ...string) (vehicleSpec, error) {
	t.Helper()
	text := strings.NewReplacer(change...).Replace(tackFile)
	spec, err := readVehicleSpec("dinghy.yaml", []byte(text))
	if err != nil {
		return vehicleSpec{}, err
	}
	return spec.posed(pose, "")
}

// partNamed is a part of a file by its name.
func partNamed(t *testing.T, spec vehicleSpec, name string) vehiclePartSpec {
	t.Helper()
	at := spec.partAt(name)
	if at < 0 {
		t.Fatalf("no part %q", name)
	}
	return spec.Parts[at]
}

// TestSheGoesAboutAndHerHullDoesNot
//
//	tests: vehicleSpec.tacked, vehicleSpec.crossed, vehicleSpec.swung
//	behaviour: on the other tack she leans and her boom swings as far the
//	other way, her sail, sheet and pole are across, the boards of a pair
//	change places, and the hull, flag, blocks and lift are as they were
//	ft:id=manufacture.vehicle_tack.she_goes_about
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestSheGoesAboutAndHerHullDoesNot(t *testing.T) {
	was, err := tackedIn(t, "")
	if err != nil {
		t.Fatal(err)
	}
	made, err := tackedIn(t, "other")
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]float64{"ship": -10, "boom": 20}; !reflect.DeepEqual(
		made.Turns, want) {
		t.Errorf("her joints turn %v, want %v", made.Turns, want)
	}
	if want := map[string]float64{"board": .6, "port/board": 0}; !reflect.
		DeepEqual(made.Slides, want) {
		t.Errorf("her joints slide %v, want %v", made.Slides, want)
	}
	for _, name := range []string{"hull", "flag", "tab", "boom", "board",
		"sheet/block"} {
		if !reflect.DeepEqual(partNamed(t, was, name),
			partNamed(t, made, name)) {
			t.Errorf("%s moved", name)
		}
	}
	sail := partNamed(t, made, "sail/main").Sail
	if sail.Lee != tackStarboard || sail.Clew != [3]float64{.68, 1.1, 1.9} {
		t.Errorf("her sail's lee is %s and its clew %v", sail.Lee, sail.Clew)
	}
	if ends := partNamed(t, made, "sheet/main").Points; ends[0][0] != .68 ||
		ends[1][0] != .3 {
		t.Errorf("her sheet is at %v", ends)
	}
	pole := partNamed(t, made, "pole")
	if pole.At[0] != -.8 || pole.TurnDeg != [3]float64{5, -70, -3} {
		t.Errorf("her pole is at %v, turned %v", pole.At, pole.TurnDeg)
	}
}

// TestAPoleAcrossIsThePoleInAMirror
//
//	tests: turnedAcross, opposite
//	behaviour: every place on the pole on the other tack is as far out on the
//	other side as the same place on it was
//	ft:id=manufacture.vehicle_tack.a_pole_across_is_seen_in_a_mirror
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAPoleAcrossIsThePoleInAMirror(t *testing.T) {
	const near = 1e-9 // metres
	was, err := tackedIn(t, "")
	if err != nil {
		t.Fatal(err)
	}
	made, err := tackedIn(t, "other")
	if err != nil {
		t.Fatal(err)
	}
	one := partNamed(t, was, "pole").frame(1)
	other := partNamed(t, made, "pole").frame(1)
	for _, end := range []maths.Vec{maths.V(.1, .2, .75),
		maths.V(-.1, .3, -.75)} {
		want, got := one.Out(end), other.Out(maths.V(-end.X, end.Y, end.Z))
		want.X = -want.X
		if !got.Near(want, near) {
			t.Errorf("a place on the pole is at %v, want %v", got, want)
		}
	}
}

// TestTheTackSheIsWrittenOnChangesNothing
//
//	tests: vehicleSpec.tacked
//	behaviour: a pose on the tack the file is written on is the file's own
//	anti-test of: TestSheGoesAboutAndHerHullDoesNot
//	ft:id=manufacture.vehicle_tack.the_written_tack_changes_nothing
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheTackSheIsWrittenOnChangesNothing(t *testing.T) {
	was, err := tackedIn(t, "")
	if err != nil {
		t.Fatal(err)
	}
	made, err := tackedIn(t, "same")
	if err != nil {
		t.Fatal(err)
	}
	made.Tack = was.Tack
	if !reflect.DeepEqual(was, made) {
		t.Error("she changed on the tack she was written on")
	}
}

// TestATackThatCannotBeIsRefused
//
//	tests: vehicleSpec.checkTacks, vehicleSpec.tacked, vehicleSpec.swing
//	behaviour: a tack that is no side, a part there is not, a tack with no
//	tacks, a joint off her middle line and a part on it are refused, by name
//	anti-test of: TestSheGoesAboutAndHerHullDoesNot
//	ft:id=manufacture.vehicle_tack.a_tack_that_cannot_be_is_refused
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestATackThatCannotBeIsRefused(t *testing.T) {
	const tacks = "tacks: {written: starboard, across: [sail, sheet, pole]}\n"
	for want, change := range map[string][2]string{
		`written "left"`:      {"written: starboard", "written: left"},
		`tack "left"`:         {"other: {tack: port}", "other: {tack: left}"},
		`across names "jib"`:  {"[sail, sheet, pole]", "[sail, jib]"},
		"write tacks at the":  {tacks, ""},
		`mount "boom" is not`: {"boom: {at: [0,1,0]", "boom: {at: [0.5,1,0]"},
		"is not on her middle": {"pole, shape: box,",
			"pole, mount: board, shape: box,"},
	} {
		_, err := tackedIn(t, "other", change[0], change[1])
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want a refusal saying %q, got %v", want, err)
		}
	}
}

// TestEndeavourIsClearOnTheOtherTack
//
//	tests: PosedKind, ExtentOf, AssessVehicle
//	behaviour: on port tack nothing goes through a sail and nothing floats,
//	she is built inside her bounds, and she leans as far the other way
//	ft:id=manufacture.vehicle_tack.endeavour_is_clear_on_the_other_tack
//	ft:role=correctness
//	ft:inputs=seeded-rng:1
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEndeavourIsClearOnTheOtherTack(t *testing.T) {
	t.Parallel()
	const other = "port-tack"
	builtInside(t, "endeavour-1934", other, "full-sail")
	row, err := PosedKind("endeavour-1934", other, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range found(t, row, massess.CodeSailThrough,
		massess.CodeSailFull, massess.CodePartFloating) {
		t.Error(one.Message)
	}
	first, err := PosedKind("endeavour-1934", "", "")
	if err != nil {
		t.Fatal(err)
	}
	here, err := ExtentOf(row, Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	there, err := ExtentOf(first, Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	const near = .05 // metres: a sail's creases are not the same twice
	if off := here.Max.X + there.Min.X; off > near || off < -near {
		t.Errorf("she reaches %.3f out to starboard, and %.3f to port on the "+
			"first tack", here.Max.X, -there.Min.X)
	}
}

// TestABoatOfNumbersGoesAbout
//
//	tests: boatyard.tacks, vehicleSpec.tacked, otherLee
//	behaviour: with tack: port a sloop and a wing lean as far the other way,
//	what they sail by blows out to starboard, the hull and the deck are the
//	same, nothing goes through a sail and nothing floats
//	ft:id=manufacture.vehicle_tack.a_boat_of_numbers_goes_about
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABoatOfNumbersGoesAbout(t *testing.T) {
	t.Parallel()
	const words = "{class: j, pose: sailing, rig: {kind: "
	for _, rig := range []string{"sloop", "wing"} {
		was, err := boatSpec(t, boatFile(words+rig+"}}", "")).posed("", "")
		if err != nil {
			t.Fatal(err)
		}
		text := boatFile(words+rig+"}, tack: port}", "")
		made, err := boatSpec(t, text).posed("", "")
		if err != nil {
			t.Fatal(err)
		}
		if lean := was.Turns[boatRoot]; lean < 5 ||
			made.Turns[boatRoot] != -lean {
			t.Errorf("%s: she leans %g, and %g on the other tack", rig, lean,
				made.Turns[boatRoot])
		}
		for _, part := range made.Parts {
			lee := tackStarboard
			switch {
			case part.Sail != nil:
				lee = part.Sail.Lee
			case part.Wing != nil:
				lee = part.Wing.Lee
			}
			if lee != tackStarboard {
				t.Errorf("%s: the lee of %s is %q", rig, part.Name, lee)
			}
		}
		for _, name := range []string{"hull", "hull/deck", "helm/rim",
			"winch/jib"} {
			if !reflect.DeepEqual(partNamed(t, was, name),
				partNamed(t, made, name)) {
				t.Errorf("%s: %s moved", rig, name)
			}
		}
		row, err := ReadVehicleProfile("example.yaml", []byte(text))
		if err != nil {
			t.Fatal(err)
		}
		for _, one := range found(t, row, massess.CodeSailThrough,
			massess.CodePartFloating) {
			t.Errorf("%s: %s", rig, one.Message)
		}
	}
}

// TestTheSchemaKnowsATack
//
//	tests: jsonschema.Schema.Validate
//	behaviour: the schema takes a boat with tacks and a pose on the other, and
//	refuses a side there is not, and tacks with nothing to go across
//	ft:id=manufacture.vehicle_tack.the_schema_knows_a_tack
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheSchemaKnowsATack(t *testing.T) {
	schema, err := jsonschema.NewCompiler().Compile(
		filepath.Join("vehicles", "vehicle.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	for text, right := range map[string]bool{tackFile: true,
		boatFile("{class: j, tack: port}", ""):                       true,
		boatFile("{class: j, tack: left}", ""):                       false,
		strings.Replace(tackFile, "{tack: port}", "{tack: left}", 1): false,
		strings.Replace(tackFile, ", across: [sail, sheet, pole]", "",
			1): false} {
		var doc any
		if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
			t.Fatal(err)
		}
		if err := schema.Validate(doc); (err == nil) != right {
			t.Errorf("want it taken %v: %v", right, err)
		}
	}
}
