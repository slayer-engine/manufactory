// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"strings"
	"testing"
	"time"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// yachtFile is a small made-up boat with something of every kind that is
// placed: a body, a mirrored pair, one laid on, a trace and a hung lamp.
const yachtFile = `version: 1
name: yacht
paint: [0.1,0.1,0.1]
trim: [0.1,0.1,0.1]
root: ship
mounts:
  ship: {at: [0,0.5,0], joint: {axis: [0,0,1], least: -90, most: 90}}
  boom: {at: [0,1,0], joint: {axis: [0,1,0], least: -60, most: 60}}
base-pose: upright
poses:
  heeled: {turns: {ship: -90}}
  rocking: {clip: rock}
clips:
  rock: {beats: {ship: {rate-hz: 1, sweep: [-30,30]}, boom: {follows: ship, lead-deg: -60, sweep: [-20,20]}}}
parts:
  - {name: hull, shape: body, sections: [[-2,0.3,-0.3,0.3],[0,0.6,-0.4,0.4],[2,0.3,-0.3,0.3]]}
  - {name: stanchion, shape: box, mirror: true, at: [0.5,0,0], size: [0.1,0.4,0.1]}
  - {name: cleat, shape: box, mirror: true, on: {part: hull, z: 0.5, out: 0.2}, size: [0.05,0.05,0.05]}
  - {name: port-light, shape: trace, mirror: true, trace: {part: hull, view: side, oval: [0,0.1,0.1,0.06], out: 0.01, deep: 0.02}}
  - {name: spar, shape: box, mount: boom, at: [0,0,1], size: [0.1,0.1,2]}
`

// yachtLamp is the yacht with a lamp that names no mount.
var yachtLamp = strings.Replace(yachtFile, "parts:\n", "lamps: [{name: "+
	"masthead, at: [0,2,0], kelvin: 2700, strength: 1}]\nparts:\n", 1)

// sailed is the yacht in a pose, made.
func sailed(t *testing.T, text, pose string) (vehicleProfile, good) {
	t.Helper()
	spec, err := readVehicleSpec("yacht.yaml", []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	if spec, err = spec.posed(pose, ""); err != nil {
		t.Fatal(err)
	}
	row, err := spec.compile()
	if err != nil {
		t.Fatal(err)
	}
	made, err := row.made(Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	return row, made
}

// cornersAt are every corner of some things at a time, as they are drawn.
func cornersAt(things []thing.Thing, at time.Duration) []maths.Vec {
	var corners []maths.Vec
	for _, one := range things {
		var drawn massess.RoundPart
		roundFaces(&drawn, one.Shape, one.Motion.At(at))
		for _, face := range drawn.Faces {
			corners = append(corners, face[:]...)
		}
	}
	return corners
}

// afloat are a made thing's corners at a time.
func afloat(t *testing.T, made good, at time.Duration) []maths.Vec {
	t.Helper()
	things, err := made.Things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	return cornersAt(things, at)
}

// TestAYachtHeelsWhole
//
//	tests: vehicleProfile.leant
//	behaviour: with a root, all that names no mount leans with it, both sides
//	the same way, and its lamp too
//	ft:id=manufacture.vehicle_root.a_yacht_heels_whole
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAYachtHeelsWhole(t *testing.T) {
	_, upright := sailed(t, yachtLamp, "")
	row, heeled := sailed(t, yachtLamp, "heeled")
	before, after := afloat(t, upright, 0), afloat(t, heeled, 0)
	if len(before) == 0 || len(before) != len(after) {
		t.Fatalf("%d corners upright and %d heeled", len(before), len(after))
	}
	box, err := row.extent(Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	near := maths.V(jointNear, jointNear, jointNear)
	box = maths.NewBox(box.Min.Sub(near), box.Max.Add(near))
	for i, p := range before {
		// a quarter turn to starboard about (0, 0.5), worked by hand: what was
		// up is to starboard, and what was to starboard is down
		want := maths.V(p.Y-.5, .5-p.X, p.Z)
		if !after[i].Near(want, jointNear) {
			t.Fatalf("corner %d of %v is at %v, not %v", i, p, after[i], want)
		}
		if held := enclosing(box, maths.NewBox(want, want)); held != box {
			t.Fatalf("%v is outside %v", want, box)
		}
	}
	// two up the mast, which is now two to starboard of the root
	if at := heeled.lights[0].At(); !at.Near(maths.V(2, .5, 0), jointNear) {
		t.Errorf("the masthead lamp is at %v", at)
	}
	if boom, _ := VehicleMount(Kind{name: "yacht", how: row}, "boom"); !boom.
		Origin.Near(maths.V(1, .5, 0), jointNear) {
		t.Errorf("the boom's mount is at %v", boom.Origin)
	}
}

// TestAYachtRocksWithItsBoom
//
//	tests: vehicleProfile.leant
//	behaviour: under a root that a clip moves everything moves, a joint on it
//	moves on it besides, and the extent holds it all
//	ft:id=manufacture.vehicle_root.a_yacht_rocks
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAYachtRocksWithItsBoom(t *testing.T) {
	row, made := sailed(t, yachtFile, "rocking")
	things, err := made.Things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	box, err := row.extent(Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	near := maths.V(jointNear, jointNear, jointNear)
	box = maths.NewBox(box.Min.Sub(near), box.Max.Add(near))
	const steps, step = 20, 50 * time.Millisecond
	apart := map[maths.Subspace]bool{}
	for i := range steps {
		at := time.Duration(i) * step
		for _, p := range cornersAt(things, at) {
			if held := enclosing(box, maths.NewBox(p, p)); held != box {
				t.Fatalf("%v at %v is outside %v", p, at, box)
			}
		}
	}
	quarter := 250 * time.Millisecond // the furthest it leans to port
	for _, one := range things {
		if one.Motion.At(0) == one.Motion.At(quarter) {
			t.Error("something stayed upright")
		}
		apart[one.Motion.At(quarter)] = true
	}
	if len(apart) != 2 {
		t.Errorf("%d ways of going, not the ship's and the boom's", len(apart))
	}
}

// TestAWrongRootIsRefusedByName
//
//	tests: vehicleRig.checkRoot
//	behaviour: a root there is not, one hung on another, and a mirrored one
//	are refused, naming the root
//	anti-test of: TestAYachtHeelsWhole
//	ft:id=manufacture.vehicle_root.a_wrong_root_is_refused
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAWrongRootIsRefusedByName(t *testing.T) {
	for _, one := range []struct{ text, old, changed, want string }{
		{yachtFile, "root: ship", "root: keel", `the root is "keel", and there is no such mount`},
		{yachtFile, "ship: {at", "ship: {on: boom, at", `the root "ship" hangs on "boom"`},
		{yachtFile, "ship: {at", "ship: {mirror: true, at", `the root "ship" is mirrored`},
	} {
		text := strings.Replace(one.text, one.old, one.changed, 1)
		_, err := ReadVehicleProfile("yacht.yaml", []byte(text))
		if err == nil || !strings.Contains(err.Error(), one.want) {
			t.Errorf("%s: want a refusal saying %q, got %v", one.changed,
				one.want, err)
		}
	}
}

// TestWithNoRootNothingLeans
//
//	tests: vehicleProfile.madeAt
//	behaviour: the same file without a root is made where it was written,
//	though its ship is turned
//	anti-test of: TestAYachtHeelsWhole
//	ft:id=manufacture.vehicle_root.no_root_no_lean
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestWithNoRootNothingLeans(t *testing.T) {
	loose := strings.Replace(yachtFile, "root: ship\n", "", 1)
	row, turned := sailed(t, loose, "heeled")
	_, upright := sailed(t, loose, "")
	if row.root != nil || row.bounds != *turned.extent {
		t.Errorf("it has a root, or bounds not its own")
	}
	before, after := afloat(t, upright, 0), afloat(t, turned, 0)
	for i, p := range before {
		if after[i] != p {
			t.Fatalf("corner %d went from %v to %v", i, p, after[i])
		}
	}
}
