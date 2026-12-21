// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package joint_test

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/cluster/joint"
	"github.com/slayer-engine/manufactory/cluster/scale"
	"github.com/slayer-engine/scrith/maths"
)

// What the turn tests read and ask, each picked by the cluster work,
// 2026-12-14, unless it says it is defined.
const (
	// turnTime is the time asked of a turn that follows a signal holding
	// still. Picked: any time will do, so a time after the start.
	turnTime = 3 * time.Second

	// turnStepAt is when the stepped signal changes. Picked: well after the
	// start, so that times on both sides of it are plain.
	turnStepAt = 5 * time.Second

	// turnBefore and turnAfter are a second either side of the step.
	turnBefore = turnStepAt - time.Second
	turnAfter  = turnStepAt + time.Second

	// The values read on the dial scale, nought to a hundred. Picked: the
	// ends, the middle, and a quarter of the way.
	valueQuarter = 25.0
	valueMiddle  = 50.0

	// valueUnder and valueOver are past the ends of the dial scale. Picked:
	// half a range beyond each end.
	valueUnder = -50.0
	valueOver  = 150.0

	// Where the dial scale puts those values, in degrees, worked by hand
	// from Start -135 and Travel 270 over a range of 100:
	// Least is at -135; a quarter is -135 + 0.25 * 270 = -135 + 67.5 =
	// -67.5; the middle is -135 + 0.5 * 270 = 0; Most is -135 + 270 = 135.
	angleAtLeast   = -135.0
	angleAtQuarter = -67.5
	angleAtMiddle  = 0.0
	angleAtMost    = 135.0

	// valueWrapped is a value of a turn and a half of the wrapping scale.
	// Picked: 90 is one and a half times wrapPer of 60. Worked by hand:
	// 360 degrees for each Per puts it at 360 * 90 / 60 = 540 degrees.
	valueWrapped = 90.0
	angleWrapped = 540.0

	// valueWrapThree is three quarters of wrapPer, picked. Worked by
	// hand: 360 * 45 / 60 = 270 degrees, a turn of three quarters.
	valueWrapThree = 45.0

	// The turns of the degree scale, in degrees, where the value is the
	// angle. Defined: a quarter turn is 90 degrees, a half is 180 and
	// three quarters 270.
	quarterTurn      = 90.0
	halfTurn         = 180.0
	threeQuarterTurn = 270.0
	noTurn           = 0.0
)

// TestTheAngleIsWhereTheScalePutsTheValue
//
//	tests: Turn.Angle
//	behaviour: the angle is where the scale puts the value, round and round if it wraps
//	added: 2026-12-14
//
//	ft:id=cluster.joint.turn.the_angle_is_where_the_scale_puts_the_value
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheAngleIsWhereTheScalePutsTheValue(test *testing.T) {
	for _, row := range []struct {
		name  string
		scale scale.Scale
		value float64
		want  float64
	}{
		{"dial at least", dialScale(), scaleLeast, angleAtLeast},
		{"dial at a quarter", dialScale(), valueQuarter, angleAtQuarter},
		{"dial at the middle", dialScale(), valueMiddle, angleAtMiddle},
		{"dial at most", dialScale(), scaleMost, angleAtMost},
		{"wrapping scale", wrapScale(), valueWrapped, angleWrapped},
	} {
		turn := joint.Turn{Scale: row.scale, Of: fixed(row.value)}
		got := turn.Angle(turnTime)
		if math.Abs(got-row.want) > numberTolerance {
			test.Errorf("%s: angle %v, want %v", row.name, got, row.want)
		}
	}
}

// TestTheAngleStaysAtTheEndsForValuesBeyondThem
//
//	tests: Turn.Angle
//	behaviour: a value past either end of an even scale gives the angle of that end
//	anti-test of: TestTheAngleIsWhereTheScalePutsTheValue
//	added: 2026-12-14
//
//	ft:id=cluster.joint.turn.the_angle_stays_at_the_ends_for_values_beyond_them
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheAngleStaysAtTheEndsForValuesBeyondThem(test *testing.T) {
	// Worked by hand: a value below Least falls where Least does, which is
	// -135 degrees, and one above Most falls where Most does, 135 degrees.
	for _, row := range []struct {
		name  string
		value float64
		want  float64
	}{
		{"under least", valueUnder, angleAtLeast},
		{"over most", valueOver, angleAtMost},
	} {
		turn := joint.Turn{Scale: dialScale(), Of: fixed(row.value)}
		got := turn.Angle(turnTime)
		if math.Abs(got-row.want) > numberTolerance {
			test.Errorf("%s: angle %v, want %v", row.name, got, row.want)
		}
	}
}

// TestTheAngleFollowsTheSignalAfterItChanges
//
//	tests: Turn.Angle
//	behaviour: after the signal steps up the angle is where the scale puts the new value
//	added: 2026-12-14
//
//	ft:id=cluster.joint.turn.the_angle_follows_the_signal_after_it_changes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheAngleFollowsTheSignalAfterItChanges(test *testing.T) {
	// Worked by hand: after the step the value is 100, which the dial puts
	// at 135 degrees.
	steps := stepped{before: valueQuarter, after: scaleMost, at: turnStepAt}
	turn := joint.Turn{Scale: dialScale(), Of: steps}
	got := turn.Angle(turnAfter)
	if math.Abs(got-angleAtMost) > numberTolerance {
		test.Errorf("angle after the step %v, want %v", got, angleAtMost)
	}
}

// TestTheAngleIsTheEarlierOneBeforeTheSignalChanges
//
//	tests: Turn.Angle
//	behaviour: before the signal steps up the angle is where the scale puts the old value
//	anti-test of: TestTheAngleFollowsTheSignalAfterItChanges
//	added: 2026-12-14
//
//	ft:id=cluster.joint.turn.the_angle_is_the_earlier_one_before_the_signal_changes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheAngleIsTheEarlierOneBeforeTheSignalChanges(test *testing.T) {
	// Worked by hand: before the step the value is 25, which the dial puts
	// at -135 + 0.25 * 270 = -67.5 degrees.
	steps := stepped{before: valueQuarter, after: scaleMost, at: turnStepAt}
	turn := joint.Turn{Scale: dialScale(), Of: steps}
	got := turn.Angle(turnBefore)
	if math.Abs(got-angleAtQuarter) > numberTolerance {
		test.Errorf("angle before the step %v, want %v", got,
			angleAtQuarter)
	}
}

// TestAQuarterTurnPointsAPartMadeUpAlongPlusX
//
//	tests: Turn.At
//	behaviour: turned clockwise from in front, a part made along y points along x then minus y
//	added: 2026-12-14
//
//	ft:id=cluster.joint.turn.a_quarter_turn_points_a_part_made_up_along_plus_x
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAQuarterTurnPointsAPartMadeUpAlongPlusX(test *testing.T) {
	// Worked by hand: seen from +z, clockwise takes up to the right. Up is
	// (0,1,0). At 90 degrees it is (1,0,0), at 180 it is (0,-1,0). The
	// wrapping scale at value 90 is 540 degrees, a turn and a half, which
	// is the same place as 180 degrees.
	up := maths.V(none, whole, none)
	for _, row := range []struct {
		name  string
		scale scale.Scale
		value float64
		want  maths.Vec
	}{
		{"quarter turn", degreeScale(), quarterTurn,
			maths.V(whole, none, none)},
		{"half turn", degreeScale(), halfTurn,
			maths.V(none, -whole, none)},
		{"turn and a half", wrapScale(), valueWrapped,
			maths.V(none, -whole, none)},
	} {
		pose := joint.Turn{Scale: row.scale, Of: fixed(row.value)}.At(turnTime)
		sends(test, pose, up, row.want, poseTolerance)
		faces(test, pose, up, row.want, poseTolerance)
	}
}

// TestThreeQuartersAroundPointsAPartMadeUpAlongMinusX
//
//	tests: Turn.At
//	behaviour: no turn leaves the part up, and three quarters round points it along minus x
//	anti-test of: TestAQuarterTurnPointsAPartMadeUpAlongPlusX
//	added: 2026-12-14
//
//	ft:id=cluster.joint.turn.three_quarters_around_points_a_part_made_up_along_minus_x
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestThreeQuartersAroundPointsAPartMadeUpAlongMinusX(test *testing.T) {
	// Worked by hand: no turn leaves up at (0,1,0). Clockwise 270 degrees
	// is anticlockwise 90, which takes up to the left, (-1,0,0). The
	// wrapping scale at value 45 is 270 degrees.
	up := maths.V(none, whole, none)
	for _, row := range []struct {
		name  string
		scale scale.Scale
		value float64
		want  maths.Vec
	}{
		{"no turn", degreeScale(), noTurn, maths.V(none, whole, none)},
		{"three quarters", degreeScale(), threeQuarterTurn,
			maths.V(-whole, none, none)},
		{"three quarters of Per", wrapScale(), valueWrapThree,
			maths.V(-whole, none, none)},
	} {
		pose := joint.Turn{Scale: row.scale, Of: fixed(row.value)}.At(turnTime)
		sends(test, pose, up, row.want, poseTolerance)
		faces(test, pose, up, row.want, poseTolerance)
	}
}

// TestATurnDoesNotMoveTheOriginOrTheZAxis
//
//	tests: Turn.At
//	behaviour: a turn about z leaves the origin and the z axis where they were
//	added: 2026-12-14
//
//	ft:id=cluster.joint.turn.a_turn_does_not_move_the_origin_or_the_z_axis
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATurnDoesNotMoveTheOriginOrTheZAxis(test *testing.T) {
	// Worked by hand: a turn about z moves no point on z, whatever the
	// angle, and the pose is not moved, so the origin is (0,0,0).
	origin := maths.V(none, none, none)
	along := maths.V(none, none, whole)
	for _, value := range []float64{quarterTurn, halfTurn} {
		pose := joint.Turn{Scale: degreeScale(), Of: fixed(value)}.At(turnTime)
		sends(test, pose, origin, origin, poseTolerance)
		sends(test, pose, along, along, poseTolerance)
		faces(test, pose, along, along, poseTolerance)
	}
}

// TestATurnDoesMoveAPointOffTheZAxis
//
//	tests: Turn.At
//	behaviour: a point on x moves down when the part turns a quarter clockwise
//	anti-test of: TestATurnDoesNotMoveTheOriginOrTheZAxis
//	added: 2026-12-14
//
//	ft:id=cluster.joint.turn.a_turn_does_move_a_point_off_the_z_axis
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATurnDoesMoveAPointOffTheZAxis(test *testing.T) {
	// Worked by hand: seen from +z, clockwise takes right to down: the
	// point (1,0,0) goes to (0,-1,0) at 90 degrees.
	pose := joint.Turn{Scale: degreeScale(), Of: fixed(quarterTurn)}.
		At(turnTime)
	sends(test, pose, maths.V(whole, none, none),
		maths.V(none, -whole, none), poseTolerance)
}

// TestATurnThatCannotBeReadStaysAsMade
//
//	tests: Turn.At
//	behaviour: a turn with no signal or with a scale that cannot be read is the identity pose
//	added: 2026-12-14
//
//	ft:id=cluster.joint.turn.a_turn_that_cannot_be_read_stays_as_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATurnThatCannotBeReadStaysAsMade(test *testing.T) {
	// Worked by hand: an invalid turn is as made, so every point goes
	// where it was and every direction faces as it did.
	for _, row := range []struct {
		name string
		turn joint.Turn
	}{
		{"no signal", joint.Turn{Scale: degreeScale(), Of: nil}},
		{"unreadable scale", joint.Turn{Scale: unreadableScale(),
			Of: fixed(quarterTurn)}},
	} {
		test.Run(row.name, func(test *testing.T) {
			asMade(test, row.turn.At(turnTime))
		})
	}
}

// TestATurnThatCanBeReadDoesNotStayAsMade
//
//	tests: Turn.At
//	behaviour: the same turn with a signal and a readable scale turns the part
//	anti-test of: TestATurnThatCannotBeReadStaysAsMade
//	added: 2026-12-14
//
//	ft:id=cluster.joint.turn.a_turn_that_can_be_read_does_not_stay_as_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATurnThatCanBeReadDoesNotStayAsMade(test *testing.T) {
	// Worked by hand: at 90 degrees up (0,1,0) goes to (1,0,0), which is
	// not where it was.
	pose := joint.Turn{Scale: degreeScale(), Of: fixed(quarterTurn)}.
		At(turnTime)
	sends(test, pose, maths.V(none, whole, none),
		maths.V(whole, none, none), poseTolerance)
}

// TestATurnWithASignalAndAReadableScaleValidates
//
//	tests: Turn.Validate
//	behaviour: a turn with a signal and a readable scale, even a wrapping one, is accepted
//	added: 2026-12-14
//
//	ft:id=cluster.joint.turn.a_turn_with_a_signal_and_a_readable_scale_validates
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATurnWithASignalAndAReadableScaleValidates(test *testing.T) {
	accepted(test, "dial turn",
		joint.Turn{Scale: dialScale(), Of: fixed(valueMiddle)}.Validate())
	accepted(test, "wrapping turn",
		joint.Turn{Scale: wrapScale(), Of: fixed(valueMiddle)}.Validate())
}

// TestATurnWithNoSignalOrAnUnreadableScaleIsRefused
//
//	tests: Turn.Validate
//	behaviour: the nearest bad turns, no signal and a scale with Least not below Most, are refused
//	anti-test of: TestATurnWithASignalAndAReadableScaleValidates
//	added: 2026-12-14
//
//	ft:id=cluster.joint.turn.a_turn_with_no_signal_or_an_unreadable_scale_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATurnWithNoSignalOrAnUnreadableScaleIsRefused(test *testing.T) {
	refused(test, "turn with no signal",
		joint.Turn{Scale: dialScale(), Of: nil}.Validate())
	refused(test, "turn on an unreadable scale",
		joint.Turn{Scale: unreadableScale(),
			Of: fixed(valueMiddle)}.Validate())
}
