// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/manufactory/cluster"
	"github.com/slayer-engine/ninjafilm/display/artwork"
	sassess "github.com/slayer-engine/scrith/assess"
)

// The numbers the opening tests share. Each was picked by the cockpit
// work, 2026-12-15, unless it says it is defined.
const (
	// openingTestWeb is the plate the suite leaves by default, in
	// millimetres. Defined by the specification of openingCriterion: the
	// default web is one millimetre.
	openingTestWeb = 1.0
	// openingTestUnder is a gap just under the web. Picked: 0.9, a tenth
	// of a millimetre short, far above rounding.
	openingTestUnder = 0.9
	// openingTestRoomy is a gap above the default web and below a web of
	// two. Picked: 1.5.
	openingTestRoomy = 1.5
	// openingTestGivenWeb is a MinWebMM above the default. Picked: 2.
	openingTestGivenWeb = 2.0
	// openingTestLowWeb is a MinWebMM below the default and below the
	// gap just under it. Picked: 0.5.
	openingTestLowWeb = 0.5
	// openingTestEdgeWide is the width of the readouts set by the edge or
	// by each other. Picked: 10, so half of it is 5.
	openingTestEdgeWide = 10.0
	// openingTestSmallSide is the side of the small square readouts that
	// cover a single mark. Picked: 2, so half of it is 1.
	openingTestSmallSide = 2.0
	// openingTestTenth is how far a small opening is put short of a mark
	// or past it. Picked: a tenth of a millimetre.
	openingTestTenth = 0.1
	// openingTestMetres is how many metres a millimetre is. Defined.
	openingTestMetres = 0.001
)

// The places the opening tests ask about, in millimetres on the face of
// the tachometer, whose dial stands on a radius of 34 and whose numerals
// stand on 25. Each was picked by the cockpit work, 2026-12-15.
const (
	// openingTestTop is where the tick of value 4 ends: the scale runs
	// from -135 to 135 degrees over 0 to 8, so value 4 is at nought
	// degrees, straight up, 34 from the middle. Worked by hand.
	openingTestTop = 34.0
	// openingTestNumeral is where the numeral of value 4 has its middle:
	// straight up, 25 from the middle. Worked by hand.
	openingTestNumeral = 25.0
	// openingTestWordX and openingTestWordY are where the test word
	// stands on the face, from the face's own place. Picked: off the
	// axes, and clear of every numeral, whose nearest is at (13.9, 20.8).
	openingTestWordX = 10.0
	openingTestWordY = 20.0
	// openingTestOffset is how far the face is set to the right. Picked:
	// 6, far above the 2 a small opening is wide.
	openingTestOffset = 6.0
	// openingTestAllMarks is the marks lost to the big opening: nine tick
	// ends at 34, nine numerals at 25 and the word at root 500, 22.4,
	// all inside 35. Worked by hand: 9 + 9 + 1.
	openingTestAllMarks = 19.0
	// openingTestNumerals is the nine numerals the default window of a
	// horizon of radius 45 covers: 0.6 of 45 is 27, over the 25 they
	// stand on. Worked by hand.
	openingTestNumerals = 9.0
)

// openingTestTach is a tachometer with its needle and face and nothing
// else. The openings tests add to it.
func openingTestTach() cluster.Instrument {
	return instrumentTestTach()
}

// openingTestSmall is a lit readout 2 by 2 about a place.
func openingTestSmall(id string, x, y float64) cluster.Readout {
	readout := instrumentTestLitReadout(id, x, openingTestSmallSide)
	readout.At.Y = y
	readout.Tall = openingTestSmallSide
	return readout
}

// openingTestPair is a panel of two readouts 10 wide, "ra" about x -10,
// so its edges are -15 and -5, and "rb" a gap along x from it.
func openingTestPair(gap float64) cluster.Instrument {
	return instrumentTestReadouts(
		instrumentTestLitReadout("ra", -10, openingTestEdgeWide),
		instrumentTestLitReadout("rb", gap, openingTestEdgeWide))
}

// openingTestFocus says if a finding's focus is not the place, in
// millimetres, as metres.
func openingTestFocus(t *testing.T, found sassess.Finding, x, y float64) {
	t.Helper()
	got := found.Region.Focus
	if math.Abs(got.X-x*openingTestMetres) > instrumentTestTolerance ||
		math.Abs(got.Y-y*openingTestMetres) > instrumentTestTolerance {
		t.Errorf("focus is %v, want (%v, %v) mm in metres", got, x, y)
	}
}

// openingTestReport is the report of the instrument under the default
// options of the tests.
func openingTestReport(t *testing.T, made cluster.Instrument) sassess.Report {
	t.Helper()
	return instrumentTestAssess(t, made, instrumentTestOptions())
}

// openingTestLost ends the test unless the report has exactly one
// mark-in-opening finding, on the face, that counts the marks given
// against none, at the place given in millimetres.
func openingTestLost(t *testing.T, report sassess.Report, marks, x, y float64) {
	t.Helper()
	found := instrumentTestOne(t, report, CodeMarkInOpening,
		sassess.SeverityWarning, instrumentTestFace)
	instrumentTestMeasure(t, found.Measurement, marks, 0, false,
		instrumentTestTolerance)
	openingTestFocus(t, found, x, y)
}

// TestTwoReadoutsJustUnderTheWebApartAreOneWarningOnTheFirst
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: readouts 0.9 apart against a web of 1 are one crowded warning on the first, between them
//	added: 2026-12-15
//
//	ft:id=assess.opening.two_readouts_just_under_the_web_apart_are_one_warning_on_the_first
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoReadoutsJustUnderTheWebApartAreOneWarningOnTheFirst(t *testing.T) {
	// Worked by hand: "ra" is 10 wide about x -10, so its right edge is
	// -5. "rb" is 10 wide about x 0.9, so its left edge is -4.1. The gap
	// is 0.9, under the web of 1. The finding is at the half way of the
	// middles, (-10 + 0.9) / 2 = -4.55, on y nought.
	report := openingTestReport(t, openingTestPair(openingTestUnder))
	found := instrumentTestOne(t, report, CodeOpeningCrowded,
		sassess.SeverityWarning, "ra")
	instrumentTestMeasure(t, found.Measurement, openingTestUnder,
		openingTestWeb, true, instrumentTestTolerance)
	openingTestFocus(t, found, (-10+openingTestUnder)/2, 0)
}

// TestTwoReadoutsExactlyTheWebApartAreNotCrowded
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: readouts exactly 1 apart against a web of 1 have no crowded finding
//	anti-test of: TestTwoReadoutsJustUnderTheWebApartAreOneWarningOnTheFirst
//	added: 2026-12-15
//
//	ft:id=assess.opening.two_readouts_exactly_the_web_apart_are_not_crowded
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoReadoutsExactlyTheWebApartAreNotCrowded(t *testing.T) {
	// Worked by hand: "rb" about x 1 has its left edge at -4, and "ra"'s
	// right edge is -5, so the gap is 1, which is not less than the web.
	report := openingTestReport(t, openingTestPair(openingTestWeb))
	instrumentTestNone(t, report, CodeOpeningCrowded)
}

// TestAReadoutJustUnderTheWebFromTheFacesEdgeIsOneWarning
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a readout 0.9 from the face's edge on a square case is one crowded warning at its middle
//	added: 2026-12-15
//
//	ft:id=assess.opening.a_readout_just_under_the_web_from_the_faces_edge_is_one_warning
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAReadoutJustUnderTheWebFromTheFacesEdgeIsOneWarning(t *testing.T) {
	// Worked by hand: the case is 80 by 60 with a bezel of 3, so the face
	// reaches x 37. A readout 10 wide about x 31.1 has its right edge at
	// 36.1, 0.9 from the face's edge (and 3.9 from the case's, so it is
	// the bezel that is counted). It is the only opening.
	readout := instrumentTestLitReadout("edge", 37-openingTestUnder-
		openingTestEdgeWide/2, openingTestEdgeWide)
	report := openingTestReport(t, instrumentTestReadouts(readout))
	found := instrumentTestOne(t, report, CodeOpeningCrowded,
		sassess.SeverityWarning, "edge")
	instrumentTestMeasure(t, found.Measurement, openingTestUnder,
		openingTestWeb, true, instrumentTestTolerance)
	openingTestFocus(t, found, readout.At.X, 0)
}

// TestAReadoutExactlyTheWebFromTheFacesEdgeIsNotCrowded
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a readout exactly 1 from the face's edge on a square case has no crowded finding
//	anti-test of: TestAReadoutJustUnderTheWebFromTheFacesEdgeIsOneWarning
//	added: 2026-12-15
//
//	ft:id=assess.opening.a_readout_exactly_the_web_from_the_faces_edge_is_not_crowded
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAReadoutExactlyTheWebFromTheFacesEdgeIsNotCrowded(t *testing.T) {
	// Worked by hand: about x 31 the right edge is 36, and 37 - 36 = 1.
	readout := instrumentTestLitReadout("edge", 31, openingTestEdgeWide)
	report := openingTestReport(t, instrumentTestReadouts(readout))
	instrumentTestNone(t, report, CodeOpeningCrowded)
}

// openingTestBall is the tachometer with its face and needle taken off
// and one horizon of radius 30 with a Window as given, about (10, 0).
func openingTestBall(window float64) cluster.Instrument {
	made := openingTestTach()
	made.Faces, made.Needles = nil, nil
	made.Horizons = []cluster.Horizon{{ID: "ball", Attitude: "pose",
		At: artwork.Point{X: 10}, Radius: 30, Window: window}}
	return made
}

// TestARoundOpeningJustUnderTheWebFromARoundFacesEdgeIsOneWarning
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a horizon window reaching 36.1 on a face of radius 37 is one crowded warning at its middle
//	added: 2026-12-15
//
//	ft:id=assess.opening.a_round_opening_just_under_the_web_from_a_round_faces_edge_is_one_warning
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoundOpeningJustUnderTheWebFromARoundFacesEdgeIsOneWarning(t *testing.T) {
	// Worked by hand: the case is of radius 40 with a bezel of 3, so the
	// face is 37. A window of 26.1 about (10, 0) reaches 10 + 26.1 =
	// 36.1, 0.9 short of the edge.
	report := openingTestReport(t, openingTestBall(26+openingTestTenth))
	found := instrumentTestOne(t, report, CodeOpeningCrowded,
		sassess.SeverityWarning, "ball")
	instrumentTestMeasure(t, found.Measurement, openingTestUnder,
		openingTestWeb, true, instrumentTestTolerance)
	openingTestFocus(t, found, 10, 0)
}

// TestARoundOpeningExactlyTheWebFromARoundFacesEdgeIsNotCrowded
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a horizon window reaching 36 on a face of radius 37 has no crowded finding
//	anti-test of: TestARoundOpeningJustUnderTheWebFromARoundFacesEdgeIsOneWarning
//	added: 2026-12-15
//
//	ft:id=assess.opening.a_round_opening_exactly_the_web_from_a_round_faces_edge_is_not_crowded
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoundOpeningExactlyTheWebFromARoundFacesEdgeIsNotCrowded(t *testing.T) {
	// Worked by hand: a window of 26 about (10, 0) reaches 36, and
	// 37 - 36 = 1.
	report := openingTestReport(t, openingTestBall(26))
	instrumentTestNone(t, report, CodeOpeningCrowded)
}

// TestAGivenMinWebAboveTheDefaultFlagsAGapOfOneAndAHalf
//
//	tests: InstrumentSuite
//	behaviour: with MinWebMM 2, readouts 1.5 apart are crowded against a limit of 2
//	added: 2026-12-15
//
//	ft:id=assess.opening.a_given_min_web_above_the_default_flags_a_gap_of_one_and_a_half
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAGivenMinWebAboveTheDefaultFlagsAGapOfOneAndAHalf(t *testing.T) {
	// Worked by hand: "rb" about x 1.5 has its left edge at -3.5, and
	// "ra"'s right edge is -5, so the gap is 1.5, under the 2 asked for.
	opts := instrumentTestOptions()
	opts.MinWebMM = openingTestGivenWeb
	report := instrumentTestAssess(t, openingTestPair(openingTestRoomy),
		opts)
	found := instrumentTestOne(t, report, CodeOpeningCrowded,
		sassess.SeverityWarning, "ra")
	instrumentTestMeasure(t, found.Measurement, openingTestRoomy,
		openingTestGivenWeb, true, instrumentTestTolerance)
}

// TestTheDefaultWebLeavesAGapOfOneAndAHalfAlone
//
//	tests: InstrumentSuite
//	behaviour: with no MinWebMM, readouts 1.5 apart are not crowded, 1.5 being over the web of 1
//	anti-test of: TestAGivenMinWebAboveTheDefaultFlagsAGapOfOneAndAHalf
//	added: 2026-12-15
//
//	ft:id=assess.opening.the_default_web_leaves_a_gap_of_one_and_a_half_alone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheDefaultWebLeavesAGapOfOneAndAHalfAlone(t *testing.T) {
	report := openingTestReport(t, openingTestPair(openingTestRoomy))
	instrumentTestNone(t, report, CodeOpeningCrowded)
}

// TestAGivenMinWebBelowTheDefaultLetsAGapOfNineTenthsPass
//
//	tests: InstrumentSuite
//	behaviour: with MinWebMM 0.5, readouts 0.9 apart are not crowded, 0.9 being over 0.5
//	added: 2026-12-15
//
//	ft:id=assess.opening.a_given_min_web_below_the_default_lets_a_gap_of_nine_tenths_pass
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAGivenMinWebBelowTheDefaultLetsAGapOfNineTenthsPass(t *testing.T) {
	opts := instrumentTestOptions()
	opts.MinWebMM = openingTestLowWeb
	report := instrumentTestAssess(t, openingTestPair(openingTestUnder),
		opts)
	instrumentTestNone(t, report, CodeOpeningCrowded)
}

// TestTheDefaultWebFlagsTheSameGapOfNineTenths
//
//	tests: InstrumentSuite
//	behaviour: with no MinWebMM, the readouts 0.9 apart that a web of 0.5 lets pass are crowded
//	anti-test of: TestAGivenMinWebBelowTheDefaultLetsAGapOfNineTenthsPass
//	added: 2026-12-15
//
//	ft:id=assess.opening.the_default_web_flags_the_same_gap_of_nine_tenths
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheDefaultWebFlagsTheSameGapOfNineTenths(t *testing.T) {
	report := openingTestReport(t, openingTestPair(openingTestUnder))
	instrumentTestOne(t, report, CodeOpeningCrowded,
		sassess.SeverityWarning, "ra")
}

// openingTestWith is the tachometer with a small readout about a place.
func openingTestWith(x, y float64) cluster.Instrument {
	made := openingTestTach()
	made.Readouts = []cluster.Readout{openingTestSmall("hole", x, y)}
	return made
}

// TestATicksOuterEndInAnOpeningIsOneMarkLostOnTheFace
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a 2 by 2 readout over the outer end of the top tick loses the face one mark
//	added: 2026-12-15
//
//	ft:id=assess.opening.a_ticks_outer_end_in_an_opening_is_one_mark_lost_on_the_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATicksOuterEndInAnOpeningIsOneMarkLostOnTheFace(t *testing.T) {
	// Worked by hand: the tick of value 4 is at nought degrees, so its
	// outer end is (0, 34). The readout, 2 by 2 about (0, 34), is x -1 to
	// 1 and y 33 to 35, which holds it. No other tick ends there, no
	// numeral has its middle there (they are on radius 25), and no word
	// stands there. One mark, at the opening's middle.
	report := openingTestReport(t, openingTestWith(0, openingTestTop))
	openingTestLost(t, report, 1, 0, openingTestTop)
}

// TestAnOpeningATenthShortOfATicksOuterEndLosesNothing
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a 2 by 2 readout ending 0.1 short of the top tick's outer end loses the face no mark
//	anti-test of: TestATicksOuterEndInAnOpeningIsOneMarkLostOnTheFace
//	added: 2026-12-15
//
//	ft:id=assess.opening.an_opening_a_tenth_short_of_a_ticks_outer_end_loses_nothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOpeningATenthShortOfATicksOuterEndLosesNothing(t *testing.T) {
	// Worked by hand: about (0, 32.9) the readout is y 31.9 to 33.9, so
	// the outer end at y 34 is 0.1 outside. The tick's body runs through
	// the opening, but only its outer end counts.
	report := openingTestReport(t,
		openingTestWith(0, openingTestTop-openingTestTenth-1))
	instrumentTestNone(t, report, CodeMarkInOpening)
}

// TestANumeralsMiddleInAnOpeningIsOneMarkLostOnTheFace
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a 2 by 2 readout over the middle of the top numeral loses the face one mark
//	added: 2026-12-15
//
//	ft:id=assess.opening.a_numerals_middle_in_an_opening_is_one_mark_lost_on_the_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANumeralsMiddleInAnOpeningIsOneMarkLostOnTheFace(t *testing.T) {
	// Worked by hand: the numeral of value 4 has its middle at (0, 25).
	// The readout about (0, 25) is x -1 to 1 and y 24 to 26. The tick's
	// outer end is at y 34, far above it, so the one mark is the numeral.
	report := openingTestReport(t, openingTestWith(0, openingTestNumeral))
	openingTestLost(t, report, 1, 0, openingTestNumeral)
}

// TestAnOpeningNotOverANumeralsMiddleLosesNothingThoughItTouchesTheGlyph
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a readout 0.9 above a numeral's middle, over its glyph but not its middle, loses no mark
//	anti-test of: TestANumeralsMiddleInAnOpeningIsOneMarkLostOnTheFace
//	added: 2026-12-15
//
//	ft:id=assess.opening.an_opening_not_over_a_numerals_middle_loses_nothing_though_it_touches_the_glyph
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOpeningNotOverANumeralsMiddleLosesNothingThoughItTouchesTheGlyph(t *testing.T) {
	// Worked by hand: the numerals are 4.5 tall, so the top one covers y
	// 22.75 to 27.25 and is under a readout about (0, 26.9), which is y
	// 25.9 to 27.9. The numeral's middle, at y 25, is 0.9 below the
	// readout, so it is outside, and only the glyph is under it.
	report := openingTestReport(t,
		openingTestWith(0, openingTestNumeral+1+openingTestUnder))
	instrumentTestNone(t, report, CodeMarkInOpening)
}

// openingTestWordFace is the tachometer with one word on its face, set
// at (10, 20) from the face's place.
func openingTestWordFace() cluster.Instrument {
	made := openingTestTach()
	made.Faces[0].Words = []cluster.Word{{
		Text: "rpm", Font: "plain", Tall: 4,
		At:     artwork.Point{X: openingTestWordX, Y: openingTestWordY},
		Anchor: artwork.Start,
	}}
	return made
}

// TestAWordsPlaceInAnOpeningIsOneMarkLostOnTheFace
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a 2 by 2 readout over the place of a word loses the face one mark
//	added: 2026-12-15
//
//	ft:id=assess.opening.a_words_place_in_an_opening_is_one_mark_lost_on_the_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWordsPlaceInAnOpeningIsOneMarkLostOnTheFace(t *testing.T) {
	// Worked by hand: the face is at the middle, so the word stands at
	// (10, 20). The readout about (10, 20) is x 9 to 11 and y 19 to 21.
	// The nearest numeral's middle, (13.9, 20.8), and every tick end are
	// outside it.
	made := openingTestWordFace()
	made.Readouts = []cluster.Readout{
		openingTestSmall("hole", openingTestWordX, openingTestWordY)}
	openingTestLost(t, openingTestReport(t, made), 1, openingTestWordX,
		openingTestWordY)
}

// TestAnOpeningAMillimetreBelowAWordsPlaceLosesNothing
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a 2 by 2 readout whose top edge is 0.9 under a word's place loses no mark
//	anti-test of: TestAWordsPlaceInAnOpeningIsOneMarkLostOnTheFace
//	added: 2026-12-15
//
//	ft:id=assess.opening.an_opening_a_millimetre_below_a_words_place_loses_nothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOpeningAMillimetreBelowAWordsPlaceLosesNothing(t *testing.T) {
	// Worked by hand: about (10, 18.1) the readout is y 17.1 to 19.1, so
	// the word's place at y 20 is 0.9 above it.
	made := openingTestWordFace()
	made.Readouts = []cluster.Readout{openingTestSmall("hole",
		openingTestWordX, openingTestWordY-1-openingTestUnder)}
	instrumentTestNone(t, openingTestReport(t, made), CodeMarkInOpening)
}

// TestAFaceSetToTheRightLosesTheMarkAtItsPlaceOnTheInstrumentsPlane
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a face at x 6 loses its top tick end to a readout at (6, 34) and not at (0, 34)
//	added: 2026-12-15
//
//	ft:id=assess.opening.a_face_set_to_the_right_loses_the_mark_at_its_place_on_the_instruments_plane
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFaceSetToTheRightLosesTheMarkAtItsPlaceOnTheInstrumentsPlane(t *testing.T) {
	// Worked by hand: the face's place is (6, 0), so the top tick ends at
	// (6, 34). The readout about (6, 34) is x 5 to 7, which holds it. The
	// numeral's middle is (6, 25), outside the readout.
	made := openingTestWith(openingTestOffset, openingTestTop)
	made.Faces[0].At = artwork.Point{X: openingTestOffset}
	openingTestLost(t, openingTestReport(t, made), 1, openingTestOffset,
		openingTestTop)
}

// TestTheOpeningWhereTheOffsetFaceWouldBeWithoutItsPlaceLosesNothing
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a face at x 6 loses nothing to a readout at (0, 34), where its top tick end would be unmoved
//	anti-test of: TestAFaceSetToTheRightLosesTheMarkAtItsPlaceOnTheInstrumentsPlane
//	added: 2026-12-15
//
//	ft:id=assess.opening.the_opening_where_the_offset_face_would_be_without_its_place_loses_nothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheOpeningWhereTheOffsetFaceWouldBeWithoutItsPlaceLosesNothing(t *testing.T) {
	// Worked by hand: with the face at (6, 0), no tick ends within the
	// readout at x -1 to 1: the nearest, value 3, ends at x 6 - 18.9
	// = -12.9, and the top one at x 6.
	made := openingTestWith(0, openingTestTop)
	made.Faces[0].At = artwork.Point{X: openingTestOffset}
	instrumentTestNone(t, openingTestReport(t, made), CodeMarkInOpening)
}

// openingTestBigBall is the tachometer with a word on its face and a
// horizon of radius 36 and a window of 35 about the middle.
func openingTestBigBall() cluster.Instrument {
	made := openingTestWordFace()
	made.Horizons = []cluster.Horizon{{ID: "ball", Attitude: "pose",
		Radius: 36, Window: 35}}
	return made
}

// TestATickANumeralAndAWordInOneOpeningAreCountedInOneWarning
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: nine tick ends, nine numerals and a word in one round opening are one warning of 19 marks
//	added: 2026-12-15
//
//	ft:id=assess.opening.a_tick_a_numeral_and_a_word_in_one_opening_are_counted_in_one_warning
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATickANumeralAndAWordInOneOpeningAreCountedInOneWarning(t *testing.T) {
	// Worked by hand: the opening is round, of radius 35 about the
	// middle. The scale has nine ticks, each major with a numeral. Their
	// outer ends are 34 out and their numerals' middles 25 out, all
	// inside 35. The word's place is (10, 20), root 500, 22.4 out. So
	// 9 + 9 + 1 = 19 marks, one warning for the face and the opening,
	// at the opening's middle, the origin.
	report := openingTestReport(t, openingTestBigBall())
	openingTestLost(t, report, openingTestAllMarks, 0, 0)
}

// TestAFaceWhoseMarksAllMissTheOpeningHasNoMarkFinding
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a face whose ticks, numerals and word all lie outside a window of 12 loses no mark
//	anti-test of: TestATickANumeralAndAWordInOneOpeningAreCountedInOneWarning
//	added: 2026-12-15
//
//	ft:id=assess.opening.a_face_whose_marks_all_miss_the_opening_has_no_mark_finding
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFaceWhoseMarksAllMissTheOpeningHasNoMarkFinding(t *testing.T) {
	// Worked by hand: a horizon of radius 20 with no Window has a window
	// of 0.6 of 20, 12. The tick ends are 34 out, the numerals 25 and
	// the word 22.4, all past 12.
	made := openingTestBigBall()
	made.Horizons[0].Radius, made.Horizons[0].Window = 20, 0
	instrumentTestNone(t, openingTestReport(t, made), CodeMarkInOpening)
}

// openingTestInset is a panel with one inset at (-20, 0): a square
// instrument 30 by 30 with two lit readouts, "ra" 6 wide about x -5
// and "rb" 6 wide a gap along x from it, in the inset's own frame.
func openingTestInset(gap float64) cluster.Instrument {
	inner := cluster.Instrument{
		Name: "manifold",
		Case: cluster.Case{Width: 30, Height: 30, Depth: 10},
		Readouts: []cluster.Readout{
			instrumentTestLitReadout("ra", -5, 6),
			instrumentTestLitReadout("rb", -2+gap+3, 6),
		},
	}
	return cluster.Instrument{
		Name:   "panel",
		Scheme: instrumentTestPlainScheme(),
		Case:   instrumentTestPanelCase(),
		Insets: []cluster.Inset{{At: artwork.Point{X: -20}, Of: inner}},
	}
}

// TestAnInsetsOwnReadoutsJustUnderTheWebApartAreCrowdedInTheInsetsFrame
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: readouts 0.9 apart inside an inset are one crowded warning, named under the inset
//	added: 2026-12-15
//
//	ft:id=assess.opening.an_insets_own_readouts_just_under_the_web_apart_are_crowded_in_the_insets_frame
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetsOwnReadoutsJustUnderTheWebApartAreCrowdedInTheInsetsFrame(t *testing.T) {
	// Worked by hand: in the inset's own frame "ra" is 6 wide about x -5,
	// its right edge -2, and "rb" about x 1.9 has its left edge at -1.1:
	// a gap of 0.9. The inset is set at (-20, 0), so the finding is at
	// the half way of the middles, (-5 + 1.9) / 2 = -1.55, moved by the
	// inset to -21.55. The inset's own opening, the outer frame's, is
	// 2 from the face's edge (its left side is at -35 against 37), so it
	// is the one crowded finding, named under the inset's name.
	report := openingTestReport(t, openingTestInset(openingTestUnder))
	found := instrumentTestOne(t, report, CodeOpeningCrowded,
		sassess.SeverityWarning, "manifold/ra")
	instrumentTestMeasure(t, found.Measurement, openingTestUnder,
		openingTestWeb, true, instrumentTestTolerance)
	openingTestFocus(t, found, -20+(-5+1.9)/2, 0)
}

// TestAnInsetsOwnReadoutsExactlyTheWebApartAreNotCrowded
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: readouts exactly 1 apart inside an inset leave no crowded finding anywhere
//	anti-test of: TestAnInsetsOwnReadoutsJustUnderTheWebApartAreCrowdedInTheInsetsFrame
//	added: 2026-12-15
//
//	ft:id=assess.opening.an_insets_own_readouts_exactly_the_web_apart_are_not_crowded
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetsOwnReadoutsExactlyTheWebApartAreNotCrowded(t *testing.T) {
	// Worked by hand: "ra" ends at -2 and "rb" about x 2 begins at -1, a
	// gap of 1. The inset's opening is 2 from the face's edge. Nothing
	// in either frame is crowded.
	report := openingTestReport(t, openingTestInset(openingTestWeb))
	instrumentTestNone(t, report, CodeOpeningCrowded)
}

// TestATachometerWithNoOpeningsHasNoOpeningFindings
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a tachometer with no readout, horizon, counter or inset has no opening finding of either code
//	added: 2026-12-15
//
//	ft:id=assess.opening.a_tachometer_with_no_openings_has_no_opening_findings
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATachometerWithNoOpeningsHasNoOpeningFindings(t *testing.T) {
	report := openingTestReport(t, openingTestTach())
	instrumentTestNone(t, report, CodeOpeningCrowded)
	instrumentTestNone(t, report, CodeMarkInOpening)
}

// TestATachometerWithOneHorizonLosesItsNumeralsToTheHorizonsWindow
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a horizon of radius 45 with no Window has a window of 27 and takes nine numerals
//	anti-test of: TestATachometerWithNoOpeningsHasNoOpeningFindings
//	added: 2026-12-15
//
//	ft:id=assess.opening.a_tachometer_with_one_horizon_loses_its_numerals_to_the_horizons_window
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATachometerWithOneHorizonLosesItsNumeralsToTheHorizonsWindow(t *testing.T) {
	// Worked by hand: 0.6 of 45 is 27, which is over the 25 the nine
	// numerals' middles stand on, and under the 34 the tick ends stand
	// on. So nine marks are lost, and the opening is 10 inside the
	// face, so it is not crowded.
	made := openingTestTach()
	made.Horizons = []cluster.Horizon{{ID: "ball", Attitude: "pose",
		Radius: 45}}
	report := openingTestReport(t, made)
	openingTestLost(t, report, openingTestNumerals, 0, 0)
	instrumentTestNone(t, report, CodeOpeningCrowded)
}

// TestAWebBelowNoughtOrNotFiniteIsErrInstrument
//
//	tests: InstrumentSuite
//	behaviour: a MinWebMM below nought, not a number or infinite is refused as an ErrInstrument
//	added: 2026-12-15
//
//	ft:id=assess.opening.a_web_below_nought_or_not_finite_is_err_instrument
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWebBelowNoughtOrNotFiniteIsErrInstrument(t *testing.T) {
	const below = -0.1 // picked by the cockpit work, 2026-12-15: under nought
	for name, web := range map[string]float64{
		"below nought":   below,
		"not a number":   math.NaN(),
		"infinite":       math.Inf(1),
		"minus infinity": math.Inf(-1),
	} {
		_, err := InstrumentSuite(InstrumentOptions{MinWebMM: web})
		if !errors.Is(err, ErrInstrument) {
			t.Errorf("%s: error is %v, want one wrapping ErrInstrument",
				name, err)
		}
	}
}

// TestAWebOfNoughtOrAPositiveNumberMakesASuite
//
//	tests: InstrumentSuite
//	behaviour: a MinWebMM of nought, a half or two makes a suite with no error
//	anti-test of: TestAWebBelowNoughtOrNotFiniteIsErrInstrument
//	added: 2026-12-15
//
//	ft:id=assess.opening.a_web_of_nought_or_a_positive_number_makes_a_suite
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWebOfNoughtOrAPositiveNumberMakesASuite(t *testing.T) {
	for name, web := range map[string]float64{
		"nought": 0, "a half": openingTestLowWeb, "two": openingTestGivenWeb,
	} {
		if _, err := InstrumentSuite(InstrumentOptions{MinWebMM: web}); err != nil {
			t.Errorf("%s: error is %v, want none", name, err)
		}
	}
}

// openingTestIDs is the ids of a suite's criteria, in order.
func openingTestIDs(t *testing.T, opts InstrumentOptions) []string {
	t.Helper()
	suite, err := InstrumentSuite(opts)
	if err != nil {
		t.Fatalf("InstrumentSuite: %v", err)
	}
	var ids []string
	for _, criterion := range suite.Criteria() {
		ids = append(ids, criterion.ID())
	}
	return ids
}

// TestTheOpeningCriterionComesTenthBeforeTheSeenOneAndAfterTheContrastOne
//
//	tests: InstrumentSuite
//	behaviour: the suite has eleven criteria, the seen one last, the openings one tenth and contrast ninth
//	added: 2026-12-15
//
//	ft:id=assess.opening.the_opening_criterion_comes_tenth_before_the_seen_one_and_after_the_contrast_one
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheOpeningCriterionComesTenthBeforeTheSeenOneAndAfterTheContrastOne(t *testing.T) {
	// By the comment on openingCriterion: the suite runs it after the
	// contrast criterion, which is the ninth, so it is the tenth. By the
	// comment on seenCriterion it runs after the openings one, so it is
	// the eleventh.
	const criteria = 11 // picked by the cockpit work, 2026-12-15: ten and one
	ids := openingTestIDs(t, InstrumentOptions{})
	if len(ids) != criteria {
		t.Fatalf("%d criteria, %v, want %d", len(ids), ids, criteria)
	}
	if ids[criteria-1] != instrumentSeenID ||
		ids[criteria-2] != instrumentOpeningsID ||
		ids[criteria-3] != instrumentContrastID {
		t.Errorf("the last three are %v, want contrast, openings, seen",
			ids[criteria-3:])
	}
}

// TestTheNineCriteriaBeforeTheOpeningOneAreUnchangedAndItIsInOnce
//
//	tests: InstrumentSuite
//	behaviour: the first nine criteria are the old ones in their old order and the openings id is once
//	anti-test of: TestTheOpeningCriterionComesTenthBeforeTheSeenOneAndAfterTheContrastOne
//	added: 2026-12-15
//
//	ft:id=assess.opening.the_nine_criteria_before_the_opening_one_are_unchanged_and_it_is_in_once
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheNineCriteriaBeforeTheOpeningOneAreUnchangedAndItIsInOnce(t *testing.T) {
	want := []string{
		instrumentNumeralsID, instrumentTicksID, instrumentStrokesID,
		instrumentReachID, instrumentLengthID, instrumentTravelID,
		instrumentPlacesID, instrumentReadoutsID, instrumentContrastID,
	}
	ids := openingTestIDs(t, InstrumentOptions{})
	if len(ids) < len(want) || !slices.Equal(ids[:len(want)], want) {
		t.Errorf("the first criteria are %v, want %v", ids, want)
	}
	count := 0
	for _, id := range ids {
		if id == instrumentOpeningsID {
			count++
		}
	}
	if count != 1 {
		t.Errorf("the openings id is in the suite %d times, want once",
			count)
	}
}
