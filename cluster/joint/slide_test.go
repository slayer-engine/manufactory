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

// What the slide tests read and ask, each picked by the cluster work,
// 2026-12-14, unless it says it is defined.
const (
	// slideTime is the time asked of a slide that follows a signal
	// holding still. Picked: any time will do.
	slideTime = 3 * time.Second

	// slideValue is the value the pose tests read. Picked: a fifth of the
	// way along the range, so the travel is not a round half.
	slideValue = 20.0

	// slideMillimetres is where the tape scale puts slideValue, worked by
	// hand: 20 / 100 of the range is 0.2 of 50 millimetres, 10 millimetres.
	slideMillimetres = 10.0

	// slideMetres is slideMillimetres in metres. Defined: a metre is a
	// thousand millimetres, so 10 millimetres is 0.010 metres.
	slideMetres = 0.010

	// The values and travels the table of the tape scale reads, in
	// millimetres, worked by hand over a range of 100 and a travel of 50:
	// a half is 50 / 100 * 50 = 25, and Most is the whole 50.
	slideHalfValue = 50.0
	slideHalfMM    = 25.0

	// slideUnder and slideOver are past the ends of the tape scale. Picked:
	// half a range beyond each end.
	slideUnder = -50.0
	slideOver  = 150.0

	// wrapTurn is the Per of a wrapping scale given to a slide, which
	// must refuse it. Picked: 360, one turn of a degree scale.
	wrapTurn = 360.0
)

// TestTheTravelIsWhereTheScalePutsTheValueInMillimetres
//
//	tests: Slide.Travel
//	behaviour: the travel is the millimetres the scale puts the value at
//	added: 2026-12-14
//
//	ft:id=cluster.joint.slide.the_travel_is_where_the_scale_puts_the_value_in_millimetres
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheTravelIsWhereTheScalePutsTheValueInMillimetres(test *testing.T) {
	for _, row := range []struct {
		name  string
		scale scale.Scale
		value float64
		want  float64
	}{
		{"tape at least", tapeScale(), scaleLeast, 0},
		{"tape at a fifth", tapeScale(), slideValue, slideMillimetres},
		{"tape at half", tapeScale(), slideHalfValue, slideHalfMM},
		{"tape at most", tapeScale(), scaleMost, tapeTravel},
		{"backwards tape at most", backwardsTape(), scaleMost, -tapeTravel},
	} {
		slide := joint.Slide{Scale: row.scale, Of: fixed(row.value)}
		got := slide.Travel(slideTime)
		if math.Abs(got-row.want) > numberTolerance {
			test.Errorf("%s: travel %v mm, want %v", row.name, got, row.want)
		}
	}
}

// TestTheTravelStaysAtTheEndsForValuesBeyondThem
//
//	tests: Slide.Travel
//	behaviour: a value past either end of the tape gives the travel of that end
//	anti-test of: TestTheTravelIsWhereTheScalePutsTheValueInMillimetres
//	added: 2026-12-14
//
//	ft:id=cluster.joint.slide.the_travel_stays_at_the_ends_for_values_beyond_them
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheTravelStaysAtTheEndsForValuesBeyondThem(test *testing.T) {
	// Worked by hand: below Least the tape is at Start, nought; above Most
	// it is at Start plus Travel, 50 millimetres.
	for _, row := range []struct {
		name  string
		value float64
		want  float64
	}{
		{"under least", slideUnder, 0},
		{"over most", slideOver, tapeTravel},
	} {
		slide := joint.Slide{Scale: tapeScale(), Of: fixed(row.value)}
		got := slide.Travel(slideTime)
		if math.Abs(got-row.want) > numberTolerance {
			test.Errorf("%s: travel %v mm, want %v", row.name, got, row.want)
		}
	}
}

// TestASlideMovesAPartUpAlongYByTheTravelInMetres
//
//	tests: Slide.At
//	behaviour: ten millimetres of travel moves the part 0.010 up y and does not turn it
//	added: 2026-12-14
//
//	ft:id=cluster.joint.slide.a_slide_moves_a_part_up_along_y_by_the_travel_in_metres
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASlideMovesAPartUpAlongYByTheTravelInMetres(test *testing.T) {
	// Worked by hand: the tape puts value 20 at 10 millimetres, which is
	// 0.010 metres. The origin goes to (0,0.010,0) and (1,2,3) to
	// (1,2.010,3). A pose that does not turn leaves each axis where it was.
	pose := joint.Slide{Scale: tapeScale(), Of: fixed(slideValue)}.
		At(slideTime)
	sends(test, pose, maths.V(none, none, none),
		maths.V(none, slideMetres, none), lengthTolerance)
	sends(test, pose, maths.V(whole, two, three),
		maths.V(whole, two+slideMetres, three), lengthTolerance)
	for _, axis := range []maths.Vec{maths.XAxis, maths.YAxis, maths.ZAxis} {
		faces(test, pose, axis, axis, poseTolerance)
	}
}

// TestASlideAtLeastDoesNotMoveAndABackwardsTapeMovesDown
//
//	tests: Slide.At
//	behaviour: a part at Least stays at the origin, and a backwards tape moves it down y
//	anti-test of: TestASlideMovesAPartUpAlongYByTheTravelInMetres
//	added: 2026-12-14
//
//	ft:id=cluster.joint.slide.a_slide_at_least_does_not_move_and_a_backwards_tape_moves_down
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASlideAtLeastDoesNotMoveAndABackwardsTapeMovesDown(test *testing.T) {
	// Worked by hand: Least is at Start, nought, so the origin stays at
	// (0,0,0). The backwards tape puts value 20 at -10 millimetres, which
	// is -0.010 metres, so the origin goes to (0,-0.010,0).
	origin := maths.V(none, none, none)
	still := joint.Slide{Scale: tapeScale(), Of: fixed(scaleLeast)}.
		At(slideTime)
	sends(test, still, origin, origin, lengthTolerance)
	down := joint.Slide{Scale: backwardsTape(), Of: fixed(slideValue)}.
		At(slideTime)
	sends(test, down, origin, maths.V(none, -slideMetres, none),
		lengthTolerance)
}

// TestASlideThatCannotBeReadStaysAsMade
//
//	tests: Slide.At
//	behaviour: no signal, an unreadable scale or a wrapping scale leaves the part as made
//	added: 2026-12-14
//
//	ft:id=cluster.joint.slide.a_slide_that_cannot_be_read_stays_as_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASlideThatCannotBeReadStaysAsMade(test *testing.T) {
	// Worked by hand: an invalid slide is as made, so every point goes
	// where it was and every direction faces as it did.
	for _, row := range []struct {
		name  string
		slide joint.Slide
	}{
		{"no signal", joint.Slide{Scale: tapeScale(), Of: nil}},
		{"unreadable scale", joint.Slide{Scale: unreadableScale(),
			Of: fixed(slideValue)}},
		{"wrapping scale", joint.Slide{Scale: scale.Scale{Per: wrapTurn},
			Of: fixed(slideValue)}},
	} {
		test.Run(row.name, func(test *testing.T) {
			asMade(test, row.slide.At(slideTime))
		})
	}
}

// TestASlideThatCanBeReadDoesNotStayAsMade
//
//	tests: Slide.At
//	behaviour: the same slide on a readable tape scale moves the part
//	anti-test of: TestASlideThatCannotBeReadStaysAsMade
//	added: 2026-12-14
//
//	ft:id=cluster.joint.slide.a_slide_that_can_be_read_does_not_stay_as_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASlideThatCanBeReadDoesNotStayAsMade(test *testing.T) {
	// Worked by hand: at value 20 the origin goes to (0,0.010,0), which is
	// not where it was.
	pose := joint.Slide{Scale: tapeScale(), Of: fixed(slideValue)}.
		At(slideTime)
	sends(test, pose, maths.V(none, none, none),
		maths.V(none, slideMetres, none), lengthTolerance)
}

// TestASlideWithASignalAndAnEvenScaleValidates
//
//	tests: Slide.Validate
//	behaviour: a slide with a signal and a readable even scale, either way round, is accepted
//	added: 2026-12-14
//
//	ft:id=cluster.joint.slide.a_slide_with_a_signal_and_an_even_scale_validates
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASlideWithASignalAndAnEvenScaleValidates(test *testing.T) {
	accepted(test, "tape slide",
		joint.Slide{Scale: tapeScale(), Of: fixed(slideValue)}.Validate())
	accepted(test, "backwards tape slide",
		joint.Slide{Scale: backwardsTape(), Of: fixed(slideValue)}.Validate())
}

// TestASlideWithNoSignalAWrappingScaleOrABadScaleIsRefused
//
//	tests: Slide.Validate
//	behaviour: no signal, a wrapping scale and an unreadable scale are each refused
//	anti-test of: TestASlideWithASignalAndAnEvenScaleValidates
//	added: 2026-12-14
//
//	ft:id=cluster.joint.slide.a_slide_with_no_signal_a_wrapping_scale_or_a_bad_scale_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASlideWithNoSignalAWrappingScaleOrABadScaleIsRefused(
	test *testing.T) {
	refused(test, "slide with no signal",
		joint.Slide{Scale: tapeScale(), Of: nil}.Validate())
	refused(test, "slide on a wrapping scale",
		joint.Slide{Scale: scale.Scale{Per: wrapTurn},
			Of: fixed(slideValue)}.Validate())
	refused(test, "slide on an unreadable scale",
		joint.Slide{Scale: unreadableScale(), Of: fixed(slideValue)}.Validate())
}
