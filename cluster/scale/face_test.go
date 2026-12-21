// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package scale_test

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/cluster/scale"
	"github.com/slayer-engine/ninjafilm/display/artwork"
)

// The dial every face test draws on, each number picked by the cluster
// work, 2026-12-14. The lengths differ so that no one can be taken for
// another: a major tick is longer than a minor one, the numerals stand
// inside the ticks, and the bands inside those.
const (
	dialRadius  = 40.0        // picked: a round face of 80 millimetres
	majorLength = 8.0         // picked: a long tick
	minorLength = 4.0         // picked: half the long tick
	strokeWidth = 1.0         // picked: a fine line
	numeralAt   = 28.0        // picked: inside the ticks' inner ends, 32
	numeralTall = 6.0         // picked: a numeral that fits the gap
	bandAt      = 33.0        // picked: a radius no other length uses
	dialFont    = "test-sans" // picked: any name, to see it passed on
	inkRole     = "ink"       // picked: a role no band has
)

// dial is the tachometer's dial, with no numerals asked for.
func dial() scale.Dial {
	return scale.Dial{
		Radius: dialRadius, MajorLength: majorLength,
		MinorLength: minorLength, Stroke: strokeWidth,
		NumeralAt: numeralAt, NumeralTall: numeralTall,
		BandAt: bandAt, Font: dialFont,
	}
}

// numeralDial is the same dial, with numerals asked for.
func numeralDial() scale.Dial {
	return dialWith(func(d *scale.Dial) { d.WithNumerals = true })
}

// dialWith is the dial with one change made to it.
func dialWith(change func(*scale.Dial)) scale.Dial {
	d := dial()
	change(&d)
	return d
}

// ask is one request an outliner was given.
type ask struct {
	words, font string
	height      float64
}

// squareOutliner is an outliner for the tests: whatever words it is
// asked for, it gives one outline, a square as tall as the height asked
// with its corner at the origin, and it records what it was asked, in
// order. Its square makes a numeral's place easy to read from its
// corners.
type squareOutliner struct {
	asked []ask
}

// Outline records the request and gives the square, with no error.
func (o *squareOutliner) Outline(words, font string,
	height float64) ([][]artwork.Point, error) {
	o.asked = append(o.asked, ask{words: words, font: font, height: height})
	return [][]artwork.Point{{
		{X: 0, Y: 0}, {X: height, Y: 0},
		{X: height, Y: height}, {X: 0, Y: height},
	}}, nil
}

// drawn is the printed artwork of a scale, or the test stops.
func drawn(t *testing.T, s scale.Scale, d scale.Dial,
	by artwork.Outliner) []scale.Printed {
	t.Helper()
	got, err := s.Face(d, inkRole, by)
	if err != nil {
		t.Fatalf("Face of %+v on %+v: %v", s, d, err)
	}
	return got
}

// inkOf is the first group of printed artwork, which must be the ink's,
// or the test stops.
func inkOf(t *testing.T, printed []scale.Printed) scale.Printed {
	t.Helper()
	if len(printed) == 0 || printed[0].Role != inkRole {
		t.Fatalf("the first group is not the ink's: %+v", printed)
	}
	return printed[0]
}

// ofKind is the marks of one kind, in order.
func ofKind(marks []artwork.Mark, kind artwork.Kind) []artwork.Mark {
	var found []artwork.Mark
	for _, mark := range marks {
		if mark.Kind == kind {
			found = append(found, mark)
		}
	}
	return found
}

// allOfKind is the marks of one kind in every group, in order.
func allOfKind(printed []scale.Printed, kind artwork.Kind) []artwork.Mark {
	var found []artwork.Mark
	for _, group := range printed {
		found = append(found, ofKind(group.Marks, kind)...)
	}
	return found
}

// pointNear is whether a point is within the length tolerance of the
// one wanted, in both directions.
func pointNear(got, want artwork.Point) bool {
	return near(got.X, want.X, lengthTolerance) &&
		near(got.Y, want.Y, lengthTolerance)
}

// turn is the degrees in a full turn, defined.
const turn = 360.0

// sameAngle is whether two angles are the same direction, to the angle
// tolerance, whole turns apart or not.
func sameAngle(a, b float64) bool {
	apart := math.Mod(a-b, turn)
	if apart < 0 {
		apart += turn
	}
	return apart <= angleTolerance || turn-apart <= angleTolerance
}

// lineEnds are the two ends worked by hand of the tick of a given index,
// counting along the tachometer's nine ticks: the outer end is on the
// dial's radius, 40, and the inner end a major or minor length in, 32
// or 36. A tick at angle a has its end at r (sin a, cos a), as nought is
// straight up and ninety is to the right.
type lineEnds struct {
	index        int
	outer, inner artwork.Point
}

// tickLineEnds are the ends of five of the nine ticks, picked by the
// cluster work, 2026-12-14: both ends of the range, the middle, and one
// minor tick on each side of it. The numbers are worked to ten places
// from sin 45 = 0.7071067812, sin 33.75 = 0.5555702330, cos 33.75 =
// 0.8314696123, sin 11.25 = 0.1950903220 and cos 11.25 = 0.9807852804.
//
//	index 0, value 0, angle -135: sin = -0.7071067812, cos = -0.7071067812
//	  outer 40 * that = (-28.2842712475, -28.2842712475)
//	  inner 32 * that = (-22.6274169980, -22.6274169980)
//	index 1, value 1000, angle -101.25: sin = -0.9807852804,
//	  cos = -0.1950903220
//	  outer 40 * that = (-39.2314112161, -7.8036128806)
//	  inner 36 * that = (-35.3082700945, -7.0232515926)
//	index 3, value 3000, angle -33.75: sin = -0.5555702330,
//	  cos = 0.8314696123
//	  outer 40 * that = (-22.2228093208, 33.2587844921)
//	  inner 36 * that = (-20.0005283887, 29.9329060429)
//	index 4, value 4000, angle 0: sin = 0, cos = 1
//	  outer (0, 40), inner (0, 32)
//	index 8, value 8000, angle 135: sin = 0.7071067812, cos = -0.7071067812
//	  outer 40 * that = (28.2842712475, -28.2842712475)
//	  inner 32 * that = (22.6274169980, -22.6274169980)
var tickLineEnds = []lineEnds{
	{index: 0,
		outer: artwork.Point{X: -28.2842712475, Y: -28.2842712475},
		inner: artwork.Point{X: -22.6274169980, Y: -22.6274169980}},
	{index: 1,
		outer: artwork.Point{X: -39.2314112161, Y: -7.8036128806},
		inner: artwork.Point{X: -35.3082700945, Y: -7.0232515926}},
	{index: 3,
		outer: artwork.Point{X: -22.2228093208, Y: 33.2587844921},
		inner: artwork.Point{X: -20.0005283887, Y: 29.9329060429}},
	{index: 4,
		outer: artwork.Point{X: 0, Y: 40},
		inner: artwork.Point{X: 0, Y: 32}},
	{index: 8,
		outer: artwork.Point{X: 28.2842712475, Y: -28.2842712475},
		inner: artwork.Point{X: 22.6274169980, Y: -22.6274169980}},
}

// tickCount is how many ticks the tachometer has with a major step of
// 2000 and a minor of two, as worked for Ticks.
const tickCount = 9

// TestEachTickIsALineFromTheDialRadiusInward
//
//	tests: Scale.Face
//	behaviour: each tick is a two-point line from the dial radius inward by its major or minor length
//	added: 2026-12-14
//
//	ft:id=cluster.scale.face.each_tick_is_a_line_from_the_dial_radius_inward
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEachTickIsALineFromTheDialRadiusInward(t *testing.T) {
	printed := drawn(t, tachometer(), dial(), nil)
	lines := ofKind(inkOf(t, printed).Marks, artwork.Line)
	if len(lines) != tickCount {
		t.Fatalf("%d lines, want %d", len(lines), tickCount)
	}
	for i, line := range lines {
		if len(line.Points) != 2 || line.Width != strokeWidth ||
			line.Radius != 0 || line.StartDeg != 0 || line.SweepDeg != 0 ||
			line.Centre != (artwork.Point{}) {
			t.Errorf("line %d is %+v, want two points of width %v",
				i, line, strokeWidth)
			continue
		}
		// The ticks alternate major and minor from a major at the first.
		inner := dialRadius - majorLength
		if i%2 == 1 {
			inner = dialRadius - minorLength
		}
		outerAt := math.Hypot(line.Points[0].X, line.Points[0].Y)
		innerAt := math.Hypot(line.Points[1].X, line.Points[1].Y)
		if !near(outerAt, dialRadius, lengthTolerance) ||
			!near(innerAt, inner, lengthTolerance) {
			t.Errorf("line %d runs from radius %v to %v, want %v to %v",
				i, outerAt, innerAt, dialRadius, inner)
		}
	}
	for _, want := range tickLineEnds {
		got := lines[want.index].Points
		if !pointNear(got[0], want.outer) || !pointNear(got[1], want.inner) {
			t.Errorf("line %d runs %+v, want %+v to %+v",
				want.index, got, want.outer, want.inner)
		}
	}
}

// TestAScaleWithNoMajorDrawsNoTickLines
//
//	tests: Scale.Face
//	behaviour: a scale with no ticks draws no line marks, in any group
//	anti-test of: TestEachTickIsALineFromTheDialRadiusInward
//	added: 2026-12-14
//
//	ft:id=cluster.scale.face.a_scale_with_no_major_draws_no_tick_lines
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAScaleWithNoMajorDrawsNoTickLines(t *testing.T) {
	bare := changed(tachometer(), func(s *scale.Scale) { s.Major = 0 })
	printed := drawn(t, bare, dial(), nil)
	if lines := allOfKind(printed, artwork.Line); len(lines) != 0 {
		t.Errorf("%d lines drawn for a scale with no ticks: %+v",
			len(lines), lines)
	}
}

// arcWant is the start and the sweep worked for a band's arc.
type arcWant struct {
	role         string
	width        float64
	start, sweep float64
}

// bandArcs are the tachometer's three arcs. Each band's start is the
// angle its From falls at, -135 + 0.03375 v, and its sweep the angle of
// To less that of From:
//
//	green  [1000, 6000): from -101.25 to 67.5, sweep 168.75, width 3
//	yellow [6000, 7000): from 67.5 to 101.25, sweep 33.75, width 2
//	red    [7000, 7800): from 101.25 to 128.25, sweep 27, width 1
//
// where 7800 falls at -135 + 263.25 = 128.25.
var bandArcs = []arcWant{
	{role: greenRole, width: greenWidth, start: -101.25, sweep: 168.75},
	{role: yellowRole, width: yellowWidth, start: 67.5, sweep: 33.75},
	{role: redRole, width: redWidth, start: 101.25, sweep: 27},
}

// TestEachBandIsAnArcOnTheBandRadiusAsWideAsTheBand
//
//	tests: Scale.Face
//	behaviour: each band is an arc about the origin on BandAt, as wide as the band, From to To
//	added: 2026-12-14
//
//	ft:id=cluster.scale.face.each_band_is_an_arc_on_the_band_radius_as_wide_as_the_band
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEachBandIsAnArcOnTheBandRadiusAsWideAsTheBand(t *testing.T) {
	printed := drawn(t, tachometer(), dial(), nil)
	arcs := allOfKind(printed, artwork.Arc)
	if len(arcs) != len(bandArcs) {
		t.Fatalf("%d arcs, want %d", len(arcs), len(bandArcs))
	}
	for i, want := range bandArcs {
		arc := arcs[i]
		if arc.Centre != (artwork.Point{}) || arc.Radius != bandAt ||
			arc.Width != want.width || len(arc.Points) != 0 {
			t.Errorf("arc %d is %+v, want centre nought, radius %v, "+
				"width %v", i, arc, bandAt, want.width)
		}
		if !sameAngle(arc.StartDeg, want.start) ||
			!near(arc.SweepDeg, want.sweep, angleTolerance) {
			t.Errorf("arc %d starts at %v and sweeps %v, want %v and %v",
				i, arc.StartDeg, arc.SweepDeg, want.start, want.sweep)
		}
	}
}

// arcEnds are where each arc ends: its start and its sweep. Worked by
// hand: green ends at 67.5, where the yellow starts; yellow at 101.25,
// where the red starts; and red at 128.25, short of 135, which is where
// Most falls.
var arcEnds = []float64{67.5, 101.25, 128.25}

// mostAt is where the tachometer's Most falls, from -135 and 270.
const mostAt = 135.0

// TestABandsArcEndsAtItsToAndNotAtTheEndOfTheScale
//
//	tests: Scale.Face
//	behaviour: each arc ends at its band's To, where the next begins, and the last stops short of Most
//	anti-test of: TestEachBandIsAnArcOnTheBandRadiusAsWideAsTheBand
//	added: 2026-12-14
//
//	ft:id=cluster.scale.face.a_bands_arc_ends_at_its_to_and_not_at_the_end_of_the_scale
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABandsArcEndsAtItsToAndNotAtTheEndOfTheScale(t *testing.T) {
	printed := drawn(t, tachometer(), dial(), nil)
	arcs := allOfKind(printed, artwork.Arc)
	if len(arcs) != len(arcEnds) {
		t.Fatalf("%d arcs, want %d", len(arcs), len(arcEnds))
	}
	for i, want := range arcEnds {
		end := arcs[i].StartDeg + arcs[i].SweepDeg
		if !sameAngle(end, want) {
			t.Errorf("arc %d ends at %v, want %v", i, end, want)
		}
		if i+1 < len(arcs) && !sameAngle(end, arcs[i+1].StartDeg) {
			t.Errorf("arc %d ends at %v, where arc %d starts at %v",
				i, end, i+1, arcs[i+1].StartDeg)
		}
	}
	last := arcs[len(arcs)-1]
	if sameAngle(last.StartDeg+last.SweepDeg, mostAt) {
		t.Errorf("the last arc runs on to Most, at %v", mostAt)
	}
}

// numeralWords are the numerals the tachometer's majors are lettered
// with, from Ticks: 0, 2000, 4000, 6000 and 8000, by "%.0f".
var numeralWords = []string{"0", "2000", "4000", "6000", "8000"}

// numeralPlaces are where each numeral's place is, at the numeral
// radius, 28, along the angle of its tick: -135, -67.5, 0, 67.5, 135.
// Worked by hand from r (sin a, cos a), with sin 45 = 0.7071067812,
// sin 67.5 = 0.9238795325 and cos 67.5 = 0.3826834324:
//
//	-135:  28 * (-0.7071067812, -0.7071067812)
//	       = (-19.7989898732, -19.7989898732)
//	-67.5: 28 * (-0.9238795325, 0.3826834324)
//	       = (-25.8686269103, 10.7151361062)
//	0:     28 * (0, 1) = (0, 28)
//	67.5:  28 * (0.9238795325, 0.3826834324)
//	       = (25.8686269103, 10.7151361062)
//	135:   28 * (0.7071067812, -0.7071067812)
//	       = (19.7989898732, -19.7989898732)
//
// A numeral is centred on its place, each way.
var numeralPlaces = []artwork.Point{
	{X: -19.7989898732, Y: -19.7989898732},
	{X: -25.8686269103, Y: 10.7151361062},
	{X: 0, Y: 28},
	{X: 25.8686269103, Y: 10.7151361062},
	{X: 19.7989898732, Y: -19.7989898732},
}

// boxOf is the low and high corners of the box that holds the points.
func boxOf(points []artwork.Point) (low, high artwork.Point) {
	low = artwork.Point{X: math.Inf(1), Y: math.Inf(1)}
	high = artwork.Point{X: math.Inf(-1), Y: math.Inf(-1)}
	for _, p := range points {
		low = artwork.Point{X: math.Min(low.X, p.X), Y: math.Min(low.Y, p.Y)}
		high = artwork.Point{
			X: math.Max(high.X, p.X), Y: math.Max(high.Y, p.Y),
		}
	}
	return low, high
}

// TestNumeralsAreLetteredCentredAtTheirPlaceOnTheNumeralRadius
//
//	tests: Scale.Face
//	behaviour: each major's numeral is outlined at the dial's font and height and centred at its place
//	added: 2026-12-14
//
//	ft:id=cluster.scale.face.numerals_are_lettered_centred_at_their_place_on_the_numeral_radius
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNumeralsAreLetteredCentredAtTheirPlaceOnTheNumeralRadius(
	t *testing.T) {
	by := &squareOutliner{}
	printed := drawn(t, tachometer(), numeralDial(), by)
	if len(by.asked) != len(numeralWords) {
		t.Fatalf("the outliner was asked %d times, want %d: %+v",
			len(by.asked), len(numeralWords), by.asked)
	}
	for i, want := range numeralWords {
		got := by.asked[i]
		if got.words != want || got.font != dialFont ||
			got.height != numeralTall {
			t.Errorf("ask %d was %+v, want %q in %q, %v tall",
				i, got, want, dialFont, numeralTall)
		}
	}
	numerals := ofKind(inkOf(t, printed).Marks, artwork.Outline)
	if len(numerals) != len(numeralPlaces) {
		t.Fatalf("%d numerals, want %d", len(numerals), len(numeralPlaces))
	}
	for i, want := range numeralPlaces {
		// The outliner gave one loop, so each numeral has one loop.
		if len(numerals[i].Loops) != 1 || len(numerals[i].Points) != 0 ||
			numerals[i].Width != 0 {
			t.Errorf("numeral %d is %+v, want one loop and no stroke",
				i, numerals[i])
			continue
		}
		low, high := boxOf(numerals[i].Loops[0])
		centre := artwork.Point{
			X: (low.X + high.X) / 2, Y: (low.Y + high.Y) / 2,
		}
		if !pointNear(centre, want) {
			t.Errorf("numeral %d is centred at %+v, want %+v", i, centre, want)
		}
		if !near(high.X-low.X, numeralTall, lengthTolerance) ||
			!near(high.Y-low.Y, numeralTall, lengthTolerance) {
			t.Errorf("numeral %d is %+v, want an upright square "+
				"%v across", i, numerals[i], numeralTall)
		}
	}
}

// TestNoNumeralsAreLetteredUnlessTheDialAsksForThem
//
//	tests: Scale.Face
//	behaviour: with numerals not asked for, the outliner is never asked and no outline is drawn
//	anti-test of: TestNumeralsAreLetteredCentredAtTheirPlaceOnTheNumeralRadius
//	added: 2026-12-14
//
//	ft:id=cluster.scale.face.no_numerals_are_lettered_unless_the_dial_asks_for_them
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNoNumeralsAreLetteredUnlessTheDialAsksForThem(t *testing.T) {
	by := &squareOutliner{}
	for name, outliner := range map[string]artwork.Outliner{
		"an outliner": by, "no outliner": nil,
	} {
		printed := drawn(t, tachometer(), dial(), outliner)
		numerals := allOfKind(printed, artwork.Outline)
		if len(numerals) != 0 {
			t.Errorf("%s: %d numerals drawn that were not asked for",
				name, len(numerals))
		}
	}
	if len(by.asked) != 0 {
		t.Errorf("the outliner was asked %+v with no numerals wanted",
			by.asked)
	}
}

// groupRoles are the roles of the printed groups of the tachometer, in
// order: the ink first, then its three bands in the order they are
// given.
var groupRoles = []string{inkRole, greenRole, yellowRole, redRole}

// TestPrintedArtworkComesBackInkFirstThenTheBandsInOrder
//
//	tests: Scale.Face
//	behaviour: the groups are the ink's, with ticks and numerals, then one for each band in its order
//	added: 2026-12-14
//
//	ft:id=cluster.scale.face.printed_artwork_comes_back_ink_first_then_the_bands_in_order
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestPrintedArtworkComesBackInkFirstThenTheBandsInOrder(t *testing.T) {
	printed := drawn(t, tachometer(), numeralDial(), &squareOutliner{})
	if len(printed) != len(groupRoles) {
		t.Fatalf("%d groups, want %d: %+v",
			len(printed), len(groupRoles), printed)
	}
	for i, want := range groupRoles {
		if printed[i].Role != want {
			t.Errorf("group %d is %q, want %q", i, printed[i].Role, want)
		}
	}
	ink := printed[0].Marks
	if got := len(ofKind(ink, artwork.Line)); got != tickCount {
		t.Errorf("the ink has %d ticks, want %d", got, tickCount)
	}
	if got := len(ofKind(ink, artwork.Outline)); got != len(numeralWords) {
		t.Errorf("the ink has %d numerals, want %d", got, len(numeralWords))
	}
}

// TestNoGroupHoldsMarksOfAnotherRole
//
//	tests: Scale.Face
//	behaviour: the ink holds no arc and each band's group holds its one arc and nothing else
//	anti-test of: TestPrintedArtworkComesBackInkFirstThenTheBandsInOrder
//	added: 2026-12-14
//
//	ft:id=cluster.scale.face.no_group_holds_marks_of_another_role
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNoGroupHoldsMarksOfAnotherRole(t *testing.T) {
	printed := drawn(t, tachometer(), numeralDial(), &squareOutliner{})
	if len(printed) != len(groupRoles) {
		t.Fatalf("%d groups, want %d", len(printed), len(groupRoles))
	}
	if arcs := ofKind(printed[0].Marks, artwork.Arc); len(arcs) != 0 {
		t.Errorf("the ink holds %d arcs", len(arcs))
	}
	for _, group := range printed[1:] {
		if len(group.Marks) != 1 || group.Marks[0].Kind != artwork.Arc {
			t.Errorf("the %s group is %+v, want one arc", group.Role,
				group.Marks)
		}
	}
}

// faceCase is a scale, a dial and an outliner to draw them with.
type faceCase struct {
	reading scale.Scale
	dial    scale.Dial
	by      artwork.Outliner
}

// facePair is a case that is refused and the nearest that is not.
type facePair struct {
	name      string
	good, bad faceCase
}

// dialPair is a pair that differs in one length of the dial, drawn
// with the tachometer and, when numerals is set, with numerals.
func dialPair(name string, set func(*scale.Dial, float64),
	good, bad float64, numerals bool) facePair {
	build := func(value float64) faceCase {
		d := dialWith(func(d *scale.Dial) {
			d.WithNumerals = numerals
			set(d, value)
		})
		return faceCase{reading: tachometer(), dial: d,
			by: &squareOutliner{}}
	}
	return facePair{name: name, good: build(good), bad: build(bad)}
}

// The spans of the stops pairs, picked by the cluster work, 2026-12-14:
// the stops fall half either side of straight up, so the span is twice
// the half, and the halves are 175 and 185 degrees, giving spans of 350
// and 370 degrees, on each side of the full turn of 360.
const (
	drawableHalf   = 175.0 // picked: a span of 350, less than a turn
	undrawableHalf = 185.0 // picked: a span of 370, more than a turn
)

// stoppedFace is the stopped scale with ticks, its stops spanning twice
// the half given.
func stoppedFace(half float64) scale.Scale {
	return changed(stopped(), func(s *scale.Scale) {
		s.Stops = stopsSpanning(half)
		s.Major = stoppedKnee
		s.Minor = 1
		s.Format = stoppedFormat
	})
}

// travelling is the tachometer with a Travel as given, and so a span of
// that many degrees. Picked by the cluster work, 2026-12-14: callers
// give twice the halves above, 350 and 370 degrees, on each side of a
// turn, as for stops.
func travelling(travel float64) scale.Scale {
	return changed(tachometer(), func(s *scale.Scale) { s.Travel = travel })
}

// plainCase is the tachometer on the usual dial, no numerals.
func plainCase() faceCase {
	return faceCase{reading: tachometer(), dial: dial()}
}

// numberRefusals are the lengths of the dial that Face must find finite,
// each with its setter.
var numberRefusals = []struct {
	name     string
	set      func(*scale.Dial, float64)
	good     float64
	numerals bool
}{
	{"Radius", func(d *scale.Dial, v float64) { d.Radius = v },
		dialRadius, false},
	{"MajorLength", func(d *scale.Dial, v float64) { d.MajorLength = v },
		majorLength, false},
	{"MinorLength", func(d *scale.Dial, v float64) { d.MinorLength = v },
		minorLength, false},
	{"Stroke", func(d *scale.Dial, v float64) { d.Stroke = v },
		strokeWidth, false},
	{"BandAt", func(d *scale.Dial, v float64) { d.BandAt = v },
		bandAt, false},
	{"NumeralAt", func(d *scale.Dial, v float64) { d.NumeralAt = v },
		numeralAt, true},
	{"NumeralTall", func(d *scale.Dial, v float64) { d.NumeralTall = v },
		numeralTall, true},
}

// facePairs returns each case Face refuses and the nearest it accepts.
// The bad numbers are picked by the cluster work, 2026-12-14: a number
// that is not a number for a length that is not finite, and nought and
// the radius's own negative for a radius not above nought.
func facePairs() []facePair {
	setRadius := func(d *scale.Dial, v float64) { d.Radius = v }
	pairs := []facePair{
		{
			name: "a scale that does not validate",
			good: plainCase(),
			bad: faceCase{dial: dial(), reading: changed(tachometer(),
				func(s *scale.Scale) { s.Travel = 0 })},
		},
		{
			name: "a wrapping scale",
			good: plainCase(),
			bad:  faceCase{dial: dial(), reading: wrapper()},
		},
		{
			name: "stops that span more than a turn",
			good: faceCase{dial: dial(), reading: stoppedFace(drawableHalf)},
			bad: faceCase{dial: dial(),
				reading: stoppedFace(undrawableHalf)},
		},
		{
			name: "a travel of more than a turn forward",
			good: faceCase{dial: dial(), reading: travelling(drawableHalf * 2)},
			bad: faceCase{dial: dial(),
				reading: travelling(undrawableHalf * 2)},
		},
		{
			name: "a travel of more than a turn back",
			good: faceCase{dial: dial(),
				reading: travelling(-drawableHalf * 2)},
			bad: faceCase{dial: dial(),
				reading: travelling(-undrawableHalf * 2)},
		},
		dialPair("a radius of nought", setRadius, dialRadius, 0, false),
		dialPair("a radius below nought", setRadius, dialRadius,
			-dialRadius, false),
		{
			name: "numerals asked for with no outliner",
			good: faceCase{reading: tachometer(), dial: numeralDial(),
				by: &squareOutliner{}},
			bad: faceCase{reading: tachometer(), dial: numeralDial()},
		},
	}
	for _, each := range numberRefusals {
		pairs = append(pairs, dialPair("a "+each.name+" not a number",
			each.set, each.good, notANumber, each.numerals))
		pairs = append(pairs, dialPair("a "+each.name+" infinite",
			each.set, each.good, infinity, each.numerals))
	}
	return pairs
}

// TestAScaleAndDialThatCanBeDrawnAreNotRefused
//
//	tests: Scale.Face
//	behaviour: the nearest case to each refusal, one fault set right, is drawn without error
//	added: 2026-12-14
//
//	ft:id=cluster.scale.face.a_scale_and_dial_that_can_be_drawn_are_not_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAScaleAndDialThatCanBeDrawnAreNotRefused(t *testing.T) {
	for _, each := range facePairs() {
		c := each.good
		if _, err := c.reading.Face(c.dial, inkRole, c.by); err != nil {
			t.Errorf("%s: the nearest good case is refused: %v",
				each.name, err)
		}
	}
}

// TestEachRefusalOfFaceIsAnErrScale
//
//	tests: Scale.Face
//	behaviour: an invalid or wrapping scale, undrawable stops, a bad length or no outliner is an ErrScale
//	anti-test of: TestAScaleAndDialThatCanBeDrawnAreNotRefused
//	added: 2026-12-14
//
//	ft:id=cluster.scale.face.each_refusal_of_face_is_an_err_scale
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEachRefusalOfFaceIsAnErrScale(t *testing.T) {
	for _, each := range facePairs() {
		c := each.bad
		_, err := c.reading.Face(c.dial, inkRole, c.by)
		if err == nil {
			t.Errorf("%s: was not refused", each.name)
			continue
		}
		if !errors.Is(err, scale.ErrScale) {
			t.Errorf("%s: the refusal %q is not an ErrScale",
				each.name, err)
		}
	}
}

// errOutliner is the error the failing outliner gives. Picked by the
// cluster work, 2026-12-14: any error will do, so long as it is one the
// test can look for by identity.
var errOutliner = errors.New("the outliner failed")

// failingOutliner is an outliner for the tests that gives errOutliner
// for any words it is asked for.
type failingOutliner struct{}

// Outline gives no outlines and errOutliner.
func (failingOutliner) Outline(words, font string,
	height float64) ([][]artwork.Point, error) {
	return nil, errOutliner
}

// TestAnOutlinersErrorIsReturnedWrappedWithErrScale
//
//	tests: Scale.Face
//	behaviour: an error from the outliner comes back as both an ErrScale and the outliner's own error
//	added: 2026-12-14
//
//	ft:id=cluster.scale.face.an_outliners_error_is_returned_wrapped_with_err_scale
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOutlinersErrorIsReturnedWrappedWithErrScale(t *testing.T) {
	_, err := tachometer().Face(numeralDial(), inkRole, failingOutliner{})
	if !errors.Is(err, scale.ErrScale) || !errors.Is(err, errOutliner) {
		t.Errorf("the error %v is not both an ErrScale and the outliner's",
			err)
	}
}

// TestAnOutlinerThatWorksGivesNoError
//
//	tests: Scale.Face
//	behaviour: the same scale and dial with an outliner that works come back with no error
//	anti-test of: TestAnOutlinersErrorIsReturnedWrappedWithErrScale
//	added: 2026-12-14
//
//	ft:id=cluster.scale.face.an_outliner_that_works_gives_no_error
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOutlinerThatWorksGivesNoError(t *testing.T) {
	_, err := tachometer().Face(numeralDial(), inkRole, &squareOutliner{})
	if err != nil {
		t.Errorf("a working outliner gave the error %v", err)
	}
}
