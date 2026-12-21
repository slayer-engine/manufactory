// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/cluster"
	"github.com/slayer-engine/ninjafilm/display/artwork"
	sassess "github.com/slayer-engine/scrith/assess"
)

// The numbers the seen tests share. Each was picked by the cockpit work,
// 2026-12-15, unless it says it is defined.
const (
	// seenTestRadius and seenTestOver and seenTestUnder are the radius of
	// a small ball and two windows it is given. Picked: 5, 4.1 and 3.9,
	// because a window of 4 on a ball of 5 stands the cap 5 - sqrt(25 -
	// 16) = 2 proud, exactly half the window, the default limit; 4.1 is
	// a tenth over that window and 3.9 a tenth under it.
	seenTestRadius = 5.0
	seenTestOver   = 4.1
	seenTestUnder  = 3.9
	// seenTestAtLimit is the window that stands the cap at exactly the
	// default limit. Worked by hand: 2 over 4 is 0.5.
	seenTestAtLimit = 4.0
	// seenTestOverShare is the share the over window gives. Worked by
	// hand: sqrt(25 - 16.81) = sqrt(8.19) = 2.861817604, so the cap is
	// 5 - 2.861817604 = 2.138182396 proud, and over 4.1 that is
	// 0.521507901.
	seenTestOverShare = 0.521507901
	// seenTestDefaultLimit is the share the suite allows with no
	// MaxProudShare. Defined by the specification: instrumentProud.
	seenTestDefaultLimit = 0.5
	// seenTestBigRadius is the radius of the ball that has no Window.
	// Picked: 20, so its default window of 0.6 of 20 is 12 and its cap
	// 20 - sqrt(400 - 144) = 20 - 16 = 4 proud: a share of 4 over 12, a
	// third.
	seenTestBigRadius = 20.0
	seenTestThird     = 1.0 / 3.0
	// seenTestGivenLimit is a MaxProudShare below that third. Picked:
	// 0.3, a thirtieth under it.
	seenTestGivenLimit = 0.3
	// seenTestWindow is the opening of the ball of radius 20 with no
	// Window. Worked by hand: 0.6 of 20 is 12.
	seenTestWindow = 12.0
	// seenTestBallX is where the big ball is set along the face. Picked:
	// 10, off the middle.
	seenTestBallX = 10.0
	// seenTestJust is how far inside or outside the opening a word is
	// put. Picked: a tenth of a millimetre, far above rounding.
	seenTestJust = 0.1
	// seenTestPlainLimit is the least contrast a counter's ground may
	// have. Defined by the specification: instrumentPlain.
	seenTestPlainLimit = 1.25
	// seenTestInkContrast is the contrast of the ink role on the face
	// role of the fixture's scheme. Worked by hand: the face #1a1a1a is
	// 26 over 255, 0.101961, and ((0.101961 + 0.055) / 1.055) ^ 2.4 is
	// 0.010330; the ink #f0f0f0 is 240 over 255, 0.941176, which gives
	// 0.871367. So (0.871367 + 0.05) / (0.010330 + 0.05) = 15.272.
	seenTestInkContrast = 15.272167
	// seenTestCounterY is where the counter is set, in millimetres.
	// Picked: below the middle.
	seenTestCounterY = -20.0
)

// seenTestBall is the tachometer with one horizon of a radius and a
// Window as given, at a place on the face.
func seenTestBall(radius, window, x float64) cluster.Instrument {
	made := instrumentTestTach()
	made.Horizons = []cluster.Horizon{{ID: "ball", Attitude: "pose",
		At: artwork.Point{X: x}, Radius: radius, Window: window}}
	return made
}

// seenTestWord is a word on a face at a place from the face's own.
func seenTestWord(x float64) cluster.Word {
	return cluster.Word{Text: "rpm", Font: "plain", Tall: 4,
		At: artwork.Point{X: x}, Anchor: artwork.Start}
}

// seenTestCounter is the tachometer with a counter of four drums whose
// ground role is as given, nought for none.
func seenTestCounter(ground string) cluster.Instrument {
	made := instrumentTestTach()
	made.Counters = []cluster.Counter{{ID: "odo", Signal: "distance",
		Step: 1, Drums: 4, Faces: 10,
		At:   artwork.Point{Y: seenTestCounterY},
		Wide: 5, Tall: 8, Ground: ground, Font: "plain"}}
	return made
}

// seenTestReport is the report of the instrument under the default
// options of the tests.
func seenTestReport(t *testing.T, made cluster.Instrument) sassess.Report {
	t.Helper()
	return instrumentTestAssess(t, made, instrumentTestOptions())
}

// TestABallStandingJustOverHalfItsOpeningIsOneAdvisory
//
//	tests: InstrumentSuite
//	behaviour: a ball of 5 with a window of 4.1 stands 0.5215 of it proud: one advisory at its place
//	added: 2026-12-15
//
//	ft:id=assess.seen.a_ball_standing_just_over_half_its_opening_is_one_advisory
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallStandingJustOverHalfItsOpeningIsOneAdvisory(t *testing.T) {
	// Worked by hand: see seenTestOverShare. 0.5215 is over the limit of
	// 0.5, so one advisory, named by the horizon, at its place, which is
	// the middle.
	report := seenTestReport(t, seenTestBall(seenTestRadius, seenTestOver, 0))
	found := instrumentTestOne(t, report, CodeBallProud,
		sassess.SeverityAdvisory, "ball")
	instrumentTestMeasure(t, found.Measurement, seenTestOverShare,
		seenTestDefaultLimit, false, instrumentTestTolerance)
	openingTestFocus(t, found, 0, 0)
}

// TestABallStandingJustUnderHalfItsOpeningOrExactlyHalfIsNotProud
//
//	tests: InstrumentSuite
//	behaviour: balls of 5 with windows of 3.9 and 4 stand 0.48 and 0.5 of them proud: no advisory
//	anti-test of: TestABallStandingJustOverHalfItsOpeningIsOneAdvisory
//	added: 2026-12-15
//
//	ft:id=assess.seen.a_ball_standing_just_under_half_its_opening_or_exactly_half_is_not_proud
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallStandingJustUnderHalfItsOpeningOrExactlyHalfIsNotProud(t *testing.T) {
	// Worked by hand: a window of 3.9 gives sqrt(25 - 15.21) = 3.128897569,
	// so 5 - 3.128897569 = 1.871102431 proud, over 3.9 that is 0.479769854,
	// under 0.5. A window of 4 gives 2 over 4, exactly 0.5, which is not
	// above the limit.
	for _, window := range []float64{seenTestUnder, seenTestAtLimit} {
		report := seenTestReport(t,
			seenTestBall(seenTestRadius, window, 0))
		instrumentTestNone(t, report, CodeBallProud)
	}
}

// TestAGivenMaxProudShareBelowTheBallsShareMakesItProud
//
//	tests: InstrumentSuite
//	behaviour: a ball of 20 with no window stands a third proud, over a MaxProudShare of 0.3
//	added: 2026-12-15
//
//	ft:id=assess.seen.a_given_max_proud_share_below_the_balls_share_makes_it_proud
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAGivenMaxProudShareBelowTheBallsShareMakesItProud(t *testing.T) {
	// Worked by hand: the ball's cap is 4 proud over a window of 12, a
	// third, 0.3333, which is over the given 0.3 and so is one advisory.
	opts := instrumentTestOptions()
	opts.MaxProudShare = seenTestGivenLimit
	report := instrumentTestAssess(t, seenTestBall(seenTestBigRadius, 0, 0),
		opts)
	found := instrumentTestOne(t, report, CodeBallProud,
		sassess.SeverityAdvisory, "ball")
	instrumentTestMeasure(t, found.Measurement, seenTestThird,
		seenTestGivenLimit, false, instrumentTestTolerance)
}

// TestTheSameBallUnderTheDefaultMaxProudShareIsNotProud
//
//	tests: InstrumentSuite
//	behaviour: the ball of 20 that is a third proud has no advisory with no MaxProudShare given
//	anti-test of: TestAGivenMaxProudShareBelowTheBallsShareMakesItProud
//	added: 2026-12-15
//
//	ft:id=assess.seen.the_same_ball_under_the_default_max_proud_share_is_not_proud
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameBallUnderTheDefaultMaxProudShareIsNotProud(t *testing.T) {
	// Worked by hand: a third, 0.3333, is under the default of 0.5.
	report := seenTestReport(t, seenTestBall(seenTestBigRadius, 0, 0))
	instrumentTestNone(t, report, CodeBallProud)
}

// TestAHorizonWithNoWordJustInsideItsOpeningIsBare
//
//	tests: InstrumentSuite
//	behaviour: a word 12.1 from a ball whose opening is 12 leaves it bare: one advisory, no measure
//	added: 2026-12-15
//
//	ft:id=assess.seen.a_horizon_with_no_word_just_inside_its_opening_is_bare
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHorizonWithNoWordJustInsideItsOpeningIsBare(t *testing.T) {
	// Worked by hand: the ball of radius 20 with no Window has an opening
	// of 12, about x 10. The word is at x 10 + 12 + 0.1 = 22.1, on a
	// face at the middle, so it is 12.1 from the ball's middle, outside.
	report := seenTestReport(t, seenTestBare(seenTestWindow+seenTestJust))
	found := instrumentTestOne(t, report, CodeHorizonBare,
		sassess.SeverityAdvisory, "ball")
	if found.Measurement != (sassess.Measurement{}) {
		t.Errorf("measurement is %+v, want none", found.Measurement)
	}
	openingTestFocus(t, found, seenTestBallX, 0)
}

// seenTestBare is the ball of radius 20 about x 10 and a word on the
// face a distance to the right of the ball's middle.
func seenTestBare(away float64) cluster.Instrument {
	made := seenTestBall(seenTestBigRadius, 0, seenTestBallX)
	made.Faces[0].Words = []cluster.Word{
		seenTestWord(seenTestBallX + away)}
	return made
}

// TestAHorizonWithAWordJustInsideItsOpeningIsNotBare
//
//	tests: InstrumentSuite
//	behaviour: a word 11.9 from a ball whose opening is 12 is a fixed mark: no bare advisory
//	anti-test of: TestAHorizonWithNoWordJustInsideItsOpeningIsBare
//	added: 2026-12-15
//
//	ft:id=assess.seen.a_horizon_with_a_word_just_inside_its_opening_is_not_bare
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHorizonWithAWordJustInsideItsOpeningIsNotBare(t *testing.T) {
	// Worked by hand: the word is at x 10 + 12 - 0.1 = 21.9, 11.9 from
	// the ball's middle, inside its opening of 12. A word exactly on the
	// edge, 12 away, is covered too.
	for _, away := range []float64{seenTestWindow - seenTestJust,
		seenTestWindow} {
		report := seenTestReport(t, seenTestBare(away))
		instrumentTestNone(t, report, CodeHorizonBare)
	}
}

// TestAWordOnAnotherFaceInsideTheOpeningIsAFixedMark
//
//	tests: InstrumentSuite
//	behaviour: a word of a second face, set off from the middle, within the ball's opening is fixed
//	added: 2026-12-15
//
//	ft:id=assess.seen.a_word_on_another_face_inside_the_opening_is_a_fixed_mark
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWordOnAnotherFaceInsideTheOpeningIsAFixedMark(t *testing.T) {
	// Worked by hand: the second face is at x 5 and its word 16.9 from
	// its own place, so it stands at x 21.9 on the plate, 11.9 from the
	// ball's middle at x 10: inside the opening of 12.
	made := seenTestBall(seenTestBigRadius, 0, seenTestBallX)
	words := instrumentTestWordsFace()
	words.At = artwork.Point{X: 5}
	words.Words = []cluster.Word{seenTestWord(seenTestBallX +
		seenTestWindow - seenTestJust - 5)}
	made.Faces = append(made.Faces, words)
	instrumentTestNone(t, seenTestReport(t, made), CodeHorizonBare)
}

// TestAWordOnAnotherFaceOutsideTheOpeningLeavesTheHorizonBare
//
//	tests: InstrumentSuite
//	behaviour: a word of a second face standing 12.1 from the ball does not count: one bare advisory
//	anti-test of: TestAWordOnAnotherFaceInsideTheOpeningIsAFixedMark
//	added: 2026-12-15
//
//	ft:id=assess.seen.a_word_on_another_face_outside_the_opening_leaves_the_horizon_bare
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWordOnAnotherFaceOutsideTheOpeningLeavesTheHorizonBare(t *testing.T) {
	// Worked by hand: as the test it is the anti-test of, but the word
	// is 17.1 along from the second face at x 5, so it stands at x 22.1,
	// 12.1 from the ball's middle, outside its opening of 12.
	made := seenTestBall(seenTestBigRadius, 0, seenTestBallX)
	words := instrumentTestWordsFace()
	words.At = artwork.Point{X: 5}
	words.Words = []cluster.Word{seenTestWord(seenTestBallX +
		seenTestWindow + seenTestJust - 5)}
	made.Faces = append(made.Faces, words)
	instrumentTestOne(t, seenTestReport(t, made), CodeHorizonBare,
		sassess.SeverityAdvisory, "ball")
}

// TestACounterWithNoGroundRoleOrTheFaceRoleIsPlain
//
//	tests: InstrumentSuite
//	behaviour: a counter whose ground is the face role, named or not, has contrast 1 under 1.25
//	added: 2026-12-15
//
//	ft:id=assess.seen.a_counter_with_no_ground_role_or_the_face_role_is_plain
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACounterWithNoGroundRoleOrTheFaceRoleIsPlain(t *testing.T) {
	// Worked by hand: with no ground the counter falls back to the face
	// role, and a colour against itself has a contrast of
	// (L + 0.05) / (L + 0.05) = 1, under the limit of 1.25. Naming the
	// face role is the same.
	for _, ground := range []string{"", cluster.RoleFace} {
		report := seenTestReport(t, seenTestCounter(ground))
		found := instrumentTestOne(t, report, CodeOpeningPlain,
			sassess.SeverityAdvisory, "odo")
		instrumentTestMeasure(t, found.Measurement, 1, seenTestPlainLimit,
			true, instrumentTestTolerance)
		openingTestFocus(t, found, 0, seenTestCounterY)
	}
}

// TestACounterWithAClearlyDifferentGroundIsNotPlain
//
//	tests: InstrumentSuite
//	behaviour: a counter whose ground is the ink role, contrast 15.3 on the face, has no finding
//	anti-test of: TestACounterWithNoGroundRoleOrTheFaceRoleIsPlain
//	added: 2026-12-15
//
//	ft:id=assess.seen.a_counter_with_a_clearly_different_ground_is_not_plain
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACounterWithAClearlyDifferentGroundIsNotPlain(t *testing.T) {
	// Worked by hand: see seenTestInkContrast, 15.27, far over 1.25.
	report := seenTestReport(t, seenTestCounter(cluster.RoleInk))
	instrumentTestNone(t, report, CodeOpeningPlain)
	if seenTestInkContrast < seenTestPlainLimit {
		t.Fatal("the worked contrast is under the limit")
	}
}

// TestAFrameWithNeitherHorizonNorCounterGivesNoneOfTheThree
//
//	tests: InstrumentSuite
//	behaviour: the plain tachometer has no ball-proud, horizon-bare or opening-plain finding
//	added: 2026-12-15
//
//	ft:id=assess.seen.a_frame_with_neither_horizon_nor_counter_gives_none_of_the_three
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFrameWithNeitherHorizonNorCounterGivesNoneOfTheThree(t *testing.T) {
	report := seenTestReport(t, instrumentTestTach())
	for _, code := range []string{CodeBallProud, CodeHorizonBare,
		CodeOpeningPlain} {
		instrumentTestNone(t, report, code)
	}
}

// TestAFrameWithAHorizonAndACounterGivesTheirFindings
//
//	tests: InstrumentSuite
//	behaviour: a tachometer with a bare ball and a plain counter has both advisories, one each
//	anti-test of: TestAFrameWithNeitherHorizonNorCounterGivesNoneOfTheThree
//	added: 2026-12-15
//
//	ft:id=assess.seen.a_frame_with_a_horizon_and_a_counter_gives_their_findings
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFrameWithAHorizonAndACounterGivesTheirFindings(t *testing.T) {
	// Worked by hand: neither has a word or a ground, so both are found,
	// one each, in whatever order the report lists them.
	made := seenTestCounter("")
	made.Horizons = []cluster.Horizon{{ID: "ball", Attitude: "pose",
		Radius: seenTestBigRadius}}
	report := seenTestReport(t, made)
	var seen []string
	for _, found := range report.Findings() {
		if found.Code == CodeOpeningPlain || found.Code == CodeHorizonBare {
			seen = append(seen, found.Code+" "+found.PartPath)
		}
	}
	want := []string{"horizon-bare ball", "opening-plain odo"}
	slices.Sort(seen)
	if !slices.Equal(seen, want) {
		t.Errorf("findings are %v, want %v", seen, want)
	}
}

// TestAMaxProudShareBelowNoughtOrNotFiniteIsErrInstrument
//
//	tests: InstrumentSuite
//	behaviour: a MaxProudShare or MinProudShare below nought, not a number or infinite is refused
//	added: 2026-12-15
//
//	ft:id=assess.seen.a_max_proud_share_below_nought_or_not_finite_is_err_instrument
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMaxProudShareBelowNoughtOrNotFiniteIsErrInstrument(t *testing.T) {
	const below = -0.1 // picked by the cockpit work, 2026-12-15: under nought
	for name, share := range map[string]float64{
		"below nought":   below,
		"not a number":   math.NaN(),
		"infinite":       math.Inf(1),
		"minus infinity": math.Inf(-1),
	} {
		for field, opts := range map[string]InstrumentOptions{
			"MaxProudShare": {MaxProudShare: share},
			"MinProudShare": {MinProudShare: share},
		} {
			_, err := InstrumentSuite(opts)
			if !errors.Is(err, ErrInstrument) {
				t.Errorf("%s %s: error is %v, want one wrapping "+
					"ErrInstrument", field, name, err)
			}
		}
	}
}

// TestAMaxProudShareOfNoughtOrAboveIsAccepted
//
//	tests: InstrumentSuite
//	behaviour: a MaxProudShare and MinProudShare of nought or 0.3 make a suite with no error
//	anti-test of: TestAMaxProudShareBelowNoughtOrNotFiniteIsErrInstrument
//	added: 2026-12-15
//
//	ft:id=assess.seen.a_max_proud_share_of_nought_or_above_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMaxProudShareOfNoughtOrAboveIsAccepted(t *testing.T) {
	for _, share := range []float64{0, seenTestGivenLimit} {
		opts := InstrumentOptions{MaxProudShare: share,
			MinProudShare: share}
		if _, err := InstrumentSuite(opts); err != nil {
			t.Errorf("share %v: error is %v, want none", share, err)
		}
	}
}

// TestTheSeenCriterionComesLastAndOnce
//
//	tests: InstrumentSuite
//	behaviour: the suite's last criterion is instrument.seen, and it is in the suite once
//	added: 2026-12-15
//
//	ft:id=assess.seen.the_seen_criterion_comes_last_and_once
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSeenCriterionComesLastAndOnce(t *testing.T) {
	ids := openingTestIDs(t, InstrumentOptions{})
	count := 0
	for _, id := range ids {
		if id == instrumentSeenID {
			count++
		}
	}
	if ids[len(ids)-1] != instrumentSeenID || count != 1 {
		t.Errorf("the criteria are %v, want the seen one once, last", ids)
	}
}

// TestTheSeenCriterionIsNotAmongTheFirstTenCriteria
//
//	tests: InstrumentSuite
//	behaviour: none of the first ten criteria is instrument.seen
//	anti-test of: TestTheSeenCriterionComesLastAndOnce
//	added: 2026-12-15
//
//	ft:id=assess.seen.the_seen_criterion_is_not_among_the_first_ten_criteria
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSeenCriterionIsNotAmongTheFirstTenCriteria(t *testing.T) {
	ids := openingTestIDs(t, InstrumentOptions{})
	if slices.Contains(ids[:len(ids)-1], instrumentSeenID) {
		t.Errorf("the criteria are %v, want the seen one only last", ids)
	}
}

// The balls the ball-deep tests ask about, each picked by the cockpit
// work, 2026-12-15, unless it says it is worked by hand.
const (
	// seenTestDeepRadius is the radius of the balls. Picked: 100, so a
	// window of a few tens makes a cap of a few millimetres.
	seenTestDeepRadius = 100.0
	// seenTestDeepUnder is a window that is deep. Picked: 19. Worked by
	// hand: the cap is 100 - sqrt(10000 - 361) = 100 - 98.178409 =
	// 1.821591 proud, a share of 0.095873 over 19, under the least 0.1.
	seenTestDeepUnder      = 19.0
	seenTestDeepUnderShare = 0.095873
	// seenTestDeepJust is a window just passing. Picked: 20. Worked by
	// hand: 100 - sqrt(10000 - 400) = 100 - 97.979590 = 2.020410, a
	// share of 0.101021, just over the least.
	seenTestDeepJust = 20.0
	// seenTestDeepWide is a window well passing. Picked: 30. Worked by
	// hand: 100 - sqrt(10000 - 900) = 4.606080, a share of 0.153536.
	seenTestDeepWide  = 30.0
	seenTestDeepShare = 0.153536
	// seenTestDeepLimit is the least share the suite allows by default.
	// Defined by the specification: instrumentDeep.
	seenTestDeepLimit = 0.1
	// seenTestDeepGiven is a MinProudShare above the wide ball's share.
	// Picked: 0.2.
	seenTestDeepGiven = 0.2
	// seenTestShareWithin is how far a share may be from the six places
	// worked by hand. Picked: 1e-5, over their rounding.
	seenTestShareWithin = 1e-5
	// seenTestWords is how a deep ball's message begins. Defined by the
	// specification of seenCriterion.
	seenTestWords = "balls too deep: "
)

// TestABallStandingJustUnderATenthOfItsOpeningIsOneDeepWarning
//
//	tests: InstrumentSuite
//	behaviour: a ball of 100 with a window of 19 stands 0.0959 of it proud: one warning at its place
//	added: 2026-12-15
//
//	ft:id=assess.seen.a_ball_standing_just_under_a_tenth_of_its_opening_is_one_deep_warning
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallStandingJustUnderATenthOfItsOpeningIsOneDeepWarning(
	t *testing.T) {
	// Worked by hand: see seenTestDeepUnderShare, under the least 0.1.
	report := seenTestReport(t, seenTestBall(seenTestDeepRadius,
		seenTestDeepUnder, 0))
	found := instrumentTestOne(t, report, CodeBallDeep,
		sassess.SeverityWarning, "ball")
	if math.Abs(found.Measurement.Measured-seenTestDeepUnderShare) >
		seenTestShareWithin ||
		found.Measurement.Limit != seenTestDeepLimit ||
		!found.Measurement.Minimum || !found.Measurement.Violated() {
		t.Errorf("measurement is %+v, want %v against a least of %v",
			found.Measurement, seenTestDeepUnderShare, seenTestDeepLimit)
	}
	openingTestFocus(t, found, 0, 0)
}

// TestABallStandingJustOverATenthOfItsOpeningIsNotDeep
//
//	tests: InstrumentSuite
//	behaviour: balls of 100 with windows of 20 and 30 stand 0.101 and 0.154 of it proud: no warning
//	anti-test of: TestABallStandingJustUnderATenthOfItsOpeningIsOneDeepWarning
//	added: 2026-12-15
//
//	ft:id=assess.seen.a_ball_standing_just_over_a_tenth_of_its_opening_is_not_deep
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallStandingJustOverATenthOfItsOpeningIsNotDeep(t *testing.T) {
	// Worked by hand: 0.101021 and 0.153536, both over 0.1.
	for _, window := range []float64{seenTestDeepJust, seenTestDeepWide} {
		report := seenTestReport(t,
			seenTestBall(seenTestDeepRadius, window, 0))
		instrumentTestNone(t, report, CodeBallDeep)
	}
}

// TestADeepBallsMessageBeginsWithBallsTooDeep
//
//	tests: InstrumentSuite
//	behaviour: the message of a ball-deep finding begins with the words balls too deep, a colon and a space
//	added: 2026-12-15
//
//	ft:id=assess.seen.a_deep_balls_message_begins_with_balls_too_deep
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADeepBallsMessageBeginsWithBallsTooDeep(t *testing.T) {
	report := seenTestReport(t, seenTestBall(seenTestDeepRadius,
		seenTestDeepUnder, 0))
	found := instrumentTestOne(t, report, CodeBallDeep,
		sassess.SeverityWarning, "ball")
	if !strings.HasPrefix(found.Message, seenTestWords) {
		t.Errorf("message is %q, want it to begin %q", found.Message,
			seenTestWords)
	}
}

// TestAProudBallsMessageDoesNotBeginWithBallsTooDeep
//
//	tests: InstrumentSuite
//	behaviour: the message of a ball-proud finding does not begin with the words balls too deep
//	anti-test of: TestADeepBallsMessageBeginsWithBallsTooDeep
//	added: 2026-12-15
//
//	ft:id=assess.seen.a_proud_balls_message_does_not_begin_with_balls_too_deep
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAProudBallsMessageDoesNotBeginWithBallsTooDeep(t *testing.T) {
	report := seenTestReport(t, seenTestBall(seenTestRadius, seenTestOver, 0))
	found := instrumentTestOne(t, report, CodeBallProud,
		sassess.SeverityAdvisory, "ball")
	if strings.HasPrefix(found.Message, seenTestWords) {
		t.Errorf("message is %q, want it not to begin %q", found.Message,
			seenTestWords)
	}
}

// TestAGivenMinProudShareAboveTheBallsShareMakesItDeep
//
//	tests: InstrumentSuite
//	behaviour: a ball of 100 with a window of 30, 0.154 proud, is deep against a MinProudShare of 0.2
//	added: 2026-12-15
//
//	ft:id=assess.seen.a_given_min_proud_share_above_the_balls_share_makes_it_deep
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAGivenMinProudShareAboveTheBallsShareMakesItDeep(t *testing.T) {
	// Worked by hand: 0.153536 is under the given 0.2.
	opts := instrumentTestOptions()
	opts.MinProudShare = seenTestDeepGiven
	report := instrumentTestAssess(t, seenTestBall(seenTestDeepRadius,
		seenTestDeepWide, 0), opts)
	found := instrumentTestOne(t, report, CodeBallDeep,
		sassess.SeverityWarning, "ball")
	if found.Measurement.Limit != seenTestDeepGiven ||
		math.Abs(found.Measurement.Measured-seenTestDeepShare) >
			seenTestShareWithin {
		t.Errorf("measurement is %+v, want %v against %v",
			found.Measurement, seenTestDeepShare, seenTestDeepGiven)
	}
}

// TestTheSameBallUnderTheDefaultMinProudShareIsNotDeep
//
//	tests: InstrumentSuite
//	behaviour: the ball of 100 with a window of 30 has no ball-deep finding with no MinProudShare given
//	anti-test of: TestAGivenMinProudShareAboveTheBallsShareMakesItDeep
//	added: 2026-12-15
//
//	ft:id=assess.seen.the_same_ball_under_the_default_min_proud_share_is_not_deep
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameBallUnderTheDefaultMinProudShareIsNotDeep(t *testing.T) {
	// Worked by hand: 0.153536 is over the default least of 0.1.
	report := seenTestReport(t, seenTestBall(seenTestDeepRadius,
		seenTestDeepWide, 0))
	instrumentTestNone(t, report, CodeBallDeep)
}
