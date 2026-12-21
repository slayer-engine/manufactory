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

// What the roll tests read and ask, each picked by the cluster work,
// 2026-12-14, unless it says it is defined.
const (
	// rollTime is the time asked of a roll that follows a signal holding
	// still. Picked: any time will do.
	rollTime = 3 * time.Second

	// rollStep is the Step of the Shows tests. Picked: two, not one, so
	// that dividing the value by Step is tried. The value is x times it,
	// and a product by two is exact, so x is the value over Step exactly.
	rollStep = 2.0

	// oneStep is the Step of the pose tests, where the value is x itself.
	// Picked: one, so the numbers read straight.
	oneStep = 1.0

	// The values of x, the value in steps, these tests read. Picked, each
	// with the digits it was chosen to give.
	xPlain      = 123.4 // lowest shows 3 turned 0.4; tens shows 2
	xNearTens   = 128.9 // lowest shows 8 turned 0.9: not yet past its 9
	xCarry      = 129.5 // lowest shows 9 turned 0.5: the tens turn with it
	xCarryOne   = 129.25
	xTens       = 130.0 // the lowest drum is at its first numeral again
	xAfterTens  = 120.6 // lowest shows 0 turned 0.6
	xCarryTwo   = 199.5 // carry runs up through two drums
	xNoCarryTwo = 189.5 // the drum below the third is at 8, not 9
	xTwelves    = 125.4 // in twelves: lowest 5, next 10
	xTwelveEdge = 131.5 // in twelves: lowest at its last numeral, 11
	xBaseTen    = 131.5 // in tens: lowest 1, next 3

	// twelveFaces is a drum with twelve numerals. Picked: neither ten nor
	// a power of ten, so that counting in tens would be wrong.
	twelveFaces = 12

	// tenFaces is a drum with ten numerals. Defined: ten is the number of
	// faces a Faces of nought stands for.
	tenFaces = 10

	// fourFaces is a drum with four numerals. Picked: a quarter turn a
	// face, so the pose is easy to see.
	fourFaces = 4

	// xTen is x of one whole turn of a ten-faced drum. Defined: ten steps.
	xTen = 10.0

	// The shares turned that the Shows tests work out by hand, each the
	// part of x after the point, as 123.4 less 123 is 0.4.
	share04 = 0.4
	share05 = 0.5
	share06 = 0.6
	share25 = 0.25
)

// rollOf is a roll of a place and a number of faces on a signal that
// holds x steps of the given Step.
func rollOf(x, step float64, place, faces int) joint.Roll {
	return joint.Roll{Of: fixed(x * step), Step: step, Place: place,
		Faces: faces}
}

// shows fails the test when the roll does not show the numeral turned by
// the share.
func shows(test *testing.T, name string, roll joint.Roll, numeral int,
	share float64) {
	test.Helper()
	gotNumeral, gotShare := roll.Shows(rollTime)
	if gotNumeral != numeral || math.Abs(gotShare-share) > numberTolerance {
		test.Errorf("%s shows %d turned %v, want %d turned %v", name,
			gotNumeral, gotShare, numeral, share)
	}
}

// TestTheLowestDrumShowsTheWholePartLessTensAndTurnsByTheRest
//
//	tests: Roll.Shows
//	behaviour: the lowest drum shows the whole part of x less tens, turned by the fraction
//	added: 2026-12-14
//
//	ft:id=cluster.joint.roll.the_lowest_drum_shows_the_whole_part_less_tens_and_turns_by_the_rest
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheLowestDrumShowsTheWholePartLessTensAndTurnsByTheRest(
	test *testing.T) {
	// Worked by hand: x = 123.4 is 3 after the 12 whole tens, turned 0.4.
	// x = 129.5 is 9 after the 12 tens, turned 0.5.
	shows(test, "x 123.4", rollOf(xPlain, rollStep, 0, 0), 3, share04)
	shows(test, "x 129.5", rollOf(xCarry, rollStep, 0, 0), 9, share05)
}

// TestTheLowestDrumGoesRoundToNoughtAfterNine
//
//	tests: Roll.Shows
//	behaviour: at a whole ten the lowest drum shows nought, not ten, and stands still
//	anti-test of: TestTheLowestDrumShowsTheWholePartLessTensAndTurnsByTheRest
//	added: 2026-12-14
//
//	ft:id=cluster.joint.roll.the_lowest_drum_goes_round_to_nought_after_nine
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheLowestDrumGoesRoundToNoughtAfterNine(test *testing.T) {
	// Worked by hand: x = 130 is 13 whole tens, nothing over: nought,
	// turned nought. x = 120.6 is 12 tens and 0.6 over: nought, turned 0.6.
	shows(test, "x 130", rollOf(xTens, rollStep, 0, 0), 0, 0)
	shows(test, "x 120.6", rollOf(xAfterTens, rollStep, 0, 0), 0, share06)
}

// TestAHigherDrumStandsStillWhileTheDrumBelowIsNotPastItsLast
//
//	tests: Roll.Shows
//	behaviour: the second drum shows its digit and is not turned until the first is past nine
//	added: 2026-12-14
//
//	ft:id=cluster.joint.roll.a_higher_drum_stands_still_while_the_drum_below_is_not_past_its_last
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHigherDrumStandsStillWhileTheDrumBelowIsNotPastItsLast(
	test *testing.T) {
	// Worked by hand: at x = 123.4 the tens digit is floor(12.34) = 12,
	// less one whole ten, 2, and the lowest is at 3, not past 9: turned
	// nought. At x = 128.9 the lowest is at 8 turned 0.9, still not at 9:
	// the tens digit is floor(12.89) = 12, so 2, turned nought.
	shows(test, "x 123.4", rollOf(xPlain, rollStep, 1, 0), 2, 0)
	shows(test, "x 128.9", rollOf(xNearTens, rollStep, 1, 0), 2, 0)
}

// TestAHigherDrumTurnsWithTheDrumBelowAsItGoesPastItsLast
//
//	tests: Roll.Shows
//	behaviour: the second drum, on its digit, turns by how far the first is past nine
//	anti-test of: TestAHigherDrumStandsStillWhileTheDrumBelowIsNotPastItsLast
//	added: 2026-12-14
//
//	ft:id=cluster.joint.roll.a_higher_drum_turns_with_the_drum_below_as_it_goes_past_its_last
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHigherDrumTurnsWithTheDrumBelowAsItGoesPastItsLast(
	test *testing.T) {
	// Worked by hand: at x = 129.5 the lowest is at 9 turned 0.5, so past
	// its last numeral by 0.5; the tens digit stays floor(12.95) = 12, so
	// 2, turned 0.5. At x = 129.25 it is turned 0.25.
	shows(test, "x 129.5", rollOf(xCarry, rollStep, 1, 0), 2, share05)
	shows(test, "x 129.25", rollOf(xCarryOne, rollStep, 1, 0), 2, share25)
}

// TestTheCarryRunsUpThroughTwoDrumsAtNines
//
//	tests: Roll.Shows
//	behaviour: with nine below, the third drum turns by the share the first is past nine
//	added: 2026-12-14
//
//	ft:id=cluster.joint.roll.the_carry_runs_up_through_two_drums_at_nines
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheCarryRunsUpThroughTwoDrumsAtNines(test *testing.T) {
	// Worked by hand: at x = 199.5 the lowest is at 9 turned 0.5; the
	// second digit is floor(19.95) = 19, less 10, 9, and it is turned 0.5
	// by the lowest; the third digit is floor(1.995) = 1, and it is turned
	// by how far the second is past its 9, which is 0.5.
	shows(test, "lowest", rollOf(xCarryTwo, rollStep, 0, 0), 9, share05)
	shows(test, "second", rollOf(xCarryTwo, rollStep, 1, 0), 9, share05)
	shows(test, "third", rollOf(xCarryTwo, rollStep, 2, 0), 1, share05)
}

// TestTheCarryStopsAtADrumThatIsNotAtNine
//
//	tests: Roll.Shows
//	behaviour: with eight below, the third drum stands still though the second is turning
//	anti-test of: TestTheCarryRunsUpThroughTwoDrumsAtNines
//	added: 2026-12-14
//
//	ft:id=cluster.joint.roll.the_carry_stops_at_a_drum_that_is_not_at_nine
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheCarryStopsAtADrumThatIsNotAtNine(test *testing.T) {
	// Worked by hand: at x = 189.5 the lowest is at 9 turned 0.5, so the
	// second, at digit 8, is turned 0.5. The second is not at its last
	// numeral, so the third, at digit 1, is turned nought.
	shows(test, "second", rollOf(xNoCarryTwo, rollStep, 1, 0), 8, share05)
	shows(test, "third", rollOf(xNoCarryTwo, rollStep, 2, 0), 1, 0)
}

// TestADrumOfTwelveFacesCountsInTwelves
//
//	tests: Roll.Shows
//	behaviour: with twelve faces the digits are in twelves and the carry comes at eleven
//	added: 2026-12-14
//
//	ft:id=cluster.joint.roll.a_drum_of_twelve_faces_counts_in_twelves
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumOfTwelveFacesCountsInTwelves(test *testing.T) {
	// Worked by hand, in twelves. x = 125.4: floor 125 less ten twelves
	// (120) is 5, turned 0.4; the next drum is floor(125.4 / 12) =
	// floor(10.45) = 10, turned nought. x = 131.5: floor 131 less ten
	// twelves is 11, the last numeral, turned 0.5; the next is
	// floor(131.5 / 12) = floor(10.96) = 10, turned 0.5 by the carry.
	shows(test, "lowest at 125.4", rollOf(xTwelves, rollStep, 0, twelveFaces),
		5, share04)
	shows(test, "next at 125.4", rollOf(xTwelves, rollStep, 1, twelveFaces),
		10, 0)
	shows(test, "lowest at 131.5",
		rollOf(xTwelveEdge, rollStep, 0, twelveFaces), 11, share05)
	shows(test, "next at 131.5",
		rollOf(xTwelveEdge, rollStep, 1, twelveFaces), 10, share05)
}

// TestADrumOfNoFacesCountsInTensAsTenFacesDo
//
//	tests: Roll.Shows
//	behaviour: Faces of nought and of ten show the same, in tens, unlike twelve faces
//	anti-test of: TestADrumOfTwelveFacesCountsInTwelves
//	added: 2026-12-14
//
//	ft:id=cluster.joint.roll.a_drum_of_no_faces_counts_in_tens_as_ten_faces_do
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumOfNoFacesCountsInTensAsTenFacesDo(test *testing.T) {
	// Worked by hand, in tens. x = 131.5: floor 131 less thirteen tens is
	// 1, turned 0.5; the next drum is floor(13.15) = 13, less one ten, 3,
	// and the lowest is at 1, not 9, so it is turned nought.
	for _, count := range []int{0, tenFaces} {
		shows(test, "lowest", rollOf(xBaseTen, rollStep, 0, count), 1,
			share05)
		shows(test, "next", rollOf(xBaseTen, rollStep, 1, count), 3, 0)
	}
}

// TestTheFrontOfADrumRisesAsTheValueGrows
//
//	tests: Roll.At
//	behaviour: at 2.5 faces the front point has risen to +y and each numeral comes to the front
//	added: 2026-12-14
//
//	ft:id=cluster.joint.roll.the_front_of_a_drum_rises_as_the_value_grows
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheFrontOfADrumRisesAsTheValueGrows(test *testing.T) {
	// Worked by hand: ten faces are 36 degrees a face. The turn is about x
	// with the front, +z, going up, toward +y: a point (0,0,1) goes to
	// (0, sin a, cos a) at a turn of a degrees. At x = 1 that is 36
	// degrees: (0, 0.5878, 0.8090). At x = 2.5 it is 90 degrees: front
	// (0,0,1) to (0,1,0); y (0,1,0) to (0,0,-1); x is not moved.
	//
	// The next numeral comes up from below, so numeral 3 is made at 108
	// degrees below the front, (0,-sin 108, cos 108) = (0,-sin 72,
	// -cos 72); at x = 3 it faces +z, so it goes to (0,0,1).
	front := maths.V(none, none, whole)
	one := rollOf(1, oneStep, 0, 0).At(rollTime)
	faces(test, one, front, maths.V(none, sin36, cos36), poseTolerance)
	half := rollOf(2.5, oneStep, 0, 0).At(rollTime)
	faces(test, half, front, maths.V(none, sin90, none), poseTolerance)
	faces(test, half, maths.V(none, whole, none),
		maths.V(none, none, -whole), poseTolerance)
	faces(test, half, maths.V(whole, none, none),
		maths.V(whole, none, none), poseTolerance)
	sends(test, half, maths.V(none, none, none), maths.V(none, none, none),
		poseTolerance)
	three := rollOf(3, oneStep, 0, 0).At(rollTime)
	faces(test, three, maths.V(none, -sin72, -cos72), front, poseTolerance)
}

// TestADrumAtNoughtOrAtATurnIsAsMade
//
//	tests: Roll.At
//	behaviour: at nought, and at ten faces round, the drum is as it was made
//	anti-test of: TestTheFrontOfADrumRisesAsTheValueGrows
//	added: 2026-12-14
//
//	ft:id=cluster.joint.roll.a_drum_at_nought_or_at_a_turn_is_as_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumAtNoughtOrAtATurnIsAsMade(test *testing.T) {
	// Worked by hand: at x = 0 the numeral is 0 turned 0: no turn. At
	// x = 10 the lowest shows 0 turned 0 again, after ten faces of 36
	// degrees, 360 degrees: no turn.
	asMade(test, rollOf(0, oneStep, 0, 0).At(rollTime))
	asMade(test, rollOf(xTen, oneStep, 0, 0).At(rollTime))
}

// TestASecondDrumTurnsByItsNumeralAndTheCarry
//
//	tests: Roll.At
//	behaviour: the second drum at 129.5 is turned two and a half faces, a quarter turn
//	added: 2026-12-14
//
//	ft:id=cluster.joint.roll.a_second_drum_turns_by_its_numeral_and_the_carry
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASecondDrumTurnsByItsNumeralAndTheCarry(test *testing.T) {
	// Worked by hand: at x = 129.5 the second drum shows 2 turned 0.5, so
	// 2.5 faces of 36 degrees, 90 degrees: the front (0,0,1) goes to
	// (0,1,0).
	pose := rollOf(xCarry, oneStep, 1, 0).At(rollTime)
	faces(test, pose, maths.V(none, none, whole),
		maths.V(none, sin90, none), poseTolerance)
}

// TestASecondDrumStandingOnItsNumeralIsTurnedByTheNumeralAlone
//
//	tests: Roll.At
//	behaviour: the second drum at 123.4 is turned two faces, 72 degrees, with no carry
//	anti-test of: TestASecondDrumTurnsByItsNumeralAndTheCarry
//	added: 2026-12-14
//
//	ft:id=cluster.joint.roll.a_second_drum_standing_on_its_numeral_is_turned_by_the_numeral_alone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASecondDrumStandingOnItsNumeralIsTurnedByTheNumeralAlone(
	test *testing.T) {
	// Worked by hand: at x = 123.4 the second drum shows 2 turned nought:
	// 2 faces of 36 degrees, 72 degrees: the front (0,0,1) goes to
	// (0, sin 72, cos 72).
	pose := rollOf(xPlain, oneStep, 1, 0).At(rollTime)
	faces(test, pose, maths.V(none, none, whole),
		maths.V(none, sin72, cos72), poseTolerance)
}

// TestAFaceIsAShareOfATurnByTheFacesOfTheDrum
//
//	tests: Roll.At
//	behaviour: a drum of four faces turns a quarter turn for each numeral
//	added: 2026-12-14
//
//	ft:id=cluster.joint.roll.a_face_is_a_share_of_a_turn_by_the_faces_of_the_drum
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFaceIsAShareOfATurnByTheFacesOfTheDrum(test *testing.T) {
	// Worked by hand: four faces are 360 / 4 = 90 degrees a face. At x = 1
	// the front (0,0,1) goes to (0,1,0) and up (0,1,0) to (0,0,-1).
	pose := rollOf(1, oneStep, 0, fourFaces).At(rollTime)
	faces(test, pose, maths.V(none, none, whole),
		maths.V(none, sin90, none), poseTolerance)
	faces(test, pose, maths.V(none, whole, none),
		maths.V(none, none, -whole), poseTolerance)
}

// TestADrumOfNoFacesTurnsAsTenFacesDo
//
//	tests: Roll.At
//	behaviour: a drum with Faces of nought turns 36 degrees for each numeral
//	anti-test of: TestAFaceIsAShareOfATurnByTheFacesOfTheDrum
//	added: 2026-12-14
//
//	ft:id=cluster.joint.roll.a_drum_of_no_faces_turns_as_ten_faces_do
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumOfNoFacesTurnsAsTenFacesDo(test *testing.T) {
	// Worked by hand: ten faces are 360 / 10 = 36 degrees a face. At x = 1
	// the front (0,0,1) goes to (0, sin 36, cos 36).
	pose := rollOf(1, oneStep, 0, 0).At(rollTime)
	faces(test, pose, maths.V(none, none, whole),
		maths.V(none, sin36, cos36), poseTolerance)
}

// TestARollThatCannotBeReadStaysAsMade
//
//	tests: Roll.At
//	behaviour: a roll with no signal, no Step or a place below nought is the identity pose
//	added: 2026-12-14
//
//	ft:id=cluster.joint.roll.a_roll_that_cannot_be_read_stays_as_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARollThatCannotBeReadStaysAsMade(test *testing.T) {
	// Worked by hand: an invalid roll is as made, so every point goes
	// where it was and every direction faces as it did, though a valid roll
	// at x = 2.5 would be turned 90 degrees.
	var held signal.Signal = fixed(2.5)
	for _, row := range []struct {
		name string
		roll joint.Roll
	}{
		{"no signal", joint.Roll{Of: nil, Step: oneStep}},
		{"no step", joint.Roll{Of: held, Step: 0}},
		{"place below nought", joint.Roll{Of: held, Step: oneStep,
			Place: -1}},
	} {
		test.Run(row.name, func(test *testing.T) {
			asMade(test, row.roll.At(rollTime))
		})
	}
}

// TestARollThatCanBeReadDoesNotStayAsMade
//
//	tests: Roll.At
//	behaviour: the same roll with a signal, a Step and a place of nought turns the drum
//	anti-test of: TestARollThatCannotBeReadStaysAsMade
//	added: 2026-12-14
//
//	ft:id=cluster.joint.roll.a_roll_that_can_be_read_does_not_stay_as_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARollThatCanBeReadDoesNotStayAsMade(test *testing.T) {
	// Worked by hand: at x = 2.5 the lowest drum is turned 90 degrees, so
	// the front (0,0,1) goes to (0,1,0), not where it was.
	pose := rollOf(2.5, oneStep, 0, 0).At(rollTime)
	faces(test, pose, maths.V(none, none, whole),
		maths.V(none, sin90, none), poseTolerance)
}

// TestARollWithASignalAStepAndAPlaceValidates
//
//	tests: Roll.Validate
//	behaviour: a roll with a signal, a Step above nought and sound Place and Faces is accepted
//	added: 2026-12-14
//
//	ft:id=cluster.joint.roll.a_roll_with_a_signal_a_step_and_a_place_validates
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARollWithASignalAStepAndAPlaceValidates(test *testing.T) {
	var held signal.Signal = fixed(1)
	for _, row := range []struct {
		name string
		roll joint.Roll
	}{
		{"plain", joint.Roll{Of: held, Step: oneStep}},
		{"a tiny step", joint.Roll{Of: held, Step: tinyStep}},
		{"a high place", joint.Roll{Of: held, Step: oneStep, Place: 3}},
		{"two faces", joint.Roll{Of: held, Step: oneStep, Faces: 2}},
		{"twelve faces", joint.Roll{Of: held, Step: oneStep,
			Faces: twelveFaces}},
	} {
		accepted(test, row.name, row.roll.Validate())
	}
}

// tinyStep is the least Step these tests accept. Picked by the cluster
// work, 2026-12-14: a millionth is above nought and still finite.
const tinyStep = 1e-6

// TestARollWithoutASignalAStepOrSoundPlaceAndFacesIsRefused
//
//	tests: Roll.Validate
//	behaviour: no signal, Step not above nought or not finite, bad Place or Faces are refused
//	anti-test of: TestARollWithASignalAStepAndAPlaceValidates
//	added: 2026-12-14
//
//	ft:id=cluster.joint.roll.a_roll_without_a_signal_a_step_or_sound_place_and_faces_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARollWithoutASignalAStepOrSoundPlaceAndFacesIsRefused(
	test *testing.T) {
	var held signal.Signal = fixed(1)
	for _, row := range []struct {
		name string
		roll joint.Roll
	}{
		{"no signal", joint.Roll{Of: nil, Step: oneStep}},
		{"step of nought", joint.Roll{Of: held, Step: 0}},
		{"step below nought", joint.Roll{Of: held, Step: -oneStep}},
		{"step that is no number", joint.Roll{Of: held,
			Step: math.NaN()}},
		{"step that is infinite", joint.Roll{Of: held,
			Step: math.Inf(1)}},
		{"place below nought", joint.Roll{Of: held, Step: oneStep,
			Place: -1}},
		{"one face", joint.Roll{Of: held, Step: oneStep, Faces: 1}},
		{"faces below nought", joint.Roll{Of: held, Step: oneStep,
			Faces: -twelveFaces}},
	} {
		refused(test, row.name, row.roll.Validate())
	}
}
