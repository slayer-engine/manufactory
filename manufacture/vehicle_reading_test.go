// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
	"gopkg.in/yaml.v3"
)

// readingFile is a small made-up lantern: a flame and a coal that breathe
// together, a dial that reads a height, and an arm that swings.
const readingFile = `version: 1
name: lantern
paint: [0.1,0.1,0.1]
trim: [0.1,0.1,0.1]
readings:
  breath: {least: 0, most: 1.5, rest: 1}
  height: {least: 0, most: 400}
mounts:
  arm: {at: [0,1,0], joint: {axis: [0,1,0], least: -60, most: 60}}
base-pose: hung
poses:
  high: {readings: {height: 300}}
  live: {clip: live}
clips:
  live:
    timing: linear
    keys:
      - {at: {value: 0, unit: s}, readings: {height: 0, breath: 0.5}}
      - {at: {value: 2, unit: s}, readings: {height: 400, breath: 1}}
    beats:
      arm: {rate-hz: 1, sweep: [-30,30]}
      breath: {follows: arm, shakes: 0.25}
lamps:
  - {name: flame, at: [0,0.6,0], kelvin: 1900, strength: 2, follows: breath}
parts:
  - {name: coal, shape: body, sections: [[-0.2,0.05,-0.05,0.05],[0,0.1,-0.1,0.1],[0.2,0.05,-0.05,0.05]], ember: {hot: [0.9,0.2,0.01], low: [0.3,0.03,0.001], at: [0], wide: 0.2, grain: 0.3, follows: breath}}
  - {name: board, shape: dial, at: [0,0.4,0], radius: 0.05, dial: {word: HEIGHT, least: 0, most: 400, reads: height, major: 100, minor: 4}}
  - {name: hook, shape: box, mount: arm, size: [0.4,0.02,0.02]}
`

// readingNear is how near two numbers here are to be one.
const readingNear = 1e-9

// lanternPosed is the lantern in a pose, with each old line changed for a
// new one, and made.
func lanternPosed(t *testing.T, pose string, change ...string) (
	vehicleProfile, good) {
	t.Helper()
	return sailed(t, strings.NewReplacer(change...).Replace(readingFile), pose)
}

// placedThings are a made thing's things, where it was made.
func placedThings(t *testing.T, made good) []thing.Thing {
	t.Helper()
	things, err := made.things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	return things
}

// coalSkin is what the coal shines with.
func coalSkin(t *testing.T, made good) texture.Texture {
	t.Helper()
	for _, one := range placedThings(t, made) {
		if one.Material != nil && strings.HasPrefix(one.Material.Name,
			"ember") {
			return one.Material.Shine
		}
	}
	t.Fatal("no coal")
	return nil
}

// stoodThings is where a point of each thing is at a time.
func stoodThings(t *testing.T, made good, at time.Duration) []maths.Vec {
	t.Helper()
	things := placedThings(t, made)
	places := make([]maths.Vec, len(things))
	point := maths.V(.01, .02, .03) // picked: off every axis
	for i, one := range things {
		places[i] = point
		if one.Motion != nil {
			places[i] = one.Motion.At(at).Out(point)
		}
	}
	return places
}

// TestAReadingMovesAllThatGoesByIt
//
//	tests: vehicleProfile.hang, vehicleProfile.followed, vehiclePart.read, emberBreath.Tick, light.share
//	behaviour: a lamp, an ember and a dial's hand are at each time where the
//	keys and the shake of their readings are, worked by hand
//	ft:id=manufacture.vehicle_reading.moves_what_goes_by_it
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAReadingMovesAllThatGoesByIt(t *testing.T) {
	_, made := lanternPosed(t, "live")
	place := maths.V(.03, -.05, .02)
	skin := coalSkin(t, made).(texture.Timed)
	whole := skin.(emberBreath).emberSkinLight.At(place)
	for _, one := range []struct {
		at             time.Duration
		breath, height float64
	}{
		{0, .5, 0},
		{250 * time.Millisecond, .5 + .0625 + .25, 50},
		{750 * time.Millisecond, .5 + .1875 - .25, 150},
		{2 * time.Second, 1, 400},
		{3250 * time.Millisecond, 1 + .25, 400}, // held, and still shaking
	} {
		share := made.lights[0].Light().Share(one.at)
		if math.Abs(share-one.breath) > readingNear {
			t.Errorf("%v: the flame is %g of itself, not %g", one.at, share,
				one.breath)
		}
		if got, want := skin.Tick(one.at).At(place),
			whole.Scale(one.breath); math.Abs(got.R-want.R) > readingNear {
			t.Errorf("%v: the coal is %v, not %v", one.at, got, want)
		}
		checkHand(t, made, one.at, one.height)
	}
}

// checkHand holds a lantern at a time to one whose dial has the number
// written on it.
func checkHand(t *testing.T, made good, at time.Duration, height float64) {
	t.Helper()
	_, fixed := lanternPosed(t, "live", "reads: height",
		"reads: "+yamlNumber(t, height))
	want := stoodThings(t, fixed, at)
	for i, place := range stoodThings(t, made, at) {
		if !place.Near(want[i], readingNear) {
			t.Errorf("%v: thing %d is at %v, and with %g written it is at %v",
				at, i, place, height, want[i])
		}
	}
}

// yamlNumber is a number as a file has it.
func yamlNumber(t *testing.T, value float64) string {
	t.Helper()
	text, err := yaml.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(text))
}

// TestWhatGoesByNoReadingStays
//
//	tests: vehiclePart.kindled, vehiclePartSpec.dialMade, light.share
//	behaviour: with the same clip playing, a lamp, an ember and a dial that
//	name no reading are the same at every time
//	anti-test of: TestAReadingMovesAllThatGoesByIt
//	ft:id=manufacture.vehicle_reading.no_reading_stays
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestWhatGoesByNoReadingStays(t *testing.T) {
	_, made := lanternPosed(t, "live", ", follows: breath}", "}",
		"reads: height", "reads: 0")
	if share := made.lights[0].Light().Share(time.Second); share != 1 {
		t.Errorf("a steady lamp is %g of itself", share)
	}
	if skin, timed := coalSkin(t, made).(texture.Timed); timed {
		t.Errorf("a steady coal has a clock: %T", skin)
	}
	_, reads := lanternPosed(t, "live")
	still, moving := 0, 0
	early, late := stoodThings(t, made, 0), stoodThings(t, made, time.Second)
	handAt := stoodThings(t, reads, 0)
	for i, hand := range stoodThings(t, reads, time.Second) {
		if !early[i].Near(late[i], readingNear) {
			still++
		}
		if !handAt[i].Near(hand, readingNear) {
			moving++
		}
	}
	// the arm swings a whole beat in a second, so only a hand has moved
	if still > 0 || moving == 0 {
		t.Errorf("%d things moved with 0 written, and %d by the reading",
			still, moving)
	}
}

// TestAPoseSetsAReading
//
//	tests: laidOver, vehicleSpec.overlaid
//	behaviour: a reading rests where the file has it until a pose sets it,
//	and one with no rest at nought
//	ft:id=manufacture.vehicle_reading.a_pose_sets_one
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAPoseSetsAReading(t *testing.T) {
	for pose, want := range map[string][2]float64{
		"hung": {1, 0}, "high": {1, 300}} {
		row, _ := lanternPosed(t, pose)
		got := [2]float64{row.levels["breath"].At(time.Hour),
			row.levels["height"].At(time.Hour)}
		if got != want {
			t.Errorf("%s: breath and height are %v, not %v", pose, got, want)
		}
	}
}

// TestAWrongReadingIsRefusedByName
//
//	tests: vehicleRig.checkReadings, vehicleClip.checkBeatReads, vehicleProfile.followed, vehiclePart.read, laidOver
//	behaviour: a reading there is not, one out of its range and one moved as
//	a joint is are refused, naming it
//	anti-test of: TestAPoseSetsAReading
//	ft:id=manufacture.vehicle_reading.a_wrong_one_is_refused
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAWrongReadingIsRefusedByName(t *testing.T) {
	for _, one := range []struct{ old, changed, want string }{
		{"height: {least: 0", "height: {least: 500", "least is under most"},
		{"rest: 1}", "rest: 2}", "its rest, 2, is outside its range, 0 to 1.5"},
		{"  height: {", "  arm: {", `reading "arm" has the name of a joint`},
		{"  height: {", "  Height: {", `invalid reading name "Height"`},
		{"{height: 300}", "{depth: 300}",
			`no reading "depth": the readings are breath, height`},
		{"{height: 300}", "{height: 500}", "its rest, 500, is outside"},
		{"height: 400,", "height: 401,",
			`key 2: reading "height": 401 is outside its range, 0 to 400`},
		{"height: 400,", "depth: 4,", `key 2: there is no reading "depth"`},
		{"shakes: 0.25", "shakes: 0.75",
			`reading "breath": -0.25 is outside its range, 0 to 1.5`},
		{"shakes: 0.25", "shakes: -0.25", "shakes is over nought"},
		{"shakes: 0.25", "sweep: [0,1]", "takes reads or shakes, and not a"},
		{"shakes: 0.25", "lead-deg: 5", "needs one of reads"},
		{"shakes: 0.25", "shakes: 0.25, reads: [0,1]", "needs one of reads"},
		{"shakes: 0.25", "reads: [1,0]", "from the less to the more"},
		{"shakes: 0.25", "reads: [0.2,1]", "say when the beat begins"},
		{"sweep: [-30,30]", "reads: [-30,30]",
			`reads and shakes are for a reading: there is no reading "arm"`},
		{"strength: 2, follows: breath", "strength: 2, follows: air",
			`lamp "flame": there is no reading "air"`},
		{"0.3, follows: breath", "0.3, follows: air",
			`part "coal": there is no reading "air"`},
		{"breath: {least: 0,", "breath: {least: -1,", "no light is under nought"},
		{"reads: height", "reads: depth", `no reading "depth"`},
		{"reads: height", "reads: height, bare: true",
			`dial "HEIGHT" is bare, and has no hand to show "height"`},
		{"reads: height", "reads: [1]", "a number, or the name of a reading"},
		{"most: 400, reads", "most: 300, reads",
			`dial "HEIGHT" shows 0 to 300, and "height" may be from 0 to 400`},
	} {
		text := strings.Replace(readingFile, one.old, one.changed, 1)
		if text == readingFile {
			t.Fatalf("%q is not in the file", one.old)
		}
		_, err := ReadVehicleProfile("lantern.yaml", []byte(text))
		if err == nil || !strings.Contains(err.Error(), one.want) {
			t.Errorf("%s: want a refusal saying %q, got %v", one.changed,
				one.want, err)
		}
	}
}

// TestAReadingsBeatTakesItFromItsKeys
//
//	tests: vehicleClip.beatOf, jointPath.at, jointPath.span
//	behaviour: with reads a beat takes a reading over from its keys as it
//	grows, and with shakes it goes about them
//	ft:id=manufacture.vehicle_reading.beats_and_keys
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAReadingsBeatTakesItFromItsKeys(t *testing.T) {
	row, _ := lanternPosed(t, "live", "shakes: 0.25",
		"reads: [0.2,1], begins: {value: 2, unit: s}, "+
			"grows: {value: 1, unit: s}")
	breath := row.levels["breath"]
	// 2.5 s is half grown at a whole half beat: halfway from 1 to the middle
	for at, want := range map[time.Duration]float64{
		time.Second: .75, 2 * time.Second: 1, 2500 * time.Millisecond: .8,
		3250 * time.Millisecond: 1, 3750 * time.Millisecond: .2} {
		if got := breath.At(at); math.Abs(got-want) > readingNear {
			t.Errorf("%v: it is %g, not %g", at, got, want)
		}
	}
	if least, most := breath.path.span(); math.Abs(least-.2) > readingNear ||
		math.Abs(most-1) > readingNear {
		t.Errorf("it is said to go from %g to %g", least, most)
	}
}

// TestAReadingsBeatDoesNotStretchTheSweep
//
//	tests: vehicleClip.moments
//	behaviour: how closely a clip is stepped through goes by what moves
//	parts, however slow or fast its readings beat
//	ft:id=manufacture.vehicle_reading.moments_ignore_readings
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAReadingsBeatDoesNotStretchTheSweep(t *testing.T) {
	want, _ := lanternPosed(t, "live")
	for _, rate := range []string{"rate-hz: 0.01", "rate-hz: 90"} {
		row, _ := lanternPosed(t, "live", "breath: {follows: arm",
			"breath: {"+rate)
		got, steps := row.clip.moments(), want.clip.moments()
		if len(got) != len(steps) || got[len(got)-1] != steps[len(steps)-1] {
			t.Errorf("%s: %d moments to %g s, not %d to %g s", rate, len(got),
				got[len(got)-1], len(steps), steps[len(steps)-1])
		}
	}
}

// TestAPartThatFollowsAReadingsRateIsSwept
//
//	tests: vehicleClip.moments
//	behaviour: a joint that takes its rate from a reading's beat is still
//	stepped through at that rate
//	anti-test of: TestAReadingsBeatDoesNotStretchTheSweep
//	ft:id=manufacture.vehicle_reading.moments_count_followers
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAPartThatFollowsAReadingsRateIsSwept(t *testing.T) {
	want, _ := lanternPosed(t, "live")
	row, _ := lanternPosed(t, "live", "arm: {rate-hz: 1", "arm: {follows: breath",
		"breath: {follows: arm", "breath: {rate-hz: 1")
	got, steps := row.clip.moments(), want.clip.moments()
	if len(got) != len(steps) || got[len(got)-1] != steps[len(steps)-1] {
		t.Errorf("%d moments, not %d", len(got), len(steps))
	}
}

// TestTheSchemaKnowsReadings
//
//	tests: jsonschema.Schema.Validate
//	behaviour: the schema takes the file the reader takes, and refuses a
//	shake of nought, a reading with no range and a lamp that follows a number
//	ft:id=manufacture.vehicle_reading.the_schema_knows_readings
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheSchemaKnowsReadings(t *testing.T) {
	schema, err := jsonschema.NewCompiler().Compile(
		filepath.Join("vehicles", "vehicle.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range []struct {
		old, changed string
		right        bool
	}{
		{"shakes: 0.25", "shakes: 0.25", true},
		{"reads: height", "reads: 120", true},
		{"shakes: 0.25", "reads: [0,1]", true},
		{"shakes: 0.25", "shakes: 0", false},
		{"height: {least: 0, most: 400}", "height: {least: 0}", false},
		{"strength: 2, follows: breath", "strength: 2, follows: 3", false},
		{"0.3, follows: breath", "0.3, follows: 3", false},
	} {
		var doc any
		text := strings.Replace(readingFile, one.old, one.changed, 1)
		if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
			t.Fatal(err)
		}
		if err := schema.Validate(doc); (err == nil) != one.right {
			t.Errorf("%s: want it taken %v: %v", one.changed, one.right, err)
		}
	}
}
