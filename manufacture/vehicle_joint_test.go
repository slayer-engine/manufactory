// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"
	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
	"gopkg.in/yaml.v3"
)

// jointedFile is a small made-up thing: a leg of two segments on each side,
// and a wing that beats and twists.
const jointedFile = `version: 1
name: bench
paint: [0.1,0.1,0.1]
trim: [0.1,0.1,0.1]
mounts:
  body: {at: [0,1,0]}
  thigh: {on: body, at: [1,0,0], mirror: true, joint: {axis: [0,0,1], least: -90, most: 90}}
  shin: {on: thigh, at: [1,0,0], joint: {axis: [0,0,1], least: -120, most: 0}}
  wing: {on: body, at: [0,1,0], mirror: true, joint: {axis: [0,0,1], least: -40, most: 60}}
  blade: {on: wing, joint: {axis: [1,0,0], least: -20, most: 45}}
  lid: {joint: {slide: {axis: [0,0,1], least: 0, most: 0.5}}}
base-pose: stood
turns: {thigh: 90, shin: -90}
slides: {lid: 0.25}
poses:
  flight:
    turns: {port/thigh: 45}
    clip: beat
clips:
  beat:
    beats:
      wing: {rate-hz: 2, sweep: [-30,50]}
      blade: {follows: wing, twist: [-10,40]}
  rise:
    keys:
      - {at: {value: 0, unit: s}, turns: {wing: -40}}
      - {at: {value: 1000, unit: ms}, turns: {wing: 60}, slides: {lid: 0.5}}
    beats:
      wing: {rate-hz: 3, sweep: [-30,50], begins: {value: 1, unit: s}, grows: {value: 1, unit: s}}
parts:
  - {name: trunk, shape: box, mount: body, size: [1,1,1]}
  - {name: foot, shape: box, mount: shin, mirror: true, at: [1,0,0], size: [0.2,0.1,0.2]}
  - {name: feather, shape: box, mount: blade, mirror: true, at: [1,0,0], size: [2,0.02,0.6]}
  - {name: cap, shape: box, mount: lid, size: [0.2,0.2,0.2]}
`

// jointed is the file in a pose, with each old line changed for a new one.
func jointed(t *testing.T, pose string, change ...string) vehicleProfile {
	t.Helper()
	text := strings.NewReplacer(change...).Replace(jointedFile)
	spec, err := readVehicleSpec("bench.yaml", []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	posed, err := spec.posed(pose, "")
	if err != nil {
		t.Fatal(err)
	}
	row, err := posed.compile()
	if err != nil {
		t.Fatal(err)
	}
	return row
}

// sideOf is the part of a name on one hand.
func sideOf(t *testing.T, row vehicleProfile, name string,
	hand float64) vehiclePart {
	t.Helper()
	for _, item := range row.parts {
		if item.spec.Name == name && item.hand == hand {
			return item
		}
	}
	t.Fatalf("no %s on hand %g", name, hand)
	return vehiclePart{}
}

// stoodAt is where a part is at a time.
func (item vehiclePart) stoodAt(at time.Duration) maths.Subspace {
	if item.moves == nil {
		return item.frame
	}
	return item.frame.Within(item.moves.At(at))
}

// jointNear is how near two places are to be one, in metres.
const jointNear = 1e-9

// TestAFootFollowsItsShinAndItsThigh
//
//	tests: vehicleProfile.hang
//	behaviour: a mount on a mount goes with it, on both sides, and port/
//	turns one side alone
//	ft:id=manufacture.vehicle_joint.a_foot_follows_its_shin
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAFootFollowsItsShinAndItsThigh(t *testing.T) {
	row := jointed(t, "")
	// thigh straight up from (1,1), shin turned back level: worked by hand
	for hand, want := range map[float64]maths.Vec{
		1: maths.V(2, 2, 0), -1: maths.V(-2, 2, 0)} {
		if at := sideOf(t, row, "foot", hand).frame.Origin; !at.Near(want,
			jointNear) {
			t.Errorf("hand %g: the foot is at %v, not %v", hand, at, want)
		}
	}
	posed := jointed(t, "flight")
	if at := sideOf(t, posed, "foot", 1).frame.Origin; !at.Near(
		maths.V(2, 2, 0), jointNear) {
		t.Errorf("the starboard foot moved: %v", at)
	}
	// 45 up, then 90 back down: along and up as far, then along and down
	want := maths.V(-1-math.Sqrt2, 1, 0)
	if at := sideOf(t, posed, "foot", -1).frame.Origin; !at.Near(want,
		jointNear) {
		t.Errorf("the port foot is at %v, not %v", at, want)
	}
}

// TestAWrongJointIsRefusedByName
//
//	tests: vehicleRig.check
//	behaviour: a ring, an unknown joint and a value out of range are refused,
//	naming the joint and the range
//	anti-test of: TestAFootFollowsItsShinAndItsThigh
//	ft:id=manufacture.vehicle_joint.a_wrong_joint_is_refused
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAWrongJointIsRefusedByName(t *testing.T) {
	for _, one := range []struct{ old, changed, want string }{
		{"body: {at: [0,1,0]}", "body: {on: shin}", "in a ring: body on shin on thigh on body"},
		{"shin: {on: thigh", "shin: {on: hip", `"shin" hangs on "hip"`},
		{"turns: {thigh: 90, shin: -90}", "turns: {thigh: 95}",
			`joint "thigh": 95 degrees is outside its range, -90 to 90`},
		{"turns: {port/thigh: 45}", "turns: {port/thigh: 99}", `"port/thigh": 99`},
		{"turns: {thigh: 90, shin: -90}", "turns: {knee: 5}", `no joint "knee": the joints are blade`},
		{"turns: {thigh: 90, shin: -90}", "turns: {lid: 5}", `"lid" does not turn`},
		{"slides: {lid: 0.25}", "slides: {lid: 0.6}", "0.6 m is outside its range, 0 to 0.5"},
		{"least: -120, most: 0}", "least: 10, most: 20}", "its rest, 0, is outside"},
		{"sweep: [-30,50]}\n", "sweep: [-30,70]}\n", `sweep: joint "wing": 70 degrees`},
		{"twist: [-10,40]", "twist: [-30,40]", `twist: joint "blade": -30 degrees`},
		{"turns: {wing: -40}", "turns: {wing: -50}", `key 1: joint "wing": -50 degrees`},
		{"follows: wing", "follows: shin", `follows "shin", which has no beat`},
		{"begins: {value: 1, unit: s}, grows: {value: 1, unit: s}", "lead-deg: 0", "say when the beat begins"},
		{"{value: 1000, unit: ms}", "{value: 0, unit: ms}", "each is later"},
		{"clip: beat", "clip: hover", `no clip "hover"`},
		{"mount: shin, mirror: true", "mount: lid, mirror: true", "give the mount mirror: true"},
	} {
		text := strings.Replace(jointedFile, one.old, one.changed, 1)
		if text == jointedFile {
			t.Fatalf("%q is not in the file", one.old)
		}
		_, err := ReadVehicleProfile("bench.yaml", []byte(text))
		if err == nil || !strings.Contains(err.Error(), one.want) {
			t.Errorf("%s: want a refusal saying %q, got %v", one.changed,
				one.want, err)
		}
	}
}

// TestAWingFeathersOnItsWayUp
//
//	tests: vehicleClip.beatOf
//	behaviour: a beat sweeps between its ends, and a twist is one value as
//	the joint it follows rises and the other as it falls
//	ft:id=manufacture.vehicle_joint.a_wing_feathers
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAWingFeathersOnItsWayUp(t *testing.T) {
	row := jointed(t, "flight")
	links := sideOf(t, row, "feather", 1).moves.links
	blade, wing := links[0].paths[jointTurns], links[1].paths[jointTurns]
	// at 2 Hz a beat is half a second: up through the middle at nought, at
	// the top an eighth on, down through the middle at a quarter
	for _, one := range []struct{ at, wing, blade float64 }{
		{0, 10, 40}, {.125, 50, 15}, {.25, 10, -10}, {.375, -30, 15}} {
		if up := wing.at(one.at); math.Abs(up-one.wing) > jointNear {
			t.Errorf("at %g s the wing is at %g, not %g", one.at, up, one.wing)
		}
		if turned := blade.at(one.at); math.Abs(turned-one.blade) > jointNear {
			t.Errorf("at %g s the blade is at %g, not %g", one.at, turned,
				one.blade)
		}
	}
}

// TestABeatTakesOverFromKeysWithinTheRange
//
//	tests: jointPath.at
//	behaviour: keys move a joint until its beat begins, nothing jumps, and
//	it never leaves its range
//	ft:id=manufacture.vehicle_joint.a_beat_takes_over
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABeatTakesOverFromKeysWithinTheRange(t *testing.T) {
	row := jointed(t, "", "base-pose: stood", "base-pose: stood\nclip: rise")
	wing := sideOf(t, row, "feather", 1).moves.links[1].paths[jointTurns]
	for at, want := range map[float64]float64{0: -40, .5: 10, 1: 60} {
		if got := wing.at(at); math.Abs(got-want) > jointNear {
			t.Errorf("at %g s it is at %g, not %g", at, got, want)
		}
	}
	const steps, second = 4000, 1000
	last := wing.at(0)
	for i := range steps {
		now := wing.at(float64(i) / second)
		if now < -40-jointNear || now > 60+jointNear ||
			math.Abs(now-last) > 2 {
			t.Fatalf("at %d ms it goes from %g to %g", i, last, now)
		}
		last = now
	}
}

// TestWhatMovesStaysInItsBoundsAndTheRestIsStill
//
//	tests: vehicleSwing.swept, vehicleProfile.carry
//	behaviour: every corner of what is made is inside the extent at every
//	time, what hangs on a moving joint moves, and nothing else does
//	ft:id=manufacture.vehicle_joint.the_swing_is_in_the_bounds
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestWhatMovesStaysInItsBoundsAndTheRestIsStill(t *testing.T) {
	row := Kind{name: "bench", how: jointed(t, "flight")}
	box, err := ExtentOf(row, Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	made, err := Make(row, Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	things, err := made.Things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	near := maths.V(jointNear, jointNear, jointNear)
	box = maths.NewBox(box.Min.Sub(near), box.Max.Add(near))
	moving := 0
	const steps, step = 50, 10 * time.Millisecond
	for _, one := range things {
		if one.Motion.At(0) != one.Motion.At(125*time.Millisecond) {
			moving++
		}
		for i := range steps {
			space := one.Motion.At(time.Duration(i) * step)
			var drawn massess.RoundPart
			roundFaces(&drawn, one.Shape, space)
			for _, face := range drawn.Faces {
				at := maths.NewBox(face[0], face[0])
				if held := enclosing(box, at); held != box {
					t.Fatalf("%v at step %d is outside %v", face[0], i, box)
				}
			}
		}
	}
	if moving != 2 {
		t.Errorf("%d things move, not the two feathers", moving)
	}
}

// TestAJointNoClipMovesMakesNothingNew
//
//	tests: vehicleProfile.mount
//	behaviour: a file with no clip playing is made of the same fused parts
//	as one that says where its mounts are outright
//	anti-test of: TestWhatMovesStaysInItsBoundsAndTheRestIsStill
//	ft:id=manufacture.vehicle_joint.a_still_joint_is_still
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAJointNoClipMovesMakesNothingNew(t *testing.T) {
	row := jointed(t, "")
	made, err := row.made(Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	if len(made.native) != 0 || len(made.parts) != len(row.parts) {
		t.Errorf("%d parts were fused and %d were not", len(made.parts),
			len(made.native))
	}
	socket := vehicleSocket{At: [3]float64{0, 1, 0}}
	if row.mounts["body"] != socket.frame(1) {
		t.Errorf("a plain mount was moved: %v", row.mounts["body"])
	}
}

// TestWhatIsLaidOnAMovingBodyGoesWithIt
//
//	tests: vehicleProfile.ride
//	behaviour: a box on a body's skin and a trace of it stay where they are
//	on the body, on both sides, when the sides are posed apart
//	ft:id=manufacture.vehicle_joint.what_is_laid_on_goes_too
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestWhatIsLaidOnAMovingBodyGoesWithIt(t *testing.T) {
	row := jointed(t, "flight", "turns: {port/thigh: 45}",
		"turns: {port/wing: -20}", "clip: beat", "clip: rise",
		"  - {name: cap,", `  - {name: hull, shape: body, mount: wing, mirror: true, at: [1,0,0], sections: [[-1,0.3,-0.3,0.3],[0,0.4,-0.4,0.4],[1,0.3,-0.3,0.3]]}
  - {name: rivet, shape: box, mirror: true, on: {part: hull, z: 0, out: 0.1}, size: [0.02,0.02,0.02]}
  - {name: plate, shape: trace, mirror: true, trace: {part: hull, view: top, oval: [0,0,0.1,0.1], out: 0.01, deep: 0.02}}
  - {name: cap,`, "turns: {wing: -40}", "turns: {wing: -40, port/wing: 0}")
	for _, name := range []string{"rivet", "plate"} {
		var held [2]maths.Vec
		for side, hand := range []float64{1, -1} {
			hull, laid := sideOf(t, row, "hull", hand), sideOf(t, row, name, hand)
			middle := laid.patchBounds.Min.Add(laid.patchBounds.Max).Scale(.5)
			held[side] = hull.frame.In(laid.frame.Out(middle))
			for _, at := range []time.Duration{0, time.Second,
				1700 * time.Millisecond} {
				now := hull.stoodAt(at).In(laid.stoodAt(at).Out(middle))
				if !now.Near(held[side], jointNear) {
					t.Errorf("%s slid on its body at %v: %v, not %v", name, at,
						now, held[side])
				}
			}
		}
		held[1].X *= -1
		if !held[0].Near(held[1], jointNear) {
			t.Errorf("%s is at %v to starboard and %v to port", name, held[0],
				held[1])
		}
	}
}

// TestAWingThatBeatsInItsShutCaseIsFound
//
//	tests: assess.SweptCriterion, ReadVehicleProfile
//	behaviour: a wing beaten under a case that no key opens is said to go
//	through it, by the names of both and of the joint, with a turn and a time
//	anti-test of: TestTheGuidesExamplesHaveNothingToAnswerFor
//	ft:id=manufacture.vehicle_joint.a_shut_case_is_found
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAWingThatBeatsInItsShutCaseIsFound(t *testing.T) {
	text := strings.Replace(massess.JointsExample, "case/hinge: 100, ", "", 1)
	row, err := ReadVehicleProfile("example.yaml", []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	said := ""
	for _, one := range found(t, row, massess.CodeSweptThrough) {
		said += one.Message + "\n" + one.Hint + "\n"
	}
	for _, want := range []string{"case#", "wing/pane#", "wing/root at",
		"degrees", " s, near [", "still clear"} {
		if !strings.Contains(said, want) {
			t.Errorf("nothing says %q:\n%s", want, said)
		}
	}
	if strings.Contains(said, "leg/") || strings.Contains(said, "thorax#") {
		t.Errorf("it blames what is clear:\n%s", said)
	}
}

// TestTheSchemaKnowsJointsAndClips
//
//	tests: jsonschema.Schema.Validate
//	behaviour: the schema takes the file the reader takes, and refuses a
//	beat with neither a rate nor a joint to follow
//	ft:id=manufacture.vehicle_joint.the_schema_knows_joints
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheSchemaKnowsJointsAndClips(t *testing.T) {
	schema, err := jsonschema.NewCompiler().Compile(
		filepath.Join("vehicles", "vehicle.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	for text, right := range map[string]bool{jointedFile: true, yachtFile: true,
		strings.Replace(jointedFile, "rate-hz: 2, ", "", 1): false} {
		var doc any
		if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
			t.Fatal(err)
		}
		if err := schema.Validate(doc); (err == nil) != right {
			t.Errorf("want it taken %v: %v", right, err)
		}
	}
}
