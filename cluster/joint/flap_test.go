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

// What the flap tests read and ask, each picked by the cluster work,
// 2026-12-14, unless it says it is defined.
const (
	// flapSnap is the time a flap takes to fall. Picked: a second, so that
	// a share of the fall and a number of seconds read the same.
	flapSnap = time.Second

	// flapChange is when the stepped signals change. Picked: ten seconds,
	// well after the start, so that a time a Snap before it is plain.
	flapChange = 10 * time.Second

	// flapFaces is the number of faces of the flaps these tests make
	// unless they say otherwise. Picked: ten, as a digit flap has.
	flapFaces = 10

	// sevenFaces is a stack of seven faces. Picked: neither ten nor a
	// divisor of it, so that taking stacks off by ten would be wrong.
	sevenFaces = 7

	// The signal values behind the faces. Picked: each is half way through
	// its face, so that no rounding can move it to the next. 4.5 shows 4
	// and 5.5 shows 5. 9.5 shows 9 and 10.5, a whole ten stack on, shows
	// nought.
	valueFour       = 4.5
	valueFive       = 5.5
	valueNine       = 9.5
	valueTenAndHalf = 10.5

	// valueTwelve is a value past a whole stack of ten and of seven.
	// Picked: the digit shown is 2 of ten faces and 5 of seven, as 12 less
	// ten is 2 and 12 less seven is 5.
	valueTwelve = 12.7

	// The values checked just either side of a whole ten stack. Picked.
	// 9.7 shows 9 and 10.2 shows nought, as 10 less a whole stack of ten
	// is nought.
	valueNinePointSeven = 9.7
	valueTenPointTwo    = 10.2

	// The share of a fall, as a time into it. Picked: a quarter, a half,
	// three quarters and all but a millisecond of a Snap.
	intoQuarter       = flapSnap / 4
	intoHalf          = flapSnap / 2
	intoThreeQuarters = flapSnap - intoQuarter
	intoNearlyAll     = flapSnap - time.Millisecond

	// The shares those are, defined: the time into the fall over Snap.
	shareQuarter       = 0.25
	shareHalf          = 0.5
	shareThreeQuarters = 0.75

	// justAfter is one nanosecond, the least time past a change. Picked.
	justAfter = time.Nanosecond

	// flapEarly is a millisecond before the change, when the flap is
	// still at rest on its first face. flapLate is a millisecond after the
	// fall ends, when it is at rest on its next. Picked.
	flapEarly = flapChange - time.Millisecond
	flapLate  = flapChange + flapSnap + time.Millisecond

	// flapResting is a time long after any change, a flap at rest.
	// Picked: five seconds on from the fall's end.
	flapResting = flapChange + flapSnap + 5*time.Second

	// halvings is how many times State halves the time between to find
	// the change. Defined: the documentation says twenty.
	halvings = 20

	// shareSlack is how far from the true share State may be. Worked by
	// hand: after twenty halvings the time that holds the change is
	// Snap / 2^20 wide, and wherever in it State reads, it is that far
	// out, a share of 1 / 2^20 = 9.5e-7. Each halving of whole
	// nanoseconds may leave one more nanosecond in the width, so one
	// nanosecond over Snap is added.
	shareSlack = 1.0/(1<<halvings) +
		float64(time.Nanosecond)/float64(flapSnap)

	// flapPoseSlack is how far a falling flap's pose may be from the one
	// worked out. Worked by hand: the share's slack turns the flap by
	// pi times that in radians, so a point a unit from the hinge is out by
	// that much, and the pose tolerance is added for rounding.
	flapPoseSlack = math.Pi*shareSlack + poseTolerance

	// The point of the flap near the end of its fall. Worked by hand: at
	// a share of 0.999 the flap has turned 179.82 degrees, 0.999 pi
	// radians. The point (0,1,0) goes to (0, cos, sin) of that angle: cos
	// is -cos(0.001 pi) = -(1 - 4.9348e-6 + 4.1e-12) = -0.9999950652 and
	// sin is sin(0.001 pi) = 0.00314159265 - 5.17e-9 = 0.0031415874859.
	nearlyFallenY = -0.9999950651978
	nearlyFallenZ = 0.0031415874859
)

// flapOn is a flap of ten faces that falls in flapSnap on the signal.
func flapOn(of signal.Signal) joint.Flap {
	return joint.Flap{Of: of, Faces: flapFaces, Snap: flapSnap}
}

// risingFlap is the flap of ten faces on a signal that steps from the
// fifth face's neighbour, face 4, to face 5 at flapChange.
func risingFlap() joint.Flap {
	return flapOn(stepped{before: valueFour, after: valueFive, at: flapChange})
}

// checkFall fails the test when the flap's state at a time is not the
// fall wanted, the share within the slack the halvings allow.
func checkFall(test *testing.T, name string, flap joint.Flap,
	t time.Duration, want joint.Fall) {
	test.Helper()
	got := flap.State(t)
	if got.Showing != want.Showing || got.Next != want.Next ||
		math.Abs(got.Share-want.Share) > shareSlack {
		test.Errorf("%s: state %+v, want %+v", name, got, want)
	}
}

// TestAFlapFallsFromTheOldFaceToTheNewByTheShareSinceTheChange
//
//	tests: Flap.State
//	behaviour: after a change the flap shows the old face, falls to the new, by time over Snap
//	added: 2026-12-14
//
//	ft:id=cluster.joint.flap.a_flap_falls_from_the_old_face_to_the_new_by_the_share_since_the_change
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapFallsFromTheOldFaceToTheNewByTheShareSinceTheChange(
	test *testing.T) {
	// Worked by hand: the signal steps from 4.5 to 5.5 at 10 s, face 4 to
	// face 5, and Snap is 1 s. At 10.25 s the face a Snap earlier was 4
	// and now is 5: falling, 0.25 s since the change, share 0.25. Across
	// the stack: 9.5 to 10.5 is face 9 to face 0 (10 less a stack of ten),
	// and at 10.75 s the share is 0.75. The share is true to Snap / 2^20,
	// as shareSlack says.
	wrap := flapOn(stepped{before: valueNine, after: valueTenAndHalf,
		at: flapChange})
	checkFall(test, "a quarter fallen", risingFlap(),
		flapChange+intoQuarter,
		joint.Fall{Showing: 4, Next: 5, Share: shareQuarter})
	checkFall(test, "across the stack", wrap, flapChange+intoThreeQuarters,
		joint.Fall{Showing: 9, Next: 0, Share: shareThreeQuarters})
}

// TestAFlapBeforeAndAfterTheFallIsAtRest
//
//	tests: Flap.State
//	behaviour: just before the change and just after the fall ends the flap is at rest
//	anti-test of: TestAFlapFallsFromTheOldFaceToTheNewByTheShareSinceTheChange
//	added: 2026-12-14
//
//	ft:id=cluster.joint.flap.a_flap_before_and_after_the_fall_is_at_rest
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapBeforeAndAfterTheFallIsAtRest(test *testing.T) {
	// Worked by hand: at 9.999 s the face now and a Snap earlier are both
	// 4: at rest on 4. At 11.001 s the face now is 5 and a Snap earlier,
	// at 10.001 s, is 5: at rest on 5. Resting has the same face for both
	// and a share of nought.
	checkFall(test, "just before", risingFlap(), flapEarly,
		joint.Fall{Showing: 4, Next: 4, Share: 0})
	checkFall(test, "just after the fall", risingFlap(), flapLate,
		joint.Fall{Showing: 5, Next: 5, Share: 0})
	checkFall(test, "long after", risingFlap(), flapResting,
		joint.Fall{Showing: 5, Next: 5, Share: 0})
}

// TestTheFaceIsTheWholePartOfTheValueLessWholeStacks
//
//	tests: Flap.State
//	behaviour: a value of 12.7 shows face 2 of ten faces and face 5 of seven
//	added: 2026-12-14
//
//	ft:id=cluster.joint.flap.the_face_is_the_whole_part_of_the_value_less_whole_stacks
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheFaceIsTheWholePartOfTheValueLessWholeStacks(test *testing.T) {
	// Worked by hand: the whole part of 12.7 is 12. Less one whole stack
	// of ten, 2. Less one whole stack of seven, 5. The signal does not
	// change, so the flap is at rest on that face.
	checkFall(test, "ten faces", flapOn(fixed(valueTwelve)), flapResting,
		joint.Fall{Showing: 2, Next: 2, Share: 0})
	checkFall(test, "seven faces", joint.Flap{Of: fixed(valueTwelve),
		Faces: sevenFaces, Snap: flapSnap}, flapResting,
		joint.Fall{Showing: 5, Next: 5, Share: 0})
}

// TestAValueJustBelowAWholeStackShowsItsLastFaceAndAtItShowsNought
//
//	tests: Flap.State
//	behaviour: 9.7 shows face 9, the last, and 10.2 shows face nought
//	anti-test of: TestTheFaceIsTheWholePartOfTheValueLessWholeStacks
//	added: 2026-12-14
//
//	ft:id=cluster.joint.flap.a_value_just_below_a_whole_stack_shows_its_last_face_and_at_it_shows_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAValueJustBelowAWholeStackShowsItsLastFaceAndAtItShowsNought(
	test *testing.T) {
	// Worked by hand: the whole part of 9.7 is 9, no whole stack of ten
	// to take off, so 9; it is not rounded up to 10. The whole part of
	// 10.2 is 10, less one whole stack, nought.
	checkFall(test, "9.7", flapOn(fixed(valueNinePointSeven)), flapResting,
		joint.Fall{Showing: 9, Next: 9, Share: 0})
	checkFall(test, "10.2", flapOn(fixed(valueTenPointTwo)), flapResting,
		joint.Fall{Showing: 0, Next: 0, Share: 0})
}

// TestAFlapWithNoSnapIsAlwaysAtRest
//
//	tests: Flap.State
//	behaviour: with no Snap the flap is at rest on the new face the moment the signal changes
//	added: 2026-12-14
//
//	ft:id=cluster.joint.flap.a_flap_with_no_snap_is_always_at_rest
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapWithNoSnapIsAlwaysAtRest(test *testing.T) {
	// Worked by hand: with Snap nought a time a Snap earlier is the time
	// itself, so the faces agree and the flap is at rest: on face 5
	// a nanosecond after the change and on face 4 a nanosecond before.
	quick := joint.Flap{Of: stepped{before: valueFour, after: valueFive,
		at: flapChange}, Faces: flapFaces, Snap: 0}
	checkFall(test, "just after", quick, flapChange+justAfter,
		joint.Fall{Showing: 5, Next: 5, Share: 0})
	checkFall(test, "just before", quick, flapChange-justAfter,
		joint.Fall{Showing: 4, Next: 4, Share: 0})
}

// TestAFlapWithASnapFallsAtOnceAfterTheChange
//
//	tests: Flap.State
//	behaviour: the same change a nanosecond ago, with a Snap, is a fall that has barely begun
//	anti-test of: TestAFlapWithNoSnapIsAlwaysAtRest
//	added: 2026-12-14
//
//	ft:id=cluster.joint.flap.a_flap_with_a_snap_falls_at_once_after_the_change
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapWithASnapFallsAtOnceAfterTheChange(test *testing.T) {
	// Worked by hand: a nanosecond after the change the face a Snap
	// earlier was 4 and now is 5: falling from 4 to 5 by 1 ns / 1 s =
	// 1e-9, which is nought within the slack the halvings allow.
	checkFall(test, "just after", risingFlap(), flapChange+justAfter,
		joint.Fall{Showing: 4, Next: 5, Share: 0})
}

// TestAFlapAtRestStandsUp
//
//	tests: Flap.At
//	behaviour: a flap at rest is as made: its face points along z and its top is along y
//	added: 2026-12-14
//
//	ft:id=cluster.joint.flap.a_flap_at_rest_stands_up
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapAtRestStandsUp(test *testing.T) {
	// Worked by hand: at rest the share fallen is nought, a turn of
	// nought about x, so every point and direction is where it was.
	asMade(test, risingFlap().At(flapResting))
	asMade(test, flapOn(fixed(valueFour)).At(flapChange))
}

// TestAFlapHalfFallenLiesTowardTheReader
//
//	tests: Flap.At
//	behaviour: half fallen the flap's top has come toward the reader and its face faces down
//	anti-test of: TestAFlapAtRestStandsUp
//	added: 2026-12-14
//
//	ft:id=cluster.joint.flap.a_flap_half_fallen_lies_toward_the_reader
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapHalfFallenLiesTowardTheReader(test *testing.T) {
	// Worked by hand: at a share of 0.5 the flap has turned half of half
	// a turn, 90 degrees, about x, hinged at its lower edge, the origin.
	// Standing, its body is along +y; falling toward the reader, +z, a
	// point (0,1,0) goes to (0, cos 90, sin 90) = (0,0,1). The direction
	// that faced +z goes to (0, -sin 90, cos 90) = (0,-1,0): it faces
	// down. The hinge, the origin, does not move. The slack is the pose's.
	pose := risingFlap().At(flapChange + intoHalf)
	sends(test, pose, maths.V(none, whole, none),
		maths.V(none, none, sin90), flapPoseSlack)
	faces(test, pose, maths.ZAxis, maths.V(none, -sin90, none),
		flapPoseSlack)
	sends(test, pose, maths.V(none, none, none), maths.V(none, none, none),
		flapPoseSlack)
}

// TestAFlapFallingHangsDownAsTheShareGrows
//
//	tests: Flap.At
//	behaviour: three quarters fallen the top is below the hinge, and when all but fallen it hangs down
//	added: 2026-12-14
//
//	ft:id=cluster.joint.flap.a_flap_falling_hangs_down_as_the_share_grows
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapFallingHangsDownAsTheShareGrows(test *testing.T) {
	// Worked by hand: a share of 0.75 is 135 degrees; the point (0,1,0)
	// goes to (0, cos 135, sin 135) = (0, -0.7071, 0.7071). A share of
	// 0.999 is 179.82 degrees; it goes to (0, -0.99999507, 0.00314159):
	// nearly straight down, which is where a fallen flap hangs.
	up := maths.V(none, whole, none)
	late := risingFlap().At(flapChange + intoThreeQuarters)
	sends(test, late, up, maths.V(none, -sin45, sin45), flapPoseSlack)
	last := risingFlap().At(flapChange + intoNearlyAll)
	sends(test, last, up, maths.V(none, nearlyFallenY, nearlyFallenZ),
		flapPoseSlack)
}

// TestAFlapOutsideTheFallStandsUp
//
//	tests: Flap.At
//	behaviour: a millisecond before the change and after the fall the flap stands up
//	anti-test of: TestAFlapFallingHangsDownAsTheShareGrows
//	added: 2026-12-14
//
//	ft:id=cluster.joint.flap.a_flap_outside_the_fall_stands_up
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapOutsideTheFallStandsUp(test *testing.T) {
	// Worked by hand: at 9.999 s and at 11.001 s the flap is at rest, so
	// it has fallen nought and is as made, not hanging down.
	asMade(test, risingFlap().At(flapEarly))
	asMade(test, risingFlap().At(flapLate))
}

// TestAFlapThatCannotBeReadStaysAsMade
//
//	tests: Flap.At
//	behaviour: no signal, one face or a Snap below nought is the identity pose, even mid-fall
//	added: 2026-12-14
//
//	ft:id=cluster.joint.flap.a_flap_that_cannot_be_read_stays_as_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapThatCannotBeReadStaysAsMade(test *testing.T) {
	// Worked by hand: an invalid flap is as made, so every point goes where
	// it was, though a valid flap on that signal is half fallen then.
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
		test.Run(row.name, func(test *testing.T) {
			asMade(test, row.flap.At(flapChange+intoHalf))
		})
	}
}

// TestAFlapThatCanBeReadDoesNotStayAsMade
//
//	tests: Flap.At
//	behaviour: the same signal and time on a sound flap has the flap half fallen
//	anti-test of: TestAFlapThatCannotBeReadStaysAsMade
//	added: 2026-12-14
//
//	ft:id=cluster.joint.flap.a_flap_that_can_be_read_does_not_stay_as_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapThatCanBeReadDoesNotStayAsMade(test *testing.T) {
	// Worked by hand: half fallen, the point (0,1,0) goes to (0,0,1), not
	// where it was.
	sends(test, risingFlap().At(flapChange+intoHalf),
		maths.V(none, whole, none), maths.V(none, none, whole),
		flapPoseSlack)
}

// TestAFlapWithASignalTwoFacesAndASnapValidates
//
//	tests: Flap.Validate
//	behaviour: a flap with a signal, at least two faces and a Snap of nought or more is accepted
//	added: 2026-12-14
//
//	ft:id=cluster.joint.flap.a_flap_with_a_signal_two_faces_and_a_snap_validates
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapWithASignalTwoFacesAndASnapValidates(test *testing.T) {
	steps := fixed(valueFour)
	accepted(test, "ten faces",
		joint.Flap{Of: steps, Faces: flapFaces, Snap: flapSnap}.Validate())
	accepted(test, "two faces and no snap",
		joint.Flap{Of: steps, Faces: 2, Snap: 0}.Validate())
}

// TestAFlapWithNoSignalOneFaceOrANegativeSnapIsRefused
//
//	tests: Flap.Validate
//	behaviour: no signal, one face, no faces and a Snap a nanosecond below nought are refused
//	anti-test of: TestAFlapWithASignalTwoFacesAndASnapValidates
//	added: 2026-12-14
//
//	ft:id=cluster.joint.flap.a_flap_with_no_signal_one_face_or_a_negative_snap_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapWithNoSignalOneFaceOrANegativeSnapIsRefused(test *testing.T) {
	steps := fixed(valueFour)
	refused(test, "flap with no signal",
		joint.Flap{Of: nil, Faces: flapFaces, Snap: flapSnap}.Validate())
	refused(test, "flap of one face",
		joint.Flap{Of: steps, Faces: 1, Snap: flapSnap}.Validate())
	refused(test, "flap of no faces",
		joint.Flap{Of: steps, Faces: 0, Snap: flapSnap}.Validate())
	refused(test, "flap with a snap below nought",
		joint.Flap{Of: steps, Faces: flapFaces,
			Snap: -justAfter}.Validate())
}
