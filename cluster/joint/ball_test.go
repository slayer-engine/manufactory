// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package joint_test

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/cluster/joint"
	"github.com/slayer-engine/manufactory/cluster/signal"
	"github.com/slayer-engine/scrith/maths"
)

// What the ball tests read and ask, each picked by the cluster work,
// 2026-12-14, unless it says it is defined.
const (
	// ballTime is the time asked of a ball that follows an attitude
	// holding still. Picked: any time will do.
	ballTime = 3 * time.Second

	// pitchTen is the pitch the tests use, in degrees. Picked: small, as a
	// craft's pitch is, and not a special angle, so that a wrong sign or a
	// swapped sine and cosine shows.
	pitchTen = 10.0

	// rollThirty is the roll the tests use, in degrees. Picked: thirty
	// has the exact sine one half, and is not a special angle for pitch.
	rollThirty = 30.0

	// gainOne is a gain of one, the ball turning a degree for a degree of
	// pitch. Defined: a gain of nought is read as this.
	gainOne = 1.0

	// gainTwo is a gain of two. Picked: doubling is easy to see.
	gainTwo = 2.0

	// gainHalf is a gain that is not a whole number. Picked: half.
	gainHalf = 0.5

	// pitchOne is one degree of pitch. Picked: the least a test of level
	// flight tells from level, 1.7e-2 of a unit at the point faced, far
	// above the tolerance.
	pitchOne = 1.0

	// tinyGain is a gain just below nought. Picked: the nearest bad gain
	// to nought that is not nought.
	tinyGain = -1e-9
)

// ballAt is the ball's pose at ballTime for a craft held at a pitch and a
// roll, in degrees, with the gain given.
func ballAt(pitch, roll, gain float64) maths.Subspace {
	ball := joint.Ball{
		Of:        holding{signal.Attitude{Pitch: pitch, Roll: roll}},
		PitchGain: gain}
	return ball.At(ballTime)
}

// TestLevelFlightLeavesTheBallAsMade
//
//	tests: Ball.At
//	behaviour: with no pitch and no roll the ball is turned by nothing and not moved
//	added: 2026-12-14
//
//	ft:id=cluster.joint.ball.level_flight_leaves_the_ball_as_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestLevelFlightLeavesTheBallAsMade(test *testing.T) {
	// Worked by hand: a ball turned by nought about x and nought about z
	// is not turned, so every point and direction is where it was.
	asMade(test, ballAt(0, 0, 0))
}

// TestAPitchOfOneDegreeIsNotLevelFlight
//
//	tests: Ball.At
//	behaviour: one degree of pitch moves the point facing out down by the sine of a degree
//	anti-test of: TestLevelFlightLeavesTheBallAsMade
//	added: 2026-12-14
//
//	ft:id=cluster.joint.ball.a_pitch_of_one_degree_is_not_level_flight
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPitchOfOneDegreeIsNotLevelFlight(test *testing.T) {
	// Worked by hand: at pitch 1 degree the direction along z faces
	// (0, -sin 1, cos 1) = (0, -0.01745, 0.99985), which is not (0,0,1).
	faces(test, ballAt(pitchOne, 0, 0), maths.ZAxis,
		maths.V(none, -sin1, cos1), poseTolerance)
}

// TestPitchAloneTurnsTheFacingPointDown
//
//	tests: Ball.At
//	behaviour: a pitch of ten degrees turns the point facing out down, about x, and moves nothing
//	added: 2026-12-14
//
//	ft:id=cluster.joint.ball.pitch_alone_turns_the_facing_point_down
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestPitchAloneTurnsTheFacingPointDown(test *testing.T) {
	// Worked by hand: the turn is about x by 10 degrees, nose up. The
	// direction z goes to (0, -sin 10, cos 10) = (0, -0.1736, 0.9848); the
	// direction y goes to (0, cos 10, sin 10); the direction x is not
	// moved. The origin is not moved.
	pose := ballAt(pitchTen, 0, 0)
	faces(test, pose, maths.ZAxis, maths.V(none, -sin10, cos10),
		poseTolerance)
	faces(test, pose, maths.YAxis, maths.V(none, cos10, sin10),
		poseTolerance)
	faces(test, pose, maths.XAxis, maths.XAxis, poseTolerance)
	sends(test, pose, maths.V(none, none, none), maths.V(none, none, none),
		poseTolerance)
}

// TestANoseDownPitchTurnsTheFacingPointUp
//
//	tests: Ball.At
//	behaviour: a pitch of minus ten degrees turns the point facing out up, not down
//	anti-test of: TestPitchAloneTurnsTheFacingPointDown
//	added: 2026-12-14
//
//	ft:id=cluster.joint.ball.a_nose_down_pitch_turns_the_facing_point_up
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANoseDownPitchTurnsTheFacingPointUp(test *testing.T) {
	// Worked by hand: at pitch -10 degrees z goes to
	// (0, -sin(-10), cos(-10)) = (0, sin 10, cos 10) = (0, 0.1736, 0.9848).
	faces(test, ballAt(-pitchTen, 0, 0), maths.ZAxis,
		maths.V(none, sin10, cos10), poseTolerance)
}

// TestRollAloneTurnsTheBallAnticlockwiseAboutZ
//
//	tests: Ball.At
//	behaviour: a roll of thirty degrees leaves z where it was and turns x anticlockwise
//	added: 2026-12-14
//
//	ft:id=cluster.joint.ball.roll_alone_turns_the_ball_anticlockwise_about_z
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestRollAloneTurnsTheBallAnticlockwiseAboutZ(test *testing.T) {
	// Worked by hand: the turn is about z, anticlockwise seen from in
	// front, by 30 degrees. The direction z is not moved. The direction x
	// goes to (cos 30, sin 30, 0) = (0.8660, 0.5, 0); the direction y goes
	// to (-sin 30, cos 30, 0) = (-0.5, 0.8660, 0).
	pose := ballAt(0, rollThirty, 0)
	faces(test, pose, maths.ZAxis, maths.ZAxis, poseTolerance)
	faces(test, pose, maths.XAxis, maths.V(cos30, sin30, none),
		poseTolerance)
	faces(test, pose, maths.YAxis, maths.V(-sin30, cos30, none),
		poseTolerance)
}

// TestALeftSideDownRollTurnsTheBallClockwise
//
//	tests: Ball.At
//	behaviour: a roll of minus thirty degrees turns x clockwise, down, not up
//	anti-test of: TestRollAloneTurnsTheBallAnticlockwiseAboutZ
//	added: 2026-12-14
//
//	ft:id=cluster.joint.ball.a_left_side_down_roll_turns_the_ball_clockwise
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALeftSideDownRollTurnsTheBallClockwise(test *testing.T) {
	// Worked by hand: at roll -30 degrees x goes to
	// (cos(-30), sin(-30), 0) = (cos 30, -sin 30, 0) = (0.8660, -0.5, 0).
	faces(test, ballAt(0, -rollThirty, 0), maths.XAxis,
		maths.V(cos30, -sin30, none), poseTolerance)
}

// TestPitchThenRollFacesTheFormulaInTheDocumentation
//
//	tests: Ball.At
//	behaviour: with pitch and roll together z faces (sin p sin r, -sin p cos r, cos p)
//	added: 2026-12-14
//
//	ft:id=cluster.joint.ball.pitch_then_roll_faces_the_formula_in_the_documentation
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestPitchThenRollFacesTheFormulaInTheDocumentation(test *testing.T) {
	// Worked by hand, p = 10 and r = 30. z faces
	// (sin 10 sin 30, -sin 10 cos 30, cos 10) = (0.0868, -0.1504, 0.9848).
	// Pitch first, then roll: y goes by pitch to (0, cos 10, sin 10), and
	// by roll to (-cos 10 sin 30, cos 10 cos 30, sin 10) = (-0.4924,
	// 0.8529, 0.1736). The pitch leaves x alone and the roll turns it to
	// (cos 30, sin 30, 0).
	pose := ballAt(pitchTen, rollThirty, 0)
	faces(test, pose, maths.ZAxis,
		maths.V(sin10*sin30, -sin10*cos30, cos10), poseTolerance)
	faces(test, pose, maths.YAxis,
		maths.V(-cos10*sin30, cos10*cos30, sin10), poseTolerance)
	faces(test, pose, maths.XAxis, maths.V(cos30, sin30, none),
		poseTolerance)
}

// TestTheOtherSignsOfPitchAndRollMirrorTheFacingPoint
//
//	tests: Ball.At
//	behaviour: roll the other way or pitch the other way flips a part of where z faces
//	anti-test of: TestPitchThenRollFacesTheFormulaInTheDocumentation
//	added: 2026-12-14
//
//	ft:id=cluster.joint.ball.the_other_signs_of_pitch_and_roll_mirror_the_facing_point
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheOtherSignsOfPitchAndRollMirrorTheFacingPoint(test *testing.T) {
	// Worked by hand from the formula (sin p sin r, -sin p cos r, cos p).
	// p = 10, r = -30: (-sin 10 sin 30, -sin 10 cos 30, cos 10), as the
	// sine of -30 is -sin 30 and its cosine is cos 30. p = -10, r = 30:
	// (-sin 10 sin 30, sin 10 cos 30, cos 10).
	faces(test, ballAt(pitchTen, -rollThirty, 0), maths.ZAxis,
		maths.V(-sin10*sin30, -sin10*cos30, cos10), poseTolerance)
	faces(test, ballAt(-pitchTen, rollThirty, 0), maths.ZAxis,
		maths.V(-sin10*sin30, sin10*cos30, cos10), poseTolerance)
}

// TestAPitchGainOfNoughtIsAGainOfOne
//
//	tests: Ball.At
//	behaviour: a gain of nought turns the ball by the pitch itself, as a gain of one does
//	added: 2026-12-14
//
//	ft:id=cluster.joint.ball.a_pitch_gain_of_nought_is_a_gain_of_one
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPitchGainOfNoughtIsAGainOfOne(test *testing.T) {
	// Worked by hand: at a gain of one the ball turns 10 degrees for 10
	// degrees of pitch, so z goes to (0, -sin 10, cos 10).
	want := maths.V(none, -sin10, cos10)
	faces(test, ballAt(pitchTen, 0, 0), maths.ZAxis, want, poseTolerance)
	faces(test, ballAt(pitchTen, 0, gainOne), maths.ZAxis, want,
		poseTolerance)
}

// TestAGainOfTwoDoublesThePitchTurnButNotTheRoll
//
//	tests: Ball.At
//	behaviour: a gain of two turns the ball twenty degrees for ten of pitch, roll unchanged
//	anti-test of: TestAPitchGainOfNoughtIsAGainOfOne
//	added: 2026-12-14
//
//	ft:id=cluster.joint.ball.a_gain_of_two_doubles_the_pitch_turn_but_not_the_roll
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAGainOfTwoDoublesThePitchTurnButNotTheRoll(test *testing.T) {
	// Worked by hand: at a gain of two, 10 degrees of pitch turn the ball
	// 20 degrees, so z goes to (0, -sin 20, cos 20). The gain is for pitch
	// alone: 30 degrees of roll still turns x to (cos 30, sin 30, 0). A gain
	// of a half turns 5 degrees, which is not one: it is not (0,-sin 10,
	// cos 10).
	faces(test, ballAt(pitchTen, 0, gainTwo), maths.ZAxis,
		maths.V(none, -sin20, cos20), poseTolerance)
	faces(test, ballAt(0, rollThirty, gainTwo), maths.XAxis,
		maths.V(cos30, sin30, none), poseTolerance)
	got := ballAt(pitchTen, 0, gainHalf).Orientation.Out(maths.ZAxis)
	if got.Near(maths.V(none, -sin10, cos10), poseTolerance) {
		test.Errorf("a gain of a half turned the ball as a gain of one: %v",
			got)
	}
}

// TestABallThatCannotBeFollowedStaysAsMade
//
//	tests: Ball.At
//	behaviour: a ball with no attitude, or a gain below nought, is the identity pose
//	added: 2026-12-14
//
//	ft:id=cluster.joint.ball.a_ball_that_cannot_be_followed_stays_as_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallThatCannotBeFollowedStaysAsMade(test *testing.T) {
	// Worked by hand: an invalid ball is as made, so every point goes where
	// it was and every direction faces as it did, though a valid ball held
	// at 10 degrees of pitch would be turned.
	attitude := holding{signal.Attitude{Pitch: pitchTen, Roll: rollThirty}}
	for _, row := range []struct {
		name string
		ball joint.Ball
	}{
		{"no attitude", joint.Ball{Of: nil}},
		{"gain below nought", joint.Ball{Of: attitude, PitchGain: -gainOne}},
	} {
		test.Run(row.name, func(test *testing.T) {
			asMade(test, row.ball.At(ballTime))
		})
	}
}

// TestABallThatCanBeFollowedDoesNotStayAsMade
//
//	tests: Ball.At
//	behaviour: the same attitude on a ball with a gain of one turns the ball
//	anti-test of: TestABallThatCannotBeFollowedStaysAsMade
//	added: 2026-12-14
//
//	ft:id=cluster.joint.ball.a_ball_that_can_be_followed_does_not_stay_as_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallThatCanBeFollowedDoesNotStayAsMade(test *testing.T) {
	// Worked by hand: at 10 degrees of pitch and a gain of one z goes to
	// (0, -sin 10, cos 10) when no roll is held, which is not (0,0,1).
	faces(test, ballAt(pitchTen, 0, gainOne), maths.ZAxis,
		maths.V(none, -sin10, cos10), poseTolerance)
}

// TestABallWithAnAttitudeAndANoughtOrPositiveGainValidates
//
//	tests: Ball.Validate
//	behaviour: a ball with an attitude and a gain of nought, one or two is accepted
//	added: 2026-12-14
//
//	ft:id=cluster.joint.ball.a_ball_with_an_attitude_and_a_nought_or_positive_gain_validates
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallWithAnAttitudeAndANoughtOrPositiveGainValidates(
	test *testing.T) {
	attitude := holding{signal.Attitude{}}
	for _, gain := range []float64{0, gainOne, gainTwo} {
		accepted(test, "ball with a gain",
			joint.Ball{Of: attitude, PitchGain: gain}.Validate())
	}
}

// TestABallWithNoAttitudeOrABadGainIsRefused
//
//	tests: Ball.Validate
//	behaviour: no attitude, a gain just below nought, or one that is not finite, is refused
//	anti-test of: TestABallWithAnAttitudeAndANoughtOrPositiveGainValidates
//	added: 2026-12-14
//
//	ft:id=cluster.joint.ball.a_ball_with_no_attitude_or_a_bad_gain_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallWithNoAttitudeOrABadGainIsRefused(test *testing.T) {
	attitude := holding{signal.Attitude{}}
	refused(test, "ball with no attitude",
		joint.Ball{Of: nil, PitchGain: gainOne}.Validate())
	for _, gain := range []float64{tinyGain, -gainOne, math.NaN(),
		math.Inf(1)} {
		refused(test, "ball with a bad gain",
			joint.Ball{Of: attitude, PitchGain: gain}.Validate())
	}
}
