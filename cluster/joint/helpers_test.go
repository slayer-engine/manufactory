// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package joint_test

import (
	"errors"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/cluster/joint"
	"github.com/slayer-engine/manufactory/cluster/scale"
	"github.com/slayer-engine/manufactory/cluster/signal"
	"github.com/slayer-engine/scrith/maths"
)

// These tests need the bodies of package scale to pass: every expected
// value follows from scale's documented contract, that an even scale puts
// Least at Start and Most at Start plus Travel, and values between in
// proportion, held at the ends, and that a wrapping scale puts a value at
// Start plus 360 degrees for each Per.

// The tolerances these tests allow, each picked by the cluster work,
// 2026-12-14.
const (
	// poseTolerance is how far a posed point or direction may be from
	// where it is worked out to be, in metres or in unit lengths. It is
	// picked: float64 sines and cosines are good to about 1e-16, so 1e-9
	// is far above rounding, while one degree of error is 1.7e-2.
	poseTolerance = 1e-9

	// lengthTolerance is how far a slide's pose may be from the metres
	// worked out. It is picked: the lengths are about 1e-2 metres, so
	// 1e-12 is a picometre, far above rounding and far below a millimetre.
	lengthTolerance = 1e-12

	// numberTolerance is how far an angle in degrees, a length in
	// millimetres or a share turned may be from the number worked out. It
	// is picked: 1e-9 is far above float64 rounding for numbers of this
	// size and far below any fault a joint could make.
	numberTolerance = 1e-9
)

// The scales these tests read, each picked by the cluster work,
// 2026-12-14.
const (
	// scaleLeast and scaleMost are the values at the ends of the even
	// scales. Picked: nought and a hundred make the shares easy to work.
	scaleLeast = 0.0
	scaleMost  = 100.0

	// dialStart and dialTravel put the dial's Least at 135 degrees
	// anticlockwise of straight up and its Most at 135 clockwise, as a
	// speedometer does. Picked: the middle of the scale is straight up.
	dialStart  = -135.0
	dialTravel = 270.0

	// degreeTravel is a scale whose value is its own angle: Least 0 at
	// Start 0 and Most 360 at 360 degrees. Picked so that a value of 90 is
	// a quarter turn.
	degreeMost   = 360.0
	degreeTravel = 360.0

	// tapeTravel is the length of the tape scale in millimetres, for
	// values nought to a hundred. Picked: half the value range, so that a
	// value is not its own length.
	tapeTravel = 50.0

	// wrapPer is the value of a full turn of the wrapping scale. Picked: it
	// divides 360 evenly, so quarter turns fall on whole values.
	wrapPer = 60.0
)

// dialScale is the dial a needle reads: values 0 to 100 over 270 degrees,
// from 135 degrees anticlockwise of up to 135 clockwise.
func dialScale() scale.Scale {
	return scale.Scale{Least: scaleLeast, Most: scaleMost,
		Start: dialStart, Travel: dialTravel}
}

// degreeScale is a scale whose value is its own angle in degrees.
func degreeScale() scale.Scale {
	return scale.Scale{Least: scaleLeast, Most: degreeMost,
		Start: 0, Travel: degreeTravel}
}

// wrapScale is a hand that goes round and round, a turn for each wrapPer.
func wrapScale() scale.Scale {
	return scale.Scale{Per: wrapPer}
}

// tapeScale is a tape reading values 0 to 100 over 50 millimetres.
func tapeScale() scale.Scale {
	return scale.Scale{Least: scaleLeast, Most: scaleMost,
		Start: 0, Travel: tapeTravel}
}

// backwardsTape is the tape scale run the other way: Most is 50
// millimetres below Least.
func backwardsTape() scale.Scale {
	return scale.Scale{Least: scaleLeast, Most: scaleMost,
		Start: 0, Travel: -tapeTravel}
}

// unreadableScale is a scale that does not validate: its Least is not
// below its Most.
func unreadableScale() scale.Scale {
	return scale.Scale{Least: scaleMost, Most: scaleMost,
		Start: 0, Travel: tapeTravel}
}

// Trigonometry worked out by hand, each defined by the angle it is the
// sine or cosine of, to the digits a float64 holds.
const (
	sin1  = 0.01745240643728351 // sine of 1 degree
	cos1  = 0.9998476951563913  // cosine of 1 degree
	sin10 = 0.17364817766693033 // sine of 10 degrees
	cos10 = 0.984807753012208   // cosine of 10 degrees
	sin20 = 0.3420201433256687  // sine of 20 degrees
	cos20 = 0.9396926207859084  // cosine of 20 degrees
	sin30 = 0.5                 // sine of 30 degrees, exactly
	cos30 = 0.8660254037844386  // cosine of 30 degrees, root three over two
	sin36 = 0.5877852522924731  // sine of 36 degrees, a tenth of a turn
	cos36 = 0.8090169943749475  // cosine of 36 degrees, (1 + root 5) / 4
	sin72 = 0.9510565162951535  // sine of 72 degrees, a fifth of a turn
	cos72 = 0.30901699437494745 // cosine of 72 degrees, (root 5 - 1) / 4
	sin45 = 0.7071067811865476  // sine and cosine of 45 degrees
	sin90 = 1.0                 // sine of 90 degrees, cosine of nought
	none  = 0.0                 // sine of nought, cosine of 90 degrees
	whole = 1.0                 // a unit length
	two   = 2.0                 // a length of two, a probe
	three = 3.0                 // a length of three, a probe
)

// probePoints are points the tests send through a pose to see that it
// leaves them as they are. Picked by the cluster work, 2026-12-14: one
// on each axis and one off all three, so that a turn about any axis
// moves at least one of them.
var probePoints = []maths.Vec{
	maths.V(whole, none, none), maths.V(none, whole, none),
	maths.V(none, none, whole), maths.V(whole, two, three),
}

// fixed is a signal that holds one value at every time.
type fixed float64

// At is the held value, whatever the time.
func (value fixed) At(time.Duration) float64 { return float64(value) }

// stepped is a signal that is before until the time at, and after from
// then on.
type stepped struct {
	before, after float64
	at            time.Duration
}

// At is before until the step and after from the step on.
func (steps stepped) At(t time.Duration) float64 {
	if t < steps.at {
		return steps.before
	}
	return steps.after
}

// holding is an attitude signal that holds one attitude at every time.
type holding struct {
	attitude signal.Attitude
}

// At is the held attitude, whatever the time.
func (held holding) At(time.Duration) signal.Attitude { return held.attitude }

// sends fails the test when the pose does not take the point to want,
// within the distance given.
func sends(test *testing.T, pose maths.Subspace, point, want maths.Vec,
	within float64) {
	test.Helper()
	if got := pose.Out(point); !got.Near(want, within) {
		test.Errorf("pose sends %v to %v, want %v", point, got, want)
	}
}

// faces fails the test when the pose does not turn the direction to
// want, within the distance given.
func faces(test *testing.T, pose maths.Subspace, direction, want maths.Vec,
	within float64) {
	test.Helper()
	if got := pose.Orientation.Out(direction); !got.Near(want, within) {
		test.Errorf("pose turns direction %v to %v, want %v", direction, got,
			want)
	}
}

// asMade fails the test when the pose moves or turns anything: each probe
// point goes where it was, and each probe direction faces as it did.
func asMade(test *testing.T, pose maths.Subspace) {
	test.Helper()
	for _, probe := range probePoints {
		sends(test, pose, probe, probe, poseTolerance)
		faces(test, pose, probe, probe, poseTolerance)
	}
}

// refused fails the test when the error is nil or is not an ErrJoint.
func refused(test *testing.T, name string, err error) {
	test.Helper()
	if err == nil {
		test.Errorf("%s was not refused", name)
	} else if !errors.Is(err, joint.ErrJoint) {
		test.Errorf("%s refused with %v, which is not an ErrJoint", name,
			err)
	}
}

// accepted fails the test when the error is not nil.
func accepted(test *testing.T, name string, err error) {
	test.Helper()
	if err != nil {
		test.Errorf("%s was refused: %v", name, err)
	}
}
