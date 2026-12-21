// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

// These tests are written against the specification in gauge_print.go
// alone, before any body exists. The readings they rest on, where the
// comments leave a choice, are these.
//
// The drum: its own space is the cylinder's, laid out turned a quarter
// turn about y, so its own z lies along the instrument's x and its own
// x points away from the reader. Angle nought is the drum's own minus
// x, angles grow toward its own minus y, and a point's angle is atan2
// of minus its y and minus its x. A character's artwork x is the drum's
// own z in millimetres, and its artwork y is the radius times the
// cell's middle less the angle, so that a point above the drum's
// middle line (own y above nought, an angle below the cell's middle)
// is above the character's middle. Cell n of N is centred at n whole
// faces of 360/N degrees and takes the angles within half a face of
// that centre, the angle brought into the turn from nought up.
//
// The ball: a bar's reach is measured across the ball as the point's
// x, in the ball's own space, as a share of the radius.
//
// The flap: the solid's own point is in metres, x and y in
// millimetres after multiplying by a thousand, and z is read only for
// the leaf, whose front is z above nought and whose back is z below.
//
// The prints from drumPrint and flapPrint are checked through the
// marks they hold, and a character's size and centring by what its
// marks cover. The radius of a drum is the faces times the window's
// height over two pi, as gaugeLayout says it is laid out.

import (
	"errors"
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/cluster"
	valued "github.com/slayer-engine/manufactory/cluster/joint"
	"github.com/slayer-engine/manufactory/cluster/scale"
	gpsignal "github.com/slayer-engine/manufactory/cluster/signal"
	"github.com/slayer-engine/ninjafilm/display/artwork"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
)

// gaugePrintTestMilli is how many metres a millimetre is. Defined.
const gaugePrintTestMilli = 0.001

// gaugePrintTestSlop is how far two lights may differ and be the same.
// Picked by the cluster work, 2026-12-15: far above the rounding of
// the sRGB curve at one, far below any difference between two colours
// these tests use.
const gaugePrintTestSlop = 1e-9

// gaugePrintTestDegree is a degree in radians, as the tests build
// their input angles. Defined: a half turn is pi radians.
const gaugePrintTestDegree = math.Pi / 180

// gaugePrintTestGround is the ground of a hand-made print. Picked by
// the cluster work, 2026-12-15, plain and far from the inks.
var gaugePrintTestGround = maths.RGB(0.1, 0.1, 0.1)

// gaugePrintTestInk is the ink of a hand-made print. Picked by the
// cluster work, 2026-12-15, plain and far from the ground.
var gaugePrintTestInk = maths.RGB(0.9, 0.9, 0.9)

// gaugePrintTestOtherInk is a second ink, for prints with two. Picked
// by the cluster work, 2026-12-15, apart from the other two lights.
var gaugePrintTestOtherInk = maths.RGB(0.5, 0.2, 0.7)

// gaugePrintTestSky is a ball's sky. Picked by the cluster work,
// 2026-12-15, apart from the ball's ground and ink.
var gaugePrintTestSky = maths.RGB(0.2, 0.3, 0.8)

// gaugePrintTestEarth is a ball's ground. Picked by the cluster work,
// 2026-12-15, apart from the ball's sky and ink.
var gaugePrintTestEarth = maths.RGB(0.4, 0.25, 0.1)

// Colours of the scheme the instruments are made in. Each part of a
// colour written in digits is nought or one, which the sRGB curve
// leaves as it is, so the expected light is written out whole.
var (
	// gaugePrintTestRed is the face role, "#ff0000".
	gaugePrintTestRed = maths.RGB(1, 0, 0)
	// gaugePrintTestGreen is the ink role, "#00ff00".
	gaugePrintTestGreen = maths.RGB(0, 1, 0)
	// gaugePrintTestBlue is the needle role, "#0000ff".
	gaugePrintTestBlue = maths.RGB(0, 0, 1)
	// gaugePrintTestYellow is the bezel role, "#ffff00".
	gaugePrintTestYellow = maths.RGB(1, 1, 0)
	// gaugePrintTestCyan is the danger role, "#00ffff".
	gaugePrintTestCyan = maths.RGB(0, 1, 1)
	// gaugePrintTestMagenta is the caution role, "#ff00ff".
	gaugePrintTestMagenta = maths.RGB(1, 0, 1)
)

// gaugePrintTestInside is how far inside a mark's edge a place is
// tried, in millimetres. Picked by the cluster work, 2026-12-15: small
// beside the marks and far above rounding.
const gaugePrintTestInside = 0.1

// errGaugePrintTest is what the broken outliner says.
var errGaugePrintTest = errors.New("the outliner is broken")

// gaugePrintTestCall is one call made to an outliner.
type gaugePrintTestCall struct {
	words, font string
	height      float64
}

// gaugePrintTestSquares is an outliner that gives one unit square loop
// for any words, from the baseline up and from x nought right, as wide
// and as tall as the height asked, and remembers each call it had.
type gaugePrintTestSquares struct {
	calls []gaugePrintTestCall
}

// Outline is the square loop, and a note of the call.
func (by *gaugePrintTestSquares) Outline(words, font string,
	height float64) ([][]artwork.Point, error) {
	by.calls = append(by.calls, gaugePrintTestCall{words, font, height})
	return [][]artwork.Point{{
		{X: 0, Y: 0}, {X: height, Y: 0},
		{X: height, Y: height}, {X: 0, Y: height},
	}}, nil
}

// gaugePrintTestBroken is an outliner that always fails.
type gaugePrintTestBroken struct{}

// Outline is the failure.
func (gaugePrintTestBroken) Outline(words, font string,
	height float64) ([][]artwork.Point, error) {
	return nil, errGaugePrintTest
}

// gaugePrintTestRect is a filled rectangle mark from its low corner
// to its high corner.
func gaugePrintTestRect(lowX, lowY, highX, highY float64) artwork.Mark {
	return artwork.Mark{Kind: artwork.Polygon, Points: []artwork.Point{
		{X: lowX, Y: lowY}, {X: highX, Y: lowY},
		{X: highX, Y: highY}, {X: lowX, Y: highY},
	}}
}

// gaugePrintTestSquare is a filled square mark about a centre, half
// its side from the centre to an edge.
func gaugePrintTestSquare(x, y, half float64) artwork.Mark {
	return gaugePrintTestRect(x-half, y-half, x+half, y+half)
}

// gaugePrintTestDisc is a filled circle mark.
func gaugePrintTestDisc(x, y, radius float64) artwork.Mark {
	return artwork.Mark{Kind: artwork.Circle,
		Centre: artwork.Point{X: x, Y: y}, Radius: radius}
}

// gaugePrintTestMM is a point of a part from x and y in millimetres,
// as the point is in metres, with z given in metres.
func gaugePrintTestMM(x, y, z float64) maths.Vec {
	return maths.V(x*gaugePrintTestMilli, y*gaugePrintTestMilli, z)
}

// gaugePrintTestShows fails the test unless the light is the one
// wanted, to within the slop.
func gaugePrintTestShows(t *testing.T, what string, got, want maths.Light) {
	t.Helper()
	if math.Abs(got.R-want.R) > gaugePrintTestSlop ||
		math.Abs(got.G-want.G) > gaugePrintTestSlop ||
		math.Abs(got.B-want.B) > gaugePrintTestSlop {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

// gaugePrintTestScheme is the scheme the instruments are made in.
func gaugePrintTestScheme() cluster.Scheme {
	return cluster.Scheme{Name: "gauge-print-test", Roles: map[string]string{
		cluster.RoleFace:    "#ff0000",
		cluster.RoleInk:     "#00ff00",
		cluster.RoleNeedle:  "#0000ff",
		cluster.RoleBezel:   "#ffff00",
		cluster.RoleDanger:  "#00ffff",
		cluster.RoleCaution: "#ff00ff",
	}}
}

// gaugePrintTestCase is a round case, fifty millimetres in radius, big
// enough to hold every part the instruments here put in it.
func gaugePrintTestCase() cluster.Case {
	return cluster.Case{Radius: 50, Depth: 10}
}

// gaugePrintTestFlatMade is an instrument with a fixed face and a card,
// each with one word, a square as wide and tall as the word's height.
// The face lies at (20, 5) with its word, ten tall, at its own origin;
// the card lies at (-20, 0) with its word, six tall. The face's word is
// in the role given.
func gaugePrintTestFlatMade(role string) cluster.Instrument {
	return cluster.Instrument{
		Name: "gauge-print-test", Scheme: gaugePrintTestScheme(),
		Case: gaugePrintTestCase(),
		Faces: []cluster.Face{{
			At: artwork.Point{X: 20, Y: 5},
			Words: []cluster.Word{{Text: "A", Tall: 10,
				Anchor: artwork.Start, Role: role}},
		}},
		Cards: []cluster.Card{{
			ID: "compass", Signal: "heading",
			Turn: scale.Scale{Per: 360},
			Face: cluster.Face{Words: []cluster.Word{{Text: "B",
				Tall: 6, Anchor: artwork.Start}}},
			At: artwork.Point{X: -20, Y: 0}, Radius: 10,
		}},
	}
}

// gaugePrintTestFaceSolid is the fixed face as a laid-out solid, in
// the role given: its source is empty and it lies at the case's middle.
func gaugePrintTestFaceSolid(role string) gaugeSolid {
	return gaugeSolid{path: "face", role: role, print: printFlat}
}

// gaugePrintTestCardSolid is the card as a laid-out solid, its own
// origin where the card lies.
func gaugePrintTestCardSolid() gaugeSolid {
	return gaugeSolid{path: "compass", role: cluster.RoleFace,
		print: printFlat, source: "compass",
		origin: artwork.Point{X: -20, Y: 0}}
}

// TestAFlatPrintIsInkWhereItsMarksCoverThePlace
//
//	tests: printedFlat.At
//	behaviour: a place inside a printed mark has the ink, whatever the point's z
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flat_print_is_ink_where_its_marks_cover_the_place
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlatPrintIsInkWhereItsMarksCoverThePlace(t *testing.T) {
	// A square of half side two millimetres about the origin.
	print := printedFlat{ground: gaugePrintTestGround,
		inks: []printedInk{{
			marks:  []artwork.Mark{gaugePrintTestSquare(0, 0, 2)},
			colour: gaugePrintTestInk}}}
	inside := 2 - gaugePrintTestInside
	// (1.9, -1.9) is inside the square, and z is not read.
	gaugePrintTestShows(t, "inside, z up",
		print.At(gaugePrintTestMM(inside, -inside, 0.05)),
		gaugePrintTestInk)
	gaugePrintTestShows(t, "inside, z down",
		print.At(gaugePrintTestMM(-inside, inside, -0.05)),
		gaugePrintTestInk)
}

// TestAFlatPrintIsGroundJustBeyondItsMarks
//
//	tests: printedFlat.At
//	behaviour: a place just outside every printed mark has the ground, whatever the point's z
//	anti-test of: TestAFlatPrintIsInkWhereItsMarksCoverThePlace
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flat_print_is_ground_just_beyond_its_marks
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlatPrintIsGroundJustBeyondItsMarks(t *testing.T) {
	print := printedFlat{ground: gaugePrintTestGround,
		inks: []printedInk{{
			marks:  []artwork.Mark{gaugePrintTestSquare(0, 0, 2)},
			colour: gaugePrintTestInk}}}
	outside := 2 + gaugePrintTestInside
	// (2.1, 0), (0, -2.1) and (-2.1, 2.1) are each outside the square.
	gaugePrintTestShows(t, "beyond in x",
		print.At(gaugePrintTestMM(outside, 0, 0)), gaugePrintTestGround)
	gaugePrintTestShows(t, "beyond in y",
		print.At(gaugePrintTestMM(0, -outside, 0)), gaugePrintTestGround)
	gaugePrintTestShows(t, "beyond in both, z up",
		print.At(gaugePrintTestMM(-outside, outside, 0.05)),
		gaugePrintTestGround)
}

// TestAFlatPrintPlacesAPointByItsOriginLessWhereTheArtworkLies
//
//	tests: printedFlat.At
//	behaviour: a place is the point in mm plus the part's origin less where the ink's artwork lies
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flat_print_places_a_point_by_its_origin_less_where_the_artwork_lies
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlatPrintPlacesAPointByItsOriginLessWhereTheArtworkLies(
	t *testing.T) {
	// The origin is (10, 3) and the artwork lies at (4, 1), so a place
	// is the point in millimetres plus (6, 2). The square of half side
	// two about the artwork's origin is then at the point (-6, -2).
	print := printedFlat{ground: gaugePrintTestGround,
		inks: []printedInk{{
			marks:  []artwork.Mark{gaugePrintTestSquare(0, 0, 2)},
			colour: gaugePrintTestInk,
			lies:   artwork.Point{X: 4, Y: 1}}},
		origin: artwork.Point{X: 10, Y: 3}}
	inside := 2 - gaugePrintTestInside
	gaugePrintTestShows(t, "the square's middle",
		print.At(gaugePrintTestMM(-6, -2, 0)), gaugePrintTestInk)
	// (-4.1, -3.9) is the place (1.9, -1.9).
	gaugePrintTestShows(t, "the square's far corner",
		print.At(gaugePrintTestMM(-6+inside, -2-inside, 0)),
		gaugePrintTestInk)
}

// TestAFlatPrintIsGroundAtThePlacesTheOriginAloneWouldPick
//
//	tests: printedFlat.At
//	behaviour: a point put at the artwork's origin ignoring the shift to the artwork is ground
//	anti-test of: TestAFlatPrintPlacesAPointByItsOriginLessWhereTheArtworkLies
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flat_print_is_ground_at_the_places_the_origin_alone_would_pick
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlatPrintIsGroundAtThePlacesTheOriginAloneWouldPick(
	t *testing.T) {
	print := printedFlat{ground: gaugePrintTestGround,
		inks: []printedInk{{
			marks:  []artwork.Mark{gaugePrintTestSquare(0, 0, 2)},
			colour: gaugePrintTestInk,
			lies:   artwork.Point{X: 4, Y: 1}}},
		origin: artwork.Point{X: 10, Y: 3}}
	outside := 2 + gaugePrintTestInside
	// The point (-10, -3) is the place (-4, -1) and not the origin.
	gaugePrintTestShows(t, "the point that cancels the origin",
		print.At(gaugePrintTestMM(-10, -3, 0)), gaugePrintTestGround)
	// (-8.1, -2) is the place (-2.1, 0), just beyond the square.
	gaugePrintTestShows(t, "just beyond the shifted square",
		print.At(gaugePrintTestMM(-6-outside, -2, 0)),
		gaugePrintTestGround)
	// (6, 2) is the place (12, 4), where the shift went the wrong way.
	gaugePrintTestShows(t, "the shift the wrong way",
		print.At(gaugePrintTestMM(6, 2, 0)), gaugePrintTestGround)
}

// TestAFlatPrintTakesTheFirstInkThatCoversThePlace
//
//	tests: printedFlat.At
//	behaviour: where two inks both cover a place the first listed ink is the colour
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flat_print_takes_the_first_ink_that_covers_the_place
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlatPrintTakesTheFirstInkThatCoversThePlace(t *testing.T) {
	// A covers within two millimetres, B within four.
	print := printedFlat{ground: gaugePrintTestGround,
		inks: []printedInk{
			{marks: []artwork.Mark{gaugePrintTestSquare(0, 0, 2)},
				colour: gaugePrintTestInk},
			{marks: []artwork.Mark{gaugePrintTestSquare(0, 0, 4)},
				colour: gaugePrintTestOtherInk}}}
	gaugePrintTestShows(t, "covered by both",
		print.At(gaugePrintTestMM(1, 0, 0)), gaugePrintTestInk)
	gaugePrintTestShows(t, "covered by the second only",
		print.At(gaugePrintTestMM(3, 0, 0)), gaugePrintTestOtherInk)
}

// TestAFlatPrintTakesTheOtherInkWhenTheOrderIsReversed
//
//	tests: printedFlat.At
//	behaviour: with the same two inks listed the other way round the other ink wins an overlap
//	anti-test of: TestAFlatPrintTakesTheFirstInkThatCoversThePlace
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flat_print_takes_the_other_ink_when_the_order_is_reversed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlatPrintTakesTheOtherInkWhenTheOrderIsReversed(t *testing.T) {
	print := printedFlat{ground: gaugePrintTestGround,
		inks: []printedInk{
			{marks: []artwork.Mark{gaugePrintTestSquare(0, 0, 4)},
				colour: gaugePrintTestOtherInk},
			{marks: []artwork.Mark{gaugePrintTestSquare(0, 0, 2)},
				colour: gaugePrintTestInk}}}
	gaugePrintTestShows(t, "covered by both",
		print.At(gaugePrintTestMM(1, 0, 0)), gaugePrintTestOtherInk)
}

// TestFlatPrintOfTheFixedFaceHasItsWordsInInkOverTheSolidsRole
//
//	tests: flatPrint, printedFlat.At
//	behaviour: the fixed face's print has its word in ink and the solid's role as ground
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.flat_print_of_the_fixed_face_has_its_words_in_ink_over_the_solids_role
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFlatPrintOfTheFixedFaceHasItsWordsInInkOverTheSolidsRole(
	t *testing.T) {
	made := gaugePrintTestFlatMade("")
	print, err := flatPrint(made, gaugePrintTestFaceSolid(cluster.RoleFace),
		&gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("flatPrint: %v", err)
	}
	// The face lies at (20, 5) and its word is a square of ten from
	// there, so the plane's (29.9, 10) is the place (9.9, 5), inside.
	gaugePrintTestShows(t, "inside the word",
		print.At(gaugePrintTestMM(29.9, 10, 0)), gaugePrintTestGreen)
	// The plane's (30.1, 10) is the place (10.1, 5), just outside.
	gaugePrintTestShows(t, "beyond the word",
		print.At(gaugePrintTestMM(30.1, 10, 0)), gaugePrintTestRed)
}

// TestFlatPrintOfTheFixedFaceHasNoneOfTheCardsWords
//
//	tests: flatPrint, printedFlat.At
//	behaviour: the fixed face's print is ground where the card's word stands
//	anti-test of: TestFlatPrintOfTheFixedFaceHasItsWordsInInkOverTheSolidsRole
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.flat_print_of_the_fixed_face_has_none_of_the_cards_words
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFlatPrintOfTheFixedFaceHasNoneOfTheCardsWords(t *testing.T) {
	made := gaugePrintTestFlatMade("")
	print, err := flatPrint(made, gaugePrintTestFaceSolid(cluster.RoleFace),
		&gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("flatPrint: %v", err)
	}
	// The card's word is on the plane at (-20..-14, 0..6). Taken as a
	// place of the fixed face, (-17, 3) less the face's (20, 5) is far
	// from the face's word, and the card's word is not on the face.
	gaugePrintTestShows(t, "where the card's word stands",
		print.At(gaugePrintTestMM(-17, 3, 0)), gaugePrintTestRed)
	// The plane's (3, 3) is the place (-17, -2), beyond the face's word.
	gaugePrintTestShows(t, "the card's own place on the face",
		print.At(gaugePrintTestMM(3, 3, 0)), gaugePrintTestRed)
}

// TestFlatPrintOfACardHasThatCardsWords
//
//	tests: flatPrint, printedFlat.At
//	behaviour: a card's print has the card's word in ink, found by the card's name
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.flat_print_of_a_card_has_that_cards_words
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFlatPrintOfACardHasThatCardsWords(t *testing.T) {
	made := gaugePrintTestFlatMade("")
	print, err := flatPrint(made, gaugePrintTestCardSolid(),
		&gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("flatPrint: %v", err)
	}
	// The card's origin is where its artwork lies, so a point in
	// millimetres is the place itself. The word is six wide and tall.
	gaugePrintTestShows(t, "inside the card's word",
		print.At(gaugePrintTestMM(5.9, 3, 0)), gaugePrintTestGreen)
	gaugePrintTestShows(t, "beyond the card's word",
		print.At(gaugePrintTestMM(6.1, 3, 0)), gaugePrintTestRed)
}

// TestFlatPrintOfACardHasNoneOfTheFixedFacesWords
//
//	tests: flatPrint, printedFlat.At
//	behaviour: a card's print is ground where the fixed face's word stands
//	anti-test of: TestFlatPrintOfACardHasThatCardsWords
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.flat_print_of_a_card_has_none_of_the_fixed_faces_words
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFlatPrintOfACardHasNoneOfTheFixedFacesWords(t *testing.T) {
	made := gaugePrintTestFlatMade("")
	print, err := flatPrint(made, gaugePrintTestCardSolid(),
		&gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("flatPrint: %v", err)
	}
	// The face's word fills the plane from (20, 5) to (30, 15). Taken
	// as a place of the card it is beyond the card's word.
	gaugePrintTestShows(t, "where the face's word stands",
		print.At(gaugePrintTestMM(25, 10, 0)), gaugePrintTestRed)
}

// gaugePrintTestTwoFacesMade is an instrument with two fixed faces on
// one plate, each with one word. The first lies at (20, 5) with a word
// ten tall, so its word is on the plane from (20, 5) to (30, 15). The
// second lies at (-25, -10) with a word six tall, so its word is on
// the plane from (-25, -10) to (-19, -4).
func gaugePrintTestTwoFacesMade() cluster.Instrument {
	return cluster.Instrument{
		Name: "gauge-print-test", Scheme: gaugePrintTestScheme(),
		Case: gaugePrintTestCase(),
		Faces: []cluster.Face{
			{At: artwork.Point{X: 20, Y: 5}, Words: []cluster.Word{{
				Text: "A", Tall: 10, Anchor: artwork.Start}}},
			{At: artwork.Point{X: -25, Y: -10}, Words: []cluster.Word{{
				Text: "C", Tall: 6, Anchor: artwork.Start}}},
		},
	}
}

// TestFlatPrintPutsEachOfTwoFacesWordsAtItsOwnPlace
//
//	tests: flatPrint, printedFlat.At
//	behaviour: two fixed faces at different places each print their word at their own place
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.flat_print_puts_each_of_two_faces_words_at_its_own_place
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFlatPrintPutsEachOfTwoFacesWordsAtItsOwnPlace(t *testing.T) {
	print, err := flatPrint(gaugePrintTestTwoFacesMade(),
		gaugePrintTestFaceSolid(cluster.RoleFace), &gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("flatPrint: %v", err)
	}
	gaugePrintTestShows(t, "inside the first face's word",
		print.At(gaugePrintTestMM(25, 10, 0)), gaugePrintTestGreen)
	gaugePrintTestShows(t, "inside the second face's word",
		print.At(gaugePrintTestMM(-22, -7, 0)), gaugePrintTestGreen)
}

// TestFlatPrintLeavesEachOfTwoFacesPlacesBareBeyondItsWord
//
//	tests: flatPrint, printedFlat.At
//	behaviour: two faces' words are not at the plane's origin, and not past their own edges
//	anti-test of: TestFlatPrintPutsEachOfTwoFacesWordsAtItsOwnPlace
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.flat_print_leaves_each_of_two_faces_places_bare_beyond_its_word
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFlatPrintLeavesEachOfTwoFacesPlacesBareBeyondItsWord(
	t *testing.T) {
	print, err := flatPrint(gaugePrintTestTwoFacesMade(),
		gaugePrintTestFaceSolid(cluster.RoleFace), &gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("flatPrint: %v", err)
	}
	// The plane's (3, 3) is where either word would be had it been
	// printed at the origin, and (-18.9, -7) is just right of the
	// second word, which ends at x of -19.
	gaugePrintTestShows(t, "at the plane's origin",
		print.At(gaugePrintTestMM(3, 3, 0)), gaugePrintTestRed)
	gaugePrintTestShows(t, "just beyond the second word",
		print.At(gaugePrintTestMM(-18.9, -7, 0)), gaugePrintTestRed)
}

// TestFlatPrintColoursAWordByItsOwnRole
//
//	tests: flatPrint, printedFlat.At
//	behaviour: a word with a role is printed in that role's colour
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.flat_print_colours_a_word_by_its_own_role
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFlatPrintColoursAWordByItsOwnRole(t *testing.T) {
	made := gaugePrintTestFlatMade(cluster.RoleNeedle)
	print, err := flatPrint(made, gaugePrintTestFaceSolid(cluster.RoleFace),
		&gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("flatPrint: %v", err)
	}
	// The plane's (25, 10) is inside the face's word.
	gaugePrintTestShows(t, "inside the needle-role word",
		print.At(gaugePrintTestMM(25, 10, 0)), gaugePrintTestBlue)
}

// TestFlatPrintColoursAWordWithNoRoleInInk
//
//	tests: flatPrint, printedFlat.At
//	behaviour: a word with no role is printed in the ink role, not in any other
//	anti-test of: TestFlatPrintColoursAWordByItsOwnRole
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.flat_print_colours_a_word_with_no_role_in_ink
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFlatPrintColoursAWordWithNoRoleInInk(t *testing.T) {
	made := gaugePrintTestFlatMade("")
	print, err := flatPrint(made, gaugePrintTestFaceSolid(cluster.RoleFace),
		&gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("flatPrint: %v", err)
	}
	gaugePrintTestShows(t, "inside the unnamed-role word",
		print.At(gaugePrintTestMM(25, 10, 0)), gaugePrintTestGreen)
}

// TestFlatPrintGroundsInTheSolidsOwnRole
//
//	tests: flatPrint, printedFlat.At
//	behaviour: where nothing is printed the colour is that of the solid's own role
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.flat_print_grounds_in_the_solids_own_role
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFlatPrintGroundsInTheSolidsOwnRole(t *testing.T) {
	made := gaugePrintTestFlatMade("")
	print, err := flatPrint(made, gaugePrintTestFaceSolid(cluster.RoleBezel),
		&gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("flatPrint: %v", err)
	}
	gaugePrintTestShows(t, "away from the word",
		print.At(gaugePrintTestMM(-30, -30, 0)), gaugePrintTestYellow)
}

// TestFlatPrintGroundsInAnotherRoleWhenTheSolidHasAnother
//
//	tests: flatPrint, printedFlat.At
//	behaviour: the same instrument printed for a solid of another role has that role's ground
//	anti-test of: TestFlatPrintGroundsInTheSolidsOwnRole
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.flat_print_grounds_in_another_role_when_the_solid_has_another
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFlatPrintGroundsInAnotherRoleWhenTheSolidHasAnother(
	t *testing.T) {
	made := gaugePrintTestFlatMade("")
	print, err := flatPrint(made, gaugePrintTestFaceSolid(cluster.RoleNeedle),
		&gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("flatPrint: %v", err)
	}
	gaugePrintTestShows(t, "away from the word",
		print.At(gaugePrintTestMM(-30, -30, 0)), gaugePrintTestBlue)
}

// TestFlatPrintRefusesASolidWhoseRoleHasNoColour
//
//	tests: flatPrint
//	behaviour: a solid whose role the scheme does not give is an error
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.flat_print_refuses_a_solid_whose_role_has_no_colour
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFlatPrintRefusesASolidWhoseRoleHasNoColour(t *testing.T) {
	made := gaugePrintTestFlatMade("")
	_, err := flatPrint(made, gaugePrintTestFaceSolid("no-such-role"),
		&gaugePrintTestSquares{})
	if err == nil {
		t.Error("a role the scheme lacks was accepted")
	}
}

// TestFlatPrintAcceptsASolidWhoseRoleHasAColour
//
//	tests: flatPrint
//	behaviour: the same solid in a role the scheme gives is not an error
//	anti-test of: TestFlatPrintRefusesASolidWhoseRoleHasNoColour
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.flat_print_accepts_a_solid_whose_role_has_a_colour
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFlatPrintAcceptsASolidWhoseRoleHasAColour(t *testing.T) {
	made := gaugePrintTestFlatMade("")
	_, err := flatPrint(made, gaugePrintTestFaceSolid(cluster.RoleFace),
		&gaugePrintTestSquares{})
	if err != nil {
		t.Errorf("a role the scheme gives was refused: %v", err)
	}
}

// TestFlatPrintFailsWhenTheOutlinerFails
//
//	tests: flatPrint
//	behaviour: an outliner that fails makes the print an error
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.flat_print_fails_when_the_outliner_fails
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFlatPrintFailsWhenTheOutlinerFails(t *testing.T) {
	made := gaugePrintTestFlatMade("")
	_, err := flatPrint(made, gaugePrintTestFaceSolid(cluster.RoleFace),
		gaugePrintTestBroken{})
	if err == nil {
		t.Error("a failing outliner gave no error")
	}
}

// TestFlatPrintSucceedsWhenTheOutlinerWorks
//
//	tests: flatPrint
//	behaviour: the same instrument with an outliner that works is not an error
//	anti-test of: TestFlatPrintFailsWhenTheOutlinerFails
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.flat_print_succeeds_when_the_outliner_works
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFlatPrintSucceedsWhenTheOutlinerWorks(t *testing.T) {
	made := gaugePrintTestFlatMade("")
	_, err := flatPrint(made, gaugePrintTestFaceSolid(cluster.RoleFace),
		&gaugePrintTestSquares{})
	if err != nil {
		t.Errorf("a working outliner gave an error: %v", err)
	}
}

// gaugePrintTestDrumRadius is the radius of the hand-made drum, in
// millimetres, and so also the distance of the points tried from its
// axis, in thousandths of a metre. Picked by the cluster work,
// 2026-12-15, so that a face of four has a cell about fifteen and a
// half millimetres tall.
const gaugePrintTestDrumRadius = 10.0

// gaugePrintTestDrum is a drum of four faces. Face 0 has a block above
// and to the right of the cell's middle, face 1 nothing, face 2 a
// square so big it covers the whole cell, and face 3 a small disc at
// the cell's middle.
func gaugePrintTestDrum() printedDrum {
	return printedDrum{ground: gaugePrintTestGround, ink: gaugePrintTestInk,
		radius: gaugePrintTestDrumRadius,
		faces: [][]artwork.Mark{
			{gaugePrintTestRect(0.5, 0.5, 3, 3)},
			nil,
			{gaugePrintTestSquare(0, 0, 20)},
			{gaugePrintTestDisc(0, 0, 2)},
		}}
}

// gaugePrintTestDrumPoint is the point of the drum at an angle, in
// radians, as the instrument sees it at rest, and at a place along the
// axis, in millimetres. The drum's own x is minus the cosine of the
// angle and its own y minus the sine, as the angle is atan2 of minus y
// and minus x, and the axis is the drum's own z.
func gaugePrintTestDrumPoint(angle, along float64) maths.Vec {
	reach := gaugePrintTestDrumRadius * gaugePrintTestMilli
	return maths.V(-math.Cos(angle)*reach, -math.Sin(angle)*reach,
		along*gaugePrintTestMilli)
}

// gaugePrintTestAbove is an angle, in radians, that is above the
// middle of a cell by a fifth of a radian. Angles grow downward, so it
// is below nought. Picked by the cluster work, 2026-12-15: at the
// drum's radius of ten it is two millimetres up the character.
const gaugePrintTestAbove = -0.2

// TestADrumPrintHasTheCharacterAboveTheCellsMiddleHigherUp
//
//	tests: printedDrum.At
//	behaviour: a point above a cell's middle line is higher on its character, as angles grow down
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_drum_print_has_the_character_above_the_cells_middle_higher_up
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumPrintHasTheCharacterAboveTheCellsMiddleHigherUp(
	t *testing.T) {
	// A fifth of a radian above nought, at radius ten, is two
	// millimetres up the character. Two along puts the place at (2, 2),
	// inside face 0's block, from (0.5, 0.5) to (3, 3).
	gaugePrintTestShows(t, "above the middle",
		gaugePrintTestDrum().At(gaugePrintTestDrumPoint(
			gaugePrintTestAbove, 2)), gaugePrintTestInk)
}

// TestADrumPrintHasTheGroundBelowTheCellsMiddleWhereTheCharacterHasNone
//
//	tests: printedDrum.At
//	behaviour: the mirror point below a cell's middle line is at minus the height, so ground
//	anti-test of: TestADrumPrintHasTheCharacterAboveTheCellsMiddleHigherUp
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_drum_print_has_the_ground_below_the_cells_middle_where_the_character_has_none
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumPrintHasTheGroundBelowTheCellsMiddleWhereTheCharacterHasNone(
	t *testing.T) {
	// A fifth of a radian below is two millimetres down: the place
	// (2, -2), below face 0's block.
	gaugePrintTestShows(t, "below the middle",
		gaugePrintTestDrum().At(gaugePrintTestDrumPoint(
			-gaugePrintTestAbove, 2)), gaugePrintTestGround)
}

// TestADrumPrintPutsPositiveZToTheRightAcrossTheCharacter
//
//	tests: printedDrum.At
//	behaviour: a point a little way along the drum's own z is to the right on its character
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_drum_print_puts_positive_z_to_the_right_across_the_character
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumPrintPutsPositiveZToTheRightAcrossTheCharacter(
	t *testing.T) {
	// A tenth of a radian above is one millimetre up. One along is the
	// place (1, 1), inside face 0's block.
	gaugePrintTestShows(t, "one along",
		gaugePrintTestDrum().At(gaugePrintTestDrumPoint(-0.1, 1)),
		gaugePrintTestInk)
}

// TestADrumPrintPutsNegativeZToTheLeftAcrossTheCharacter
//
//	tests: printedDrum.At
//	behaviour: a point as far the other way along the drum's own z is to the left, so ground
//	anti-test of: TestADrumPrintPutsPositiveZToTheRightAcrossTheCharacter
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_drum_print_puts_negative_z_to_the_left_across_the_character
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumPrintPutsNegativeZToTheLeftAcrossTheCharacter(
	t *testing.T) {
	// The place (-1, 1) is left of face 0's block.
	gaugePrintTestShows(t, "one back",
		gaugePrintTestDrum().At(gaugePrintTestDrumPoint(-0.1, -1)),
		gaugePrintTestGround)
}

// TestADrumPrintTakesTheCellByTheAngleWithinHalfAFaceOfItsMiddle
//
//	tests: printedDrum.At
//	behaviour: just inside a cell's edge the point is in that cell, both edges of cell two
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_drum_print_takes_the_cell_by_the_angle_within_half_a_face_of_its_middle
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumPrintTakesTheCellByTheAngleWithinHalfAFaceOfItsMiddle(
	t *testing.T) {
	// Four faces are ninety degrees each, and cell two is centred at a
	// hundred and eighty, from a hundred and thirty-five to two hundred
	// and twenty-five. A degree inside either edge, in the cell of the
	// square that covers it whole.
	gaugePrintTestShows(t, "a degree into cell two at its start",
		gaugePrintTestDrum().At(gaugePrintTestDrumPoint(
			136*gaugePrintTestDegree, 0)), gaugePrintTestInk)
	gaugePrintTestShows(t, "a degree into cell two at its end",
		gaugePrintTestDrum().At(gaugePrintTestDrumPoint(
			224*gaugePrintTestDegree, 0)), gaugePrintTestInk)
}

// TestADrumPrintLeavesTheCellJustBeyondItsEdge
//
//	tests: printedDrum.At
//	behaviour: just outside cell two's edges the point is in the next cells, which show ground
//	anti-test of: TestADrumPrintTakesTheCellByTheAngleWithinHalfAFaceOfItsMiddle
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_drum_print_leaves_the_cell_just_beyond_its_edge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumPrintLeavesTheCellJustBeyondItsEdge(t *testing.T) {
	// At a hundred and thirty-four degrees the point is in cell one,
	// which has no marks. At two hundred and twenty-six it is in cell
	// three, a degree from its start and so about seven and a
	// half millimetres from the disc's middle, beyond the disc.
	gaugePrintTestShows(t, "a degree short of cell two",
		gaugePrintTestDrum().At(gaugePrintTestDrumPoint(
			134*gaugePrintTestDegree, 0)), gaugePrintTestGround)
	gaugePrintTestShows(t, "a degree past cell two",
		gaugePrintTestDrum().At(gaugePrintTestDrumPoint(
			226*gaugePrintTestDegree, 0)), gaugePrintTestGround)
}

// TestADrumPrintPutsTheTopOfTheDrumInTheLastCell
//
//	tests: printedDrum.At
//	behaviour: the point straight up from the axis is in the last cell, centred at minus ninety
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_drum_print_puts_the_top_of_the_drum_in_the_last_cell
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumPrintPutsTheTopOfTheDrumInTheLastCell(t *testing.T) {
	// Straight up is an angle of minus ninety, which is two hundred and
	// seventy: the middle of cell three, at its disc's middle.
	gaugePrintTestShows(t, "the top",
		gaugePrintTestDrum().At(gaugePrintTestDrumPoint(
			-90*gaugePrintTestDegree, 0)), gaugePrintTestInk)
}

// TestADrumPrintPutsTheBottomOfTheDrumInTheSecondCell
//
//	tests: printedDrum.At
//	behaviour: the point straight down from the axis is in cell one, which has no marks
//	anti-test of: TestADrumPrintPutsTheTopOfTheDrumInTheLastCell
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_drum_print_puts_the_bottom_of_the_drum_in_the_second_cell
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumPrintPutsTheBottomOfTheDrumInTheSecondCell(t *testing.T) {
	// Straight down is an angle of ninety: the middle of cell one.
	gaugePrintTestShows(t, "the bottom",
		gaugePrintTestDrum().At(gaugePrintTestDrumPoint(
			90*gaugePrintTestDegree, 0)), gaugePrintTestGround)
}

// gaugePrintTestCounter is a counter of four faces with a window
// twenty millimetres tall, set in a font that is not the default.
func gaugePrintTestCounter() cluster.Counter {
	return cluster.Counter{ID: "odometer", Signal: "distance", Step: 1,
		Drums: 3, Faces: 4, Wide: 10, Tall: 20, Font: "go-mono"}
}

// gaugePrintTestCounterMade is a valid instrument holding the counter.
func gaugePrintTestCounterMade(counter cluster.Counter) cluster.Instrument {
	return cluster.Instrument{Name: "gauge-print-test",
		Scheme: gaugePrintTestScheme(), Case: gaugePrintTestCase(),
		Counters: []cluster.Counter{counter}}
}

// gaugePrintTestWords is the words of a run of calls, in order.
func gaugePrintTestWords(calls []gaugePrintTestCall) []string {
	words := make([]string, len(calls))
	for i, call := range calls {
		words[i] = call.words
	}
	return words
}

// gaugePrintTestNumerals is the numerals from nought, a count of them.
func gaugePrintTestNumerals(count int) []string {
	numerals := make([]string, count)
	for i := range numerals {
		numerals[i] = strconv.Itoa(i)
	}
	return numerals
}

// gaugePrintTestHeightSlop is how far a height asked of an outliner
// may differ from the share worked out by hand. Picked by the cluster
// work, 2026-12-15: far above the rounding of one product.
const gaugePrintTestHeightSlop = 1e-9

// gaugePrintTestCallsAre fails the test unless the calls are for the
// words given, in order, each in the font and at the height given.
func gaugePrintTestCallsAre(t *testing.T, calls []gaugePrintTestCall,
	words []string, font string, height float64) {
	t.Helper()
	if got := gaugePrintTestWords(calls); !reflect.DeepEqual(got, words) {
		t.Fatalf("lettered %q, want %q", got, words)
	}
	for _, call := range calls {
		if call.font != font {
			t.Errorf("%q set in %q, want %q", call.words, call.font, font)
		}
		if math.Abs(call.height-height) > gaugePrintTestHeightSlop {
			t.Errorf("%q asked at height %v, want %v", call.words,
				call.height, height)
		}
	}
}

// TestADrumPrintLettersEachNumeralFromNoughtAtTheCapitalShare
//
//	tests: drumPrint
//	behaviour: a drum of four faces has the numerals nought to three, in the counter's font
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_drum_print_letters_each_numeral_from_nought_at_the_capital_share
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumPrintLettersEachNumeralFromNoughtAtTheCapitalShare(
	t *testing.T) {
	counter := gaugePrintTestCounter()
	by := &gaugePrintTestSquares{}
	print, err := drumPrint(gaugePrintTestCounterMade(counter), counter, by)
	if err != nil {
		t.Fatalf("drumPrint: %v", err)
	}
	if len(print.faces) != 4 {
		t.Errorf("%d faces, want 4", len(print.faces))
	}
	// Twenty millimetres of window at the capital share.
	gaugePrintTestCallsAre(t, by.calls, gaugePrintTestNumerals(4),
		"go-mono", gaugeCapital*20)
}

// TestADrumPrintOfNoFacesGivenHasTenNumerals
//
//	tests: drumPrint
//	behaviour: a counter with Faces nought has ten faces, the numerals nought to nine
//	anti-test of: TestADrumPrintLettersEachNumeralFromNoughtAtTheCapitalShare
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_drum_print_of_no_faces_given_has_ten_numerals
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumPrintOfNoFacesGivenHasTenNumerals(t *testing.T) {
	counter := gaugePrintTestCounter()
	counter.Faces = 0
	by := &gaugePrintTestSquares{}
	print, err := drumPrint(gaugePrintTestCounterMade(counter), counter, by)
	if err != nil {
		t.Fatalf("drumPrint: %v", err)
	}
	if len(print.faces) != 10 {
		t.Errorf("%d faces, want 10 and not 4", len(print.faces))
	}
	gaugePrintTestCallsAre(t, by.calls, gaugePrintTestNumerals(10),
		"go-mono", gaugeCapital*20)
}

// gaugePrintTestCharacter is the sizes at which a centred square
// character is tried, as half the character's side in millimetres, and
// how far either side of its edge a place is tried.
type gaugePrintTestCharacter struct {
	half, edge float64
}

// gaugePrintTestCovers fails the test unless the marks cover each
// corner of the square character and no place just beyond its sides.
func gaugePrintTestCovers(t *testing.T, marks []artwork.Mark,
	size gaugePrintTestCharacter) {
	t.Helper()
	near, far := size.half-size.edge, size.half+size.edge
	for _, corner := range []artwork.Point{
		{X: near, Y: near}, {X: -near, Y: near},
		{X: near, Y: -near}, {X: -near, Y: -near},
	} {
		if !artwork.Covered(marks, corner) {
			t.Errorf("the character does not cover %v", corner)
		}
	}
	for _, beyond := range []artwork.Point{
		{X: far, Y: 0}, {X: -far, Y: 0}, {X: 0, Y: far}, {X: 0, Y: -far},
	} {
		if artwork.Covered(marks, beyond) {
			t.Errorf("the character covers %v, beyond its sides", beyond)
		}
	}
}

// TestADrumPrintCentresEachCharacterAcrossAndUpOnItsCell
//
//	tests: drumPrint
//	behaviour: each character, a square as asked, is centred on its cell's middle
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_drum_print_centres_each_character_across_and_up_on_its_cell
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumPrintCentresEachCharacterAcrossAndUpOnItsCell(t *testing.T) {
	counter := gaugePrintTestCounter()
	print, err := drumPrint(gaugePrintTestCounterMade(counter), counter,
		&gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("drumPrint: %v", err)
	}
	// The window is twenty tall, the character is seven tenths of it,
	// a square fourteen across, from minus seven to seven each way.
	size := gaugePrintTestCharacter{half: gaugeCapital * 20 / 2,
		edge: gaugePrintTestInside}
	for n, marks := range print.faces {
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			gaugePrintTestCovers(t, marks, size)
		})
	}
}

// TestADrumPrintDoesNotCentreTheCharacterOffItsCell
//
//	tests: drumPrint
//	behaviour: a character is not left at its baseline, so the lower left corner is not at the middle
//	anti-test of: TestADrumPrintCentresEachCharacterAcrossAndUpOnItsCell
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_drum_print_does_not_centre_the_character_off_its_cell
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumPrintDoesNotCentreTheCharacterOffItsCell(t *testing.T) {
	counter := gaugePrintTestCounter()
	print, err := drumPrint(gaugePrintTestCounterMade(counter), counter,
		&gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("drumPrint: %v", err)
	}
	// An uncentred square, from nought to fourteen each way, would cover
	// (10, 10) and not (-3, -3). Centred it covers neither.
	for n, marks := range print.faces {
		if artwork.Covered(marks, artwork.Point{X: 10, Y: 10}) {
			t.Errorf("face %d covers (10, 10), beyond a centred square", n)
		}
		if !artwork.Covered(marks, artwork.Point{X: -3, Y: -3}) {
			t.Errorf("face %d does not cover (-3, -3), inside it", n)
		}
	}
}

// TestADrumPrintHasTheColoursOfTheCountersRoles
//
//	tests: drumPrint
//	behaviour: a counter's ground and ink roles give the drum's ground and ink
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_drum_print_has_the_colours_of_the_counters_roles
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumPrintHasTheColoursOfTheCountersRoles(t *testing.T) {
	counter := gaugePrintTestCounter()
	counter.Ground, counter.Ink = cluster.RoleDanger, cluster.RoleCaution
	print, err := drumPrint(gaugePrintTestCounterMade(counter), counter,
		&gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("drumPrint: %v", err)
	}
	gaugePrintTestShows(t, "ground", print.ground, gaugePrintTestCyan)
	gaugePrintTestShows(t, "ink", print.ink, gaugePrintTestMagenta)
}

// TestADrumPrintFallsBackToTheFaceAndInkRoles
//
//	tests: drumPrint
//	behaviour: a counter with no roles has the face role as ground and the ink role as ink
//	anti-test of: TestADrumPrintHasTheColoursOfTheCountersRoles
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_drum_print_falls_back_to_the_face_and_ink_roles
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumPrintFallsBackToTheFaceAndInkRoles(t *testing.T) {
	counter := gaugePrintTestCounter()
	print, err := drumPrint(gaugePrintTestCounterMade(counter), counter,
		&gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("drumPrint: %v", err)
	}
	gaugePrintTestShows(t, "ground", print.ground, gaugePrintTestRed)
	gaugePrintTestShows(t, "ink", print.ink, gaugePrintTestGreen)
}

// TestADrumPrintHasTheRadiusThatPutsAWindowRoundItForEachFace
//
//	tests: drumPrint
//	behaviour: the radius is the faces times the window's height over two pi, in millimetres
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_drum_print_has_the_radius_that_puts_a_window_round_it_for_each_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumPrintHasTheRadiusThatPutsAWindowRoundItForEachFace(
	t *testing.T) {
	counter := gaugePrintTestCounter()
	print, err := drumPrint(gaugePrintTestCounterMade(counter), counter,
		&gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("drumPrint: %v", err)
	}
	// Four faces of a window twenty tall: 4 * 20 / (2 pi) = 12.7324.
	want := 4.0 * 20.0 / (2 * math.Pi)
	if math.Abs(print.radius-want) > gaugePrintTestHeightSlop {
		t.Errorf("radius %v, want %v", print.radius, want)
	}
}

// TestADrumPrintOfMoreFacesHasAProportionatelyBiggerRadius
//
//	tests: drumPrint
//	behaviour: five faces of the same window give five fourths of the radius four give
//	anti-test of: TestADrumPrintHasTheRadiusThatPutsAWindowRoundItForEachFace
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_drum_print_of_more_faces_has_a_proportionately_bigger_radius
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumPrintOfMoreFacesHasAProportionatelyBiggerRadius(
	t *testing.T) {
	counter := gaugePrintTestCounter()
	counter.Faces = 5
	print, err := drumPrint(gaugePrintTestCounterMade(counter), counter,
		&gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("drumPrint: %v", err)
	}
	// 5 * 20 / (2 pi) = 15.9155, and not the 12.7324 of four faces.
	want := 5.0 * 20.0 / (2 * math.Pi)
	if math.Abs(print.radius-want) > gaugePrintTestHeightSlop {
		t.Errorf("radius %v, want %v", print.radius, want)
	}
}

// TestADrumPrintRefusesARoleWithNoColour
//
//	tests: drumPrint
//	behaviour: a counter with a ground role the scheme lacks is an error
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_drum_print_refuses_a_role_with_no_colour
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumPrintRefusesARoleWithNoColour(t *testing.T) {
	counter := gaugePrintTestCounter()
	counter.Ground = "no-such-role"
	_, err := drumPrint(gaugePrintTestCounterMade(counter), counter,
		&gaugePrintTestSquares{})
	if err == nil {
		t.Error("a role the scheme lacks was accepted")
	}
}

// TestADrumPrintAcceptsARoleWithAColour
//
//	tests: drumPrint
//	behaviour: a counter with ground and ink roles the scheme gives is not an error
//	anti-test of: TestADrumPrintRefusesARoleWithNoColour
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_drum_print_accepts_a_role_with_a_colour
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumPrintAcceptsARoleWithAColour(t *testing.T) {
	counter := gaugePrintTestCounter()
	counter.Ground = cluster.RoleDanger
	_, err := drumPrint(gaugePrintTestCounterMade(counter), counter,
		&gaugePrintTestSquares{})
	if err != nil {
		t.Errorf("a role the scheme gives was refused: %v", err)
	}
}

// TestADrumPrintFailsWhenTheOutlinerFails
//
//	tests: drumPrint
//	behaviour: an outliner that fails makes the drum's print an error
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_drum_print_fails_when_the_outliner_fails
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumPrintFailsWhenTheOutlinerFails(t *testing.T) {
	counter := gaugePrintTestCounter()
	_, err := drumPrint(gaugePrintTestCounterMade(counter), counter,
		gaugePrintTestBroken{})
	if err == nil {
		t.Error("a failing outliner gave no error")
	}
}

// TestADrumPrintSucceedsWhenTheOutlinerWorks
//
//	tests: drumPrint
//	behaviour: the same counter with an outliner that works is not an error
//	anti-test of: TestADrumPrintFailsWhenTheOutlinerFails
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_drum_print_succeeds_when_the_outliner_works
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumPrintSucceedsWhenTheOutlinerWorks(t *testing.T) {
	counter := gaugePrintTestCounter()
	_, err := drumPrint(gaugePrintTestCounterMade(counter), counter,
		&gaugePrintTestSquares{})
	if err != nil {
		t.Errorf("a working outliner gave an error: %v", err)
	}
}

// gaugePrintTestBallRadius is the radius of the hand-made ball, in
// metres. Picked by the cluster work, 2026-12-15: a ball of two
// centimetres, as a small gauge has.
const gaugePrintTestBallRadius = 0.02

// gaugePrintTestBall is a ball of the radius above.
func gaugePrintTestBall() printedBall {
	return printedBall{sky: gaugePrintTestSky,
		ground: gaugePrintTestEarth, ink: gaugePrintTestInk,
		radius: gaugePrintTestBallRadius}
}

// gaugePrintTestBallPoint is the point on the ball's surface at an
// elevation in degrees and an across, its x as a share of the radius.
// It is on the front half when front is above nought, and on the back
// half when below. Built from the elevation's sine, so that the
// direction's angle above the plane of x and z is as asked.
func gaugePrintTestBallPoint(elevation, across, front float64) maths.Vec {
	y := gaugePrintTestBallRadius * math.Sin(elevation*gaugePrintTestDegree)
	x := gaugePrintTestBallRadius * across
	z := math.Sqrt(gaugePrintTestBallRadius*gaugePrintTestBallRadius -
		x*x - y*y)
	if front < 0 {
		z = -z
	}
	return maths.V(x, y, z)
}

// gaugePrintTestFront is a front half of the ball, for a point built
// by gaugePrintTestBallPoint. Defined.
const gaugePrintTestFront = 1.0

// gaugePrintTestBack is a back half of the ball. Defined.
const gaugePrintTestBack = -1.0

// The half widths of the line and of a bar, in degrees, as the
// specification has them. Picked by the cluster work, 2026-12-15, and
// written out here and not read from the code under test.
const (
	// gaugePrintTestHalfLine is half the line's width: one degree.
	gaugePrintTestHalfLine = 1.0
	// gaugePrintTestHalfBar is half a bar's width: half a degree.
	gaugePrintTestHalfBar = 0.5
)

// gaugePrintTestNudge is how far inside or outside a half width, in
// degrees, an elevation is tried. Picked by the cluster work,
// 2026-12-15: a tenth of a degree is small beside the bar's width and
// far above rounding.
const gaugePrintTestNudge = 0.1

// TestABallIsSkyAboveItsMiddle
//
//	tests: printedBall.At
//	behaviour: a point fifteen degrees up, between two bars, is the sky
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_ball_is_sky_above_its_middle
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallIsSkyAboveItsMiddle(t *testing.T) {
	// Fifteen degrees is five from the bar at ten and five from the
	// bar at twenty, and fourteen from the line.
	gaugePrintTestShows(t, "above the middle",
		gaugePrintTestBall().At(gaugePrintTestBallPoint(
			15, 0, gaugePrintTestFront)), gaugePrintTestSky)
}

// TestABallIsGroundBelowItsMiddle
//
//	tests: printedBall.At
//	behaviour: a point fifteen degrees down, between two bars, is the ground
//	anti-test of: TestABallIsSkyAboveItsMiddle
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_ball_is_ground_below_its_middle
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallIsGroundBelowItsMiddle(t *testing.T) {
	gaugePrintTestShows(t, "below the middle",
		gaugePrintTestBall().At(gaugePrintTestBallPoint(
			-15, 0, gaugePrintTestFront)), gaugePrintTestEarth)
}

// TestABallHasInkWithinTheLinesHalfWidthEitherSideOfTheEquator
//
//	tests: printedBall.At
//	behaviour: points just inside a degree either side of the equator are ink, front or back
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_ball_has_ink_within_the_lines_half_width_either_side_of_the_equator
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallHasInkWithinTheLinesHalfWidthEitherSideOfTheEquator(
	t *testing.T) {
	inside := gaugePrintTestHalfLine - gaugePrintTestNudge
	gaugePrintTestShows(t, "just above, front",
		gaugePrintTestBall().At(gaugePrintTestBallPoint(
			inside, 0, gaugePrintTestFront)), gaugePrintTestInk)
	gaugePrintTestShows(t, "just below, front",
		gaugePrintTestBall().At(gaugePrintTestBallPoint(
			-inside, 0, gaugePrintTestFront)), gaugePrintTestInk)
	gaugePrintTestShows(t, "just above, back",
		gaugePrintTestBall().At(gaugePrintTestBallPoint(
			inside, 0, gaugePrintTestBack)), gaugePrintTestInk)
}

// TestABallHasNoInkJustBeyondTheLinesHalfWidth
//
//	tests: printedBall.At
//	behaviour: points just outside a degree either side of the equator are sky and ground
//	anti-test of: TestABallHasInkWithinTheLinesHalfWidthEitherSideOfTheEquator
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_ball_has_no_ink_just_beyond_the_lines_half_width
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallHasNoInkJustBeyondTheLinesHalfWidth(t *testing.T) {
	outside := gaugePrintTestHalfLine + gaugePrintTestNudge
	gaugePrintTestShows(t, "just above",
		gaugePrintTestBall().At(gaugePrintTestBallPoint(
			outside, 0, gaugePrintTestFront)), gaugePrintTestSky)
	gaugePrintTestShows(t, "just below",
		gaugePrintTestBall().At(gaugePrintTestBallPoint(
			-outside, 0, gaugePrintTestFront)), gaugePrintTestEarth)
}

// TestABallHasABarAtEveryTenDegreesUpToThree
//
//	tests: printedBall.At
//	behaviour: the front has ink at ten, twenty and thirty degrees, above and below
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_ball_has_a_bar_at_every_ten_degrees_up_to_three
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallHasABarAtEveryTenDegreesUpToThree(t *testing.T) {
	for _, elevation := range []float64{10, 20, 30, -10, -20, -30} {
		gaugePrintTestShows(t, "bar at "+strconv.FormatFloat(
			elevation, 'f', 0, 64),
			gaugePrintTestBall().At(gaugePrintTestBallPoint(
				elevation, 0, gaugePrintTestFront)), gaugePrintTestInk)
	}
}

// TestABallHasNoBarAtFortyDegrees
//
//	tests: printedBall.At
//	behaviour: the front has no bar at forty degrees, up or down, only sky and ground
//	anti-test of: TestABallHasABarAtEveryTenDegreesUpToThree
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_ball_has_no_bar_at_forty_degrees
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallHasNoBarAtFortyDegrees(t *testing.T) {
	gaugePrintTestShows(t, "forty up",
		gaugePrintTestBall().At(gaugePrintTestBallPoint(
			40, 0, gaugePrintTestFront)), gaugePrintTestSky)
	gaugePrintTestShows(t, "forty down",
		gaugePrintTestBall().At(gaugePrintTestBallPoint(
			-40, 0, gaugePrintTestFront)), gaugePrintTestEarth)
}

// TestABallsBarIsInkWithinHalfADegreeOfItsStep
//
//	tests: printedBall.At
//	behaviour: just inside half a degree either side of the bar at ten degrees is ink
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_balls_bar_is_ink_within_half_a_degree_of_its_step
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallsBarIsInkWithinHalfADegreeOfItsStep(t *testing.T) {
	inside := gaugePrintTestHalfBar - gaugePrintTestNudge
	gaugePrintTestShows(t, "just above the bar's middle",
		gaugePrintTestBall().At(gaugePrintTestBallPoint(
			10+inside, 0, gaugePrintTestFront)), gaugePrintTestInk)
	gaugePrintTestShows(t, "just below the bar's middle",
		gaugePrintTestBall().At(gaugePrintTestBallPoint(
			10-inside, 0, gaugePrintTestFront)), gaugePrintTestInk)
}

// TestABallsBarIsNotInkJustBeyondHalfADegreeOfItsStep
//
//	tests: printedBall.At
//	behaviour: just outside half a degree either side of the bar at ten degrees is sky
//	anti-test of: TestABallsBarIsInkWithinHalfADegreeOfItsStep
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_balls_bar_is_not_ink_just_beyond_half_a_degree_of_its_step
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallsBarIsNotInkJustBeyondHalfADegreeOfItsStep(t *testing.T) {
	outside := gaugePrintTestHalfBar + gaugePrintTestNudge
	gaugePrintTestShows(t, "just above the bar",
		gaugePrintTestBall().At(gaugePrintTestBallPoint(
			10+outside, 0, gaugePrintTestFront)), gaugePrintTestSky)
	gaugePrintTestShows(t, "just below the bar",
		gaugePrintTestBall().At(gaugePrintTestBallPoint(
			10-outside, 0, gaugePrintTestFront)), gaugePrintTestSky)
}

// TestABallsBarIsOnTheFrontHalf
//
//	tests: printedBall.At
//	behaviour: a bar's elevation is ink on the front half at the middle of the bar
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_balls_bar_is_on_the_front_half
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallsBarIsOnTheFrontHalf(t *testing.T) {
	gaugePrintTestShows(t, "bar, front",
		gaugePrintTestBall().At(gaugePrintTestBallPoint(
			10, 0, gaugePrintTestFront)), gaugePrintTestInk)
}

// TestABallsBarIsNotOnTheBackHalf
//
//	tests: printedBall.At
//	behaviour: the same elevation on the back half is sky, as there are no bars behind
//	anti-test of: TestABallsBarIsOnTheFrontHalf
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_balls_bar_is_not_on_the_back_half
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallsBarIsNotOnTheBackHalf(t *testing.T) {
	gaugePrintTestShows(t, "bar elevation, back",
		gaugePrintTestBall().At(gaugePrintTestBallPoint(
			10, 0, gaugePrintTestBack)), gaugePrintTestSky)
}

// TestABallsBarReachesAQuarterOfTheRadiusEitherSideAcross
//
//	tests: printedBall.At
//	behaviour: a point at a fifth of the radius across, at a bar's elevation, is ink either side
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_balls_bar_reaches_a_quarter_of_the_radius_either_side_across
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallsBarReachesAQuarterOfTheRadiusEitherSideAcross(
	t *testing.T) {
	// The reach is a quarter of the radius; a fifth is inside it.
	gaugePrintTestShows(t, "right of the middle",
		gaugePrintTestBall().At(gaugePrintTestBallPoint(
			10, 0.2, gaugePrintTestFront)), gaugePrintTestInk)
	gaugePrintTestShows(t, "left of the middle",
		gaugePrintTestBall().At(gaugePrintTestBallPoint(
			10, -0.2, gaugePrintTestFront)), gaugePrintTestInk)
}

// TestABallsBarDoesNotReachBeyondAQuarterOfTheRadiusAcross
//
//	tests: printedBall.At
//	behaviour: a point at three tenths of the radius across, at a bar's elevation, is sky
//	anti-test of: TestABallsBarReachesAQuarterOfTheRadiusEitherSideAcross
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_balls_bar_does_not_reach_beyond_a_quarter_of_the_radius_across
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallsBarDoesNotReachBeyondAQuarterOfTheRadiusAcross(
	t *testing.T) {
	// Three tenths is beyond the reach of a quarter.
	gaugePrintTestShows(t, "beyond on the right",
		gaugePrintTestBall().At(gaugePrintTestBallPoint(
			10, 0.3, gaugePrintTestFront)), gaugePrintTestSky)
	gaugePrintTestShows(t, "beyond on the left",
		gaugePrintTestBall().At(gaugePrintTestBallPoint(
			10, -0.3, gaugePrintTestFront)), gaugePrintTestSky)
}

// gaugePrintTestFlapFaces is the faces of the hand-made flap, with the
// places of their marks in millimetres from the middle of a cell forty
// tall. Face 0 has a disc
// of three at (-12, 12) above the middle and one at (-4, -12) below,
// face 1 one at (12, 12) and one at (4, -12), and face 2 one at (0, 12)
// and one at (0, -12). No two of the discs touch, and each face's
// upper disc is at a different place from its lower, mirrored or not.
func gaugePrintTestFlapFaces() [][]artwork.Mark {
	return [][]artwork.Mark{
		{gaugePrintTestDisc(-12, 12, 3), gaugePrintTestDisc(-4, -12, 3)},
		{gaugePrintTestDisc(12, 12, 3), gaugePrintTestDisc(4, -12, 3)},
		{gaugePrintTestDisc(0, 12, 3), gaugePrintTestDisc(0, -12, 3)},
	}
}

// gaugePrintTestSnap is how long the hand-made flap takes to fall.
// Picked by the cluster work, 2026-12-15, a plain four tenths of a
// second.
const gaugePrintTestSnap = 400 * time.Millisecond

// gaugePrintTestStep is when the ramp of the falling flap steps from
// face nought to face one. Picked by the cluster work, 2026-12-15,
// well after time nought.
const gaugePrintTestStep = time.Second

// gaugePrintTestFalling is a time when the falling flap is mid-fall.
// The step is at a second and the fall lasts four tenths, so at one
// and two tenths the signal's face one, a snap earlier it was face
// nought, and the flap has fallen half way.
const gaugePrintTestFalling = 1200 * time.Millisecond

// gaugePrintTestLanded is a time after the falling flap has fallen.
// At a second and a half, a snap earlier is a second and a tenth,
// after the step, so the flap is at rest on face one.
const gaugePrintTestLanded = 1500 * time.Millisecond

// gaugePrintTestFlapFalling is a flap of three faces whose signal
// steps from nought to one at a second: before it, at rest on face
// nought, mid-fall from nought to one at one and two tenths, and
// after it at rest on face one.
func gaugePrintTestFlapFalling() valued.Flap {
	return valued.Flap{Of: gpsignal.Ramp{From: 0, To: 1,
		Start: gaugePrintTestStep}, Faces: 3, Snap: gaugePrintTestSnap}
}

// gaugePrintTestFlapResting is a flap of three faces that stands at
// rest on face two at every time.
func gaugePrintTestFlapResting() valued.Flap {
	return valued.Flap{Of: gpsignal.Const(2), Faces: 3,
		Snap: gaugePrintTestSnap}
}

// gaugePrintTestFlap is one solid of a cell forty millimetres tall.
func gaugePrintTestFlap(flap valued.Flap, which int) printedFlap {
	return printedFlap{ground: gaugePrintTestGround, ink: gaugePrintTestInk,
		flap: flap, faces: gaugePrintTestFlapFaces(), which: which,
		tall: 40}
}

// gaugePrintTestLeafFront and gaugePrintTestLeafBack are a thickness
// of the leaf either side of its middle, in metres, for a point on its
// front and on its back. Picked by the cluster work, 2026-12-15: half
// of the leaf's two tenths of a millimetre.
const (
	gaugePrintTestLeafFront = 0.0001
	gaugePrintTestLeafBack  = -0.0001
)

// gaugePrintTestPlate is a z for the upper and lower halves, which do
// not read it, in metres: half a plate in front. Picked by the cluster
// work, 2026-12-15.
const gaugePrintTestPlate = 0.00025

// TestAFlapsUpperHalfShowsTheFaceItIsFallingTo
//
//	tests: printedFlap.Tick, printedFlap.At
//	behaviour: mid-fall the upper half has the next face, a quarter of the cell's height down
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flaps_upper_half_shows_the_face_it_is_falling_to
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapsUpperHalfShowsTheFaceItIsFallingTo(t *testing.T) {
	// Flap.State at 1.2 s: the signal is face 1 now and was face 0 at
	// 0.8 s, so it falls from 0 to 1, Showing 0 and Next 1. The upper
	// half's point (12, 2) is the cell's place (12, 12) a quarter of
	// forty up, the middle of face 1's upper disc.
	tick := gaugePrintTestFlap(gaugePrintTestFlapFalling(),
		printUpper).Tick(gaugePrintTestFalling)
	gaugePrintTestShows(t, "upper half, next face",
		tick.At(gaugePrintTestMM(12, 2, gaugePrintTestPlate)),
		gaugePrintTestInk)
}

// TestAFlapsUpperHalfDoesNotShowTheFaceThatShowedBefore
//
//	tests: printedFlap.Tick
//	behaviour: mid-fall the upper half has nothing where the earlier face's upper disc is
//	anti-test of: TestAFlapsUpperHalfShowsTheFaceItIsFallingTo
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flaps_upper_half_does_not_show_the_face_that_showed_before
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapsUpperHalfDoesNotShowTheFaceThatShowedBefore(t *testing.T) {
	// Face 0's upper disc is at the place (-12, 12), the upper half's
	// point (-12, 2).
	tick := gaugePrintTestFlap(gaugePrintTestFlapFalling(),
		printUpper).Tick(gaugePrintTestFalling)
	gaugePrintTestShows(t, "upper half, earlier face",
		tick.At(gaugePrintTestMM(-12, 2, gaugePrintTestPlate)),
		gaugePrintTestGround)
}

// TestAFlapsLowerHalfShowsTheFaceThatShowedBefore
//
//	tests: printedFlap.Tick
//	behaviour: mid-fall the lower half has the earlier face, a quarter of the cell's height up
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flaps_lower_half_shows_the_face_that_showed_before
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapsLowerHalfShowsTheFaceThatShowedBefore(t *testing.T) {
	// Showing 0. The lower half's point (-4, -2) is the cell's place
	// (-4, -12), the middle of face 0's lower disc.
	tick := gaugePrintTestFlap(gaugePrintTestFlapFalling(),
		printLower).Tick(gaugePrintTestFalling)
	gaugePrintTestShows(t, "lower half, earlier face",
		tick.At(gaugePrintTestMM(-4, -2, -gaugePrintTestPlate)),
		gaugePrintTestInk)
}

// TestAFlapsLowerHalfDoesNotShowTheFaceItIsFallingTo
//
//	tests: printedFlap.Tick
//	behaviour: mid-fall the lower half has nothing where the next face's lower disc is
//	anti-test of: TestAFlapsLowerHalfShowsTheFaceThatShowedBefore
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flaps_lower_half_does_not_show_the_face_it_is_falling_to
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapsLowerHalfDoesNotShowTheFaceItIsFallingTo(t *testing.T) {
	// Face 1's lower disc is at the place (4, -12), the lower half's
	// point (4, -2).
	tick := gaugePrintTestFlap(gaugePrintTestFlapFalling(),
		printLower).Tick(gaugePrintTestFalling)
	gaugePrintTestShows(t, "lower half, next face",
		tick.At(gaugePrintTestMM(4, -2, -gaugePrintTestPlate)),
		gaugePrintTestGround)
}

// TestAFlapsLeafFrontShowsTheFaceThatShowedBefore
//
//	tests: printedFlap.Tick
//	behaviour: mid-fall the leaf's front has the earlier face at the leaf's place above the hinge
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flaps_leaf_front_shows_the_face_that_showed_before
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapsLeafFrontShowsTheFaceThatShowedBefore(t *testing.T) {
	// Showing 0. The leaf's point (-12, 2) is the place (-12, 12), a
	// quarter of forty above the hinge: the middle of face 0's upper
	// disc. Its z is above nought, so this is the front.
	tick := gaugePrintTestFlap(gaugePrintTestFlapFalling(),
		printLeaf).Tick(gaugePrintTestFalling)
	gaugePrintTestShows(t, "leaf front, earlier face",
		tick.At(gaugePrintTestMM(-12, 2, gaugePrintTestLeafFront)),
		gaugePrintTestInk)
}

// TestAFlapsLeafFrontDoesNotShowTheFaceItIsFallingTo
//
//	tests: printedFlap.Tick
//	behaviour: mid-fall the leaf's front has nothing where the next face's upper disc is
//	anti-test of: TestAFlapsLeafFrontShowsTheFaceThatShowedBefore
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flaps_leaf_front_does_not_show_the_face_it_is_falling_to
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapsLeafFrontDoesNotShowTheFaceItIsFallingTo(t *testing.T) {
	// Face 1's upper disc is at the place (12, 12), the leaf's point
	// (12, 2).
	tick := gaugePrintTestFlap(gaugePrintTestFlapFalling(),
		printLeaf).Tick(gaugePrintTestFalling)
	gaugePrintTestShows(t, "leaf front, next face",
		tick.At(gaugePrintTestMM(12, 2, gaugePrintTestLeafFront)),
		gaugePrintTestGround)
}

// TestAFlapsLeafBackShowsTheNextFaceMirroredBelowTheHinge
//
//	tests: printedFlap.Tick
//	behaviour: mid-fall the leaf's back has the next face at the place mirrored below the hinge
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flaps_leaf_back_shows_the_next_face_mirrored_below_the_hinge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapsLeafBackShowsTheNextFaceMirroredBelowTheHinge(
	t *testing.T) {
	// Next 1. The leaf's point (4, 2) is the place (4, 12) above the
	// hinge, mirrored below it as (4, -12): the middle of face 1's
	// lower disc. Its z is below nought, so this is the back.
	tick := gaugePrintTestFlap(gaugePrintTestFlapFalling(),
		printLeaf).Tick(gaugePrintTestFalling)
	gaugePrintTestShows(t, "leaf back, mirrored",
		tick.At(gaugePrintTestMM(4, 2, gaugePrintTestLeafBack)),
		gaugePrintTestInk)
}

// TestAFlapsLeafBackIsNotTheNextFaceUnmirrored
//
//	tests: printedFlap.Tick
//	behaviour: mid-fall the leaf's back has nothing where the next face's upper disc is, unmirrored
//	anti-test of: TestAFlapsLeafBackShowsTheNextFaceMirroredBelowTheHinge
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flaps_leaf_back_is_not_the_next_face_unmirrored
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapsLeafBackIsNotTheNextFaceUnmirrored(t *testing.T) {
	// The leaf's point (12, 2) is the place (12, 12), which unmirrored
	// is face 1's upper disc, and mirrored is (12, -12), where face 1
	// has nothing.
	tick := gaugePrintTestFlap(gaugePrintTestFlapFalling(),
		printLeaf).Tick(gaugePrintTestFalling)
	gaugePrintTestShows(t, "leaf back, unmirrored place",
		tick.At(gaugePrintTestMM(12, 2, gaugePrintTestLeafBack)),
		gaugePrintTestGround)
}

// gaugePrintTestRestingPoints are one point of each solid, with the z
// that says front or back for the leaf, each at the place where the
// resting face has its disc: the upper half's (0, 2) is the place
// (0, 12), the lower's (0, -2) is (0, -12), the leaf's front (0, 2) is
// (0, 12) and its back (0, 2) mirrored is (0, -12).
var gaugePrintTestRestingPoints = []struct {
	name  string
	which int
	point maths.Vec
}{
	{"upper", printUpper, gaugePrintTestMM(0, 2, gaugePrintTestPlate)},
	{"lower", printLower, gaugePrintTestMM(0, -2, gaugePrintTestPlate)},
	{"leaf front", printLeaf,
		gaugePrintTestMM(0, 2, gaugePrintTestLeafFront)},
	{"leaf back", printLeaf,
		gaugePrintTestMM(0, 2, gaugePrintTestLeafBack)},
}

// TestAFlapAtRestShowsOneFaceOnEveryPart
//
//	tests: printedFlap.Tick
//	behaviour: at rest on face two the upper, lower, leaf front and leaf back all show face two
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flap_at_rest_shows_one_face_on_every_part
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapAtRestShowsOneFaceOnEveryPart(t *testing.T) {
	// Const(2) is face 2 at every time, and a flap that was on it a
	// snap before is at rest: Showing and Next are both 2.
	for _, each := range gaugePrintTestRestingPoints {
		tick := gaugePrintTestFlap(gaugePrintTestFlapResting(),
			each.which).Tick(gaugePrintTestFalling)
		gaugePrintTestShows(t, each.name, tick.At(each.point),
			gaugePrintTestInk)
	}
}

// TestAFlapAtRestShowsNoOtherFaceOnAnyPart
//
//	tests: printedFlap.Tick
//	behaviour: at rest on face two no part has the discs of face nought or face one
//	anti-test of: TestAFlapAtRestShowsOneFaceOnEveryPart
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flap_at_rest_shows_no_other_face_on_any_part
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapAtRestShowsNoOtherFaceOnAnyPart(t *testing.T) {
	// Each point is the place of a disc of face 0 or face 1, for the
	// part named: the upper's (-12, 2) and (12, 2); the lower's (-4, -2)
	// and (4, -2); the leaf front's (-12, 2) and (12, 2); the leaf
	// back's (-4, 2) mirrored to (-4, -12) and (4, 2) to (4, -12).
	others := []struct {
		name  string
		which int
		point maths.Vec
	}{
		{"upper, face 0", printUpper,
			gaugePrintTestMM(-12, 2, gaugePrintTestPlate)},
		{"upper, face 1", printUpper,
			gaugePrintTestMM(12, 2, gaugePrintTestPlate)},
		{"lower, face 0", printLower,
			gaugePrintTestMM(-4, -2, gaugePrintTestPlate)},
		{"lower, face 1", printLower,
			gaugePrintTestMM(4, -2, gaugePrintTestPlate)},
		{"leaf front, face 0", printLeaf,
			gaugePrintTestMM(-12, 2, gaugePrintTestLeafFront)},
		{"leaf front, face 1", printLeaf,
			gaugePrintTestMM(12, 2, gaugePrintTestLeafFront)},
		{"leaf back, face 0", printLeaf,
			gaugePrintTestMM(-4, 2, gaugePrintTestLeafBack)},
		{"leaf back, face 1", printLeaf,
			gaugePrintTestMM(4, 2, gaugePrintTestLeafBack)},
	}
	for _, each := range others {
		tick := gaugePrintTestFlap(gaugePrintTestFlapResting(),
			each.which).Tick(gaugePrintTestFalling)
		gaugePrintTestShows(t, each.name, tick.At(each.point),
			gaugePrintTestGround)
	}
}

// TestAFlapsLowerHalfShowsTheNewFaceOnceItHasFallen
//
//	tests: printedFlap.Tick
//	behaviour: after the fall the lower half shows the face it fell to
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flaps_lower_half_shows_the_new_face_once_it_has_fallen
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapsLowerHalfShowsTheNewFaceOnceItHasFallen(t *testing.T) {
	// At 1.5 s the signal is face 1 now and was face 1 at 1.1 s: at
	// rest on face 1. The lower half's point (4, -2) is the place
	// (4, -12), the middle of face 1's lower disc.
	tick := gaugePrintTestFlap(gaugePrintTestFlapFalling(),
		printLower).Tick(gaugePrintTestLanded)
	gaugePrintTestShows(t, "lower half after the fall",
		tick.At(gaugePrintTestMM(4, -2, 0)), gaugePrintTestInk)
}

// TestAFlapsLowerHalfHasLostTheOldFaceOnceItHasFallen
//
//	tests: printedFlap.Tick
//	behaviour: after the fall the lower half has nothing where the old face's lower disc was
//	anti-test of: TestAFlapsLowerHalfShowsTheNewFaceOnceItHasFallen
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flaps_lower_half_has_lost_the_old_face_once_it_has_fallen
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapsLowerHalfHasLostTheOldFaceOnceItHasFallen(t *testing.T) {
	// Face 0's lower disc is at (-4, -12), the lower half's (-4, -2).
	tick := gaugePrintTestFlap(gaugePrintTestFlapFalling(),
		printLower).Tick(gaugePrintTestLanded)
	gaugePrintTestShows(t, "lower half, old face",
		tick.At(gaugePrintTestMM(-4, -2, 0)), gaugePrintTestGround)
}

// TestAFlapsAtIsThePrintAtTimeNought
//
//	tests: printedFlap.At
//	behaviour: At on a flap that falls later shows the face it is at rest on at time nought
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flaps_at_is_the_print_at_time_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapsAtIsThePrintAtTimeNought(t *testing.T) {
	// The ramp steps at a second, so at time nought the flap is at rest
	// on face 0: both halves show face 0. The upper half's (-12, 2) is
	// the place (-12, 12) and the lower's (-4, -2) the place (-4, -12).
	upper := gaugePrintTestFlap(gaugePrintTestFlapFalling(), printUpper)
	lower := gaugePrintTestFlap(gaugePrintTestFlapFalling(), printLower)
	gaugePrintTestShows(t, "upper at nought",
		upper.At(gaugePrintTestMM(-12, 2, 0)), gaugePrintTestInk)
	gaugePrintTestShows(t, "lower at nought",
		lower.At(gaugePrintTestMM(-4, -2, 0)), gaugePrintTestInk)
}

// TestAFlapsAtIsNotThePrintOfTheFaceItFallsToLater
//
//	tests: printedFlap.At
//	behaviour: At on a flap that falls later has nothing at the later face's discs
//	anti-test of: TestAFlapsAtIsThePrintAtTimeNought
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flaps_at_is_not_the_print_of_the_face_it_falls_to_later
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapsAtIsNotThePrintOfTheFaceItFallsToLater(t *testing.T) {
	// Face 1's discs, which show after the step, are at (12, 12) above
	// and (4, -12) below.
	upper := gaugePrintTestFlap(gaugePrintTestFlapFalling(), printUpper)
	lower := gaugePrintTestFlap(gaugePrintTestFlapFalling(), printLower)
	gaugePrintTestShows(t, "upper at nought, later face",
		upper.At(gaugePrintTestMM(12, 2, 0)), gaugePrintTestGround)
	gaugePrintTestShows(t, "lower at nought, later face",
		lower.At(gaugePrintTestMM(4, -2, 0)), gaugePrintTestGround)
}

// gaugePrintTestBoard is a board of two cells of three faces, with no
// glyphs, in a font that is not the default, forty millimetres tall.
func gaugePrintTestBoard() cluster.Board {
	return cluster.Board{ID: "departures", Signals: []string{"a", "b"},
		Faces: 3, Snap: gaugePrintTestSnap, Wide: 30, Tall: 40, Gap: 2,
		Font: "go-medium"}
}

// gaugePrintTestBoardMade is a valid instrument holding the board.
func gaugePrintTestBoardMade(board cluster.Board) cluster.Instrument {
	return cluster.Instrument{Name: "gauge-print-test",
		Scheme: gaugePrintTestScheme(), Case: gaugePrintTestCase(),
		Boards: []cluster.Board{board}}
}

// TestAFlapPrintLettersTheNumeralsFromNoughtWhenTheBoardHasNoGlyphs
//
//	tests: flapPrint
//	behaviour: a board of three faces with no glyphs has the numerals nought to two
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flap_print_letters_the_numerals_from_nought_when_the_board_has_no_glyphs
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapPrintLettersTheNumeralsFromNoughtWhenTheBoardHasNoGlyphs(
	t *testing.T) {
	board := gaugePrintTestBoard()
	by := &gaugePrintTestSquares{}
	print, err := flapPrint(gaugePrintTestBoardMade(board), board,
		gaugePrintTestFlapResting(), printUpper, by)
	if err != nil {
		t.Fatalf("flapPrint: %v", err)
	}
	if len(print.faces) != 3 {
		t.Errorf("%d faces, want 3", len(print.faces))
	}
	// Forty of cell height at the capital share.
	gaugePrintTestCallsAre(t, by.calls, gaugePrintTestNumerals(3),
		"go-medium", gaugeCapital*40)
}

// TestAFlapPrintLettersTheBoardsGlyphsWhenItHasThem
//
//	tests: flapPrint
//	behaviour: a board with glyphs has one character from them for each face, in order
//	anti-test of: TestAFlapPrintLettersTheNumeralsFromNoughtWhenTheBoardHasNoGlyphs
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flap_print_letters_the_boards_glyphs_when_it_has_them
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapPrintLettersTheBoardsGlyphsWhenItHasThem(t *testing.T) {
	board := gaugePrintTestBoard()
	board.Glyphs = "XYZ"
	by := &gaugePrintTestSquares{}
	print, err := flapPrint(gaugePrintTestBoardMade(board), board,
		gaugePrintTestFlapResting(), printLower, by)
	if err != nil {
		t.Fatalf("flapPrint: %v", err)
	}
	if len(print.faces) != 3 {
		t.Errorf("%d faces, want 3", len(print.faces))
	}
	gaugePrintTestCallsAre(t, by.calls, []string{"X", "Y", "Z"},
		"go-medium", gaugeCapital*40)
}

// TestAFlapPrintCentresEachCharacterAcrossAndUpOnTheCell
//
//	tests: flapPrint
//	behaviour: each character, a square as asked, is centred on the cell's middle
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flap_print_centres_each_character_across_and_up_on_the_cell
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapPrintCentresEachCharacterAcrossAndUpOnTheCell(t *testing.T) {
	board := gaugePrintTestBoard()
	print, err := flapPrint(gaugePrintTestBoardMade(board), board,
		gaugePrintTestFlapResting(), printUpper,
		&gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("flapPrint: %v", err)
	}
	// The cell is forty tall and the character seven tenths of it, a
	// square twenty-eight across, from minus fourteen to fourteen.
	size := gaugePrintTestCharacter{half: gaugeCapital * 40 / 2,
		edge: gaugePrintTestInside}
	for n, marks := range print.faces {
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			gaugePrintTestCovers(t, marks, size)
		})
	}
}

// TestAFlapPrintDoesNotLeaveTheCharacterOnItsBaseline
//
//	tests: flapPrint
//	behaviour: a character is not left at its baseline, so it covers the middle and not far up
//	anti-test of: TestAFlapPrintCentresEachCharacterAcrossAndUpOnTheCell
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flap_print_does_not_leave_the_character_on_its_baseline
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapPrintDoesNotLeaveTheCharacterOnItsBaseline(t *testing.T) {
	board := gaugePrintTestBoard()
	print, err := flapPrint(gaugePrintTestBoardMade(board), board,
		gaugePrintTestFlapResting(), printUpper,
		&gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("flapPrint: %v", err)
	}
	// An uncentred square from nought to twenty-eight each way would
	// cover (20, 20) and not (-5, -5). Centred it covers neither way.
	for n, marks := range print.faces {
		if artwork.Covered(marks, artwork.Point{X: 20, Y: 20}) {
			t.Errorf("face %d covers (20, 20), beyond a centred square", n)
		}
		if !artwork.Covered(marks, artwork.Point{X: -5, Y: -5}) {
			t.Errorf("face %d does not cover (-5, -5), inside it", n)
		}
	}
}

// TestAFlapPrintHasTheColoursOfTheBoardsRoles
//
//	tests: flapPrint
//	behaviour: a board's ground and ink roles give the print's ground and ink
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flap_print_has_the_colours_of_the_boards_roles
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapPrintHasTheColoursOfTheBoardsRoles(t *testing.T) {
	board := gaugePrintTestBoard()
	board.Ground, board.Ink = cluster.RoleDanger, cluster.RoleCaution
	print, err := flapPrint(gaugePrintTestBoardMade(board), board,
		gaugePrintTestFlapResting(), printUpper,
		&gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("flapPrint: %v", err)
	}
	gaugePrintTestShows(t, "ground", print.ground, gaugePrintTestCyan)
	gaugePrintTestShows(t, "ink", print.ink, gaugePrintTestMagenta)
}

// TestAFlapPrintFallsBackToTheFaceAndInkRoles
//
//	tests: flapPrint
//	behaviour: a board with no roles has the face role as ground and the ink role as ink
//	anti-test of: TestAFlapPrintHasTheColoursOfTheBoardsRoles
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flap_print_falls_back_to_the_face_and_ink_roles
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapPrintFallsBackToTheFaceAndInkRoles(t *testing.T) {
	board := gaugePrintTestBoard()
	print, err := flapPrint(gaugePrintTestBoardMade(board), board,
		gaugePrintTestFlapResting(), printUpper,
		&gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("flapPrint: %v", err)
	}
	gaugePrintTestShows(t, "ground", print.ground, gaugePrintTestRed)
	gaugePrintTestShows(t, "ink", print.ink, gaugePrintTestGreen)
}

// TestAFlapPrintKeepsTheSolidTheFlapAndTheCellsHeight
//
//	tests: flapPrint
//	behaviour: the print says which solid it is, its flap's faces and the cell's height
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flap_print_keeps_the_solid_the_flap_and_the_cells_height
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapPrintKeepsTheSolidTheFlapAndTheCellsHeight(t *testing.T) {
	board := gaugePrintTestBoard()
	print, err := flapPrint(gaugePrintTestBoardMade(board), board,
		gaugePrintTestFlapFalling(), printLeaf, &gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("flapPrint: %v", err)
	}
	if print.which != printLeaf {
		t.Errorf("which is %d, want the leaf, %d", print.which, printLeaf)
	}
	if print.tall != 40 {
		t.Errorf("tall is %v, want the cell's 40", print.tall)
	}
	if print.flap.Faces != 3 || print.flap.Snap != gaugePrintTestSnap {
		t.Errorf("flap is %+v, want the one given", print.flap)
	}
}

// TestAFlapPrintKeepsTheOtherSolidWhenAskedForIt
//
//	tests: flapPrint
//	behaviour: asked for the lower half the print says it is the lower half, not the leaf
//	anti-test of: TestAFlapPrintKeepsTheSolidTheFlapAndTheCellsHeight
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flap_print_keeps_the_other_solid_when_asked_for_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapPrintKeepsTheOtherSolidWhenAskedForIt(t *testing.T) {
	board := gaugePrintTestBoard()
	print, err := flapPrint(gaugePrintTestBoardMade(board), board,
		gaugePrintTestFlapFalling(), printLower, &gaugePrintTestSquares{})
	if err != nil {
		t.Fatalf("flapPrint: %v", err)
	}
	if print.which != printLower {
		t.Errorf("which is %d, want the lower half, %d", print.which,
			printLower)
	}
}

// TestAFlapPrintRefusesARoleWithNoColour
//
//	tests: flapPrint
//	behaviour: a board with an ink role the scheme lacks is an error
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flap_print_refuses_a_role_with_no_colour
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapPrintRefusesARoleWithNoColour(t *testing.T) {
	board := gaugePrintTestBoard()
	board.Ink = "no-such-role"
	_, err := flapPrint(gaugePrintTestBoardMade(board), board,
		gaugePrintTestFlapResting(), printUpper,
		&gaugePrintTestSquares{})
	if err == nil {
		t.Error("a role the scheme lacks was accepted")
	}
}

// TestAFlapPrintAcceptsARoleWithAColour
//
//	tests: flapPrint
//	behaviour: a board with an ink role the scheme gives is not an error
//	anti-test of: TestAFlapPrintRefusesARoleWithNoColour
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flap_print_accepts_a_role_with_a_colour
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapPrintAcceptsARoleWithAColour(t *testing.T) {
	board := gaugePrintTestBoard()
	board.Ink = cluster.RoleCaution
	_, err := flapPrint(gaugePrintTestBoardMade(board), board,
		gaugePrintTestFlapResting(), printUpper,
		&gaugePrintTestSquares{})
	if err != nil {
		t.Errorf("a role the scheme gives was refused: %v", err)
	}
}

// TestAFlapPrintFailsWhenTheOutlinerFails
//
//	tests: flapPrint
//	behaviour: an outliner that fails makes the flap's print an error
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flap_print_fails_when_the_outliner_fails
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapPrintFailsWhenTheOutlinerFails(t *testing.T) {
	board := gaugePrintTestBoard()
	_, err := flapPrint(gaugePrintTestBoardMade(board), board,
		gaugePrintTestFlapResting(), printUpper, gaugePrintTestBroken{})
	if err == nil {
		t.Error("a failing outliner gave no error")
	}
}

// TestAFlapPrintSucceedsWhenTheOutlinerWorks
//
//	tests: flapPrint
//	behaviour: the same board with an outliner that works is not an error
//	anti-test of: TestAFlapPrintFailsWhenTheOutlinerFails
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_flap_print_succeeds_when_the_outliner_works
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapPrintSucceedsWhenTheOutlinerWorks(t *testing.T) {
	board := gaugePrintTestBoard()
	_, err := flapPrint(gaugePrintTestBoardMade(board), board,
		gaugePrintTestFlapResting(), printUpper,
		&gaugePrintTestSquares{})
	if err != nil {
		t.Errorf("a working outliner gave an error: %v", err)
	}
}

// gaugePrintTestHeight is the capital height asked of the real
// outliner, in millimetres. Picked by the cluster work, 2026-12-15:
// ten, so that a share of it is read straight off.
const gaugePrintTestHeight = 10.0

// gaugePrintTestSpan is how far the capital's height drawn by the
// real face may differ from the height asked, in millimetres. Picked
// by the cluster work, 2026-12-15: half a millimetre, a twentieth of
// the height, because a face's capital is only about seven tenths of
// its em and is scaled from that.
const gaugePrintTestSpan = 0.5

// gaugePrintTestLeft is how far from x nought the least x of a word
// may lie, in millimetres. Picked by the cluster work, 2026-12-15:
// half a millimetre, as for the height.
const gaugePrintTestLeft = 0.5

// gaugePrintTestExtent is the least and greatest x and y of the points
// of all the loops.
type gaugePrintTestExtent struct {
	lowX, highX, lowY, highY float64
}

// gaugePrintTestExtentOf is the extent of the loops given. It is
// empty, all nought, for no points.
func gaugePrintTestExtentOf(loops [][]artwork.Point) gaugePrintTestExtent {
	first := true
	var out gaugePrintTestExtent
	for _, loop := range loops {
		for _, p := range loop {
			if first {
				out = gaugePrintTestExtent{p.X, p.X, p.Y, p.Y}
				first = false
				continue
			}
			out.lowX = math.Min(out.lowX, p.X)
			out.highX = math.Max(out.highX, p.X)
			out.lowY = math.Min(out.lowY, p.Y)
			out.highY = math.Max(out.highY, p.Y)
		}
	}
	return out
}

// TestTheTypeOutlinerGivesACapitalAsTallAsAskedFromTheBaseline
//
//	tests: typeOutliner.Outline
//	behaviour: the loops of a capital I asked at ten span from y nought to about ten
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.the_type_outliner_gives_a_capital_as_tall_as_asked_from_the_baseline
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheTypeOutlinerGivesACapitalAsTallAsAskedFromTheBaseline(
	t *testing.T) {
	loops, err := typeOutliner{}.Outline("I", "go", gaugePrintTestHeight)
	if err != nil {
		t.Fatalf("Outline: %v", err)
	}
	got := gaugePrintTestExtentOf(loops)
	if math.Abs(got.lowY) > gaugePrintTestSpan {
		t.Errorf("the I's least y is %v, want nought", got.lowY)
	}
	if math.Abs(got.highY-gaugePrintTestHeight) > gaugePrintTestSpan {
		t.Errorf("the I's greatest y is %v, want %v", got.highY,
			gaugePrintTestHeight)
	}
}

// TestTheTypeOutlinerScalesACapitalWithTheHeightAsked
//
//	tests: typeOutliner.Outline
//	behaviour: the loops of a capital I asked at twenty span about twenty and not about ten
//	anti-test of: TestTheTypeOutlinerGivesACapitalAsTallAsAskedFromTheBaseline
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.the_type_outliner_scales_a_capital_with_the_height_asked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheTypeOutlinerScalesACapitalWithTheHeightAsked(t *testing.T) {
	// Twice the height of the other test, so a fixed size would fail.
	const twice = 2 * gaugePrintTestHeight
	loops, err := typeOutliner{}.Outline("I", "go", twice)
	if err != nil {
		t.Fatalf("Outline: %v", err)
	}
	got := gaugePrintTestExtentOf(loops)
	if math.Abs(got.highY-twice) > gaugePrintTestSpan {
		t.Errorf("the I's greatest y is %v, want %v", got.highY, twice)
	}
	if got.highY < gaugePrintTestHeight+gaugePrintTestSpan {
		t.Errorf("the I's greatest y is %v, no more than at ten",
			got.highY)
	}
}

// TestTheTypeOutlinerGivesTwoLoopsForAnO
//
//	tests: typeOutliner.Outline
//	behaviour: a capital O has two loops, the outside of the letter and the hole in it
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.the_type_outliner_gives_two_loops_for_an_o
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheTypeOutlinerGivesTwoLoopsForAnO(t *testing.T) {
	loops, err := typeOutliner{}.Outline("O", "go", gaugePrintTestHeight)
	if err != nil {
		t.Fatalf("Outline: %v", err)
	}
	if len(loops) != 2 {
		t.Errorf("%d loops, want 2", len(loops))
	}
}

// TestTheTypeOutlinerGivesOneLoopForAnI
//
//	tests: typeOutliner.Outline
//	behaviour: a capital I has one loop, as it has no hole
//	anti-test of: TestTheTypeOutlinerGivesTwoLoopsForAnO
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.the_type_outliner_gives_one_loop_for_an_i
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheTypeOutlinerGivesOneLoopForAnI(t *testing.T) {
	loops, err := typeOutliner{}.Outline("I", "go", gaugePrintTestHeight)
	if err != nil {
		t.Fatalf("Outline: %v", err)
	}
	if len(loops) != 1 {
		t.Errorf("%d loops, want 1", len(loops))
	}
}

// TestTheTypeOutlinerStartsWordsAtXNought
//
//	tests: typeOutliner.Outline
//	behaviour: the least x of any point of a word of three letters is at or near nought
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.the_type_outliner_starts_words_at_x_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheTypeOutlinerStartsWordsAtXNought(t *testing.T) {
	loops, err := typeOutliner{}.Outline("III", "go", gaugePrintTestHeight)
	if err != nil {
		t.Fatalf("Outline: %v", err)
	}
	got := gaugePrintTestExtentOf(loops)
	if math.Abs(got.lowX) > gaugePrintTestLeft {
		t.Errorf("the least x is %v, want nought", got.lowX)
	}
}

// TestTheTypeOutlinerRunsAWordRightFromItsStart
//
//	tests: typeOutliner.Outline
//	behaviour: three letters run further right than one, from the same start, and are not centred
//	anti-test of: TestTheTypeOutlinerStartsWordsAtXNought
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.the_type_outliner_runs_a_word_right_from_its_start
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheTypeOutlinerRunsAWordRightFromItsStart(t *testing.T) {
	one, err := typeOutliner{}.Outline("I", "go", gaugePrintTestHeight)
	if err != nil {
		t.Fatalf("Outline: %v", err)
	}
	three, err := typeOutliner{}.Outline("III", "go", gaugePrintTestHeight)
	if err != nil {
		t.Fatalf("Outline: %v", err)
	}
	short, long := gaugePrintTestExtentOf(one), gaugePrintTestExtentOf(three)
	// Three letters in a row reach more than twice as far as one does:
	// the first is at the start and two more follow it.
	if long.highX <= 2*short.highX {
		t.Errorf("III reaches %v, I reaches %v: want more than twice",
			long.highX, short.highX)
	}
	// A word centred on nought would have its least x well below it.
	if long.lowX < -gaugePrintTestLeft {
		t.Errorf("III starts at %v, left of nought", long.lowX)
	}
}

// TestTheTypeOutlinerRefusesAFontItDoesNotKnow
//
//	tests: typeOutliner.Outline
//	behaviour: a font name that is no face typography knows is an error
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.the_type_outliner_refuses_a_font_it_does_not_know
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheTypeOutlinerRefusesAFontItDoesNotKnow(t *testing.T) {
	_, err := typeOutliner{}.Outline("I", "no-such-face",
		gaugePrintTestHeight)
	if err == nil {
		t.Error("an unknown font was accepted")
	}
}

// TestTheTypeOutlinerAcceptsAFontItKnows
//
//	tests: typeOutliner.Outline
//	behaviour: a font name typography knows, go-bold, is not an error
//	anti-test of: TestTheTypeOutlinerRefusesAFontItDoesNotKnow
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.the_type_outliner_accepts_a_font_it_knows
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheTypeOutlinerAcceptsAFontItKnows(t *testing.T) {
	_, err := typeOutliner{}.Outline("I", "go-bold", gaugePrintTestHeight)
	if err != nil {
		t.Errorf("a known font was refused: %v", err)
	}
}

// TestTheTypeOutlinerSetsAnEmptyFontInTheDefaultFace
//
//	tests: typeOutliner.Outline
//	behaviour: an empty font gives exactly the loops of the face named go
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.the_type_outliner_sets_an_empty_font_in_the_default_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheTypeOutlinerSetsAnEmptyFontInTheDefaultFace(t *testing.T) {
	plain, err := typeOutliner{}.Outline("I", "", gaugePrintTestHeight)
	if err != nil {
		t.Fatalf("empty font: %v", err)
	}
	named, err := typeOutliner{}.Outline("I", gaugeFace,
		gaugePrintTestHeight)
	if err != nil {
		t.Fatalf("named font: %v", err)
	}
	if !reflect.DeepEqual(plain, named) {
		t.Errorf("an empty font gave %v, and go gave %v", plain, named)
	}
}

// TestTheTypeOutlinerSetsAnotherFaceDifferentlyFromTheDefault
//
//	tests: typeOutliner.Outline
//	behaviour: the bold face gives different loops from an empty font, so a font is read at all
//	anti-test of: TestTheTypeOutlinerSetsAnEmptyFontInTheDefaultFace
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.the_type_outliner_sets_another_face_differently_from_the_default
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheTypeOutlinerSetsAnotherFaceDifferentlyFromTheDefault(
	t *testing.T) {
	plain, err := typeOutliner{}.Outline("I", "", gaugePrintTestHeight)
	if err != nil {
		t.Fatalf("empty font: %v", err)
	}
	bold, err := typeOutliner{}.Outline("I", "go-bold", gaugePrintTestHeight)
	if err != nil {
		t.Fatalf("bold font: %v", err)
	}
	if reflect.DeepEqual(plain, bold) {
		t.Error("the bold face gave the same loops as the empty font")
	}
}

// TestTheTypeOutlinerRefusesALetterTheFaceHasNoGlyphFor
//
//	tests: typeOutliner.Outline
//	behaviour: a word with a letter the face has no glyph for is an error
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.the_type_outliner_refuses_a_letter_the_face_has_no_glyph_for
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheTypeOutlinerRefusesALetterTheFaceHasNoGlyphFor(t *testing.T) {
	// Go's own faces carry no Han characters.
	_, err := typeOutliner{}.Outline("漢", "go", gaugePrintTestHeight)
	if err == nil {
		t.Error("a letter the face lacks was accepted")
	}
}

// TestTheTypeOutlinerAcceptsALetterTheFaceHasAGlyphFor
//
//	tests: typeOutliner.Outline
//	behaviour: a word of letters the face has glyphs for is not an error
//	anti-test of: TestTheTypeOutlinerRefusesALetterTheFaceHasNoGlyphFor
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.the_type_outliner_accepts_a_letter_the_face_has_a_glyph_for
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheTypeOutlinerAcceptsALetterTheFaceHasAGlyphFor(t *testing.T) {
	_, err := typeOutliner{}.Outline("A", "go", gaugePrintTestHeight)
	if err != nil {
		t.Errorf("a letter the face has was refused: %v", err)
	}
}

// The tracer asks a moving texture to be a texture.Timed, and a
// printed flap is one.
var _ texture.Timed = printedFlap{}

// gaugePrintTestLevel is the level the lamps of the lighting tests
// shine at. Picked by the cockpit work, 2026-12-15: two, so that a
// colour times it is neither the colour nor one, and the arithmetic
// is easy by hand.
const gaugePrintTestLevel = 2.0

// gaugePrintTestLamp is a lamp of the level above that shines each
// ink in its own colour.
func gaugePrintTestLamp() gaugeLamp {
	return gaugeLamp{level: gaugePrintTestLevel}
}

// gaugePrintTestRoleLamp is a lamp of the level above that shines
// every ink in blue, the colour of the needle role, as a lighting
// that names a role does.
func gaugePrintTestRoleLamp() gaugeLamp {
	return gaugeLamp{level: gaugePrintTestLevel,
		role: gaugePrintTestBlue, named: true}
}

// gaugePrintTestShone is what the lamp makes of a print, or the end of
// the test when it makes nothing.
func gaugePrintTestShone(t *testing.T, lamp gaugeLamp,
	print texture.Texture) texture.Texture {
	t.Helper()
	shone := lamp.shone(print)
	if shone == nil {
		t.Fatalf("a lamp made no shine of %T", print)
	}
	return shone
}

// gaugePrintTestTwoInks is a flat print of a ground and two inks: a
// square four millimetres across about the origin in the first ink, and
// another about (10, 0) in the second.
func gaugePrintTestTwoInks() printedFlat {
	return printedFlat{ground: gaugePrintTestGround,
		inks: []printedInk{
			{marks: []artwork.Mark{gaugePrintTestSquare(0, 0, 2)},
				colour: gaugePrintTestInk},
			{marks: []artwork.Mark{gaugePrintTestSquare(10, 0, 2)},
				colour: gaugePrintTestOtherInk}}}
}

// gaugePrintTestShineOf is a print as the lamp shines it, sampled at
// the point asked.
func gaugePrintTestShineOf(t *testing.T, lamp gaugeLamp,
	print texture.Texture, at maths.Vec) maths.Light {
	t.Helper()
	return gaugePrintTestShone(t, lamp, print).At(at)
}

// TestAShoneFlatPrintIsEachInksColourTimesTheLevelWhereItsMarksCover
//
//	tests: gaugeLamp.shone
//	behaviour: a flat print shines each ink in its own colour times the level, and is not changed
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_shone_flat_print_is_each_inks_colour_times_the_level_where_its_marks_cover
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAShoneFlatPrintIsEachInksColourTimesTheLevelWhereItsMarksCover(
	t *testing.T) {
	// Level 2. The first ink (0.9, 0.9, 0.9) over its square is
	// (1.8, 1.8, 1.8). The second (0.5, 0.2, 0.7) over (10, 0) is
	// (1.0, 0.4, 1.4).
	print := gaugePrintTestTwoInks()
	lamp := gaugePrintTestLamp()
	gaugePrintTestShows(t, "first ink", gaugePrintTestShineOf(t, lamp,
		print, gaugePrintTestMM(0, 0, 0)), maths.RGB(1.8, 1.8, 1.8))
	gaugePrintTestShows(t, "second ink", gaugePrintTestShineOf(t, lamp,
		print, gaugePrintTestMM(10, 0, 0)), maths.RGB(1.0, 0.4, 1.4))
	// The print itself still paints its own ink: shining it took
	// nothing from it.
	gaugePrintTestShows(t, "the print itself", print.At(
		gaugePrintTestMM(0, 0, 0)), gaugePrintTestInk)
}

// TestAShoneFlatPrintIsBlackWhereNoInkCovers
//
//	tests: gaugeLamp.shone
//	behaviour: a flat print shines black on its bare ground, between and beside its marks
//	anti-test of: TestAShoneFlatPrintIsEachInksColourTimesTheLevelWhereItsMarksCover
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_shone_flat_print_is_black_where_no_ink_covers
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAShoneFlatPrintIsBlackWhereNoInkCovers(t *testing.T) {
	// (5, 0) is between the two squares, whose edges are at 2 and 8,
	// and (0, 6) is above the first, whose top is at 2.
	for _, at := range []maths.Vec{gaugePrintTestMM(5, 0, 0),
		gaugePrintTestMM(0, 6, 0)} {
		gaugePrintTestShows(t, "bare ground", gaugePrintTestShineOf(t,
			gaugePrintTestLamp(), gaugePrintTestTwoInks(), at),
			maths.Light{})
	}
}

// TestAShoneFlatPrintWithARoleIsThatColourTimesTheLevelOnEveryInk
//
//	tests: gaugeLamp.shone
//	behaviour: a flat print shines every ink in the lamp's role colour times the level
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_shone_flat_print_with_a_role_is_that_colour_times_the_level_on_every_ink
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAShoneFlatPrintWithARoleIsThatColourTimesTheLevelOnEveryInk(
	t *testing.T) {
	// Blue is (0, 0, 1), and at level 2 it is (0, 0, 2) on both inks.
	for _, at := range []maths.Vec{gaugePrintTestMM(0, 0, 0),
		gaugePrintTestMM(10, 0, 0)} {
		gaugePrintTestShows(t, "ink", gaugePrintTestShineOf(t,
			gaugePrintTestRoleLamp(), gaugePrintTestTwoInks(), at),
			maths.RGB(0, 0, 2))
	}
}

// TestAShoneFlatPrintWithNoRoleDoesNotTakeAnyRolesColour
//
//	tests: gaugeLamp.shone
//	behaviour: a flat print shone by a lamp with no role keeps the second ink's own colour
//	anti-test of: TestAShoneFlatPrintWithARoleIsThatColourTimesTheLevelOnEveryInk
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_shone_flat_print_with_no_role_does_not_take_any_roles_colour
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAShoneFlatPrintWithNoRoleDoesNotTakeAnyRolesColour(t *testing.T) {
	// The second ink (0.5, 0.2, 0.7) at level 2 is (1.0, 0.4, 1.4), not
	// the (0, 0, 2) of the role.
	got := gaugePrintTestShineOf(t, gaugePrintTestLamp(),
		gaugePrintTestTwoInks(), gaugePrintTestMM(10, 0, 0))
	if got == maths.RGB(0, 0, 2) {
		t.Errorf("a lamp with no role shone the role's colour %v", got)
	}
	gaugePrintTestShows(t, "second ink", got, maths.RGB(1.0, 0.4, 1.4))
}

// TestAShoneDrumIsTheInkTimesTheLevelOnACharacter
//
//	tests: gaugeLamp.shone
//	behaviour: a drum shines its ink times the level on a character, and is not changed
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_shone_drum_is_the_ink_times_the_level_on_a_character
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAShoneDrumIsTheInkTimesTheLevelOnACharacter(t *testing.T) {
	// The place tried is the one the drum's own test works out inside
	// face 0's block: (0.9, 0.9, 0.9) at level 2 is (1.8, 1.8, 1.8).
	at := gaugePrintTestDrumPoint(gaugePrintTestAbove, 2)
	gaugePrintTestShows(t, "on a character", gaugePrintTestShineOf(t,
		gaugePrintTestLamp(), gaugePrintTestDrum(), at),
		maths.RGB(1.8, 1.8, 1.8))
	gaugePrintTestShows(t, "the drum itself",
		gaugePrintTestDrum().At(at), gaugePrintTestInk)
}

// TestAShoneDrumIsBlackOffACharacter
//
//	tests: gaugeLamp.shone
//	behaviour: a drum shines black where its character has no ink
//	anti-test of: TestAShoneDrumIsTheInkTimesTheLevelOnACharacter
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_shone_drum_is_black_off_a_character
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAShoneDrumIsBlackOffACharacter(t *testing.T) {
	// The mirror place below the cell's middle is below face 0's block.
	gaugePrintTestShows(t, "off a character", gaugePrintTestShineOf(t,
		gaugePrintTestLamp(), gaugePrintTestDrum(),
		gaugePrintTestDrumPoint(-gaugePrintTestAbove, 2)),
		maths.Light{})
}

// TestAShoneDrumWithARoleIsThatColourTimesTheLevel
//
//	tests: gaugeLamp.shone
//	behaviour: a drum shines the lamp's role colour times the level on a character
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_shone_drum_with_a_role_is_that_colour_times_the_level
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAShoneDrumWithARoleIsThatColourTimesTheLevel(t *testing.T) {
	// Blue (0, 0, 1) at level 2.
	gaugePrintTestShows(t, "on a character", gaugePrintTestShineOf(t,
		gaugePrintTestRoleLamp(), gaugePrintTestDrum(),
		gaugePrintTestDrumPoint(gaugePrintTestAbove, 2)),
		maths.RGB(0, 0, 2))
}

// TestAShoneDrumWithARoleIsStillBlackOffACharacter
//
//	tests: gaugeLamp.shone
//	behaviour: a drum shone by a role lamp is black where its character has no ink
//	anti-test of: TestAShoneDrumWithARoleIsThatColourTimesTheLevel
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_shone_drum_with_a_role_is_still_black_off_a_character
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAShoneDrumWithARoleIsStillBlackOffACharacter(t *testing.T) {
	gaugePrintTestShows(t, "off a character", gaugePrintTestShineOf(t,
		gaugePrintTestRoleLamp(), gaugePrintTestDrum(),
		gaugePrintTestDrumPoint(-gaugePrintTestAbove, 2)),
		maths.Light{})
}

// TestAShoneBallIsTheInkTimesTheLevelOnItsLine
//
//	tests: gaugeLamp.shone
//	behaviour: a ball shines its ink times the level on the line, and is not changed
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_shone_ball_is_the_ink_times_the_level_on_its_line
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAShoneBallIsTheInkTimesTheLevelOnItsLine(t *testing.T) {
	// Elevation nought is on the line: (0.9, 0.9, 0.9) at level 2 is
	// (1.8, 1.8, 1.8).
	at := gaugePrintTestBallPoint(0, 0, gaugePrintTestFront)
	gaugePrintTestShows(t, "on the line", gaugePrintTestShineOf(t,
		gaugePrintTestLamp(), gaugePrintTestBall(), at),
		maths.RGB(1.8, 1.8, 1.8))
	gaugePrintTestShows(t, "the ball itself",
		gaugePrintTestBall().At(at), gaugePrintTestInk)
}

// TestAShoneBallIsBlackInItsSkyAndItsGround
//
//	tests: gaugeLamp.shone
//	behaviour: a ball shines black fifteen degrees above and below its line
//	anti-test of: TestAShoneBallIsTheInkTimesTheLevelOnItsLine
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_shone_ball_is_black_in_its_sky_and_its_ground
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAShoneBallIsBlackInItsSkyAndItsGround(t *testing.T) {
	// Fifteen degrees either way is between bars, in sky above and
	// ground below.
	for _, elevation := range []float64{15, -15} {
		gaugePrintTestShows(t, "off the line", gaugePrintTestShineOf(t,
			gaugePrintTestLamp(), gaugePrintTestBall(),
			gaugePrintTestBallPoint(elevation, 0, gaugePrintTestFront)),
			maths.Light{})
	}
}

// TestAShoneBallWithARoleIsThatColourTimesTheLevelOnItsLine
//
//	tests: gaugeLamp.shone
//	behaviour: a ball shines the lamp's role colour times the level on its line
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_shone_ball_with_a_role_is_that_colour_times_the_level_on_its_line
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAShoneBallWithARoleIsThatColourTimesTheLevelOnItsLine(
	t *testing.T) {
	gaugePrintTestShows(t, "on the line", gaugePrintTestShineOf(t,
		gaugePrintTestRoleLamp(), gaugePrintTestBall(),
		gaugePrintTestBallPoint(0, 0, gaugePrintTestFront)),
		maths.RGB(0, 0, 2))
}

// TestAShoneBallWithARoleIsStillBlackInItsSky
//
//	tests: gaugeLamp.shone
//	behaviour: a ball shone by a role lamp is black fifteen degrees above its line
//	anti-test of: TestAShoneBallWithARoleIsThatColourTimesTheLevelOnItsLine
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_shone_ball_with_a_role_is_still_black_in_its_sky
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAShoneBallWithARoleIsStillBlackInItsSky(t *testing.T) {
	gaugePrintTestShows(t, "in the sky", gaugePrintTestShineOf(t,
		gaugePrintTestRoleLamp(), gaugePrintTestBall(),
		gaugePrintTestBallPoint(15, 0, gaugePrintTestFront)),
		maths.Light{})
}

// gaugePrintTestShineOfFlap is the lamp's shine of the hand-made flap
// solid at a time, sampled at the point.
func gaugePrintTestShineOfFlap(t *testing.T, lamp gaugeLamp, which int,
	at maths.Vec) maths.Light {
	t.Helper()
	shone := gaugePrintTestShone(t, lamp, gaugePrintTestFlap(
		gaugePrintTestFlapFalling(), which))
	timed, isTimed := shone.(texture.Timed)
	if !isTimed {
		t.Fatalf("the shine of a flap is %T, which does not move", shone)
	}
	return timed.Tick(gaugePrintTestFalling).At(at)
}

// TestAShoneFlapIsTheInkTimesTheLevelOnItsCharacterAtThatTime
//
//	tests: gaugeLamp.shone
//	behaviour: a flap mid-fall shines its ink times the level on the face it shows then
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_shone_flap_is_the_ink_times_the_level_on_its_character_at_that_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAShoneFlapIsTheInkTimesTheLevelOnItsCharacterAtThatTime(
	t *testing.T) {
	// As the flap's own test works it out: at 1.2 s the upper half has
	// the next face, whose upper disc is at the point (12, 2). The ink
	// (0.9, 0.9, 0.9) at level 2 is (1.8, 1.8, 1.8).
	gaugePrintTestShows(t, "upper half", gaugePrintTestShineOfFlap(t,
		gaugePrintTestLamp(), printUpper,
		gaugePrintTestMM(12, 2, gaugePrintTestPlate)),
		maths.RGB(1.8, 1.8, 1.8))
}

// TestAShoneFlapIsBlackWhereTheFaceItShowsHasNoInk
//
//	tests: gaugeLamp.shone
//	behaviour: a flap mid-fall shines black where only the earlier face had ink
//	anti-test of: TestAShoneFlapIsTheInkTimesTheLevelOnItsCharacterAtThatTime
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_shone_flap_is_black_where_the_face_it_shows_has_no_ink
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAShoneFlapIsBlackWhereTheFaceItShowsHasNoInk(t *testing.T) {
	// The point (-12, 2) is face 0's upper disc, which the upper half
	// no longer shows.
	gaugePrintTestShows(t, "upper half", gaugePrintTestShineOfFlap(t,
		gaugePrintTestLamp(), printUpper,
		gaugePrintTestMM(-12, 2, gaugePrintTestPlate)), maths.Light{})
}

// TestAShoneFlapWithARoleIsThatColourTimesTheLevel
//
//	tests: gaugeLamp.shone
//	behaviour: a flap shines the lamp's role colour times the level on its character
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_shone_flap_with_a_role_is_that_colour_times_the_level
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAShoneFlapWithARoleIsThatColourTimesTheLevel(t *testing.T) {
	// The lower half has the earlier face, whose lower disc is at the
	// point (-4, -2). Blue at level 2.
	gaugePrintTestShows(t, "lower half", gaugePrintTestShineOfFlap(t,
		gaugePrintTestRoleLamp(), printLower,
		gaugePrintTestMM(-4, -2, -gaugePrintTestPlate)),
		maths.RGB(0, 0, 2))
}

// TestAShoneFlapWithARoleIsStillBlackWhereTheFaceItShowsHasNoInk
//
//	tests: gaugeLamp.shone
//	behaviour: a flap shone by a role lamp is black where the next face's lower disc is
//	anti-test of: TestAShoneFlapWithARoleIsThatColourTimesTheLevel
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_shone_flap_with_a_role_is_still_black_where_the_face_it_shows_has_no_ink
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAShoneFlapWithARoleIsStillBlackWhereTheFaceItShowsHasNoInk(
	t *testing.T) {
	// Face 1's lower disc is at (4, -2), not shown by the lower half.
	gaugePrintTestShows(t, "lower half", gaugePrintTestShineOfFlap(t,
		gaugePrintTestRoleLamp(), printLower,
		gaugePrintTestMM(4, -2, -gaugePrintTestPlate)), maths.Light{})
}

// TestALampMakesNoShineOfATextureThatIsNotAPrint
//
//	tests: gaugeLamp.shone
//	behaviour: a lamp shines nothing of no texture and nothing of a texture that is not a print
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_lamp_makes_no_shine_of_a_texture_that_is_not_a_print
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALampMakesNoShineOfATextureThatIsNotAPrint(t *testing.T) {
	lamp := gaugePrintTestLamp()
	other := texture.Checker(1, gaugePrintTestInk, gaugePrintTestGround)
	if got := lamp.shone(nil); got != nil {
		t.Errorf("shone of no texture = %v, want none", got)
	}
	if got := lamp.shone(other); got != nil {
		t.Errorf("shone of a checker = %v, want none", got)
	}
}

// TestALampMakesAShineOfAPrint
//
//	tests: gaugeLamp.shone
//	behaviour: a lamp shines a print of each of the four kinds
//	anti-test of: TestALampMakesNoShineOfATextureThatIsNotAPrint
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_lamp_makes_a_shine_of_a_print
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALampMakesAShineOfAPrint(t *testing.T) {
	lamp := gaugePrintTestLamp()
	for _, print := range []texture.Texture{gaugePrintTestTwoInks(),
		gaugePrintTestDrum(), gaugePrintTestBall(),
		gaugePrintTestFlap(gaugePrintTestFlapResting(), printUpper)} {
		if lamp.shone(print) == nil {
			t.Errorf("a lamp made no shine of %T", print)
		}
	}
}

// TestALampsColourIsTheLevelTimesTheInkOrTheRole
//
//	tests: gaugeLamp.of
//	behaviour: a lamp with no role scales the colour given, and one with a role scales its own
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_lamps_colour_is_the_level_times_the_ink_or_the_role
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALampsColourIsTheLevelTimesTheInkOrTheRole(t *testing.T) {
	// (0.5, 0.2, 0.7) at level 2 is (1.0, 0.4, 1.4); a lamp with a
	// role of blue gives (0, 0, 2) whatever colour it is given.
	gaugePrintTestShows(t, "no role", gaugePrintTestLamp().of(
		gaugePrintTestOtherInk), maths.RGB(1.0, 0.4, 1.4))
	gaugePrintTestShows(t, "role", gaugePrintTestRoleLamp().of(
		gaugePrintTestOtherInk), maths.RGB(0, 0, 2))
}

// TestALampOfNoLevelGivesNoLight
//
//	tests: gaugeLamp.of
//	behaviour: a lamp of level nought gives black of any colour, with a role or without
//	anti-test of: TestALampsColourIsTheLevelTimesTheInkOrTheRole
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_lamp_of_no_level_gives_no_light
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALampOfNoLevelGivesNoLight(t *testing.T) {
	// Any colour times nought is black.
	for _, lamp := range []gaugeLamp{{},
		{role: gaugePrintTestBlue, named: true}} {
		gaugePrintTestShows(t, "no level", lamp.of(gaugePrintTestOtherInk),
			maths.Light{})
	}
}

// The chart prints are written against the specification in gauge.go's
// gaugeLayout comment and cluster.Chart's alone, before any body exists.
// A chart's plate is 10 mm wide and 16 tall about its own middle, so a
// place of the plate is x across and y up from that middle in
// millimetres, and the strip's place there is x across from the strip's
// middle and, along it, the run of the strip plus 8 plus the plate's y,
// the plate's bottom being 8 below its middle. The signal is the ramp
// from nought to ten over ten seconds, and a Per of 2 turns each unit
// into 2 mm of strip.

var _ texture.Timed = printedChart{}

// The times the chart prints are asked at, picked by the cockpit work,
// 2026-12-15.
const (
	// gaugeChartStart is the start of the ramp: the signal is nought and
	// the strip has run nothing.
	gaugeChartStart = time.Duration(0)
	// gaugeChartRunFive is when the ramp is at 2.5, which at 2 mm a unit
	// is 5 mm of strip: a quarter of ten seconds.
	gaugeChartRunFive = 2500 * time.Millisecond
	// gaugeChartRunTwenty is when the ramp is at ten, which is 20 mm of
	// strip: the whole ten seconds.
	gaugeChartRunTwenty = 10 * time.Second
)

// The lights of the roles the chart prints are in, in linear light, from
// the test scheme: face "#ff0000", ink "#ffffff", needle "#00ff00" and
// bezel "#0000ff". Worked by hand: a screen colour of 255 or 0 is one or
// nought.
var (
	gaugeChartFace   = maths.RGB(1, 0, 0)
	gaugeChartInk    = maths.RGB(1, 1, 1)
	gaugeChartNeedle = maths.RGB(0, 1, 0)
	gaugeChartBezel  = maths.RGB(0, 0, 1)
)

// gaugeChartGlowThree is the Glow the shine tests give: three. Picked
// by the cockpit work, 2026-12-15, apart from one, so that a shine that
// was not multiplied would show.
const gaugeChartGlowThree = 3.0

// gaugeChartPlace is a place of the chart's plate, in millimetres from
// its middle, x across and y up.
type gaugeChartPlace struct{ x, y float64 }

// gaugeChartAcross is a line one millimetre wide across the strip, from
// x of -4 to 4 on its 10 mm width, at a place along it.
func gaugeChartAcross(along float64) cluster.ChartLine {
	return cluster.ChartLine{From: artwork.Point{X: -4, Y: along},
		To: artwork.Point{X: 4, Y: along}, Stroke: 1}
}

// gaugeChartLooks is the light a texture, ticked to a time, gives at a
// place of the chart's plate, or a failed test when it does not move.
func gaugeChartLooks(t *testing.T, print texture.Texture, at time.Duration,
	place gaugeChartPlace) maths.Light {
	t.Helper()
	timed, ok := print.(texture.Timed)
	if !ok {
		t.Fatalf("the print is a %T, which is not Timed", print)
	}
	return timed.Tick(at).At(gaugePrintTestMM(place.x, place.y,
		gaugePrintTestPlate))
}

// gaugeChartAll fails the test unless the texture gives the light wanted
// at every place, at the time given.
func gaugeChartAll(t *testing.T, what string, print texture.Texture,
	at time.Duration, want maths.Light, places ...gaugeChartPlace) {
	t.Helper()
	for _, place := range places {
		if got := gaugeChartLooks(t, print, at, place); !gaugeTestLike(got,
			want) {
			t.Errorf("%s at %v: (%v, %v) mm gives %v, want %v", what, at,
				place.x, place.y, got, want)
		}
	}
}

// gaugeChartWith is the material a chart is given when the base chart is
// edited and its signal is the one given.
func gaugeChartWith(t *testing.T, edit func(*cluster.Chart),
	distance gpsignal.Signal) *thing.Material {
	t.Helper()
	return gaugeTestChartWorn(t, gaugeTestWithChart(edit), distance)
}

// gaugeChartLineTen rules one line across the strip, 10 mm along it.
func gaugeChartLineTen(chart *cluster.Chart) {
	chart.Lines = []cluster.ChartLine{gaugeChartAcross(10)}
}

// TestAChartLineTenUpTheStripIsSeenTenAboveThePlatesBottomAtASignalOfNought
//
//	tests: printedChart.At, printedChart.Tick
//	behaviour: with the strip run nothing a line ruled at 10 is ink 10 above the plate's bottom
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_chart_line_ten_up_the_strip_is_seen_ten_above_the_plates_bottom_at_a_signal_of_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartLineTenUpTheStripIsSeenTenAboveThePlatesBottomAtASignalOfNought(
	t *testing.T) {
	// Worked by hand: at nought the strip has run 0, so the strip's y is
	// the plate's y plus 8. The line at 10 is at the plate's y 2, 10 above
	// the bottom at -8, and with a stroke of 1 it covers 9.5 to 10.5, plate
	// y 1.5 to 2.5. The ink is the chart's, the ink role, white.
	worn := gaugeChartWith(t, gaugeChartLineTen, gaugeTestChartOver)
	gaugeChartAll(t, "the line", worn.Texture, gaugeChartStart,
		gaugeChartInk, gaugeChartPlace{0, 2}, gaugeChartPlace{3, 2},
		gaugeChartPlace{0, 2.4}, gaugeChartPlace{0, 1.6})
	if got := worn.Texture.At(gaugePrintTestMM(0, 2,
		gaugePrintTestPlate)); !gaugeTestLike(got, gaugeChartInk) {
		t.Errorf("At gives %v at (0, 2) mm, want the print at time nought, "+
			"%v", got, gaugeChartInk)
	}
}

// TestThatChartLineIsNotSeenFiveOrFifteenAboveTheBottomAtASignalOfNought
//
//	tests: printedChart.At, printedChart.Tick
//	behaviour: with the strip run nothing the same line is ground 5 above the bottom, 15 above, and just beside
//	anti-test of: TestAChartLineTenUpTheStripIsSeenTenAboveThePlatesBottomAtASignalOfNought
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.that_chart_line_is_not_seen_five_or_fifteen_above_the_bottom_at_a_signal_of_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestThatChartLineIsNotSeenFiveOrFifteenAboveTheBottomAtASignalOfNought(
	t *testing.T) {
	// Worked by hand: 5 above the bottom is the plate's y -3, strip 5; 15
	// above is the plate's 7, strip 15; 2.6 and 1.4 are strip 10.6 and
	// 9.4, a tenth outside the line's 9.5 to 10.5. All ground, the face
	// role, red.
	worn := gaugeChartWith(t, gaugeChartLineTen, gaugeTestChartOver)
	gaugeChartAll(t, "beside the line", worn.Texture, gaugeChartStart,
		gaugeChartFace, gaugeChartPlace{0, -3}, gaugeChartPlace{0, 7},
		gaugeChartPlace{0, 2.6}, gaugeChartPlace{0, 1.4})
}

// TestAfterTheChartStripHasRunFiveTheLineIsSeenFiveAboveTheBottom
//
//	tests: printedChart.Tick
//	behaviour: after the signal has run 5 mm of strip the line at 10 is ink 5 above the plate's bottom
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.after_the_chart_strip_has_run_five_the_line_is_seen_five_above_the_bottom
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAfterTheChartStripHasRunFiveTheLineIsSeenFiveAboveTheBottom(
	t *testing.T) {
	// Worked by hand: at 2.5 s the ramp is at 2.5, and 2.5 times 2 is 5 mm
	// run. The strip's y is the plate's y plus 8 plus 5, so the line at 10
	// is at the plate's y -3, 5 above the bottom, covering -3.5 to -2.5.
	worn := gaugeChartWith(t, gaugeChartLineTen, gaugeTestChartOver)
	gaugeChartAll(t, "the line", worn.Texture, gaugeChartRunFive,
		gaugeChartInk, gaugeChartPlace{0, -3}, gaugeChartPlace{3, -3},
		gaugeChartPlace{0, -2.6}, gaugeChartPlace{0, -3.4})
}

// TestAfterTheChartStripHasRunFiveTheLineIsNoLongerTenAboveTheBottom
//
//	tests: printedChart.Tick
//	behaviour: after 5 mm of run the places the line was at, 10 above, and just beside its new place, are ground
//	anti-test of: TestAfterTheChartStripHasRunFiveTheLineIsSeenFiveAboveTheBottom
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.after_the_chart_strip_has_run_five_the_line_is_no_longer_ten_above_the_bottom
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAfterTheChartStripHasRunFiveTheLineIsNoLongerTenAboveTheBottom(
	t *testing.T) {
	// Worked by hand: the line is now at the plate's y -3. The plate's y 2
	// is strip 15, and -3.6 and -2.4 are strip 9.4 and 10.6. All ground.
	worn := gaugeChartWith(t, gaugeChartLineTen, gaugeTestChartOver)
	gaugeChartAll(t, "beside the line", worn.Texture, gaugeChartRunFive,
		gaugeChartFace, gaugeChartPlace{0, 2}, gaugeChartPlace{3, 2},
		gaugeChartPlace{0, -3.6}, gaugeChartPlace{0, -2.4})
}

// gaugeChartSweep is every place of the window along the strip's middle
// and a place off it, from the bottom to the top, every half millimetre.
func gaugeChartSweep() []gaugeChartPlace {
	var places []gaugeChartPlace
	for y := -8.0; y <= 8; y += 0.5 {
		places = append(places, gaugeChartPlace{0, y},
			gaugeChartPlace{3, y})
	}
	return places
}

// gaugeChartLineThirty rules one line across the strip, 30 mm along it:
// beyond the 16 mm the window shows with the strip run nothing.
func gaugeChartLineThirty(chart *cluster.Chart) {
	chart.Lines = []cluster.ChartLine{gaugeChartAcross(30)}
}

// TestAChartLineBeyondTheWindowIsNotSeenAnywhereOnThePlate
//
//	tests: printedChart.Tick
//	behaviour: with the strip run nothing a line at 30 is nowhere on a plate showing 0 to 16
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_chart_line_beyond_the_window_is_not_seen_anywhere_on_the_plate
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartLineBeyondTheWindowIsNotSeenAnywhereOnThePlate(t *testing.T) {
	// Worked by hand: the window shows the strip from 0 to 16, and the line
	// is at 29.5 to 30.5. Every place of the plate, from y -8 to 8, is
	// ground.
	worn := gaugeChartWith(t, gaugeChartLineThirty, gaugeTestChartOver)
	gaugeChartAll(t, "the plate", worn.Texture, gaugeChartStart,
		gaugeChartFace, gaugeChartSweep()...)
}

// TestTheChartLineBeyondTheWindowIsSeenOnceTheStripHasRunUpToIt
//
//	tests: printedChart.Tick
//	behaviour: with 20 mm of run the line at 30 is ink 10 above the bottom, and ground just beside it
//	anti-test of: TestAChartLineBeyondTheWindowIsNotSeenAnywhereOnThePlate
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.the_chart_line_beyond_the_window_is_seen_once_the_strip_has_run_up_to_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheChartLineBeyondTheWindowIsSeenOnceTheStripHasRunUpToIt(t *testing.T) {
	// Worked by hand: at 10 s the ramp is at ten, 20 mm run. The window
	// shows 20 to 36, the strip's y is the plate's plus 28, and the line
	// at 30 is at the plate's y 2. The plate's 2.6 and 1.4 are 30.6 and
	// 29.4, outside it.
	worn := gaugeChartWith(t, gaugeChartLineThirty, gaugeTestChartOver)
	gaugeChartAll(t, "the line", worn.Texture, gaugeChartRunTwenty,
		gaugeChartInk, gaugeChartPlace{0, 2}, gaugeChartPlace{3, 2})
	gaugeChartAll(t, "beside the line", worn.Texture, gaugeChartRunTwenty,
		gaugeChartFace, gaugeChartPlace{0, 2.6}, gaugeChartPlace{0, 1.4})
}

// gaugeChartGridded is a chart with a grid every 4 mm, a full stroke of 1
// and the needle role for its ink, so that the grid is green.
func gaugeChartGridded(grid float64) func(*cluster.Chart) {
	return func(chart *cluster.Chart) {
		chart.Grid, chart.GridStroke = grid, 1
		chart.Ink = "needle"
	}
}

// TestAChartGridRulesALineAcrossAndAlongEveryFewMillimetresHalfAStroke
//
//	tests: printedChart.Tick
//	behaviour: a grid of 4 and a stroke of 1 rules green lines at every 4 mm, 0.5 wide, over the strip's width
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_chart_grid_rules_a_line_across_and_along_every_few_millimetres_half_a_stroke
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartGridRulesALineAcrossAndAlongEveryFewMillimetresHalfAStroke(
	t *testing.T) {
	// Worked by hand: with the strip run nothing the strip's y is the
	// plate's plus 8. Lines across are at 0, 4, 8, 12 and 16, the plate's
	// y -8, -4, 0, 4 and 8; lines along are at x of -4, 0 and 4, those
	// past the half width of 5 being off the strip. The grid's stroke is
	// half the 1, 0.5, so a line covers 0.25 either side: 4.2 is on the
	// line at 4, a plate's y of -3.8, and 4.3 is off it, -3.7. In the
	// same way x of -3.8 and 0.2 are on lines along, and -3.7 and 0.3 not.
	worn := gaugeChartWith(t, gaugeChartGridded(4), gaugeTestChartOver)
	gaugeChartAll(t, "the grid", worn.Texture, gaugeChartStart,
		gaugeChartNeedle, gaugeChartPlace{2, -4}, gaugeChartPlace{2, -3.8},
		gaugeChartPlace{2, 0}, gaugeChartPlace{2, 4},
		gaugeChartPlace{4.9, -4}, gaugeChartPlace{-4.9, -4},
		gaugeChartPlace{0, -2}, gaugeChartPlace{4, -2},
		gaugeChartPlace{-4, -2}, gaugeChartPlace{-3.8, -2},
		gaugeChartPlace{0.2, -2})
	gaugeChartAll(t, "between the lines", worn.Texture, gaugeChartStart,
		gaugeChartFace, gaugeChartPlace{2, -3.7}, gaugeChartPlace{2, -2},
		gaugeChartPlace{2, 2}, gaugeChartPlace{-2, -2},
		gaugeChartPlace{-3.7, -2}, gaugeChartPlace{0.3, -2})
}

// TestAChartWithNoGridHasNoGridLines
//
//	tests: printedChart.Tick
//	behaviour: the same chart with a Grid of nought has ground on every place the grid was ruled
//	anti-test of: TestAChartGridRulesALineAcrossAndAlongEveryFewMillimetresHalfAStroke
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_chart_with_no_grid_has_no_grid_lines
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartWithNoGridHasNoGridLines(t *testing.T) {
	// Worked by hand: no grid, so none of the places that were on a line
	// is ink, whatever the GridStroke the chart still holds.
	worn := gaugeChartWith(t, gaugeChartGridded(0), gaugeTestChartOver)
	gaugeChartAll(t, "the plate", worn.Texture, gaugeChartStart,
		gaugeChartFace, gaugeChartPlace{2, -4}, gaugeChartPlace{0, -2},
		gaugeChartPlace{4, -2}, gaugeChartPlace{-4, -2},
		gaugeChartPlace{4.9, -4})
}

// gaugeChartMarked is a chart with one mark, a disc of radius 2 in the
// needle role 12 mm along the strip on its middle.
func gaugeChartMarked(chart *cluster.Chart) {
	chart.Marks = []cluster.ChartMark{{At: artwork.Point{X: 0, Y: 12},
		Radius: 2, Role: "needle"}}
}

// TestAChartMarkIsADiscOfItsRadiusInItsRole
//
//	tests: printedChart.Tick
//	behaviour: a mark of radius 2 at 12 along is green at its middle and everywhere up to 2 from it
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_chart_mark_is_a_disc_of_its_radius_in_its_role
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartMarkIsADiscOfItsRadiusInItsRole(t *testing.T) {
	// Worked by hand: with the strip run nothing the mark is at the
	// plate's (0, 4). Places 1.9 to the side, or 1.9 up or down, are
	// inside its radius of 2.
	worn := gaugeChartWith(t, gaugeChartMarked, gaugeTestChartOver)
	gaugeChartAll(t, "the mark", worn.Texture, gaugeChartStart,
		gaugeChartNeedle, gaugeChartPlace{0, 4}, gaugeChartPlace{1.9, 4},
		gaugeChartPlace{-1.9, 4}, gaugeChartPlace{0, 5.9},
		gaugeChartPlace{0, 2.1})
}

// TestAChartMarkIsNotSeenPastItsRadius
//
//	tests: printedChart.Tick
//	behaviour: a mark of radius 2 is ground at 2.1 to the side, 2.1 up or down and on the square's corner
//	anti-test of: TestAChartMarkIsADiscOfItsRadiusInItsRole
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_chart_mark_is_not_seen_past_its_radius
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartMarkIsNotSeenPastItsRadius(t *testing.T) {
	// Worked by hand: (1.5, 5.5) is 1.5 across and 1.5 up from (0, 4),
	// the root of 4.5, 2.12, past 2, though inside the square of side 4.
	worn := gaugeChartWith(t, gaugeChartMarked, gaugeTestChartOver)
	gaugeChartAll(t, "past the mark", worn.Texture, gaugeChartStart,
		gaugeChartFace, gaugeChartPlace{2.1, 4}, gaugeChartPlace{0, 6.1},
		gaugeChartPlace{0, 1.9}, gaugeChartPlace{1.5, 5.5},
		gaugeChartPlace{-1.5, 2.5})
}

// gaugeChartOnBezel is a chart with the bezel role for its ground and a
// line across the strip at 10.
func gaugeChartOnBezel(chart *cluster.Chart) {
	chart.Ground = "bezel"
	gaugeChartLineTen(chart)
}

// TestTheGroundIsTheChartsGroundRoleWhereNothingIsDrawn
//
//	tests: printedChart.Tick
//	behaviour: a chart whose Ground is the bezel role is blue where nothing is drawn, and ink on its line
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.the_ground_is_the_charts_ground_role_where_nothing_is_drawn
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheGroundIsTheChartsGroundRoleWhereNothingIsDrawn(t *testing.T) {
	// Worked by hand: bezel is "#0000ff", blue. The line is at the
	// plate's y 2; (4.5, -7), (-4.5, 7) and (0, -3) are far from it.
	worn := gaugeChartWith(t, gaugeChartOnBezel, gaugeTestChartOver)
	gaugeChartAll(t, "the ground", worn.Texture, gaugeChartStart,
		gaugeChartBezel, gaugeChartPlace{4.5, -7}, gaugeChartPlace{-4.5, 7},
		gaugeChartPlace{0, -3})
	gaugeChartAll(t, "the line", worn.Texture, gaugeChartStart,
		gaugeChartInk, gaugeChartPlace{0, 2})
}

// TestTheGroundIsTheFaceRoleWhereAChartNamesNone
//
//	tests: printedChart.Tick
//	behaviour: a chart with no Ground is red, the face role, where nothing is drawn
//	anti-test of: TestTheGroundIsTheChartsGroundRoleWhereNothingIsDrawn
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.the_ground_is_the_face_role_where_a_chart_names_none
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheGroundIsTheFaceRoleWhereAChartNamesNone(t *testing.T) {
	worn := gaugeChartWith(t, gaugeChartLineTen, gaugeTestChartOver)
	gaugeChartAll(t, "the ground", worn.Texture, gaugeChartStart,
		gaugeChartFace, gaugeChartPlace{4.5, -7}, gaugeChartPlace{-4.5, 7},
		gaugeChartPlace{0, -3})
}

// gaugeChartWorded is a chart with the word N, 4 tall, set from the
// strip's place (-4, 6) with its start there.
func gaugeChartWorded(chart *cluster.Chart) {
	chart.Words = []cluster.Word{{Text: "N", Tall: 4,
		At: artwork.Point{X: -4, Y: 6}, Anchor: artwork.Start}}
}

// TestAWordIsLetteredFromItsPlaceInTheChartsInk
//
//	tests: printedChart.Tick
//	behaviour: the word N, 4 tall from (-4, 6), is ink over the square the test outliner gives it
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_word_is_lettered_from_its_place_in_the_charts_ink
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWordIsLetteredFromItsPlaceInTheChartsInk(t *testing.T) {
	// Worked by hand: the test outliner gives a square of the height
	// asked, 4, from x nought on the baseline. Set with its start at
	// (-4, 6) it covers x -4 to 0 and the strip's y 6 to 10, which with the
	// strip run nothing is the plate's y -2 to 2. The chart has no Ink, so
	// the ink role, white.
	worn := gaugeChartWith(t, gaugeChartWorded, gaugeTestChartOver)
	gaugeChartAll(t, "the word", worn.Texture, gaugeChartStart,
		gaugeChartInk, gaugeChartPlace{-2, 0}, gaugeChartPlace{-3.9, -1.9},
		gaugeChartPlace{-0.1, 1.9})
}

// TestAChartWordIsNotSeenOutsideItsLetters
//
//	tests: printedChart.Tick
//	behaviour: the word N is ground to its right, left, above and below its square
//	anti-test of: TestAWordIsLetteredFromItsPlaceInTheChartsInk
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_chart_word_is_not_seen_outside_its_letters
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartWordIsNotSeenOutsideItsLetters(t *testing.T) {
	// Worked by hand: the square is x -4 to 0, plate's y -2 to 2. (1, 0)
	// is right of it, (-4.2, 0) left, (-2, 2.2) above and (-2, -2.2) below.
	worn := gaugeChartWith(t, gaugeChartWorded, gaugeTestChartOver)
	gaugeChartAll(t, "beside the word", worn.Texture, gaugeChartStart,
		gaugeChartFace, gaugeChartPlace{1, 0}, gaugeChartPlace{-4.2, 0},
		gaugeChartPlace{-2, 2.2}, gaugeChartPlace{-2, -2.2})
}

// gaugeChartGlowing is the line chart with a glow of three.
func gaugeChartGlowing(chart *cluster.Chart) {
	gaugeChartLineTen(chart)
	chart.Glow = gaugeChartGlowThree
}

// gaugeChartShineOf fails the test unless the material has a shine, and
// gives it.
func gaugeChartShineOf(t *testing.T, worn *thing.Material) texture.Texture {
	t.Helper()
	if worn.Shine == nil {
		t.Fatal("the chart has no shine")
	}
	return worn.Shine
}

// TestAChartWithAGlowShinesItsWholePictureTimesTheGlow
//
//	tests: printedChart.Tick
//	behaviour: with a Glow of 3 the shine is ink times three on the line and the ground times three elsewhere
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_chart_with_a_glow_shines_its_whole_picture_times_the_glow
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartWithAGlowShinesItsWholePictureTimesTheGlow(t *testing.T) {
	// Worked by hand: the line at the plate's y 2 is white, (1, 1, 1), so
	// it shines (3, 3, 3). Elsewhere is the face role, red, (1, 0, 0),
	// which shines (3, 0, 0): the ground shines too.
	worn := gaugeChartWith(t, gaugeChartGlowing, gaugeTestChartOver)
	shine := gaugeChartShineOf(t, worn)
	gaugeChartAll(t, "the line's shine", shine, gaugeChartStart,
		maths.RGB(3, 3, 3), gaugeChartPlace{0, 2})
	gaugeChartAll(t, "the ground's shine", shine, gaugeChartStart,
		maths.RGB(3, 0, 0), gaugeChartPlace{0, -3}, gaugeChartPlace{4, 6})
}

// TestAChartWithNoGlowHasNoShine
//
//	tests: printedChart.Tick
//	behaviour: the same chart with a Glow of nought has no shine at all
//	anti-test of: TestAChartWithAGlowShinesItsWholePictureTimesTheGlow
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_chart_with_no_glow_has_no_shine
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartWithNoGlowHasNoShine(t *testing.T) {
	worn := gaugeChartWith(t, gaugeChartLineTen, gaugeTestChartOver)
	if worn.Shine != nil {
		t.Errorf("a chart with no Glow shines: %v", worn.Shine)
	}
}

// TestTheShineMovesWithTheStripAsThePrintDoes
//
//	tests: printedChart.Tick
//	behaviour: after 5 mm of run the shine of the line is 5 above the bottom, and the old place shines ground
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.the_shine_moves_with_the_strip_as_the_print_does
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheShineMovesWithTheStripAsThePrintDoes(t *testing.T) {
	// Worked by hand: after 5 mm of run the line is at the plate's y -3
	// and shines (3, 3, 3), and the plate's y 2 is ground, red, shining
	// (3, 0, 0).
	worn := gaugeChartWith(t, gaugeChartGlowing, gaugeTestChartOver)
	shine := gaugeChartShineOf(t, worn)
	gaugeChartAll(t, "the line's shine", shine, gaugeChartRunFive,
		maths.RGB(3, 3, 3), gaugeChartPlace{0, -3})
	gaugeChartAll(t, "the old place", shine, gaugeChartRunFive,
		maths.RGB(3, 0, 0), gaugeChartPlace{0, 2})
}

// TestThePrintItselfIsNotMultipliedByTheGlow
//
//	tests: printedChart.Tick
//	behaviour: with a Glow of 3 the print is still ink (1, 1, 1) on the line and ground (1, 0, 0) beside it
//	anti-test of: TestTheShineMovesWithTheStripAsThePrintDoes
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.the_print_itself_is_not_multiplied_by_the_glow
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestThePrintItselfIsNotMultipliedByTheGlow(t *testing.T) {
	// Worked by hand: after 5 mm of run the line is at the plate's y -3.
	worn := gaugeChartWith(t, gaugeChartGlowing, gaugeTestChartOver)
	gaugeChartAll(t, "the line", worn.Texture, gaugeChartRunFive,
		gaugeChartInk, gaugeChartPlace{0, -3})
	gaugeChartAll(t, "the ground", worn.Texture, gaugeChartRunFive,
		gaugeChartFace, gaugeChartPlace{0, 2})
}

// gaugeChartLit is the glowing chart on an instrument whose own Lighting
// has a Level of 5 in the lit role.
func gaugeChartLit(glow float64) cluster.Instrument {
	made := gaugeTestWithChart(func(chart *cluster.Chart) {
		gaugeChartLineTen(chart)
		chart.Glow = glow
	})
	made.Lighting = cluster.Lighting{Level: 5, Role: "lit"}
	return made
}

// TestTheInstrumentsLightingDoesNotChangeAChartsShine
//
//	tests: gaugeWorn
//	behaviour: a Lighting of level 5 in the lit role leaves a chart's shine at its Glow, ink and ground
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.the_instruments_lighting_does_not_change_a_charts_shine
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheInstrumentsLightingDoesNotChangeAChartsShine(t *testing.T) {
	// Worked by hand: the shine is the Glow, 3, times the chart's own
	// colours, white and red, whatever the 5 and the lit role's yellow.
	worn := gaugeTestChartWorn(t, gaugeChartLit(gaugeChartGlowThree),
		gaugeTestChartOver)
	shine := gaugeChartShineOf(t, worn)
	gaugeChartAll(t, "the line's shine", shine, gaugeChartStart,
		maths.RGB(3, 3, 3), gaugeChartPlace{0, 2})
	gaugeChartAll(t, "the ground's shine", shine, gaugeChartStart,
		maths.RGB(3, 0, 0), gaugeChartPlace{0, -3})
}

// TestTheInstrumentsLightingGivesAChartWithNoGlowNoShine
//
//	tests: gaugeWorn
//	behaviour: a Lighting of level 5 gives a chart with no Glow no shine
//	anti-test of: TestTheInstrumentsLightingDoesNotChangeAChartsShine
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.the_instruments_lighting_gives_a_chart_with_no_glow_no_shine
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheInstrumentsLightingGivesAChartWithNoGlowNoShine(t *testing.T) {
	worn := gaugeTestChartWorn(t, gaugeChartLit(0), gaugeTestChartOver)
	if worn.Shine != nil {
		t.Errorf("a chart with no Glow shines in a lit instrument: %v",
			worn.Shine)
	}
}

// gaugeChartViewed is the texture the chart's part of an instrument made
// into a view wears, when the chart's signal is the one given, or a
// failed test.
func gaugeChartViewed(t *testing.T,
	distance gpsignal.Signal) texture.Texture {
	t.Helper()
	made := gaugeTestWithChart(gaugeChartLineTen)
	view, err := gaugeView(made, gaugeTestChartBound(distance),
		gaugeTestOutliner{})
	if err != nil {
		t.Fatalf("gaugeView: %v", err)
	}
	for _, part := range view.parts {
		if part.path == gaugeTestChartName {
			return part.worn.Texture
		}
	}
	t.Fatalf("the view has no part %q", gaugeTestChartName)
	return nil
}

// TestASignalBoundFromOutsideMovesTheChart
//
//	tests: gaugeView
//	behaviour: bound to a signal held at 2.5, the line at 10 is seen 5 above the bottom at time nought
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_signal_bound_from_outside_moves_the_chart
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASignalBoundFromOutsideMovesTheChart(t *testing.T) {
	// Worked by hand: 2.5 times 2 mm a unit is 5 mm of run, so the line at
	// 10 is at the plate's y -3, and the plate's y 2 is ground.
	print := gaugeChartViewed(t, gpsignal.Const(2.5))
	gaugeChartAll(t, "the line", print, gaugeChartStart, gaugeChartInk,
		gaugeChartPlace{0, -3})
	gaugeChartAll(t, "the old place", print, gaugeChartStart,
		gaugeChartFace, gaugeChartPlace{0, 2})
}

// TestASignalBoundToNoughtLeavesTheChartAtItsStart
//
//	tests: gaugeView
//	behaviour: bound to a signal held at nought, the line at 10 is seen 10 above the bottom
//	anti-test of: TestASignalBoundFromOutsideMovesTheChart
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_signal_bound_to_nought_leaves_the_chart_at_its_start
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASignalBoundToNoughtLeavesTheChartAtItsStart(t *testing.T) {
	print := gaugeChartViewed(t, gpsignal.Const(0))
	gaugeChartAll(t, "the line", print, gaugeChartStart, gaugeChartInk,
		gaugeChartPlace{0, 2})
	gaugeChartAll(t, "the new place", print, gaugeChartStart,
		gaugeChartFace, gaugeChartPlace{0, -3})
}

// gaugeChartEnds is a chart with a line at 2 and a line at 58 along its
// strip of 60.
func gaugeChartEnds(chart *cluster.Chart) {
	chart.Lines = []cluster.ChartLine{gaugeChartAcross(2),
		gaugeChartAcross(58)}
}

// TestAChartSignalPastTheEndHoldsTheStripAtItsEnd
//
//	tests: printedChart.Tick
//	behaviour: a signal of 100 runs the strip 44, so the line at 58 is seen 14 above the bottom, and 2 is not
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_chart_signal_past_the_end_holds_the_strip_at_its_end
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartSignalPastTheEndHoldsTheStripAtItsEnd(t *testing.T) {
	// Worked by hand: 100 times 2 is 200, held to 60 less 16, 44 mm. The
	// strip's y is the plate's plus 52: the line at 58 is at the plate's 6,
	// and the plate's -6 is strip 46, which has nothing on it.
	worn := gaugeChartWith(t, gaugeChartEnds, gpsignal.Const(100))
	gaugeChartAll(t, "the far line", worn.Texture, gaugeChartStart,
		gaugeChartInk, gaugeChartPlace{0, 6}, gaugeChartPlace{3, 6})
	gaugeChartAll(t, "the near line's place", worn.Texture,
		gaugeChartStart, gaugeChartFace, gaugeChartPlace{0, -6})
}

// TestAChartSignalBelowNoughtHoldsTheStripAtItsStart
//
//	tests: printedChart.Tick
//	behaviour: a signal of -5 runs the strip nothing, so the line at 2 is seen 6 below the middle, and 58 is not
//	anti-test of: TestAChartSignalPastTheEndHoldsTheStripAtItsEnd
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_chart_signal_below_nought_holds_the_strip_at_its_start
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartSignalBelowNoughtHoldsTheStripAtItsStart(t *testing.T) {
	// Worked by hand: -5 times 2 is -10, held to nought. The strip's y is
	// the plate's plus 8: the line at 2 is at the plate's -6, and the
	// plate's 6 is strip 14, which has nothing on it.
	worn := gaugeChartWith(t, gaugeChartEnds, gpsignal.Const(-5))
	gaugeChartAll(t, "the near line", worn.Texture, gaugeChartStart,
		gaugeChartInk, gaugeChartPlace{0, -6}, gaugeChartPlace{3, -6})
	gaugeChartAll(t, "the far line's place", worn.Texture, gaugeChartStart,
		gaugeChartFace, gaugeChartPlace{0, 6})
}

// gaugeChartApart is the chart's plate laid out, the movers its
// instrument gives, and the solid's print by hand, for the tests that
// ask gaugeWorn about a part with something missing.
func gaugeChartApart(t *testing.T, edit func(*cluster.Chart)) (
	cluster.Instrument, map[string]cluster.Mover, gaugeSolid) {
	t.Helper()
	made := gaugeTestWithChart(edit)
	movers := gaugeTestChartMovers(t, made, gaugeTestChartOver)
	solids, err := gaugeLayout(made, movers, 0)
	if err != nil {
		t.Fatalf("gaugeLayout: %v", err)
	}
	return made, movers, gaugeTestFind(t, solids, gaugeTestChartName)
}

// gaugeChartWornBy is gaugeWorn of the part, the way the tests ask it.
func gaugeChartWornBy(made cluster.Instrument, part gaugeSolid,
	movers map[string]cluster.Mover, by artwork.Outliner) error {
	_, err := gaugeWorn(made, part, movers, by,
		map[string]*thing.Material{})
	return err
}

// TestAChartPlateWhoseChartIsNotThereIsRefused
//
//	tests: gaugeWorn
//	behaviour: a chart plate printed from a name the instrument has no chart of is an ErrCluster naming it
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_chart_plate_whose_chart_is_not_there_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartPlateWhoseChartIsNotThereIsRefused(t *testing.T) {
	made, movers, part := gaugeChartApart(t, func(*cluster.Chart) {})
	part.source = "ghost"
	err := gaugeChartWornBy(made, part, movers, gaugeTestOutliner{})
	if !errors.Is(err, cluster.ErrCluster) ||
		!strings.Contains(err.Error(), `"ghost"`) ||
		!strings.Contains(err.Error(), "chart") {
		t.Errorf("a plate of a chart that is not there gave %v, want an "+
			"ErrCluster naming the chart \"ghost\"", err)
	}
}

// TestAChartPlateWhoseChartIsThereIsWorn
//
//	tests: gaugeWorn
//	behaviour: the same plate printed from the instrument's own chart is worn with no error
//	anti-test of: TestAChartPlateWhoseChartIsNotThereIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_chart_plate_whose_chart_is_there_is_worn
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartPlateWhoseChartIsThereIsWorn(t *testing.T) {
	made, movers, part := gaugeChartApart(t, func(*cluster.Chart) {})
	if err := gaugeChartWornBy(made, part, movers,
		gaugeTestOutliner{}); err != nil {
		t.Errorf("a plate of a chart that is there gave %v", err)
	}
}

// TestAChartWithNoMoverAmongTheMoversIsRefused
//
//	tests: gaugeWorn
//	behaviour: a chart whose name is not among the movers is an ErrCluster naming it
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_chart_with_no_mover_among_the_movers_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartWithNoMoverAmongTheMoversIsRefused(t *testing.T) {
	made, movers, part := gaugeChartApart(t, func(*cluster.Chart) {})
	delete(movers, gaugeTestChartName)
	err := gaugeChartWornBy(made, part, movers, gaugeTestOutliner{})
	if !errors.Is(err, cluster.ErrCluster) ||
		!strings.Contains(err.Error(), `"`+gaugeTestChartName+`"`) {
		t.Errorf("a chart with no mover gave %v, want an ErrCluster naming "+
			"%q", err, gaugeTestChartName)
	}
}

// TestAChartWithItsMoverAmongTheMoversIsWorn
//
//	tests: gaugeWorn
//	behaviour: the same chart with its mover among the movers is worn with no error
//	anti-test of: TestAChartWithNoMoverAmongTheMoversIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_chart_with_its_mover_among_the_movers_is_worn
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartWithItsMoverAmongTheMoversIsWorn(t *testing.T) {
	made, movers, part := gaugeChartApart(t, func(*cluster.Chart) {})
	if err := gaugeChartWornBy(made, part, movers,
		gaugeTestOutliner{}); err != nil {
		t.Errorf("a chart with its mover gave %v", err)
	}
}

// TestAChartWhoseInkTheSchemeLacksIsRefused
//
//	tests: gaugeWorn
//	behaviour: a chart whose ink role is not in the scheme is an ErrCluster, as a missing role always is
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_chart_whose_ink_the_scheme_lacks_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartWhoseInkTheSchemeLacksIsRefused(t *testing.T) {
	// The ink is the role of whatever the chart draws with no role of
	// its own, so the chart draws a line.
	made, movers, part := gaugeChartApart(t, gaugeChartLineTen)
	bad := made.Charts[0]
	bad.Ink = "no-such-role"
	made.Charts = []cluster.Chart{bad}
	err := gaugeChartWornBy(made, part, movers, gaugeTestOutliner{})
	if !errors.Is(err, cluster.ErrCluster) {
		t.Errorf("a chart with an ink the scheme lacks gave %v, want an "+
			"ErrCluster", err)
	}
}

// TestAChartWhoseInkTheSchemeHasIsWorn
//
//	tests: gaugeWorn
//	behaviour: the same chart with the needle role for its ink is worn with no error
//	anti-test of: TestAChartWhoseInkTheSchemeLacksIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_chart_whose_ink_the_scheme_has_is_worn
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartWhoseInkTheSchemeHasIsWorn(t *testing.T) {
	made, movers, part := gaugeChartApart(t, func(chart *cluster.Chart) {
		gaugeChartLineTen(chart)
		chart.Ink = "needle"
	})
	if err := gaugeChartWornBy(made, part, movers,
		gaugeTestOutliner{}); err != nil {
		t.Errorf("a chart with the needle for its ink gave %v", err)
	}
}

// TestAChartWhoseWordCannotBeLetteredIsRefused
//
//	tests: gaugeWorn
//	behaviour: a chart with a word the outliner cannot letter is an ErrCluster
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_chart_whose_word_cannot_be_lettered_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartWhoseWordCannotBeLetteredIsRefused(t *testing.T) {
	made, movers, part := gaugeChartApart(t, gaugeChartWorded)
	err := gaugeChartWornBy(made, part, movers, gaugeTestBroken{})
	if !errors.Is(err, cluster.ErrCluster) {
		t.Errorf("a word that cannot be lettered gave %v, want an "+
			"ErrCluster", err)
	}
}

// TestAChartWhoseWordCanBeLetteredIsWorn
//
//	tests: gaugeWorn
//	behaviour: the same chart lettered by an outliner that works is worn with no error
//	anti-test of: TestAChartWhoseWordCannotBeLetteredIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_print.a_chart_whose_word_can_be_lettered_is_worn
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartWhoseWordCanBeLetteredIsWorn(t *testing.T) {
	made, movers, part := gaugeChartApart(t, gaugeChartWorded)
	if err := gaugeChartWornBy(made, part, movers,
		gaugeTestOutliner{}); err != nil {
		t.Errorf("a word that can be lettered gave %v", err)
	}
}
