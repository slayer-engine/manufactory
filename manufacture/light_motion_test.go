// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
)

// benchLamps are a lamp on each wing of the bench, shining down, one on a
// foot that no clip moves, and one that names no mount.
const benchLamps = `lamps:
  - {name: tip, mount: wing, at: [2,0,0], aim: [0,-1,0], arc: 60, kelvin: 2700, strength: 1}
  - {name: port-tip, mount: port/wing, at: [-2,0,0], aim: [0,-1,0], arc: 60, kelvin: 2700, strength: 1}
  - {name: toe, mount: shin, at: [1,0,0], aim: [1,0,0], arc: 40, kelvin: 2700, strength: 1}
  - {name: loose, at: [0,3,0], kelvin: 2700, strength: 1}
parts:
`

// benchLit is the bench in flight, made, with its lamps.
func benchLit(t *testing.T) good {
	t.Helper()
	made, err := jointed(t, "flight", "parts:\n", benchLamps).made(Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// lightsAt are a made thing's lights at a place and a time.
func lightsAt(t *testing.T, made good, place maths.Subspace,
	at time.Duration) []AttachedLight {
	t.Helper()
	lights, err := PlaceLightsAt(made.Descriptions(), place, at)
	if err != nil {
		t.Fatal(err)
	}
	return lights
}

// TestALampOnAWingBeatsWithIt
//
//	tests: PlaceLightsAt, vehicleProfile.hangLamps
//	behaviour: a lamp on a beating wing is where the wing is and shines as it
//	leans, on both sides, at the top, the middle and the foot of the beat
//	ft:id=manufacture.light_motion.a_lamp_on_a_wing_beats_with_it
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALampOnAWingBeatsWithIt(t *testing.T) {
	made := benchLit(t)
	// the wing hangs at (0, 2) and beats twice a second from -30 to 50, so
	// it is at its middle at nought, and at its ends an eighth of a second
	// and three eighths after
	for at, degrees := range map[time.Duration]float64{0: 10,
		125 * time.Millisecond: 50, 375 * time.Millisecond: -30} {
		sin, cos := math.Sincos(degrees * maths.Degree)
		lights := lightsAt(t, made, maths.Local(), at)
		for i, hand := range []float64{1, -1} {
			place := maths.V(hand*2*cos, 2+2*sin, 0)
			if got := lights[i].At(); !got.Near(place, jointNear) {
				t.Errorf("hand %g at %v: the lamp is at %v, not %v", hand, at,
					got, place)
			}
			way := maths.V(hand*sin, -cos, 0)
			if got := lights[i].Toward(); !got.Near(way, jointNear) {
				t.Errorf("hand %g at %v: it shines to %v, not %v", hand, at,
					got, way)
			}
		}
	}
}

// TestALampThatStaysIsTheSameAtEveryMoment
//
//	tests: PlaceLightsAt
//	behaviour: under a clip that does not move them, a lamp on a posed mount
//	and one on none have no motion, and are to the bit what PlaceLights gives
//	anti-test of: TestALampOnAWingBeatsWithIt
//	ft:id=manufacture.light_motion.a_lamp_that_stays_is_the_same
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALampThatStaysIsTheSameAtEveryMoment(t *testing.T) {
	still := benchLit(t).Descriptions()[2:]
	if at := still[0].At(); !at.Near(maths.V(2, 2, 0), jointNear) {
		t.Errorf("the lamp is at %v, not on the foot", at)
	}
	place := maths.NewSubspace(maths.V(3, .1, -7),
		maths.Rotation(maths.YAxis, .3), 1.7)
	before, err := PlaceLights(still, place)
	if err != nil {
		t.Fatal(err)
	}
	for _, at := range []time.Duration{0, 125 * time.Millisecond, time.Hour} {
		after, err := PlaceLightsAt(still, place, at)
		if err != nil {
			t.Fatal(err)
		}
		for i, one := range after {
			was := before[i]
			if still[i].moves != nil || one.at != was.at ||
				one.toward != was.toward || one.beyond != was.beyond {
				t.Errorf("%s at %v is %v, not %v", one.name, at, one, was)
			}
		}
	}
	place.Scale = -1
	if _, err := PlaceLightsAt(still, place, 0); err == nil {
		t.Error("it took a place turned inside out")
	}
}

// TestAMastheadLampRocksWithItsYacht
//
//	tests: vehicleProfile.leant
//	behaviour: under a root that a clip moves a lamp goes with the root, and
//	one on a joint of it goes with both
//	ft:id=manufacture.light_motion.a_masthead_lamp_rocks
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAMastheadLampRocksWithItsYacht(t *testing.T) {
	text := strings.Replace(yachtLamp, "strength: 1}]", "strength: 1}, "+
		"{name: boom, mount: boom, at: [0,0,1], kelvin: 2700, strength: 1}]", 1)
	_, made := sailed(t, text, "rocking")
	if at := made.lights[0].At(); !at.Near(maths.V(0, 2.5, 0), jointNear) {
		t.Errorf("at nought the masthead lamp is at %v", at)
	}
	// a quarter of a second in, the ship leans 30 to port about (0, 0.5) and
	// the boom, a sixth of a beat behind, has swung 10
	lights := lightsAt(t, made, maths.Local(), 250*time.Millisecond)
	sin, cos := math.Sincos(30 * maths.Degree)
	out, along := math.Sincos(10 * maths.Degree)
	for i, want := range []maths.Vec{maths.V(-2*sin, .5+2*cos, 0),
		maths.V(out*cos-sin, .5+out*sin+cos, along)} {
		if at := lights[i].At(); !at.Near(want, jointNear) {
			t.Errorf("%s is at %v, not %v", lights[i].name, at, want)
		}
	}
}

// TestAThingPutDownKeepsItsMovingLamps
//
//	tests: good.placed, PlaceLights
//	behaviour: a thing placed and then lit at a time has its lamps where the
//	thing lit at that time and then placed has them, and a light once placed
//	stays there
//	ft:id=manufacture.light_motion.a_placed_thing_keeps_its_lamps
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAThingPutDownKeepsItsMovingLamps(t *testing.T) {
	made, at := benchLit(t), 125*time.Millisecond
	place := maths.NewSubspace(maths.V(3, .1, -7),
		maths.Rotation(maths.YAxis, .3), 1.7)
	put, err := made.placed(place)
	if err != nil {
		t.Fatal(err)
	}
	want := lightsAt(t, made, place, at)
	for i, one := range lightsAt(t, put, maths.Local(), at) {
		if !one.At().Near(want[i].At(), jointNear) ||
			!one.Toward().Near(want[i].Toward(), jointNear) {
			t.Errorf("%s is at %v, not %v", one.name, one.At(), want[i].At())
		}
	}
	again, err := PlaceLightsAt(want, maths.Local(), 375*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if again[0].At() != want[0].At() {
		t.Errorf("a placed light went from %v to %v", want[0].At(),
			again[0].At())
	}
}
