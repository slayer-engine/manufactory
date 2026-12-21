// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package joint_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/cluster/joint"
)

// What the reach tests read, each picked by the cluster work, 2026-12-14,
// unless it says it is defined.
const (
	// belowNought is half a step below nought, in steps. Picked: its whole
	// part toward minus infinity is minus one, the number every digit of
	// which is the last numeral.
	belowNought = -0.5

	// aboveNought is half a step above nought, in steps. Picked: the
	// mirror of belowNought, whole part nought.
	aboveNought = 0.5

	// halfShare is the share turned of a value half a step past a whole
	// step. Defined: the part after the point of 0.5 is 0.5, and of -0.5
	// is 0.5 too, as -0.5 less its whole part -1 is 0.5.
	halfShare = 0.5

	// lastOfTen and lastOfTwelve are the last numerals of ten and twelve
	// faces. Defined: the faces less one.
	lastOfTen    = 9
	lastOfTwelve = 11

	// highTenPlace and highTwelvePlace are drums high enough that the
	// digits run out. Picked: place 2 of ten faces has digits of minus one
	// below it, and place 3 likewise of twelve.
	highTenPlace    = 2
	highTwelvePlace = 3

	// plainValue is a value held by a roll, in steps, that has a plain
	// numeral. Picked: seven, a whole number short of a carry.
	plainValue = 7.0

	// halfStep is a Step of one half. Picked: a value near the largest
	// float64 over it overflows to infinity.
	halfStep = 0.5
)

// TestAValueBelowNoughtShowsTheLastNumeralOfTheLowestDrum
//
//	tests: Roll.Shows
//	behaviour: half a step below nought shows the last numeral turned half, in tens and twelves
//	added: 2026-12-15
//
//	ft:id=cluster.joint.reach.a_value_below_nought_shows_the_last_numeral_of_the_lowest_drum
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAValueBelowNoughtShowsTheLastNumeralOfTheLowestDrum(
	test *testing.T) {
	// Worked by hand: the whole part of -0.5 is -1, and -1 less whole
	// tens toward minus infinity is 9, as -1 + 10 is; in twelves it is 11.
	// The share is -0.5 less -1, which is 0.5.
	shows(test, "tens", rollOf(belowNought, oneStep, 0, 0), lastOfTen,
		halfShare)
	shows(test, "twelves", rollOf(belowNought, oneStep, 0, twelveFaces),
		lastOfTwelve, halfShare)
}

// TestAValueAboveNoughtShowsNoughtOnTheLowestDrum
//
//	tests: Roll.Shows
//	behaviour: half a step above nought shows numeral nought turned half, in tens and twelves
//	anti-test of: TestAValueBelowNoughtShowsTheLastNumeralOfTheLowestDrum
//	added: 2026-12-15
//
//	ft:id=cluster.joint.reach.a_value_above_nought_shows_nought_on_the_lowest_drum
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAValueAboveNoughtShowsNoughtOnTheLowestDrum(test *testing.T) {
	// Worked by hand: the whole part of 0.5 is 0, which is numeral 0 in
	// any base, and the share is 0.5.
	shows(test, "tens", rollOf(aboveNought, oneStep, 0, 0), 0, halfShare)
	shows(test, "twelves", rollOf(aboveNought, oneStep, 0, twelveFaces), 0,
		halfShare)
}

// TestAHighDrumOfAValueBelowNoughtShowsTheLastNumeral
//
//	tests: Roll.Shows
//	behaviour: past the digits of minus one a drum shows the last numeral and keeps the carry
//	added: 2026-12-15
//
//	ft:id=cluster.joint.reach.a_high_drum_of_a_value_below_nought_shows_the_last_numeral
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHighDrumOfAValueBelowNoughtShowsTheLastNumeral(test *testing.T) {
	// Worked by hand: minus one is nines (or elevens) all the way up, and
	// the drum below the first is at its last numeral, so the carry of
	// 0.5 is kept.
	shows(test, "tens", rollOf(belowNought, oneStep, highTenPlace, 0),
		lastOfTen, halfShare)
	shows(test, "twelves",
		rollOf(belowNought, oneStep, highTwelvePlace, twelveFaces),
		lastOfTwelve, halfShare)
}

// TestAHighDrumOfAValueAboveNoughtShowsNoughtTurnedNought
//
//	tests: Roll.Shows
//	behaviour: past the digits of a number below one a drum shows nought turned nought
//	anti-test of: TestAHighDrumOfAValueBelowNoughtShowsTheLastNumeral
//	added: 2026-12-15
//
//	ft:id=cluster.joint.reach.a_high_drum_of_a_value_above_nought_shows_nought_turned_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHighDrumOfAValueAboveNoughtShowsNoughtTurnedNought(
	test *testing.T) {
	// Worked by hand: 0.5 has whole part 0, so every digit above the
	// lowest is nought and the drum below is not at its last numeral.
	shows(test, "tens", rollOf(aboveNought, oneStep, highTenPlace, 0), 0, 0)
	shows(test, "twelves",
		rollOf(aboveNought, oneStep, highTwelvePlace, twelveFaces), 0, 0)
}

// TestARollOnAValueThatIsNoNumberOrIsInfiniteShowsNoughtTurnedNought
//
//	tests: Roll.Shows
//	behaviour: a signal that is NaN or infinite, or steps that overflow, show nought turned nought
//	added: 2026-12-15
//
//	ft:id=cluster.joint.reach.a_roll_on_a_value_that_is_no_number_or_is_infinite_shows_nought_turned_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARollOnAValueThatIsNoNumberOrIsInfiniteShowsNoughtTurnedNought(
	test *testing.T) {
	// Worked by hand: no number or infinity has no digits, and the value
	// of the largest float64 over a half is twice it, beyond the largest.
	for _, row := range []struct {
		name string
		roll joint.Roll
	}{
		{"no number", rollOf(math.NaN(), oneStep, 0, 0)},
		{"plus infinity", rollOf(math.Inf(1), oneStep, 0, 0)},
		{"minus infinity", rollOf(math.Inf(-1), oneStep, 0, 0)},
		{"overflowing steps", joint.Roll{Of: fixed(math.MaxFloat64),
			Step: halfStep}},
	} {
		shows(test, row.name, row.roll, 0, 0)
	}
}

// TestARollOnAFiniteWholeValueShowsItsNumeral
//
//	tests: Roll.Shows
//	behaviour: a finite whole number of steps shows its own numeral turned nought
//	anti-test of: TestARollOnAValueThatIsNoNumberOrIsInfiniteShowsNoughtTurnedNought
//	added: 2026-12-15
//
//	ft:id=cluster.joint.reach.a_roll_on_a_finite_whole_value_shows_its_numeral
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARollOnAFiniteWholeValueShowsItsNumeral(test *testing.T) {
	// Worked by hand: seven steps of one is the whole number 7 and no
	// part after the point.
	shows(test, "seven", rollOf(plainValue, oneStep, 0, 0), int(plainValue),
		0)
}

// TestAFlapThatCannotBeReadIsAtRestOnFaceNought
//
//	tests: Flap.State
//	behaviour: no signal, one face or a Snap below nought has state of face nought at rest
//	added: 2026-12-15
//
//	ft:id=cluster.joint.reach.a_flap_that_cannot_be_read_is_at_rest_on_face_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapThatCannotBeReadIsAtRestOnFaceNought(test *testing.T) {
	// Worked by hand: an invalid flap is at rest on face nought, though a
	// valid flap on the same signal at the same time is on face 4 or 5.
	steps := stepped{before: valueFour, after: valueFive, at: flapChange}
	for _, row := range []struct {
		name string
		flap joint.Flap
	}{
		{"no signal", joint.Flap{Of: nil, Faces: flapFaces, Snap: flapSnap}},
		{"one face", joint.Flap{Of: steps, Faces: 1, Snap: flapSnap}},
		{"snap below nought", joint.Flap{Of: steps, Faces: flapFaces,
			Snap: -flapSnap}},
	} {
		if got := row.flap.State(flapLate); got != (joint.Fall{}) {
			test.Errorf("%s: state %+v, want face nought at rest",
				row.name, got)
		}
	}
}

// TestAFlapThatCanBeReadIsAtRestOnItsFace
//
//	tests: Flap.State
//	behaviour: a sound flap on the same signal and time rests on its own face, not nought
//	anti-test of: TestAFlapThatCannotBeReadIsAtRestOnFaceNought
//	added: 2026-12-15
//
//	ft:id=cluster.joint.reach.a_flap_that_can_be_read_is_at_rest_on_its_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapThatCanBeReadIsAtRestOnItsFace(test *testing.T) {
	// Worked by hand: long after the change to 5.5 the face is 5.
	steps := stepped{before: valueFour, after: valueFive, at: flapChange}
	got := flapOn(steps).State(flapLate)
	if want := (joint.Fall{Showing: 5, Next: 5}); got != want {
		test.Errorf("state %+v, want %+v", got, want)
	}
}

// TestAFlapOnAValueThatIsNoNumberOrIsInfiniteShowsFaceNought
//
//	tests: Flap.State
//	behaviour: a signal that is NaN or infinite picks face nought, even when a face above is held
//	added: 2026-12-15
//
//	ft:id=cluster.joint.reach.a_flap_on_a_value_that_is_no_number_or_is_infinite_shows_face_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapOnAValueThatIsNoNumberOrIsInfiniteShowsFaceNought(
	test *testing.T) {
	// Worked by hand: the documentation says such a value picks face
	// nought, so the flap rests on it.
	for _, row := range []struct {
		name  string
		value float64
	}{
		{"no number", math.NaN()},
		{"plus infinity", math.Inf(1)},
		{"minus infinity", math.Inf(-1)},
	} {
		got := flapOn(fixed(row.value)).State(flapResting)
		if got != (joint.Fall{}) {
			test.Errorf("%s: state %+v, want face nought at rest",
				row.name, got)
		}
	}
}

// TestAFlapOnAFiniteValueShowsTheFaceItPicks
//
//	tests: Flap.State
//	behaviour: a finite value held picks its own face, not nought
//	anti-test of: TestAFlapOnAValueThatIsNoNumberOrIsInfiniteShowsFaceNought
//	added: 2026-12-15
//
//	ft:id=cluster.joint.reach.a_flap_on_a_finite_value_shows_the_face_it_picks
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapOnAFiniteValueShowsTheFaceItPicks(test *testing.T) {
	// Worked by hand: 4.5 has whole part 4, and 4 less whole tens is 4.
	got := flapOn(fixed(valueFour)).State(flapResting)
	if want := (joint.Fall{Showing: 4, Next: 4}); got != want {
		test.Errorf("state %+v, want %+v", got, want)
	}
}

// TestATurnAndASlideWithNoSignalAreAtNought
//
//	tests: Turn.Angle, Slide.Travel
//	behaviour: without a signal a turn's angle and a slide's travel are nought, whatever the scale
//	added: 2026-12-15
//
//	ft:id=cluster.joint.reach.a_turn_and_a_slide_with_no_signal_are_at_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATurnAndASlideWithNoSignalAreAtNought(test *testing.T) {
	// Worked by hand: the documentation says nought. The dial scale would
	// put its Start, -135, at the least, and the tape its Most, 50, were a
	// signal reading the most, so nought is not the scale speaking.
	turn := joint.Turn{Scale: dialScale()}
	if got := turn.Angle(turnTime); got != 0 {
		test.Errorf("angle %v, want 0", got)
	}
	slide := joint.Slide{Scale: tapeScale()}
	if got := slide.Travel(slideTime); got != 0 {
		test.Errorf("travel %v, want 0", got)
	}
}

// TestATurnAndASlideWithASignalFollowTheScale
//
//	tests: Turn.Angle, Slide.Travel
//	behaviour: with a signal at Most the angle is 135 on the dial and the travel 50 on the tape
//	anti-test of: TestATurnAndASlideWithNoSignalAreAtNought
//	added: 2026-12-15
//
//	ft:id=cluster.joint.reach.a_turn_and_a_slide_with_a_signal_follow_the_scale
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATurnAndASlideWithASignalFollowTheScale(test *testing.T) {
	// Worked by hand: Most is at Start plus Travel, -135 + 270 = 135
	// degrees on the dial and 0 + 50 = 50 millimetres on the tape.
	turn := joint.Turn{Scale: dialScale(), Of: fixed(scaleMost)}
	if got := turn.Angle(turnTime); math.Abs(got-angleAtMost) >
		numberTolerance {
		test.Errorf("angle %v, want %v", got, angleAtMost)
	}
	slide := joint.Slide{Scale: tapeScale(), Of: fixed(scaleMost)}
	if got := slide.Travel(slideTime); math.Abs(got-tapeTravel) >
		numberTolerance {
		test.Errorf("travel %v, want %v", got, tapeTravel)
	}
}

// TestARollThatCannotBeReadShowsNoughtTurnedNought
//
//	tests: Roll.Shows
//	behaviour: no signal, no Step, a Place below nought or one face shows nought turned nought
//	added: 2026-12-15
//
//	ft:id=cluster.joint.reach.a_roll_that_cannot_be_read_shows_nought_turned_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARollThatCannotBeReadShowsNoughtTurnedNought(test *testing.T) {
	// Worked by hand: an invalid roll shows nought turned nought, though a
	// sound roll on the same value shows its seven.
	held := fixed(plainValue)
	for _, row := range []struct {
		name string
		roll joint.Roll
	}{
		{"no signal", joint.Roll{Step: oneStep}},
		{"no step", joint.Roll{Of: held}},
		{"place below nought", joint.Roll{Of: held, Step: oneStep,
			Place: -1}},
		{"one face", joint.Roll{Of: held, Step: oneStep, Faces: 1}},
	} {
		shows(test, row.name, row.roll, 0, 0)
	}
}

// TestARollThatCanBeReadShowsItsNumeral
//
//	tests: Roll.Shows
//	behaviour: the same value on a sound roll shows seven turned nought
//	anti-test of: TestARollThatCannotBeReadShowsNoughtTurnedNought
//	added: 2026-12-15
//
//	ft:id=cluster.joint.reach.a_roll_that_can_be_read_shows_its_numeral
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARollThatCanBeReadShowsItsNumeral(test *testing.T) {
	// Worked by hand: seven steps of one is the whole number 7.
	shows(test, "sound", joint.Roll{Of: fixed(plainValue), Step: oneStep},
		int(plainValue), 0)
}
