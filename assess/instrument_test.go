// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/cluster"
	"github.com/slayer-engine/manufactory/cluster/scale"
	"github.com/slayer-engine/manufactory/cluster/signal"
	"github.com/slayer-engine/ninjafilm/display"
	"github.com/slayer-engine/ninjafilm/display/artwork"
	"github.com/slayer-engine/ninjafilm/display/screen"
	"github.com/slayer-engine/ninjafilm/display/segment"
	"github.com/slayer-engine/ninjafilm/display/stock"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// The tolerances the tests compare numbers with. Each was picked by the
// cluster work, 2026-12-15.
const (
	// instrumentTestTolerance is how far a measured number may be from
	// the one worked by hand. Picked: far above the rounding of a few
	// operations on numbers near a hundred, far below any gap between
	// the values the tests tell apart.
	instrumentTestTolerance = 1e-9
	// instrumentTestContrastTolerance is the same for a contrast ratio
	// worked from luminances written to six places. Picked: a thousandth
	// is above that rounding and far below the gap to the limit of 3.
	instrumentTestContrastTolerance = 1e-3
)

// The sizes of the round tachometer every test starts from, in
// millimetres unless it says otherwise. Each was picked by the cluster
// work, 2026-12-15, unless it says it is defined.
const (
	// instrumentTestRadius is the case's radius. Picked: a small gauge.
	instrumentTestRadius = 40.0
	// instrumentTestBezel is the rim's width. Picked: narrow beside the
	// radius.
	instrumentTestBezel = 3.0
	// instrumentTestFaceLimit is how far a mark may reach from the
	// middle. Defined: the radius less the bezel, 40 less 3.
	instrumentTestFaceLimit = 37.0
	// instrumentTestDepth is the case's depth. Picked: any depth above
	// nought.
	instrumentTestDepth = 20.0
	// instrumentTestDialRadius is the radius the ticks stand on.
	// Picked: three millimetres inside the face limit.
	instrumentTestDialRadius = 34.0
	// instrumentTestMajorLength is how long a major tick is. Picked:
	// so the ticks' inner end is at 34 less 5, which is 29.
	instrumentTestMajorLength = 5.0
	// instrumentTestStroke is the tick stroke. Picked: a fine line.
	instrumentTestStroke = 0.6
	// instrumentTestNumeralAt is the radius numerals stand on. Picked:
	// well inside the ticks.
	instrumentTestNumeralAt = 25.0
	// instrumentTestNumeralTall is how tall numerals are. Picked: a
	// share of 4.5 over 34, which is 0.132, well over the 0.08 limit.
	instrumentTestNumeralTall = 4.5
	// instrumentTestBandAt is the radius a band stands on. Picked:
	// between the numerals and the ticks.
	instrumentTestBandAt = 30.0
	// instrumentTestNeedleLength is the needle's length. Picked: 30 is
	// over 26.1, which is 0.9 of 29, and under the dial radius of 34.
	instrumentTestNeedleLength = 30.0
	// instrumentTestTail is the needle's tail. Picked: a sixth of the
	// length or so.
	instrumentTestTail = 5.0
	// instrumentTestNeedleWide is how wide the needle is. Picked: a
	// fine hand.
	instrumentTestNeedleWide = 1.5
	// instrumentTestMost is the top of the dial's scale. Picked: with a
	// major step of one it gives nine ticks, nought to eight.
	instrumentTestMost = 8.0
	// instrumentTestStart and instrumentTestTravel put the scale's ends
	// 135 degrees either side of straight up. Picked: 270 of travel.
	instrumentTestStart  = -135.0
	instrumentTestTravel = 270.0
)

// The names the tests use. Each was picked by the cluster work,
// 2026-12-15: any name without a stroke, unlike the others.
const (
	// instrumentTestName names the tachometer.
	instrumentTestName = "tach"
	// instrumentTestNeedle names the tachometer's needle.
	instrumentTestNeedle = "needle"
	// instrumentTestSignal is the signal the needle reads.
	instrumentTestSignal = "rpm"
	// instrumentTestFace is the part path of the first face. Defined by
	// the specification of InstrumentSubject: the word face, a hyphen
	// and the place, here nought.
	instrumentTestFace = "face-0"
	// instrumentTestLit is the colour role of a panel's lit regions.
	instrumentTestLit = "lit"
)

// The colours of the fixture's scheme, as a screen shows them. Each was
// picked by the cluster work, 2026-12-15.
const (
	// instrumentTestDark is the face: a near black, luminance 0.0103.
	instrumentTestDark = "#1a1a1a"
	// instrumentTestPale is the ink: a near white, luminance 0.871.
	instrumentTestPale = "#f0f0f0"
	// instrumentTestOrange is the needle: luminance 0.3157.
	instrumentTestOrange = "#ff6a00"
	// instrumentTestGrey is a mid grey, luminance 0.215862, used as a
	// face that ink must stand out from. Worked by hand: 128 over 255
	// is 0.501961, and ((0.501961+0.055)/1.055)^2.4 is 0.215862.
	instrumentTestGrey = "#808080"
	// instrumentTestNearGrey is ink a little darker than the grey,
	// luminance 0.184477. Worked by hand: 119 over 255 is 0.466667, and
	// ((0.466667+0.055)/1.055)^2.4 is 0.184477.
	instrumentTestNearGrey = "#777777"
	// instrumentTestCharcoal is ink dark enough on the grey, luminance
	// 0.033105. Worked by hand: 51 over 255 is 0.2, and
	// ((0.2+0.055)/1.055)^2.4 is 0.033105.
	instrumentTestCharcoal = "#333333"
	// instrumentTestBlack is black, luminance nought.
	instrumentTestBlack = "#000000"
)

// The time the suite looks across, and what the ramps do in it. Each was
// picked by the cluster work, 2026-12-15.
const (
	// instrumentTestSpan is the span of time looked at. Picked: ten
	// seconds, so the default eleven looks fall on whole seconds.
	instrumentTestSpan = 10 * time.Second
	// instrumentTestBeforeEnd is a span's end a little under the ramp's
	// start. Picked: 9.9 seconds, under ten by less than one look.
	instrumentTestBeforeEnd = 9900 * time.Millisecond
)

// The hand-worked answers the tests compare against, each with its
// working, picked by the cluster work, 2026-12-15.
const (
	// instrumentTestSmallNumeral is a numeral height too small for the
	// dial. Picked: 2 millimetres.
	instrumentTestSmallNumeral = 2.0
	// instrumentTestSmallShare is its share of the dial. Worked: 2 over
	// 34 is 0.0588235.
	instrumentTestSmallShare = 2.0 / 34.0
	// instrumentTestNumeralLimit is the share's limit. Defined by the
	// specification: the share picked for numerals.
	instrumentTestNumeralLimit = 0.08
	// instrumentTestJustTall is a numeral height just over the limit.
	// Picked: 2.8 over 34 is 0.0824, over 0.08 by a little.
	instrumentTestJustTall = 2.8
	// instrumentTestTightGap is the arc of 0.5 degrees on a dial of 34.
	// Worked: 34 times 0.5 times pi over 180 is 0.2967 millimetres.
	instrumentTestTightGap = 34.0 * 0.5 * math.Pi / 180.0
	// instrumentTestGapLimit is the tick gap's limit in millimetres.
	// Defined by the specification.
	instrumentTestGapLimit = 0.8
	// instrumentTestManyTicks is one tick more than the most allowed.
	// Defined: the scale 0 to 400 by one has 401 ticks.
	instrumentTestManyTicks = 401.0
	// instrumentTestTickLimit is the most ticks a scale may have.
	// Defined by the specification.
	instrumentTestTickLimit = 400.0
	// instrumentTestShortLimit is the needle length below which it is
	// short. Worked: 0.9 of 29 is 26.1.
	instrumentTestShortLimit = 26.1
	// instrumentTestShortNeedle is a needle that is short. Picked: 20.
	instrumentTestShortNeedle = 20.0
	// instrumentTestFairNeedle is a needle that is not short. Picked:
	// 26.5, over 26.1 by a little and not long.
	instrumentTestFairNeedle = 26.5
	// instrumentTestLongNeedle is a needle past the dial. Picked: 36
	// against a radius of 34.
	instrumentTestLongNeedle = 36.0
	// instrumentTestSelfContrast is the contrast of a colour against
	// itself. Defined: the same luminance over the same luminance is 1.
	instrumentTestSelfContrast = 1.0
	// instrumentTestNearContrast is the contrast of 777777 on 808080.
	// Worked: (0.215862+0.05) over (0.184477+0.05) is 1.1338.
	instrumentTestNearContrast = 1.133847
	// instrumentTestContrastLimit is the least contrast. Defined by the
	// specification.
	instrumentTestContrastLimit = 3.0
)

// instrumentTestScale is the dial scale of the tachometer: 0 to 8 by
// one over 270 degrees, nine ticks 33.75 degrees apart.
func instrumentTestScale() scale.Scale {
	return scale.Scale{
		Least: 0, Most: instrumentTestMost,
		Start: instrumentTestStart, Travel: instrumentTestTravel,
		Major: 1, Minor: 1, Format: "%g",
	}
}

// instrumentTestDial is the dial of the tachometer, with numerals.
func instrumentTestDial() scale.Dial {
	return scale.Dial{
		Radius:       instrumentTestDialRadius,
		MajorLength:  instrumentTestMajorLength,
		MinorLength:  3,
		Stroke:       instrumentTestStroke,
		NumeralAt:    instrumentTestNumeralAt,
		NumeralTall:  instrumentTestNumeralTall,
		BandAt:       instrumentTestBandAt,
		Font:         "plain",
		WithNumerals: true,
	}
}

// instrumentTestScheme is a scheme with the three roles the contrast
// tests vary and every other role the fixtures ask for.
func instrumentTestScheme(face, ink, needle string) cluster.Scheme {
	return cluster.Scheme{
		Name: "dark",
		Roles: map[string]string{
			cluster.RoleFace:   face,
			cluster.RoleInk:    ink,
			cluster.RoleNeedle: needle,
			cluster.RoleBezel:  instrumentTestGrey,
			cluster.RoleNormal: "#00aa00",
			cluster.RoleDanger: "#ff0000",
			cluster.RoleSky:    "#3070c0",
			cluster.RoleGround: "#704020",
		},
	}
}

// instrumentTestPlainScheme is the scheme of the tachometer: ink,
// needle and bezel each well apart from the face.
func instrumentTestPlainScheme() cluster.Scheme {
	return instrumentTestScheme(
		instrumentTestDark, instrumentTestPale, instrumentTestOrange)
}

// instrumentTestTach is the round tachometer every test starts from:
// valid, and with no finding of any kind. Each call gives a fresh one.
func instrumentTestTach() cluster.Instrument {
	return cluster.Instrument{
		Name:   instrumentTestName,
		Title:  "Tachometer",
		Scheme: instrumentTestPlainScheme(),
		Case: cluster.Case{
			Radius: instrumentTestRadius,
			Depth:  instrumentTestDepth,
			Bezel:  instrumentTestBezel,
		},
		Faces: []cluster.Face{{
			Scale: instrumentTestScale(),
			Dial:  instrumentTestDial(),
		}},
		Needles: []cluster.Needle{{
			ID:     instrumentTestNeedle,
			Signal: instrumentTestSignal,
			Scale:  instrumentTestScale(),
			Length: instrumentTestNeedleLength,
			Tail:   instrumentTestTail,
			Width:  instrumentTestNeedleWide,
		}},
	}
}

// instrumentTestSetScale gives the tachometer's face and its needle the
// same scale.
func instrumentTestSetScale(made *cluster.Instrument, with scale.Scale) {
	made.Faces[0].Scale = with
	made.Needles[0].Scale = with
}

// instrumentTestBound binds the tachometer's signal to a ramp over the
// span from one value to another.
func instrumentTestBound(from, to float64) cluster.Bound {
	return cluster.Bound{Signals: map[string]signal.Signal{
		instrumentTestSignal: signal.Ramp{
			From: from, To: to, Over: instrumentTestSpan,
		},
	}}
}

// instrumentTestOptions is the options the tachometer is assessed with:
// the whole span looked at, and a ramp from nought to the scale's top.
func instrumentTestOptions() InstrumentOptions {
	return InstrumentOptions{
		To:    instrumentTestSpan,
		Bound: instrumentTestBound(0, instrumentTestMost),
	}
}

// instrumentTestAssess runs the suite made from the options on the
// instrument and gives its report, ending the test on any error.
func instrumentTestAssess(t *testing.T, made cluster.Instrument,
	opts InstrumentOptions) sassess.Report {
	t.Helper()
	suite, err := InstrumentSuite(opts)
	if err != nil {
		t.Fatalf("InstrumentSuite: %v", err)
	}
	subject, err := InstrumentSubject(made)
	if err != nil {
		t.Fatalf("InstrumentSubject: %v", err)
	}
	report, err := suite.Assess(context.Background(), subject)
	if err != nil {
		t.Fatalf("Assess: %v", err)
	}
	return report
}

// instrumentTestCoded is the findings of a report with one code.
func instrumentTestCoded(report sassess.Report, code string) []sassess.Finding {
	var hits []sassess.Finding
	for _, found := range report.Findings() {
		if found.Code == code {
			hits = append(hits, found)
		}
	}
	return hits
}

// instrumentTestOne ends the test unless the report has exactly one
// finding with the code, and says if its severity or part path is not
// the one given or its hint is empty. It gives that finding.
func instrumentTestOne(t *testing.T, report sassess.Report, code string,
	severity sassess.Severity, path string) sassess.Finding {
	t.Helper()
	hits := instrumentTestCoded(report, code)
	if len(hits) != 1 {
		t.Fatalf("want one %q finding, got %d: %+v", code, len(hits), hits)
	}
	found := hits[0]
	if found.Severity != severity {
		t.Errorf("%q severity is %v, want %v", code, found.Severity, severity)
	}
	if found.PartPath != path {
		t.Errorf("%q part path is %q, want %q", code, found.PartPath, path)
	}
	if found.Hint == "" {
		t.Errorf("%q has no hint", code)
	}
	return found
}

// instrumentTestNone says if the report has any finding with the code.
func instrumentTestNone(t *testing.T, report sassess.Report, code string) {
	t.Helper()
	if hits := instrumentTestCoded(report, code); len(hits) != 0 {
		t.Errorf("want no %q finding, got %+v", code, hits)
	}
}

// instrumentTestMeasure says if a measurement is not the one worked by
// hand: a quantity named, the measured number and the limit within the
// tolerance, the direction of the limit, and a measurement that is in
// fact outside its limit.
func instrumentTestMeasure(t *testing.T, got sassess.Measurement,
	measured, limit float64, minimum bool, tolerance float64) {
	t.Helper()
	if got.Quantity == "" {
		t.Errorf("measurement has no quantity: %+v", got)
	}
	if math.Abs(got.Measured-measured) > tolerance {
		t.Errorf("measured %v, want %v", got.Measured, measured)
	}
	if math.Abs(got.Limit-limit) > tolerance {
		t.Errorf("limit %v, want %v", got.Limit, limit)
	}
	if got.Minimum != minimum {
		t.Errorf("minimum is %v, want %v", got.Minimum, minimum)
	}
	if !got.Violated() {
		t.Errorf("measurement is within its limit: %+v", got)
	}
}

// instrumentTestPaths is the part paths of the findings with a code,
// in the report's order.
func instrumentTestPaths(report sassess.Report, code string) []string {
	var paths []string
	for _, found := range instrumentTestCoded(report, code) {
		paths = append(paths, found.PartPath)
	}
	return paths
}

// instrumentTestRect is a filled rectangle of artwork from one corner
// to the other.
func instrumentTestRect(x0, y0, x1, y1 float64) artwork.Mark {
	return artwork.Mark{
		Kind: artwork.Polygon,
		Points: []artwork.Point{
			{X: x0, Y: y0}, {X: x1, Y: y0}, {X: x1, Y: y1}, {X: x0, Y: y1},
		},
	}
}

// instrumentTestRegion is a region of a panel wide millimetres across
// and 5 tall, lit in the lit role.
func instrumentTestRegion(id string, wide float64) segment.Region {
	const tall = 5.0 // picked by the cluster work, 2026-12-15: well over 0.3
	return segment.Region{
		ID:    id,
		Marks: []artwork.Mark{instrumentTestRect(0, 0, wide, tall)},
		Role:  instrumentTestLit,
	}
}

// instrumentTestPanel is a panel of the regions, lit by the controllers.
func instrumentTestPanel(regions []segment.Region,
	control ...segment.Controller) *display.Panel {
	return &display.Panel{
		Display: segment.Segmented{Regions: regions, Control: control},
		Colours: display.Colours{instrumentTestLit: maths.RGB(1, 1, 1)},
	}
}

// instrumentTestLamps lights each named region with its own value.
func instrumentTestLamps(lamps map[string]segment.Value) segment.Lamps {
	of := make(map[string]segment.Lamp, len(lamps))
	for name, value := range lamps {
		of[name] = segment.Lamp{On: value}
	}
	return segment.Lamps{Of: of}
}

// instrumentTestPanelCase is the square case the readout tests sit in:
// 80 wide and 60 tall with a bezel of 3, so a mark may reach 37 along x
// and 27 along y. Each was picked by the cluster work, 2026-12-15.
func instrumentTestPanelCase() cluster.Case {
	return cluster.Case{Width: 80, Height: 60, Depth: 10, Bezel: 3}
}

// instrumentTestReadouts is an instrument of nothing but readouts in the
// square case.
func instrumentTestReadouts(readouts ...cluster.Readout) cluster.Instrument {
	return cluster.Instrument{
		Name:     "panel",
		Scheme:   instrumentTestPlainScheme(),
		Case:     instrumentTestPanelCase(),
		Readouts: readouts,
	}
}

// instrumentTestLitReadout is a readout 4 tall with one region that a
// lamp always lights, centred on x and wide millimetres across.
func instrumentTestLitReadout(id string, x, wide float64) cluster.Readout {
	regions := []segment.Region{instrumentTestRegion("lamp", 2)}
	lamps := instrumentTestLamps(map[string]segment.Value{
		"lamp": signal.Const(1),
	})
	return cluster.Readout{
		ID: id, At: artwork.Point{X: x}, Wide: wide, Tall: 4,
		Panel: instrumentTestPanel(regions, lamps),
	}
}

// instrumentTestTwoRegions is a readout with two regions, a and b, each
// wide enough to see, lit by the controller given.
func instrumentTestTwoRegions(control segment.Controller) cluster.Readout {
	regions := []segment.Region{
		instrumentTestRegion("a", 2), instrumentTestRegion("b", 2),
	}
	return cluster.Readout{
		ID: "pair", Wide: 12, Tall: 4,
		Panel: instrumentTestPanel(regions, control),
	}
}

// instrumentTestDigits is a readout of three cells of seven segments
// written by the format from the value.
func instrumentTestDigits(t *testing.T, format string,
	value segment.Value) cluster.Readout {
	t.Helper()
	const cells = 3 // picked by the cluster work, 2026-12-15: three cells
	var regions []segment.Region
	var names [][]string
	for index := range cells {
		cell, err := stock.Seven(fmt.Sprintf("c%d", index),
			artwork.Point{X: float64(index) * 5}, 4, 8, 1, 0.2)
		if err != nil {
			t.Fatalf("stock.Seven: %v", err)
		}
		var cellNames []string
		for _, region := range cell {
			region.Role = instrumentTestLit
			regions = append(regions, region)
			cellNames = append(cellNames, region.ID)
		}
		names = append(names, cellNames)
	}
	digits := segment.Digits{
		Of: value, Format: format, Cells: names, Font: stock.SevenFont(),
	}
	return cluster.Readout{
		ID: "digits", Wide: 16, Tall: 10,
		Panel: instrumentTestPanel(regions, digits),
	}
}

// instrumentTestEverything is an instrument with one of every kind of
// part and an inset, valid, for the subject tests. Its sizes are picked
// by the cluster work, 2026-12-15, to be unlike each other.
func instrumentTestEverything() cluster.Instrument {
	big := instrumentTestDial()
	small := scale.Dial{
		Radius: 8, MajorLength: 2, MinorLength: 1, Stroke: 0.4,
		NumeralAt: 5, NumeralTall: 1, BandAt: 6, Font: "plain",
	}
	inner := scale.Dial{
		Radius: 9, MajorLength: 2, MinorLength: 1, Stroke: 0.4,
		NumeralAt: 6, NumeralTall: 1, BandAt: 7, Font: "plain",
	}
	return cluster.Instrument{
		Name:   "gauges",
		Title:  "Gauges",
		Scheme: instrumentTestPlainScheme(),
		Case: cluster.Case{
			Radius: 50, Depth: instrumentTestDepth,
			Bezel: instrumentTestBezel,
		},
		Faces: []cluster.Face{
			{Scale: instrumentTestScale(), Dial: big},
			{
				At:    artwork.Point{X: 15, Y: -5},
				Scale: instrumentTestScale(), Dial: small,
			},
		},
		Needles: []cluster.Needle{{
			ID: "hand", Signal: instrumentTestSignal,
			Scale: instrumentTestScale(), Length: 30, Tail: 5, Width: 1.5,
		}},
		Cards: []cluster.Card{{
			ID: "compass", Signal: "heading", Turn: scale.Scale{Per: 360},
			Face: cluster.Face{Scale: instrumentTestScale(), Dial: small},
			At:   artwork.Point{X: -20, Y: 20}, Radius: 10,
		}},
		Tapes: []cluster.Tape{{
			ID: "level", Signal: "fuel",
			Scale: scale.Scale{Least: 0, Most: 100, Travel: 50},
			At:    artwork.Point{X: 25, Y: -20}, Wide: 4, Tall: 12,
		}},
		Counters: []cluster.Counter{{
			ID: "odo", Signal: "distance", Step: 1, Drums: 4, Faces: 10,
			At: artwork.Point{Y: -20}, Wide: 5, Tall: 8, Font: "plain",
		}},
		Boards: []cluster.Board{{
			ID: "flip", Signals: []string{"s0", "s1", "s2"}, Faces: 10,
			At:   artwork.Point{X: 10, Y: 30},
			Wide: 6, Tall: 9, Gap: 2, Font: "plain",
		}},
		Horizons: []cluster.Horizon{{
			ID: "ball", Attitude: "pose",
			At: artwork.Point{X: 20, Y: 20}, Radius: 8,
		}},
		Readouts: []cluster.Readout{func() cluster.Readout {
			made := instrumentTestLitReadout("lamp", 30, 12)
			made.At.Y = -10
			made.Tall = 6
			return made
		}()},
		Insets: []cluster.Inset{{
			At: artwork.Point{X: -25, Y: -25},
			Of: cluster.Instrument{
				Name: "manifold",
				Case: cluster.Case{Radius: 12, Depth: 10},
				Faces: []cluster.Face{
					{Scale: instrumentTestScale(), Dial: inner},
				},
				Needles: []cluster.Needle{{
					ID: "needle", Signal: "map",
					Scale: instrumentTestScale(), Length: 8, Tail: 2, Width: 1,
				}},
			},
		}},
	}
}

// instrumentTestBox is the upright box from one corner to the other in
// metres, flat at nought.
func instrumentTestBox(x0, y0, x1, y1 float64) maths.Box {
	return maths.Box{Min: maths.V(x0, y0, 0), Max: maths.V(x1, y1, 0)}
}

// instrumentTestSameBox is whether two boxes are the same to within the
// tolerance.
func instrumentTestSameBox(got, want maths.Box) bool {
	near := func(a, b float64) bool {
		return math.Abs(a-b) <= instrumentTestTolerance
	}
	return near(got.Min.X, want.Min.X) && near(got.Min.Y, want.Min.Y) &&
		near(got.Min.Z, want.Min.Z) && near(got.Max.X, want.Max.X) &&
		near(got.Max.Y, want.Max.Y) && near(got.Max.Z, want.Max.Z)
}

// instrumentTestSubjectPaths is the part paths of an instrument's
// subject, in the subject's order, ending the test on an error.
func instrumentTestSubjectPaths(t *testing.T,
	made cluster.Instrument) (sassess.Subject, []string) {
	t.Helper()
	subject, err := InstrumentSubject(made)
	if err != nil {
		t.Fatalf("InstrumentSubject: %v", err)
	}
	var paths []string
	for _, part := range subject.Parts() {
		paths = append(paths, part.Path)
	}
	return subject, paths
}

// TestAFlawlessTachometerHasNoFindings
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a round tachometer with no flaw has a report that is OK with no findings at all
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_flawless_tachometer_has_no_findings
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlawlessTachometerHasNoFindings(t *testing.T) {
	report := instrumentTestAssess(t, instrumentTestTach(),
		instrumentTestOptions())
	if got := report.Findings(); len(got) != 0 {
		t.Errorf("want no findings, got %+v", got)
	}
	if !report.OK() {
		t.Error("the report is not OK")
	}
	if report.Family() != "instrument" {
		t.Errorf("family is %q, want %q", report.Family(), "instrument")
	}
}

// TestATachometerWithTinyNumeralsIsNotOK
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: the same tachometer with numerals 2 millimetres tall has a report that is not OK
//	anti-test of: TestAFlawlessTachometerHasNoFindings
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_tachometer_with_tiny_numerals_is_not_ok
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATachometerWithTinyNumeralsIsNotOK(t *testing.T) {
	made := instrumentTestTach()
	made.Faces[0].Dial.NumeralTall = instrumentTestSmallNumeral
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	if report.OK() {
		t.Error("the report is OK, want a warning")
	}
	if len(report.Findings()) == 0 {
		t.Error("want a finding, got none")
	}
}

// TestNumeralsTooSmallForTheirDialAreAWarning
//
//	tests: InstrumentSuite
//	behaviour: numerals 2 mm tall on a 34 mm dial are a warning at share 0.0588 against 0.08
//	added: 2026-12-15
//
//	ft:id=assess.instrument.numerals_too_small_for_their_dial_are_a_warning
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNumeralsTooSmallForTheirDialAreAWarning(t *testing.T) {
	// The face and the needle stand 2 mm right of the middle, so the
	// finding's place is the face's place and not the origin: 2 mm is
	// 0.002 m. The dial still fits: 2 plus 34 is 36, under 37.
	const place = 2.0 // picked by the cluster work, 2026-12-15
	made := instrumentTestTach()
	made.Faces[0].At = artwork.Point{X: place}
	made.Needles[0].Pivot = artwork.Point{X: place}
	made.Faces[0].Dial.NumeralTall = instrumentTestSmallNumeral
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeNumeralSmall,
		sassess.SeverityWarning, instrumentTestFace)
	instrumentTestMeasure(t, found.Measurement, instrumentTestSmallShare,
		instrumentTestNumeralLimit, true, instrumentTestTolerance)
	if math.Abs(found.Region.Focus.X-place/1000) > instrumentTestTolerance ||
		math.Abs(found.Region.Focus.Y) > instrumentTestTolerance {
		t.Errorf("focus is %v, want the face's place, 0.002 m right",
			found.Region.Focus)
	}
}

// TestNumeralsJustOverTheLimitAreNotFlagged
//
//	tests: InstrumentSuite
//	behaviour: numerals 2.8 mm tall on a 34 mm dial, share 0.0824, have no numeral finding
//	anti-test of: TestNumeralsTooSmallForTheirDialAreAWarning
//	added: 2026-12-15
//
//	ft:id=assess.instrument.numerals_just_over_the_limit_are_not_flagged
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNumeralsJustOverTheLimitAreNotFlagged(t *testing.T) {
	made := instrumentTestTach()
	made.Faces[0].Dial.NumeralTall = instrumentTestJustTall
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeNumeralSmall)
}

// TestADialWithoutNumeralsHasNoNumeralFinding
//
//	tests: InstrumentSuite
//	behaviour: tiny numeral height is not a finding on a dial that prints no numerals
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_dial_without_numerals_has_no_numeral_finding
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADialWithoutNumeralsHasNoNumeralFinding(t *testing.T) {
	made := instrumentTestTach()
	made.Faces[0].Dial.NumeralTall = instrumentTestSmallNumeral
	made.Faces[0].Dial.WithNumerals = false
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeNumeralSmall)
}

// TestADialWithTinyNumeralsPrintedIsFlagged
//
//	tests: InstrumentSuite
//	behaviour: the same tiny numeral height on a dial that does print numerals is flagged
//	anti-test of: TestADialWithoutNumeralsHasNoNumeralFinding
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_dial_with_tiny_numerals_printed_is_flagged
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADialWithTinyNumeralsPrintedIsFlagged(t *testing.T) {
	made := instrumentTestTach()
	made.Faces[0].Dial.NumeralTall = instrumentTestSmallNumeral
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	if len(instrumentTestCoded(report, CodeNumeralSmall)) != 1 {
		t.Errorf("want one %q finding", CodeNumeralSmall)
	}
}

// TestTicksHalfADegreeApartAreCrowded
//
//	tests: InstrumentSuite
//	behaviour: ticks 0.5 degrees apart on a 34 mm dial are 0.2967 mm apart against 0.8
//	added: 2026-12-15
//
//	ft:id=assess.instrument.ticks_half_a_degree_apart_are_crowded
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTicksHalfADegreeApartAreCrowded(t *testing.T) {
	// The scale runs 0 to 8 over 8 degrees, so one unit is a degree and
	// a major step of 0.5 puts ticks half a degree apart: 17 ticks.
	made := instrumentTestTach()
	instrumentTestSetScale(&made, scale.Scale{
		Least: 0, Most: instrumentTestMost, Start: -4, Travel: 8,
		Major: 0.5, Minor: 1, Format: "%g",
	})
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeTicksCrowded,
		sassess.SeverityWarning, instrumentTestFace)
	instrumentTestMeasure(t, found.Measurement, instrumentTestTightGap,
		instrumentTestGapLimit, true, instrumentTestTolerance)
}

// TestTicksOneAndAHalfDegreesApartAreNotCrowded
//
//	tests: InstrumentSuite
//	behaviour: ticks 1.5 degrees apart on a 34 mm dial are 0.89 mm apart and not crowded
//	anti-test of: TestTicksHalfADegreeApartAreCrowded
//	added: 2026-12-15
//
//	ft:id=assess.instrument.ticks_one_and_a_half_degrees_apart_are_not_crowded
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTicksOneAndAHalfDegreesApartAreNotCrowded(t *testing.T) {
	// The same scale over 24 degrees: a unit is 3 degrees, so a step of
	// 0.5 is 1.5 degrees, 0.8901 mm, over the least gap of 0.8.
	made := instrumentTestTach()
	instrumentTestSetScale(&made, scale.Scale{
		Least: 0, Most: instrumentTestMost, Start: -12, Travel: 24,
		Major: 0.5, Minor: 1, Format: "%g",
	})
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeTicksCrowded)
}

// TestTheSmallestGapBetweenTicksIsTheOneReported
//
//	tests: InstrumentSuite
//	behaviour: one crowded finding per face measures the smallest of the gaps, not the first
//	added: 2026-12-15
//
//	ft:id=assess.instrument.the_smallest_gap_between_ticks_is_the_one_reported
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSmallestGapBetweenTicksIsTheOneReported(t *testing.T) {
	// An uneven scale with ticks at values 0 to 4 falls at -100, -60,
	// -59.5, -20 and 20 degrees. The gaps are 40, 0.5, 39.5 and 40
	// degrees; the smallest, 0.5, is 0.2967 mm on a radius of 34.
	made := instrumentTestTach()
	instrumentTestSetScale(&made, scale.Scale{
		Least: 0, Most: 4, Major: 1, Minor: 1, Format: "%g",
		Stops: []scale.Stop{
			{Value: 0, At: -100}, {Value: 1, At: -60},
			{Value: 2, At: -59.5}, {Value: 3, At: -20},
			{Value: 4, At: 20},
		},
	})
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeTicksCrowded,
		sassess.SeverityWarning, instrumentTestFace)
	instrumentTestMeasure(t, found.Measurement, instrumentTestTightGap,
		instrumentTestGapLimit, true, instrumentTestTolerance)
}

// TestWhenNoGapIsSmallNoTicksAreCrowded
//
//	tests: InstrumentSuite
//	behaviour: the same uneven scale with its smallest gap 1.5 degrees, 0.89 mm, has no crowding
//	anti-test of: TestTheSmallestGapBetweenTicksIsTheOneReported
//	added: 2026-12-15
//
//	ft:id=assess.instrument.when_no_gap_is_small_no_ticks_are_crowded
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestWhenNoGapIsSmallNoTicksAreCrowded(t *testing.T) {
	// The gaps are 40, 1.5, 38.5 and 40 degrees; 1.5 degrees is 0.8901
	// mm, over the least gap of 0.8.
	made := instrumentTestTach()
	instrumentTestSetScale(&made, scale.Scale{
		Least: 0, Most: 4, Major: 1, Minor: 1, Format: "%g",
		Stops: []scale.Stop{
			{Value: 0, At: -100}, {Value: 1, At: -60},
			{Value: 2, At: -58.5}, {Value: 3, At: -20},
			{Value: 4, At: 20},
		},
	})
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeTicksCrowded)
}

// TestAScaleOfFourHundredAndOneTicksHasTooMany
//
//	tests: InstrumentSuite
//	behaviour: a scale of 401 ticks is an advisory measuring 401 against 400
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_scale_of_four_hundred_and_one_ticks_has_too_many
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAScaleOfFourHundredAndOneTicksHasTooMany(t *testing.T) {
	// The scale 0 to 400 by one has 401 ticks. It runs over 720 degrees,
	// so the gap is 1.8 degrees, 1.07 mm, and is not crowded.
	made := instrumentTestTach()
	instrumentTestSetScale(&made, scale.Scale{
		Least: 0, Most: 400, Start: -360, Travel: 720,
		Major: 1, Minor: 1, Format: "%g",
	})
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeTicksMany,
		sassess.SeverityAdvisory, instrumentTestFace)
	instrumentTestMeasure(t, found.Measurement, instrumentTestManyTicks,
		instrumentTestTickLimit, false, instrumentTestTolerance)
}

// TestAScaleOfFourHundredTicksIsNotTooMany
//
//	tests: InstrumentSuite
//	behaviour: a scale of 400 ticks, the most allowed, has no many-ticks finding
//	anti-test of: TestAScaleOfFourHundredAndOneTicksHasTooMany
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_scale_of_four_hundred_ticks_is_not_too_many
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAScaleOfFourHundredTicksIsNotTooMany(t *testing.T) {
	// The scale 0 to 399 by one has 400 ticks over the same 720 degrees.
	made := instrumentTestTach()
	instrumentTestSetScale(&made, scale.Scale{
		Least: 0, Most: 399, Start: -360, Travel: 720,
		Major: 1, Minor: 1, Format: "%g",
	})
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeTicksMany)
}

// TestATickStrokeOfNoughtIsAWarning
//
//	tests: InstrumentSuite
//	behaviour: a face with ticks and a dial stroke of nought is a warning on that face
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_tick_stroke_of_nought_is_a_warning
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATickStrokeOfNoughtIsAWarning(t *testing.T) {
	made := instrumentTestTach()
	made.Faces[0].Dial.Stroke = 0
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestOne(t, report, CodeStrokeNone,
		sassess.SeverityWarning, instrumentTestFace)
}

// TestATickStrokeOfSixTenthsIsNotAFinding
//
//	tests: InstrumentSuite
//	behaviour: a face with ticks and a dial stroke of 0.6 mm has no stroke finding
//	anti-test of: TestATickStrokeOfNoughtIsAWarning
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_tick_stroke_of_six_tenths_is_not_a_finding
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATickStrokeOfSixTenthsIsNotAFinding(t *testing.T) {
	report := instrumentTestAssess(t, instrumentTestTach(),
		instrumentTestOptions())
	instrumentTestNone(t, report, CodeStrokeNone)
}

// TestABandOfWidthNoughtIsAWarningOnItsOwn
//
//	tests: InstrumentSuite
//	behaviour: of two bands only the one of width nought is a stroke warning, once
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_band_of_width_nought_is_a_warning_on_its_own
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABandOfWidthNoughtIsAWarningOnItsOwn(t *testing.T) {
	made := instrumentTestTach()
	made.Faces[0].Scale.Bands = []scale.Band{
		{From: 0, To: 4, Role: cluster.RoleNormal, Width: 2},
		{From: 4, To: 8, Role: cluster.RoleDanger, Width: 0},
	}
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestOne(t, report, CodeStrokeNone,
		sassess.SeverityWarning, instrumentTestFace)
}

// TestBandsOfWidthAreNotAStrokeFinding
//
//	tests: InstrumentSuite
//	behaviour: the same two bands, each with a width above nought, have no stroke finding
//	anti-test of: TestABandOfWidthNoughtIsAWarningOnItsOwn
//	added: 2026-12-15
//
//	ft:id=assess.instrument.bands_of_width_are_not_a_stroke_finding
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestBandsOfWidthAreNotAStrokeFinding(t *testing.T) {
	made := instrumentTestTach()
	made.Faces[0].Scale.Bands = []scale.Band{
		{From: 0, To: 4, Role: cluster.RoleNormal, Width: 2},
		{From: 4, To: 8, Role: cluster.RoleDanger, Width: 2},
	}
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeStrokeNone)
}

// TestADialOfRadiusThirtyNinePastAFaceOfThirtySevenIsAWarning
//
//	tests: InstrumentSuite
//	behaviour: a dial of radius 39 in a case whose face reaches 37 is a warning of 39 against 37
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_dial_of_radius_thirty_nine_past_a_face_of_thirty_seven_is_a_warning
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADialOfRadiusThirtyNinePastAFaceOfThirtySevenIsAWarning(t *testing.T) {
	// The case is 40 with a bezel of 3, so a mark may reach 37.
	const wide = 39.0 // picked by the cluster work, 2026-12-15: 2 over 37
	made := instrumentTestTach()
	made.Faces[0].Dial.Radius = wide
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeMarkOffFace,
		sassess.SeverityWarning, instrumentTestFace)
	instrumentTestMeasure(t, found.Measurement, wide,
		instrumentTestFaceLimit, false, instrumentTestTolerance)
}

// TestADialOfRadiusThirtySevenFitsAFaceOfThirtySeven
//
//	tests: InstrumentSuite
//	behaviour: a dial of radius 37 in a case whose face reaches 37 has no off-face finding
//	anti-test of: TestADialOfRadiusThirtyNinePastAFaceOfThirtySevenIsAWarning
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_dial_of_radius_thirty_seven_fits_a_face_of_thirty_seven
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADialOfRadiusThirtySevenFitsAFaceOfThirtySeven(t *testing.T) {
	made := instrumentTestTach()
	made.Faces[0].Dial.Radius = instrumentTestFaceLimit
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeMarkOffFace)
}

// TestABandStandingPastTheFaceIsAWarning
//
//	tests: InstrumentSuite
//	behaviour: a band at radius 37 and 4 wide reaches 39, past a face of 37, though the dial fits
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_band_standing_past_the_face_is_a_warning
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABandStandingPastTheFaceIsAWarning(t *testing.T) {
	// The band's reach is its radius 37 plus half its width, 2: 39.
	const reach = 39.0 // worked: 37 plus half of 4
	made := instrumentTestTach()
	made.Faces[0].Scale.Bands = []scale.Band{
		{From: 0, To: 4, Role: cluster.RoleNormal, Width: 4},
	}
	made.Faces[0].Dial.BandAt = 37
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeMarkOffFace,
		sassess.SeverityWarning, instrumentTestFace)
	instrumentTestMeasure(t, found.Measurement, reach,
		instrumentTestFaceLimit, false, instrumentTestTolerance)
}

// TestABandWhoseEdgeJustReachesTheFaceIsNotAFinding
//
//	tests: InstrumentSuite
//	behaviour: a band at radius 35 and 4 wide reaches 37, the face's limit, and is not flagged
//	anti-test of: TestABandStandingPastTheFaceIsAWarning
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_band_whose_edge_just_reaches_the_face_is_not_a_finding
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABandWhoseEdgeJustReachesTheFaceIsNotAFinding(t *testing.T) {
	made := instrumentTestTach()
	made.Faces[0].Scale.Bands = []scale.Band{
		{From: 0, To: 4, Role: cluster.RoleNormal, Width: 4},
	}
	made.Faces[0].Dial.BandAt = 35
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeMarkOffFace)
}

// TestADialTallerThanASquareCaseIsMeasuredAlongY
//
//	tests: InstrumentSuite
//	behaviour: in an 80 by 60 case with a bezel of 3 a dial of radius 28 reaches 28 against 27 along y
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_dial_taller_than_a_square_case_is_measured_along_y
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADialTallerThanASquareCaseIsMeasuredAlongY(t *testing.T) {
	// Half the height is 30, less the bezel 3, is 27. Along x the room
	// is 40 less 3, 37, which the dial does not pass.
	const tall = 28.0 // picked by the cluster work, 2026-12-15: 1 over 27
	const room = 27.0 // worked: 60 over 2, less the bezel of 3
	made := instrumentTestTach()
	made.Case = instrumentTestPanelCase()
	made.Faces[0].Dial.Radius = tall
	made.Needles[0].Length = instrumentTestFairNeedle
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeMarkOffFace,
		sassess.SeverityWarning, instrumentTestFace)
	instrumentTestMeasure(t, found.Measurement, tall, room, false,
		instrumentTestTolerance)
}

// TestADialThatFitsASquareCaseAlongYIsNotAFinding
//
//	tests: InstrumentSuite
//	behaviour: in the same square case a dial of radius 27 reaches 27 along y and is not flagged
//	anti-test of: TestADialTallerThanASquareCaseIsMeasuredAlongY
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_dial_that_fits_a_square_case_along_y_is_not_a_finding
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADialThatFitsASquareCaseAlongYIsNotAFinding(t *testing.T) {
	made := instrumentTestTach()
	made.Case = instrumentTestPanelCase()
	made.Faces[0].Dial.Radius = 27
	made.Needles[0].Length = instrumentTestFairNeedle
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeMarkOffFace)
}

// TestANeedleTwentyLongOnAThirtyFourDialIsShort
//
//	tests: InstrumentSuite
//	behaviour: a needle 20 long against ticks ending at 29 is an advisory of 20 against 26.1
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_needle_twenty_long_on_a_thirty_four_dial_is_short
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANeedleTwentyLongOnAThirtyFourDialIsShort(t *testing.T) {
	// The ticks' inner end is 34 less 5, 29. The short share, 0.9 of 29,
	// is 26.1.
	made := instrumentTestTach()
	made.Needles[0].Length = instrumentTestShortNeedle
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeNeedleShort,
		sassess.SeverityAdvisory, instrumentTestNeedle)
	instrumentTestMeasure(t, found.Measurement, instrumentTestShortNeedle,
		instrumentTestShortLimit, true, instrumentTestTolerance)
}

// TestANeedleOfTwentySixAndAHalfIsNotShort
//
//	tests: InstrumentSuite
//	behaviour: a needle 26.5 long, over 0.9 of the ticks' inner end at 29, has no short finding
//	anti-test of: TestANeedleTwentyLongOnAThirtyFourDialIsShort
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_needle_of_twenty_six_and_a_half_is_not_short
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANeedleOfTwentySixAndAHalfIsNotShort(t *testing.T) {
	made := instrumentTestTach()
	made.Needles[0].Length = instrumentTestFairNeedle
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeNeedleShort)
}

// TestANeedleOnNoFaceIsPassedOver
//
//	tests: InstrumentSuite
//	behaviour: a short needle whose pivot is at no face's place has no length finding
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_needle_on_no_face_is_passed_over
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANeedleOnNoFaceIsPassedOver(t *testing.T) {
	// The face is at the middle and the pivot 15 mm right of it, so the
	// needle has no dial to be measured against.
	made := instrumentTestTach()
	made.Needles[0].Length = instrumentTestShortNeedle
	made.Needles[0].Pivot = artwork.Point{X: 15}
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeNeedleShort)
	instrumentTestNone(t, report, CodeNeedleLong)
}

// TestTheSameShortNeedleOnAFaceIsFlagged
//
//	tests: InstrumentSuite
//	behaviour: the same short needle with its pivot at the face's place is flagged as short
//	anti-test of: TestANeedleOnNoFaceIsPassedOver
//	added: 2026-12-15
//
//	ft:id=assess.instrument.the_same_short_needle_on_a_face_is_flagged
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameShortNeedleOnAFaceIsFlagged(t *testing.T) {
	made := instrumentTestTach()
	made.Needles[0].Length = instrumentTestShortNeedle
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestOne(t, report, CodeNeedleShort,
		sassess.SeverityAdvisory, instrumentTestNeedle)
}

// TestANeedleThirtySixLongOnAThirtyFourDialIsLong
//
//	tests: InstrumentSuite
//	behaviour: a needle 36 long on a dial of radius 34 is a warning of 36 against 34
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_needle_thirty_six_long_on_a_thirty_four_dial_is_long
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANeedleThirtySixLongOnAThirtyFourDialIsLong(t *testing.T) {
	made := instrumentTestTach()
	made.Needles[0].Length = instrumentTestLongNeedle
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeNeedleLong,
		sassess.SeverityWarning, instrumentTestNeedle)
	instrumentTestMeasure(t, found.Measurement, instrumentTestLongNeedle,
		instrumentTestDialRadius, false, instrumentTestTolerance)
}

// TestANeedleAsLongAsTheDialIsNotLong
//
//	tests: InstrumentSuite
//	behaviour: a needle 34 long on a dial of radius 34 reaches no further than it and is not flagged
//	anti-test of: TestANeedleThirtySixLongOnAThirtyFourDialIsLong
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_needle_as_long_as_the_dial_is_not_long
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANeedleAsLongAsTheDialIsNotLong(t *testing.T) {
	made := instrumentTestTach()
	made.Needles[0].Length = instrumentTestDialRadius
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeNeedleLong)
}

// TestARampRunningNinePastAScaleToEightIsPegged
//
//	tests: InstrumentSuite
//	behaviour: a ramp that runs to 9 on a scale to 8 is one warning measuring 9 against 8
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_ramp_running_nine_past_a_scale_to_eight_is_pegged
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARampRunningNinePastAScaleToEightIsPegged(t *testing.T) {
	// The ramp is read at 0, 1, 2 ... 10 seconds: 0, 0.9 ... 9. Eight
	// of those looks are not past the top, but the furthest, 9, is one
	// past it, and it is told once.
	const furthest = 9.0 // the ramp's end, picked: one past the top, 8
	opts := instrumentTestOptions()
	opts.Bound = instrumentTestBound(0, furthest)
	report := instrumentTestAssess(t, instrumentTestTach(), opts)
	found := instrumentTestOne(t, report, CodeNeedlePegged,
		sassess.SeverityWarning, instrumentTestNeedle)
	instrumentTestMeasure(t, found.Measurement, furthest,
		instrumentTestMost, false, instrumentTestTolerance)
}

// TestARampRunningToEightOnAScaleToEightIsNotPegged
//
//	tests: InstrumentSuite
//	behaviour: a ramp that runs to exactly 8 on a scale to 8 reaches its end and is not pegged
//	anti-test of: TestARampRunningNinePastAScaleToEightIsPegged
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_ramp_running_to_eight_on_a_scale_to_eight_is_not_pegged
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARampRunningToEightOnAScaleToEightIsNotPegged(t *testing.T) {
	report := instrumentTestAssess(t, instrumentTestTach(),
		instrumentTestOptions())
	instrumentTestNone(t, report, CodeNeedlePegged)
}

// TestARampRunningBelowTheLeastOfAScaleIsPegged
//
//	tests: InstrumentSuite
//	behaviour: a ramp that starts at -1 on a scale from 0 is one warning measuring -1 against 0
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_ramp_running_below_the_least_of_a_scale_is_pegged
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARampRunningBelowTheLeastOfAScaleIsPegged(t *testing.T) {
	// The ramp runs from -1 up to 4 and is -1 at its first look. A value
	// under the least must be at least the least, so the limit is a
	// minimum.
	opts := instrumentTestOptions()
	opts.Bound = instrumentTestBound(-1, 4)
	report := instrumentTestAssess(t, instrumentTestTach(), opts)
	found := instrumentTestOne(t, report, CodeNeedlePegged,
		sassess.SeverityWarning, instrumentTestNeedle)
	instrumentTestMeasure(t, found.Measurement, -1, 0, true,
		instrumentTestTolerance)
}

// TestARampRunningFromNoughtIsNotPeggedBelow
//
//	tests: InstrumentSuite
//	behaviour: a ramp from 0 to 4 on a scale from 0 never goes under its least and is not pegged
//	anti-test of: TestARampRunningBelowTheLeastOfAScaleIsPegged
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_ramp_running_from_nought_is_not_pegged_below
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARampRunningFromNoughtIsNotPeggedBelow(t *testing.T) {
	opts := instrumentTestOptions()
	opts.Bound = instrumentTestBound(0, 4)
	report := instrumentTestAssess(t, instrumentTestTach(), opts)
	instrumentTestNone(t, report, CodeNeedlePegged)
}

// TestAWrappingScaleIsNeverPegged
//
//	tests: InstrumentSuite
//	behaviour: a needle on a wrapping scale reading 9 turns is not pegged at any value
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_wrapping_scale_is_never_pegged
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWrappingScaleIsNeverPegged(t *testing.T) {
	// A scale with Per goes round and round; it has no end to be held at.
	made := instrumentTestTach()
	made.Needles[0].Scale = scale.Scale{Per: 4}
	opts := instrumentTestOptions()
	opts.Bound = instrumentTestBound(0, 9)
	report := instrumentTestAssess(t, made, opts)
	instrumentTestNone(t, report, CodeNeedlePegged)
}

// TestTheSameRampOnAScaleThatStopsIsPegged
//
//	tests: InstrumentSuite
//	behaviour: the same ramp to 9 on a needle whose scale has an end at 8 is pegged
//	anti-test of: TestAWrappingScaleIsNeverPegged
//	added: 2026-12-15
//
//	ft:id=assess.instrument.the_same_ramp_on_a_scale_that_stops_is_pegged
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameRampOnAScaleThatStopsIsPegged(t *testing.T) {
	opts := instrumentTestOptions()
	opts.Bound = instrumentTestBound(0, 9)
	report := instrumentTestAssess(t, instrumentTestTach(), opts)
	instrumentTestOne(t, report, CodeNeedlePegged,
		sassess.SeverityWarning, instrumentTestNeedle)
}

// TestAStepOfFiveSecondsLooksAtTheEndOfTheSpan
//
//	tests: InstrumentSuite
//	behaviour: with a step of 5 s over 10 s the looks are 0, 5 and 10 s and a ramp's end at 10 s shows
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_step_of_five_seconds_looks_at_the_end_of_the_span
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAStepOfFiveSecondsLooksAtTheEndOfTheSpan(t *testing.T) {
	// The ramp runs 0 to 9 over ten seconds; only the look at 10 s is
	// past the top of the scale, at 9.
	opts := instrumentTestOptions()
	opts.Bound = instrumentTestBound(0, 9)
	opts.Step = 5 * time.Second
	report := instrumentTestAssess(t, instrumentTestTach(), opts)
	found := instrumentTestOne(t, report, CodeNeedlePegged,
		sassess.SeverityWarning, instrumentTestNeedle)
	instrumentTestMeasure(t, found.Measurement, 9, instrumentTestMost,
		false, instrumentTestTolerance)
}

// TestAStepOfFourSecondsNeverLooksAtTenSeconds
//
//	tests: InstrumentSuite
//	behaviour: with a step of 4 s the looks are 0, 4 and 8 s, and the ramp is 7.2 at its last look
//	anti-test of: TestAStepOfFiveSecondsLooksAtTheEndOfTheSpan
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_step_of_four_seconds_never_looks_at_ten_seconds
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAStepOfFourSecondsNeverLooksAtTenSeconds(t *testing.T) {
	// At 8 s the ramp to 9 over 10 s is 0.8 of 9, 7.2, under the top.
	opts := instrumentTestOptions()
	opts.Bound = instrumentTestBound(0, 9)
	opts.Step = 4 * time.Second
	report := instrumentTestAssess(t, instrumentTestTach(), opts)
	instrumentTestNone(t, report, CodeNeedlePegged)
}

// TestTheDefaultLooksIncludeBothEndsOfTheSpan
//
//	tests: InstrumentSuite
//	behaviour: with no step the eleven looks include the span's end, where a stepped signal first shows 9
//	added: 2026-12-15
//
//	ft:id=assess.instrument.the_default_looks_include_both_ends_of_the_span
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheDefaultLooksIncludeBothEndsOfTheSpan(t *testing.T) {
	// The signal is 4 until ten seconds and 9 from then on, so only a
	// look at the very end of the span, 10 s, sees it past the top, 8.
	opts := instrumentTestOptions()
	opts.Bound = cluster.Bound{Signals: map[string]signal.Signal{
		instrumentTestSignal: signal.Ramp{
			From: 4, To: 9, Start: instrumentTestSpan,
		},
	}}
	report := instrumentTestAssess(t, instrumentTestTach(), opts)
	instrumentTestOne(t, report, CodeNeedlePegged,
		sassess.SeverityWarning, instrumentTestNeedle)
}

// TestASpanEndingBeforeTheStepNeverSeesIt
//
//	tests: InstrumentSuite
//	behaviour: a span ending at 9.9 s has no look at 10 s, so the stepped signal stays at 4
//	anti-test of: TestTheDefaultLooksIncludeBothEndsOfTheSpan
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_span_ending_before_the_step_never_sees_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASpanEndingBeforeTheStepNeverSeesIt(t *testing.T) {
	opts := instrumentTestOptions()
	opts.To = instrumentTestBeforeEnd
	opts.Bound = cluster.Bound{Signals: map[string]signal.Signal{
		instrumentTestSignal: signal.Ramp{
			From: 4, To: 9, Start: instrumentTestSpan,
		},
	}}
	report := instrumentTestAssess(t, instrumentTestTach(), opts)
	instrumentTestNone(t, report, CodeNeedlePegged)
}

// TestTwoNeedlesReadingOneUnboundSignalAreToldOnce
//
//	tests: InstrumentSuite
//	behaviour: two needles on one unbound signal name give one unbound advisory, not two
//	added: 2026-12-15
//
//	ft:id=assess.instrument.two_needles_reading_one_unbound_signal_are_told_once
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoNeedlesReadingOneUnboundSignalAreToldOnce(t *testing.T) {
	made := instrumentTestTach()
	second := made.Needles[0]
	second.ID = "hand-b"
	made.Needles[0].ID = "hand-a"
	made.Needles = append(made.Needles, second)
	opts := instrumentTestOptions()
	opts.Bound = cluster.Bound{}
	report := instrumentTestAssess(t, made, opts)
	hits := instrumentTestCoded(report, CodeSignalUnbound)
	if len(hits) != 1 {
		t.Fatalf("want one %q finding, got %d: %+v",
			CodeSignalUnbound, len(hits), hits)
	}
	if hits[0].Severity != sassess.SeverityAdvisory {
		t.Errorf("severity is %v, want advisory", hits[0].Severity)
	}
	if hits[0].PartPath != "hand-a" && hits[0].PartPath != "hand-b" {
		t.Errorf("part path is %q, want a needle", hits[0].PartPath)
	}
	if hits[0].Hint == "" {
		t.Error("the finding has no hint")
	}
}

// TestTwoNeedlesReadingTwoUnboundSignalsAreToldEach
//
//	tests: InstrumentSuite
//	behaviour: two needles on two unbound signal names give two unbound advisories, one each
//	anti-test of: TestTwoNeedlesReadingOneUnboundSignalAreToldOnce
//	added: 2026-12-15
//
//	ft:id=assess.instrument.two_needles_reading_two_unbound_signals_are_told_each
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoNeedlesReadingTwoUnboundSignalsAreToldEach(t *testing.T) {
	made := instrumentTestTach()
	second := made.Needles[0]
	second.ID = "hand-b"
	second.Signal = "boost"
	made.Needles[0].ID = "hand-a"
	made.Needles = append(made.Needles, second)
	opts := instrumentTestOptions()
	opts.Bound = cluster.Bound{}
	report := instrumentTestAssess(t, made, opts)
	paths := instrumentTestPaths(report, CodeSignalUnbound)
	slices.Sort(paths)
	if want := []string{"hand-a", "hand-b"}; !slices.Equal(paths, want) {
		t.Errorf("unbound paths are %v, want %v", paths, want)
	}
}

// TestANeedleWithNoSignalBoundIsAnAdvisory
//
//	tests: InstrumentSuite
//	behaviour: a needle whose signal is not in the bound is one unbound advisory on the needle
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_needle_with_no_signal_bound_is_an_advisory
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANeedleWithNoSignalBoundIsAnAdvisory(t *testing.T) {
	opts := instrumentTestOptions()
	opts.Bound = cluster.Bound{}
	report := instrumentTestAssess(t, instrumentTestTach(), opts)
	instrumentTestOne(t, report, CodeSignalUnbound,
		sassess.SeverityAdvisory, instrumentTestNeedle)
}

// TestANeedleWithItsSignalBoundIsNotUnbound
//
//	tests: InstrumentSuite
//	behaviour: a needle whose signal is bound to a ramp has no unbound finding
//	anti-test of: TestANeedleWithNoSignalBoundIsAnAdvisory
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_needle_with_its_signal_bound_is_not_unbound
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANeedleWithItsSignalBoundIsNotUnbound(t *testing.T) {
	report := instrumentTestAssess(t, instrumentTestTach(),
		instrumentTestOptions())
	instrumentTestNone(t, report, CodeSignalUnbound)
}

// instrumentTestHorizon is an instrument of one horizon at the middle
// of a round case, for the attitude tests.
func instrumentTestHorizon() cluster.Instrument {
	return cluster.Instrument{
		Name:   "horizon",
		Scheme: instrumentTestPlainScheme(),
		Case: cluster.Case{
			Radius: instrumentTestRadius, Depth: instrumentTestDepth,
			Bezel: instrumentTestBezel,
		},
		Horizons: []cluster.Horizon{{ID: "ball", Attitude: "pose", Radius: 10}},
	}
}

// TestAHorizonWithNoAttitudeBoundIsAnAdvisory
//
//	tests: InstrumentSuite
//	behaviour: a horizon whose attitude is not bound is one unbound advisory on the horizon
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_horizon_with_no_attitude_bound_is_an_advisory
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHorizonWithNoAttitudeBoundIsAnAdvisory(t *testing.T) {
	report := instrumentTestAssess(t, instrumentTestHorizon(),
		instrumentTestOptions())
	instrumentTestOne(t, report, CodeSignalUnbound,
		sassess.SeverityAdvisory, "ball")
}

// TestAHorizonWithItsAttitudeBoundIsNotUnbound
//
//	tests: InstrumentSuite
//	behaviour: a horizon whose attitude is bound to a posed attitude has no unbound finding
//	anti-test of: TestAHorizonWithNoAttitudeBoundIsAnAdvisory
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_horizon_with_its_attitude_bound_is_not_unbound
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHorizonWithItsAttitudeBoundIsNotUnbound(t *testing.T) {
	opts := instrumentTestOptions()
	opts.Bound = cluster.Bound{Attitudes: map[string]signal.AttitudeSignal{
		"pose": signal.Posed{},
	}}
	report := instrumentTestAssess(t, instrumentTestHorizon(), opts)
	instrumentTestNone(t, report, CodeSignalUnbound)
}

// TestAReadoutHangingOffTheFaceIsAWarning
//
//	tests: InstrumentSuite
//	behaviour: a readout 10 wide centred at x 34 reaches 39 against a limit of 37 and is a warning
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_readout_hanging_off_the_face_is_a_warning
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAReadoutHangingOffTheFaceIsAWarning(t *testing.T) {
	// The case is 80 wide with a bezel of 3, so a part may reach 37
	// along x. The readout's right edge is at 34 plus half of 10, 39.
	const edge = 39.0 // worked: 34 plus half of 10
	made := instrumentTestReadouts(
		instrumentTestLitReadout("ro-a", 34, 10))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodePartOffFace,
		sassess.SeverityWarning, "ro-a")
	instrumentTestMeasure(t, found.Measurement, edge,
		instrumentTestFaceLimit, false, instrumentTestTolerance)
}

// TestAReadoutWhoseEdgeJustReachesTheFaceIsNotAFinding
//
//	tests: InstrumentSuite
//	behaviour: a readout 10 wide centred at x 32 reaches 37, the face's limit, and is not flagged
//	anti-test of: TestAReadoutHangingOffTheFaceIsAWarning
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_readout_whose_edge_just_reaches_the_face_is_not_a_finding
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAReadoutWhoseEdgeJustReachesTheFaceIsNotAFinding(t *testing.T) {
	made := instrumentTestReadouts(
		instrumentTestLitReadout("ro-a", 32, 10))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodePartOffFace)
}

// TestTwoOverlappingReadoutsCollideOnceOnTheFirst
//
//	tests: InstrumentSuite
//	behaviour: readouts spanning -16 to -4 and -11 to 1 give one collision warning, on the first, naming both
//	added: 2026-12-15
//
//	ft:id=assess.instrument.two_overlapping_readouts_collide_once_on_the_first
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoOverlappingReadoutsCollideOnceOnTheFirst(t *testing.T) {
	// The first is 12 wide centred at -10, x from -16 to -4. The second
	// is 12 wide centred at -5, x from -11 to 1. They share x from -11
	// to -4 and both stand between y -2 and 2.
	made := instrumentTestReadouts(
		instrumentTestLitReadout("ro-a", -10, 12),
		instrumentTestLitReadout("ro-b", -5, 12))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodePartsCollide,
		sassess.SeverityWarning, "ro-a")
	// The shared box is 7 across, from -11 to -4, and 4 up, from -2 to
	// 2: 28 square millimetres, against a limit of nought.
	instrumentTestMeasure(t, found.Measurement, 28, 0, false,
		instrumentTestTolerance)
	for _, name := range []string{"ro-a", "ro-b"} {
		if !strings.Contains(found.Message, name) {
			t.Errorf("message %q does not name %q", found.Message, name)
		}
	}
}

// TestTwoReadoutsSharingOnlyAnEdgeDoNotCollide
//
//	tests: InstrumentSuite
//	behaviour: readouts spanning -16 to -4 and -4 to 8 meet at an edge and give no collision
//	anti-test of: TestTwoOverlappingReadoutsCollideOnceOnTheFirst
//	added: 2026-12-15
//
//	ft:id=assess.instrument.two_readouts_sharing_only_an_edge_do_not_collide
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoReadoutsSharingOnlyAnEdgeDoNotCollide(t *testing.T) {
	// The second is 12 wide centred at 2, x from -4 to 8: it touches the
	// first at x of -4 and shares nothing more.
	made := instrumentTestReadouts(
		instrumentTestLitReadout("ro-a", -10, 12),
		instrumentTestLitReadout("ro-b", 2, 12))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodePartsCollide)
}

// TestARegionTwoTenthsWideIsTooSmallToSee
//
//	tests: InstrumentSuite
//	behaviour: a panel region 0.2 mm wide is an advisory measuring 0.2 against 0.3
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_region_two_tenths_wide_is_too_small_to_see
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARegionTwoTenthsWideIsTooSmallToSee(t *testing.T) {
	// The region is 0.2 wide and 5 tall, so its shorter side is 0.2.
	const thin = 0.2 // picked by the cluster work, 2026-12-15: under 0.3
	regions := []segment.Region{instrumentTestRegion("thin", thin)}
	lamps := instrumentTestLamps(map[string]segment.Value{
		"thin": signal.Const(1),
	})
	made := instrumentTestReadouts(cluster.Readout{
		ID: "ro-a", Wide: 12, Tall: 4,
		Panel: instrumentTestPanel(regions, lamps),
	})
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeRegionSmall,
		sassess.SeverityAdvisory, "ro-a")
	instrumentTestMeasure(t, found.Measurement, thin, 0.3, true,
		instrumentTestTolerance)
}

// TestARegionFourTenthsWideIsBigEnoughToSee
//
//	tests: InstrumentSuite
//	behaviour: a panel region 0.4 mm wide, over the 0.3 smallest, has no small-region finding
//	anti-test of: TestARegionTwoTenthsWideIsTooSmallToSee
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_region_four_tenths_wide_is_big_enough_to_see
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARegionFourTenthsWideIsBigEnoughToSee(t *testing.T) {
	const wide = 0.4 // picked by the cluster work, 2026-12-15: over 0.3
	regions := []segment.Region{instrumentTestRegion("thin", wide)}
	lamps := instrumentTestLamps(map[string]segment.Value{
		"thin": signal.Const(1),
	})
	made := instrumentTestReadouts(cluster.Readout{
		ID: "ro-a", Wide: 12, Tall: 4,
		Panel: instrumentTestPanel(regions, lamps),
	})
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeRegionSmall)
}

// TestARegionNoControllerLightsIsDead
//
//	tests: InstrumentSuite
//	behaviour: a region that no controller lights is one dead advisory, and its lit neighbour is not
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_region_no_controller_lights_is_dead
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARegionNoControllerLightsIsDead(t *testing.T) {
	lamps := instrumentTestLamps(map[string]segment.Value{
		"a": signal.Const(1),
	})
	made := instrumentTestReadouts(instrumentTestTwoRegions(lamps))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestOne(t, report, CodeRegionDead,
		sassess.SeverityAdvisory, "pair")
}

// TestEveryRegionALampLightsIsNotDead
//
//	tests: InstrumentSuite
//	behaviour: the same panel with a lamp on each of its two regions has no dead region
//	anti-test of: TestARegionNoControllerLightsIsDead
//	added: 2026-12-15
//
//	ft:id=assess.instrument.every_region_a_lamp_lights_is_not_dead
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEveryRegionALampLightsIsNotDead(t *testing.T) {
	lamps := instrumentTestLamps(map[string]segment.Value{
		"a": signal.Const(1), "b": signal.Const(1),
	})
	made := instrumentTestReadouts(instrumentTestTwoRegions(lamps))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeRegionDead)
}

// TestARegionLitOnlyAtTheEndOfTheSpanIsNotDead
//
//	tests: InstrumentSuite
//	behaviour: a region whose lamp comes on at 10 s is not dead when the span runs to 10 s
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_region_lit_only_at_the_end_of_the_span_is_not_dead
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARegionLitOnlyAtTheEndOfTheSpanIsNotDead(t *testing.T) {
	// The lamp's value is nought until 10 s and 1 from then, and a lamp
	// is on above a half.
	late := signal.Ramp{From: 0, To: 1, Start: instrumentTestSpan}
	lamps := instrumentTestLamps(map[string]segment.Value{
		"a": signal.Const(1), "b": late,
	})
	made := instrumentTestReadouts(instrumentTestTwoRegions(lamps))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeRegionDead)
}

// TestARegionLitOnlyAfterTheFirstLookIsDeadWhenOnlyTheFirstIsLooked
//
//	tests: InstrumentSuite
//	behaviour: the same late lamp is a dead region when no span is given and only time 0 is looked at
//	anti-test of: TestARegionLitOnlyAtTheEndOfTheSpanIsNotDead
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_region_lit_only_after_the_first_look_is_dead_when_only_the_first_is_looked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARegionLitOnlyAfterTheFirstLookIsDeadWhenOnlyTheFirstIsLooked(t *testing.T) {
	late := signal.Ramp{From: 0, To: 1, Start: instrumentTestSpan}
	lamps := instrumentTestLamps(map[string]segment.Value{
		"a": signal.Const(1), "b": late,
	})
	made := instrumentTestReadouts(instrumentTestTwoRegions(lamps))
	opts := instrumentTestOptions()
	opts.To = 0
	report := instrumentTestAssess(t, made, opts)
	instrumentTestOne(t, report, CodeRegionDead,
		sassess.SeverityAdvisory, "pair")
}

// TestFiveCharactersInThreeCellsOverflow
//
//	tests: InstrumentSuite
//	behaviour: "%5.0f" of 42 into three cells is a warning of 5 characters against 3 cells
//	added: 2026-12-15
//
//	ft:id=assess.instrument.five_characters_in_three_cells_overflow
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFiveCharactersInThreeCellsOverflow(t *testing.T) {
	// "%5.0f" writes 42 as three spaces and 42: five characters.
	made := instrumentTestReadouts(
		instrumentTestDigits(t, "%5.0f", signal.Const(42)))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeDigitsOverflow,
		sassess.SeverityWarning, "digits")
	instrumentTestMeasure(t, found.Measurement, 5, 3, false,
		instrumentTestTolerance)
}

// TestThreeCharactersInThreeCellsFit
//
//	tests: InstrumentSuite
//	behaviour: "%3.0f" of 42 into three cells is three characters and does not overflow
//	anti-test of: TestFiveCharactersInThreeCellsOverflow
//	added: 2026-12-15
//
//	ft:id=assess.instrument.three_characters_in_three_cells_fit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestThreeCharactersInThreeCellsFit(t *testing.T) {
	made := instrumentTestReadouts(
		instrumentTestDigits(t, "%3.0f", signal.Const(42)))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeDigitsOverflow)
}

// TestAFullStopTakesNoCell
//
//	tests: InstrumentSuite
//	behaviour: "%4.1f" of 4.2 is four characters with a full stop but three cells hold it
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_full_stop_takes_no_cell
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFullStopTakesNoCell(t *testing.T) {
	// "%4.1f" writes 4.2 as a space, 4, a stop and 2: three characters
	// once the stop is not counted.
	made := instrumentTestReadouts(
		instrumentTestDigits(t, "%4.1f", signal.Const(4.2)))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeDigitsOverflow)
}

// TestAFullStopDoesNotHideAFourthCharacter
//
//	tests: InstrumentSuite
//	behaviour: "%5.1f" of 4.2 is four characters beside its full stop and overflows three cells
//	anti-test of: TestAFullStopTakesNoCell
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_full_stop_does_not_hide_a_fourth_character
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFullStopDoesNotHideAFourthCharacter(t *testing.T) {
	// "%5.1f" writes 4.2 as two spaces, 4, a stop and 2: four characters
	// once the stop is not counted.
	made := instrumentTestReadouts(
		instrumentTestDigits(t, "%5.1f", signal.Const(4.2)))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeDigitsOverflow,
		sassess.SeverityWarning, "digits")
	instrumentTestMeasure(t, found.Measurement, 4, 3, false,
		instrumentTestTolerance)
}

// TestANumberThatGrowsToFourDigitsOverflowsWithinTheSpan
//
//	tests: InstrumentSuite
//	behaviour: a value rising from 99 to 1000 overflows three cells at the span's end, 4 against 3
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_number_that_grows_to_four_digits_overflows_within_the_span
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANumberThatGrowsToFourDigitsOverflowsWithinTheSpan(t *testing.T) {
	// The value is 99 at the start and 1000 at ten seconds, written with
	// no padding: two characters, then three, then four at 10 s.
	rising := signal.Ramp{From: 99, To: 1000, Over: instrumentTestSpan}
	made := instrumentTestReadouts(instrumentTestDigits(t, "%.0f", rising))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeDigitsOverflow,
		sassess.SeverityWarning, "digits")
	instrumentTestMeasure(t, found.Measurement, 4, 3, false,
		instrumentTestTolerance)
}

// TestANumberStillTwoDigitsAtTheOnlyLookDoesNotOverflow
//
//	tests: InstrumentSuite
//	behaviour: the same rising value looked at only at time 0 is 99, two characters, and fits
//	anti-test of: TestANumberThatGrowsToFourDigitsOverflowsWithinTheSpan
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_number_still_two_digits_at_the_only_look_does_not_overflow
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANumberStillTwoDigitsAtTheOnlyLookDoesNotOverflow(t *testing.T) {
	rising := signal.Ramp{From: 99, To: 1000, Over: instrumentTestSpan}
	made := instrumentTestReadouts(instrumentTestDigits(t, "%.0f", rising))
	opts := instrumentTestOptions()
	opts.To = 0
	report := instrumentTestAssess(t, made, opts)
	instrumentTestNone(t, report, CodeDigitsOverflow)
}

// TestInkSevenSevenSevenOnGreyEightZeroEightIsLowContrast
//
//	tests: InstrumentSuite
//	behaviour: ink 777777 on face 808080 has contrast 1.134 against 3, one warning on the face
//	added: 2026-12-15
//
//	ft:id=assess.instrument.ink_seven_seven_seven_on_grey_eight_zero_eight_is_low_contrast
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestInkSevenSevenSevenOnGreyEightZeroEightIsLowContrast(t *testing.T) {
	// The luminances of the greys are their linear values, since the
	// weights sum to one: 0.184477 for ink and 0.215862 for the face.
	// The contrast is (0.215862+0.05) over (0.184477+0.05): 1.1338.
	made := instrumentTestTach()
	made.Scheme = instrumentTestScheme(instrumentTestGrey,
		instrumentTestNearGrey, instrumentTestBlack)
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeContrastLow,
		sassess.SeverityWarning, instrumentTestFace)
	instrumentTestMeasure(t, found.Measurement, instrumentTestNearContrast,
		instrumentTestContrastLimit, true, instrumentTestContrastTolerance)
}

// TestInkThreeThreeThreeOnGreyEightZeroEightStandsOut
//
//	tests: InstrumentSuite
//	behaviour: ink 333333 on face 808080 has contrast 3.2, over 3, and no contrast finding
//	anti-test of: TestInkSevenSevenSevenOnGreyEightZeroEightIsLowContrast
//	added: 2026-12-15
//
//	ft:id=assess.instrument.ink_three_three_three_on_grey_eight_zero_eight_stands_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestInkThreeThreeThreeOnGreyEightZeroEightStandsOut(t *testing.T) {
	// The contrast is (0.215862+0.05) over (0.033105+0.05): 3.199.
	made := instrumentTestTach()
	made.Scheme = instrumentTestScheme(instrumentTestGrey,
		instrumentTestCharcoal, instrumentTestBlack)
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeContrastLow)
}

// TestOneRoleOnTwoFacesIsToldOnceOnTheFirst
//
//	tests: InstrumentSuite
//	behaviour: two faces printed in one low-contrast ink role give one finding, on the first face
//	added: 2026-12-15
//
//	ft:id=assess.instrument.one_role_on_two_faces_is_told_once_on_the_first
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestOneRoleOnTwoFacesIsToldOnceOnTheFirst(t *testing.T) {
	made := instrumentTestTach()
	made.Scheme = instrumentTestScheme(instrumentTestGrey,
		instrumentTestNearGrey, instrumentTestBlack)
	made.Faces = append(made.Faces, made.Faces[0])
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestOne(t, report, CodeContrastLow,
		sassess.SeverityWarning, instrumentTestFace)
}

// TestTwoRolesOnTwoFacesAreToldEach
//
//	tests: InstrumentSuite
//	behaviour: two faces in two different low-contrast ink roles give two findings, one on each face
//	anti-test of: TestOneRoleOnTwoFacesIsToldOnceOnTheFirst
//	added: 2026-12-15
//
//	ft:id=assess.instrument.two_roles_on_two_faces_are_told_each
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoRolesOnTwoFacesAreToldEach(t *testing.T) {
	// The second ink, 7a7a7a, is 0.19449 against the face's 0.215862, a
	// contrast of 1.087, as low as the first.
	made := instrumentTestTach()
	made.Scheme = instrumentTestScheme(instrumentTestGrey,
		instrumentTestNearGrey, instrumentTestBlack).With("dim",
		map[string]string{"ink2": "#7a7a7a"})
	second := made.Faces[0]
	second.Ink = "ink2"
	made.Faces = append(made.Faces, second)
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	paths := instrumentTestPaths(report, CodeContrastLow)
	slices.Sort(paths)
	if want := []string{"face-0", "face-1"}; !slices.Equal(paths, want) {
		t.Errorf("contrast paths are %v, want %v", paths, want)
	}
}

// TestANeedleTheColourOfTheFaceIsLowContrast
//
//	tests: InstrumentSuite
//	behaviour: a needle in the colour of the face has contrast 1 against 3, a warning on the needle
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_needle_the_colour_of_the_face_is_low_contrast
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANeedleTheColourOfTheFaceIsLowContrast(t *testing.T) {
	// The same colour over itself is contrast 1, the ratio of equals.
	made := instrumentTestTach()
	made.Scheme = instrumentTestScheme(instrumentTestGrey,
		instrumentTestCharcoal, instrumentTestGrey)
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeContrastLow,
		sassess.SeverityWarning, instrumentTestNeedle)
	instrumentTestMeasure(t, found.Measurement,
		instrumentTestSelfContrast, instrumentTestContrastLimit, true,
		instrumentTestTolerance)
}

// TestABlackNeedleOnGreyStandsOut
//
//	tests: InstrumentSuite
//	behaviour: a black needle on a grey face has contrast 5.3 and no contrast finding
//	anti-test of: TestANeedleTheColourOfTheFaceIsLowContrast
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_black_needle_on_grey_stands_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABlackNeedleOnGreyStandsOut(t *testing.T) {
	// The contrast is (0.215862+0.05) over (0+0.05): 5.317.
	made := instrumentTestTach()
	made.Scheme = instrumentTestScheme(instrumentTestGrey,
		instrumentTestCharcoal, instrumentTestBlack)
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeContrastLow)
}

// TestAWordInTheColourOfTheFaceIsLowContrast
//
//	tests: InstrumentSuite
//	behaviour: a word in the face's own colour has contrast 1 against 3, a warning on its face
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_word_in_the_colour_of_the_face_is_low_contrast
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWordInTheColourOfTheFaceIsLowContrast(t *testing.T) {
	made := instrumentTestTach()
	made.Scheme = instrumentTestScheme(instrumentTestGrey,
		instrumentTestCharcoal, instrumentTestBlack).With("dim",
		map[string]string{"label": instrumentTestGrey})
	made.Faces[0].Words = []cluster.Word{{
		Text: "rpm", Font: "plain", Tall: 3,
		At: artwork.Point{Y: -15}, Anchor: artwork.Middle, Role: "label",
	}}
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeContrastLow,
		sassess.SeverityWarning, instrumentTestFace)
	instrumentTestMeasure(t, found.Measurement,
		instrumentTestSelfContrast, instrumentTestContrastLimit, true,
		instrumentTestTolerance)
}

// TestABlackWordOnGreyStandsOut
//
//	tests: InstrumentSuite
//	behaviour: a black word on a grey face has contrast 5.3 and no contrast finding
//	anti-test of: TestAWordInTheColourOfTheFaceIsLowContrast
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_black_word_on_grey_stands_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABlackWordOnGreyStandsOut(t *testing.T) {
	made := instrumentTestTach()
	made.Scheme = instrumentTestScheme(instrumentTestGrey,
		instrumentTestCharcoal, instrumentTestBlack).With("dim",
		map[string]string{"label": instrumentTestBlack})
	made.Faces[0].Words = []cluster.Word{{
		Text: "rpm", Font: "plain", Tall: 3,
		At: artwork.Point{Y: -15}, Anchor: artwork.Middle, Role: "label",
	}}
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeContrastLow)
}

// TestALowerNumeralShareLetsSmallNumeralsPass
//
//	tests: InstrumentSuite
//	behaviour: MinNumeralShare 0.05 lets numerals at share 0.0588 pass where 0.08 flags them
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_lower_numeral_share_lets_small_numerals_pass
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALowerNumeralShareLetsSmallNumeralsPass(t *testing.T) {
	made := instrumentTestTach()
	made.Faces[0].Dial.NumeralTall = instrumentTestSmallNumeral
	opts := instrumentTestOptions()
	opts.MinNumeralShare = 0.05 // picked: under 0.0588, over nought
	report := instrumentTestAssess(t, made, opts)
	instrumentTestNone(t, report, CodeNumeralSmall)
}

// TestTheDefaultNumeralShareFlagsTheSameNumerals
//
//	tests: InstrumentSuite
//	behaviour: with no MinNumeralShare the same numerals at share 0.0588 are flagged against 0.08
//	anti-test of: TestALowerNumeralShareLetsSmallNumeralsPass
//	added: 2026-12-15
//
//	ft:id=assess.instrument.the_default_numeral_share_flags_the_same_numerals
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheDefaultNumeralShareFlagsTheSameNumerals(t *testing.T) {
	made := instrumentTestTach()
	made.Faces[0].Dial.NumeralTall = instrumentTestSmallNumeral
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeNumeralSmall,
		sassess.SeverityWarning, instrumentTestFace)
	instrumentTestMeasure(t, found.Measurement, instrumentTestSmallShare,
		instrumentTestNumeralLimit, true, instrumentTestTolerance)
}

// TestALowerTickGapLetsCrowdedTicksPass
//
//	tests: InstrumentSuite
//	behaviour: MinTickGapMM 0.2 lets ticks 0.2967 mm apart pass where 0.8 flags them
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_lower_tick_gap_lets_crowded_ticks_pass
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALowerTickGapLetsCrowdedTicksPass(t *testing.T) {
	made := instrumentTestTach()
	instrumentTestSetScale(&made, scale.Scale{
		Least: 0, Most: instrumentTestMost, Start: -4, Travel: 8,
		Major: 0.5, Minor: 1, Format: "%g",
	})
	opts := instrumentTestOptions()
	opts.MinTickGapMM = 0.2 // picked: under 0.2967, over nought
	report := instrumentTestAssess(t, made, opts)
	instrumentTestNone(t, report, CodeTicksCrowded)
}

// TestTheDefaultTickGapFlagsTheSameTicks
//
//	tests: InstrumentSuite
//	behaviour: with no MinTickGapMM the same ticks 0.2967 mm apart are flagged against 0.8
//	anti-test of: TestALowerTickGapLetsCrowdedTicksPass
//	added: 2026-12-15
//
//	ft:id=assess.instrument.the_default_tick_gap_flags_the_same_ticks
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheDefaultTickGapFlagsTheSameTicks(t *testing.T) {
	made := instrumentTestTach()
	instrumentTestSetScale(&made, scale.Scale{
		Least: 0, Most: instrumentTestMost, Start: -4, Travel: 8,
		Major: 0.5, Minor: 1, Format: "%g",
	})
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeTicksCrowded,
		sassess.SeverityWarning, instrumentTestFace)
	instrumentTestMeasure(t, found.Measurement, instrumentTestTightGap,
		instrumentTestGapLimit, true, instrumentTestTolerance)
}

// TestALowerContrastLetsGreyInkPass
//
//	tests: InstrumentSuite
//	behaviour: MinContrast 1 lets ink at contrast 1.134 pass where 3 flags it
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_lower_contrast_lets_grey_ink_pass
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALowerContrastLetsGreyInkPass(t *testing.T) {
	made := instrumentTestTach()
	made.Scheme = instrumentTestScheme(instrumentTestGrey,
		instrumentTestNearGrey, instrumentTestBlack)
	opts := instrumentTestOptions()
	opts.MinContrast = 1 // picked: under 1.134, over nought
	report := instrumentTestAssess(t, made, opts)
	instrumentTestNone(t, report, CodeContrastLow)
}

// TestTheDefaultContrastFlagsTheSameInk
//
//	tests: InstrumentSuite
//	behaviour: with no MinContrast the same ink at contrast 1.134 is flagged against 3
//	anti-test of: TestALowerContrastLetsGreyInkPass
//	added: 2026-12-15
//
//	ft:id=assess.instrument.the_default_contrast_flags_the_same_ink
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheDefaultContrastFlagsTheSameInk(t *testing.T) {
	made := instrumentTestTach()
	made.Scheme = instrumentTestScheme(instrumentTestGrey,
		instrumentTestNearGrey, instrumentTestBlack)
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeContrastLow,
		sassess.SeverityWarning, instrumentTestFace)
	instrumentTestMeasure(t, found.Measurement, instrumentTestNearContrast,
		instrumentTestContrastLimit, true, instrumentTestContrastTolerance)
}

// TestEveryPartOfAnInstrumentIsNamedInOrder
//
//	tests: InstrumentSubject
//	behaviour: parts are the case, each face, then needle, card, tape, counter, board, horizon, readout, inset
//	added: 2026-12-15
//
//	ft:id=assess.instrument.every_part_of_an_instrument_is_named_in_order
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEveryPartOfAnInstrumentIsNamedInOrder(t *testing.T) {
	_, paths := instrumentTestSubjectPaths(t, instrumentTestEverything())
	want := []string{
		"case", "face-0", "face-1", "hand", "compass", "level", "odo",
		"flip", "ball", "lamp",
		"manifold/case", "manifold/face-0", "manifold/needle",
	}
	if !slices.Equal(paths, want) {
		t.Errorf("part paths are %v, want %v", paths, want)
	}
}

// TestAPlainTachometerHasOnlyItsCaseFaceAndNeedle
//
//	tests: InstrumentSubject
//	behaviour: a tachometer with one face and one needle has three parts and no others
//	anti-test of: TestEveryPartOfAnInstrumentIsNamedInOrder
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_plain_tachometer_has_only_its_case_face_and_needle
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPlainTachometerHasOnlyItsCaseFaceAndNeedle(t *testing.T) {
	_, paths := instrumentTestSubjectPaths(t, instrumentTestTach())
	want := []string{"case", "face-0", "needle"}
	if !slices.Equal(paths, want) {
		t.Errorf("part paths are %v, want %v", paths, want)
	}
}

// TestEachPartsBoundsAreItsBoxOnTheFaceInMetres
//
//	tests: InstrumentSubject
//	behaviour: every kind of part has the upright box worked by hand, in metres and flat at z nought
//	added: 2026-12-15
//
//	ft:id=assess.instrument.each_parts_bounds_are_its_box_on_the_face_in_metres
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEachPartsBoundsAreItsBoxOnTheFaceInMetres(t *testing.T) {
	// Each box is worked from the instrument's millimetres, over 1000.
	want := map[string]maths.Box{
		// the case, radius 50
		"case": instrumentTestBox(-0.050, -0.050, 0.050, 0.050),
		// a face of dial radius 34 at the middle
		"face-0": instrumentTestBox(-0.034, -0.034, 0.034, 0.034),
		// a face of dial radius 8 at (15, -5): x 7 to 23, y -13 to 3
		"face-1": instrumentTestBox(0.007, -0.013, 0.023, 0.003),
		// a needle 30 long about the middle
		"hand": instrumentTestBox(-0.030, -0.030, 0.030, 0.030),
		// a card of radius 10 at (-20, 20): x -30 to -10, y 10 to 30
		"compass": instrumentTestBox(-0.030, 0.010, -0.010, 0.030),
		// a tape 4 wide and 12 tall at (25, -20): x 23 to 27, y -26 to -14
		"level": instrumentTestBox(0.023, -0.026, 0.027, -0.014),
		// a counter of 4 drums 5 wide and 8 tall at (0, -20): the row is
		// 4 times 5, 20 wide: x -10 to 10, y -24 to -16
		"odo": instrumentTestBox(-0.010, -0.024, 0.010, -0.016),
		// a board of 3 cells 6 wide, gaps of 2 between, 9 tall, at (10, 30):
		// the row is 3 times 6 plus 2 times 2, 22 wide: x -1 to 21, y 25.5
		// to 34.5
		"flip": instrumentTestBox(-0.001, 0.0255, 0.021, 0.0345),
		// a horizon of radius 8 at (20, 20): x 12 to 28, y 12 to 28
		"ball": instrumentTestBox(0.012, 0.012, 0.028, 0.028),
		// a readout 12 wide and 6 tall at (30, -10): x 24 to 36, y -13 to -7
		"lamp": instrumentTestBox(0.024, -0.013, 0.036, -0.007),
		// an inset's case, radius 12, moved to (-25, -25)
		"manifold/case": instrumentTestBox(-0.037, -0.037, -0.013, -0.013),
		// its face, dial radius 9, moved to the same place
		"manifold/face-0": instrumentTestBox(-0.034, -0.034, -0.016, -0.016),
		// its needle, 8 long, moved to the same place
		"manifold/needle": instrumentTestBox(-0.033, -0.033, -0.017, -0.017),
	}
	subject, _ := instrumentTestSubjectPaths(t, instrumentTestEverything())
	for path, box := range want {
		part, ok := subject.Part(path)
		if !ok {
			t.Errorf("no part %q", path)
			continue
		}
		if !instrumentTestSameBox(part.Bounds, box) {
			t.Errorf("%q bounds are %v, want %v", path, part.Bounds, box)
		}
	}
	if !instrumentTestSameBox(subject.Bounds(), want["case"]) {
		t.Errorf("subject bounds are %v, want the case's %v",
			subject.Bounds(), want["case"])
	}
}

// TestAWiderReadoutHasAWiderBoxAndNothingElseMoves
//
//	tests: InstrumentSubject
//	behaviour: widening a readout from 12 to 14 widens its box by 2 mm and leaves the level's box as it was
//	anti-test of: TestEachPartsBoundsAreItsBoxOnTheFaceInMetres
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_wider_readout_has_a_wider_box_and_nothing_else_moves
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWiderReadoutHasAWiderBoxAndNothingElseMoves(t *testing.T) {
	// 14 wide at x 30 is x from 23 to 37, y still -13 to -7.
	made := instrumentTestEverything()
	made.Readouts[0].Wide = 14
	subject, _ := instrumentTestSubjectPaths(t, made)
	lamp, _ := subject.Part("lamp")
	if want := instrumentTestBox(0.023, -0.013, 0.037, -0.007); !instrumentTestSameBox(lamp.Bounds, want) {
		t.Errorf("lamp bounds are %v, want %v", lamp.Bounds, want)
	}
	level, _ := subject.Part("level")
	if want := instrumentTestBox(0.023, -0.026, 0.027, -0.014); !instrumentTestSameBox(level.Bounds, want) {
		t.Errorf("level bounds are %v, want %v", level.Bounds, want)
	}
}

// TestARoundCaseHasABoundsOfItsRadiusEachWay
//
//	tests: InstrumentSubject
//	behaviour: a round case of radius 40 has subject bounds of 0.04 m each way, flat at z nought
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_round_case_has_a_bounds_of_its_radius_each_way
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoundCaseHasABoundsOfItsRadiusEachWay(t *testing.T) {
	subject, _ := instrumentTestSubjectPaths(t, instrumentTestTach())
	want := instrumentTestBox(-0.040, -0.040, 0.040, 0.040)
	if !instrumentTestSameBox(subject.Bounds(), want) {
		t.Errorf("bounds are %v, want %v", subject.Bounds(), want)
	}
}

// TestASquareCaseHasABoundsOfItsHalfSides
//
//	tests: InstrumentSubject
//	behaviour: a square case 80 by 60 has subject bounds of 0.04 m along x and 0.03 m along y
//	anti-test of: TestARoundCaseHasABoundsOfItsRadiusEachWay
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_square_case_has_a_bounds_of_its_half_sides
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASquareCaseHasABoundsOfItsHalfSides(t *testing.T) {
	subject, _ := instrumentTestSubjectPaths(t,
		instrumentTestReadouts(instrumentTestLitReadout("ro-a", 0, 10)))
	want := instrumentTestBox(-0.040, -0.030, 0.040, 0.030)
	if !instrumentTestSameBox(subject.Bounds(), want) {
		t.Errorf("bounds are %v, want %v", subject.Bounds(), want)
	}
}

// TestEachPartCarriesItsClusterValue
//
//	tests: InstrumentSubject
//	behaviour: each part's value has the type of the cluster object it stands for, an inset's too
//	added: 2026-12-15
//
//	ft:id=assess.instrument.each_part_carries_its_cluster_value
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEachPartCarriesItsClusterValue(t *testing.T) {
	want := map[string]string{
		"case": "cluster.Instrument", "face-0": "cluster.Face",
		"face-1": "cluster.Face", "hand": "cluster.Needle",
		"compass": "cluster.Card", "level": "cluster.Tape",
		"odo": "cluster.Counter", "flip": "cluster.Board",
		"ball": "cluster.Horizon", "lamp": "cluster.Readout",
		"manifold/case":   "cluster.Instrument",
		"manifold/face-0": "cluster.Face",
		"manifold/needle": "cluster.Needle",
	}
	subject, _ := instrumentTestSubjectPaths(t, instrumentTestEverything())
	for path, typeName := range want {
		part, ok := subject.Part(path)
		if !ok {
			t.Errorf("no part %q", path)
			continue
		}
		if got := fmt.Sprintf("%T", part.Value); got != typeName {
			t.Errorf("%q value is a %s, want a %s", path, got, typeName)
		}
	}
}

// TestACaseIsTheInstrumentItSitsInAndAnInsetsCaseIsTheInset
//
//	tests: InstrumentSubject
//	behaviour: the case's value is the instrument named gauges and the inset's case is the one named manifold
//	anti-test of: TestEachPartCarriesItsClusterValue
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_case_is_the_instrument_it_sits_in_and_an_insets_case_is_the_inset
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACaseIsTheInstrumentItSitsInAndAnInsetsCaseIsTheInset(t *testing.T) {
	subject, _ := instrumentTestSubjectPaths(t, instrumentTestEverything())
	for path, name := range map[string]string{
		"case": "gauges", "manifold/case": "manifold",
	} {
		part, ok := subject.Part(path)
		if !ok {
			t.Errorf("no part %q", path)
			continue
		}
		held, isInstrument := part.Value.(cluster.Instrument)
		if !isInstrument || held.Name != name {
			t.Errorf("%q value is %+v, want the instrument %q",
				path, part.Value, name)
		}
	}
}

// TestAnInstrumentThatDoesNotValidateIsAnErrInstrument
//
//	tests: InstrumentSubject
//	behaviour: a tachometer whose case has no depth gives no subject and an error wrapping ErrInstrument
//	added: 2026-12-15
//
//	ft:id=assess.instrument.an_instrument_that_does_not_validate_is_an_err_instrument
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentThatDoesNotValidateIsAnErrInstrument(t *testing.T) {
	made := instrumentTestTach()
	made.Case.Depth = 0
	subject, err := InstrumentSubject(made)
	if !errors.Is(err, ErrInstrument) {
		t.Errorf("error is %v, want one wrapping ErrInstrument", err)
	}
	if subject != nil {
		t.Errorf("subject is %v, want nil", subject)
	}
}

// TestAnInstrumentThatValidatesMakesASubject
//
//	tests: InstrumentSubject
//	behaviour: the same tachometer with a case 20 deep gives a subject and no error
//	anti-test of: TestAnInstrumentThatDoesNotValidateIsAnErrInstrument
//	added: 2026-12-15
//
//	ft:id=assess.instrument.an_instrument_that_validates_makes_a_subject
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentThatValidatesMakesASubject(t *testing.T) {
	subject, err := InstrumentSubject(instrumentTestTach())
	if err != nil {
		t.Errorf("error is %v, want none", err)
	}
	if subject == nil {
		t.Error("subject is nil")
	}
}

// TestLimitsBelowNoughtAndBackwardsSpansAreErrInstrument
//
//	tests: InstrumentSuite
//	behaviour: a negative or non-finite limit, To before From, or a negative Step is an ErrInstrument
//	added: 2026-12-15
//
//	ft:id=assess.instrument.limits_below_nought_and_backwards_spans_are_err_instrument
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestLimitsBelowNoughtAndBackwardsSpansAreErrInstrument(t *testing.T) {
	const below = -0.1 // picked by the cluster work, 2026-12-15: under nought
	cases := map[string]InstrumentOptions{
		"numeral share below nought": {MinNumeralShare: below},
		"tick gap below nought":      {MinTickGapMM: below},
		"contrast below nought":      {MinContrast: below},
		"numeral share not a number": {MinNumeralShare: math.NaN()},
		"tick gap infinite":          {MinTickGapMM: math.Inf(1)},
		"contrast infinite":          {MinContrast: math.Inf(1)},
		"to before from": {
			From: 5 * time.Second, To: 4 * time.Second,
		},
		"step below nought": {Step: -time.Second},
	}
	for name, opts := range cases {
		if _, err := InstrumentSuite(opts); !errors.Is(err, ErrInstrument) {
			t.Errorf("%s: error is %v, want one wrapping ErrInstrument",
				name, err)
		}
	}
}

// TestLimitsOfNoughtAndAnEmptySpanMakeASuiteOfElevenCriteria
//
//	tests: InstrumentSuite
//	behaviour: limits of nought, From equal to To and no Step make the instrument suite of eleven criteria
//	anti-test of: TestLimitsBelowNoughtAndBackwardsSpansAreErrInstrument
//	added: 2026-12-15
//
//	ft:id=assess.instrument.limits_of_nought_and_an_empty_span_make_a_suite_of_eleven_criteria
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestLimitsOfNoughtAndAnEmptySpanMakeASuiteOfElevenCriteria(t *testing.T) {
	// The criteria are numerals, ticks, strokes, the dial's reach,
	// needles' lengths, needles' travel, parts' places, readouts, contrast,
	// openings and what is seen through them: eleven.
	const criteria = 11
	for name, opts := range map[string]InstrumentOptions{
		"all nought":     {},
		"from equal to":  {From: 5 * time.Second, To: 5 * time.Second},
		"limits to hand": {MinNumeralShare: 0.1, MinTickGapMM: 1, MinContrast: 2},
	} {
		suite, err := InstrumentSuite(opts)
		if err != nil {
			t.Errorf("%s: error is %v, want none", name, err)
			continue
		}
		if suite.Family() != "instrument" {
			t.Errorf("%s: family is %q, want %q",
				name, suite.Family(), "instrument")
		}
		if got := len(suite.Criteria()); got != criteria {
			t.Errorf("%s: %d criteria, want %d", name, got, criteria)
		}
	}
}

// TestASubjectNotMadeByInstrumentSubjectIsAnInvalidSubject
//
//	tests: InstrumentSuite
//	behaviour: assessing a subject made from bare parts gives an error wrapping ErrInvalidSubject
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_subject_not_made_by_instrument_subject_is_an_invalid_subject
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASubjectNotMadeByInstrumentSubjectIsAnInvalidSubject(t *testing.T) {
	suite, err := InstrumentSuite(InstrumentOptions{})
	if err != nil {
		t.Fatalf("InstrumentSuite: %v", err)
	}
	subject, err := SubjectFromParts("bare", []sassess.PartRef{
		{Path: "case", Value: "not an instrument"},
	})
	if err != nil {
		t.Fatalf("SubjectFromParts: %v", err)
	}
	if _, err := suite.Assess(context.Background(), subject); !errors.Is(err, ErrInvalidSubject) {
		t.Errorf("error is %v, want one wrapping ErrInvalidSubject", err)
	}
}

// TestASubjectMadeByInstrumentSubjectIsAssessedWithoutError
//
//	tests: InstrumentSuite
//	behaviour: assessing a subject made by InstrumentSubject gives a report and no error
//	anti-test of: TestASubjectNotMadeByInstrumentSubjectIsAnInvalidSubject
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_subject_made_by_instrument_subject_is_assessed_without_error
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASubjectMadeByInstrumentSubjectIsAssessedWithoutError(t *testing.T) {
	suite, err := InstrumentSuite(instrumentTestOptions())
	if err != nil {
		t.Fatalf("InstrumentSuite: %v", err)
	}
	subject, err := InstrumentSubject(instrumentTestTach())
	if err != nil {
		t.Fatalf("InstrumentSubject: %v", err)
	}
	if _, err := suite.Assess(context.Background(), subject); err != nil {
		t.Errorf("error is %v, want none", err)
	}
}

// instrumentTestInset is an inset named manifold at a place: a round
// case of radius 12 with a face of dial radius 9 and a needle 8 long
// that reads "map", under the scheme given. Picked by the cluster work,
// 2026-12-15, so that it is valid and has no finding of its own: the
// ticks begin at 7, and 0.9 of that, 6.3, is under the needle's 8.
func instrumentTestInset(at artwork.Point, scheme cluster.Scheme) cluster.Inset {
	dial := scale.Dial{
		Radius: 9, MajorLength: 2, MinorLength: 1, Stroke: 0.4,
		NumeralAt: 6, NumeralTall: 1, BandAt: 7, Font: "plain",
		WithNumerals: true,
	}
	return cluster.Inset{At: at, Of: cluster.Instrument{
		Name:   "manifold",
		Scheme: scheme,
		Case:   cluster.Case{Radius: 12, Depth: 10},
		Faces: []cluster.Face{
			{Scale: instrumentTestScale(), Dial: dial},
		},
		Needles: []cluster.Needle{{
			ID: "needle", Signal: "map", Scale: instrumentTestScale(),
			Length: 8, Tail: 2, Width: 1,
		}},
	}}
}

// instrumentTestEverythingBound binds every name the instrument of
// everything reads to nought, but for the fuel, which is the value
// given.
func instrumentTestEverythingBound(fuel float64) cluster.Bound {
	signals := map[string]signal.Signal{}
	for _, name := range []string{
		instrumentTestSignal, "heading", "distance", "s0", "s1", "s2",
		"map",
	} {
		signals[name] = signal.Const(0)
	}
	signals["fuel"] = signal.Const(fuel)
	return cluster.Bound{
		Signals:   signals,
		Attitudes: map[string]signal.AttitudeSignal{"pose": signal.Posed{}},
	}
}

// instrumentTestRoundReadouts is an instrument of nothing but readouts
// in a round case of radius 40 with a bezel of 3, so a part may reach
// 37 from the middle.
func instrumentTestRoundReadouts(readouts ...cluster.Readout) cluster.Instrument {
	made := instrumentTestTach()
	made.Name = "round"
	made.Faces, made.Needles = nil, nil
	made.Readouts = readouts
	return made
}

// TestAReadoutCornerPastARoundFaceIsAWarning
//
//	tests: InstrumentSuite
//	behaviour: in a round case a readout 10 wide at x 34 reaches 39.05 by its corner against 37
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_readout_corner_past_a_round_face_is_a_warning
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAReadoutCornerPastARoundFaceIsAWarning(t *testing.T) {
	// The readout is 10 wide and 4 tall at (34, 0), so its far corner is
	// at (39, 2): 39 squared plus 2 squared is 1525, and its root is
	// 39.0512. A round face allows 40 less 3, 37.
	reach := math.Sqrt(39*39 + 2*2)
	made := instrumentTestRoundReadouts(
		instrumentTestLitReadout("ro-a", 34, 10))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodePartOffFace,
		sassess.SeverityWarning, "ro-a")
	instrumentTestMeasure(t, found.Measurement, reach,
		instrumentTestFaceLimit, false, instrumentTestTolerance)
}

// TestAReadoutCornerInsideARoundFaceIsNotAFinding
//
//	tests: InstrumentSuite
//	behaviour: in a round case a readout 10 wide at x 30 reaches 35.06 by its corner and is not flagged
//	anti-test of: TestAReadoutCornerPastARoundFaceIsAWarning
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_readout_corner_inside_a_round_face_is_not_a_finding
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAReadoutCornerInsideARoundFaceIsNotAFinding(t *testing.T) {
	// The far corner is at (35, 2): 35 squared plus 2 squared is 1229,
	// and its root, 35.06, is under 37.
	made := instrumentTestRoundReadouts(
		instrumentTestLitReadout("ro-a", 30, 10))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodePartOffFace)
}

// TestAnInsetWithASchemeOfItsOwnIsMeasuredInIt
//
//	tests: InstrumentSuite
//	behaviour: an inset in its own low-contrast scheme gets a finding on its own face, in the inset's place
//	added: 2026-12-15
//
//	ft:id=assess.instrument.an_inset_with_a_scheme_of_its_own_is_measured_in_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetWithASchemeOfItsOwnIsMeasuredInIt(t *testing.T) {
	// The inset's middle is at (-15, -15), so its face, at the inset's
	// own middle, is at -0.015 m on each axis in the outer frame.
	const place = -15.0 // picked by the cluster work, 2026-12-15
	made := instrumentTestTach()
	made.Insets = []cluster.Inset{instrumentTestInset(
		artwork.Point{X: place, Y: place},
		instrumentTestScheme(instrumentTestGrey, instrumentTestNearGrey,
			instrumentTestBlack))}
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeContrastLow,
		sassess.SeverityWarning, "manifold/face-0")
	if math.Abs(found.Region.Focus.X-place/1000) > instrumentTestTolerance ||
		math.Abs(found.Region.Focus.Y-place/1000) > instrumentTestTolerance {
		t.Errorf("focus is %v, want -0.015 m on each axis", found.Region.Focus)
	}
}

// TestAnInsetWithNoSchemeTakesTheOneItIsSetInto
//
//	tests: InstrumentSuite
//	behaviour: the same inset with no scheme is measured in the outer scheme and has no contrast finding
//	anti-test of: TestAnInsetWithASchemeOfItsOwnIsMeasuredInIt
//	added: 2026-12-15
//
//	ft:id=assess.instrument.an_inset_with_no_scheme_takes_the_one_it_is_set_into
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetWithNoSchemeTakesTheOneItIsSetInto(t *testing.T) {
	made := instrumentTestTach()
	made.Insets = []cluster.Inset{instrumentTestInset(
		artwork.Point{X: -15, Y: -15}, cluster.Scheme{})}
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeContrastLow)
}

// TestAnInsetReachingPastTheFaceIsAWarning
//
//	tests: InstrumentSuite
//	behaviour: an inset of radius 12 at x 30 reaches 42 against 37 and is a warning on its case
//	added: 2026-12-15
//
//	ft:id=assess.instrument.an_inset_reaching_past_the_face_is_a_warning
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetReachingPastTheFaceIsAWarning(t *testing.T) {
	// The inset is a disc of radius 12 about (30, 0): 30 plus 12 is 42.
	made := instrumentTestTach()
	made.Insets = []cluster.Inset{instrumentTestInset(
		artwork.Point{X: 30}, instrumentTestPlainScheme())}
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodePartOffFace,
		sassess.SeverityWarning, "manifold/case")
	instrumentTestMeasure(t, found.Measurement, 42,
		instrumentTestFaceLimit, false, instrumentTestTolerance)
}

// TestAnInsetWhoseEdgeJustReachesTheFaceIsNotAFinding
//
//	tests: InstrumentSuite
//	behaviour: an inset of radius 12 at x 25 reaches 37, the face's limit, and is not flagged
//	anti-test of: TestAnInsetReachingPastTheFaceIsAWarning
//	added: 2026-12-15
//
//	ft:id=assess.instrument.an_inset_whose_edge_just_reaches_the_face_is_not_a_finding
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetWhoseEdgeJustReachesTheFaceIsNotAFinding(t *testing.T) {
	made := instrumentTestTach()
	made.Insets = []cluster.Inset{instrumentTestInset(
		artwork.Point{X: 25}, instrumentTestPlainScheme())}
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodePartOffFace)
}

// TestADialWithNoTicksHasNoNumeralOrStrokeFinding
//
//	tests: InstrumentSuite
//	behaviour: a scale of bands only prints no ticks, so tiny numeral height and stroke 0 are not flagged
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_dial_with_no_ticks_has_no_numeral_or_stroke_finding
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADialWithNoTicksHasNoNumeralOrStrokeFinding(t *testing.T) {
	// A scale with no Major has no ticks, and so no numerals either.
	made := instrumentTestTach()
	bands := instrumentTestScale()
	bands.Major = 0
	bands.Bands = []scale.Band{
		{From: 0, To: instrumentTestMost, Role: cluster.RoleNormal, Width: 2},
	}
	instrumentTestSetScale(&made, bands)
	made.Faces[0].Dial.NumeralTall = instrumentTestSmallNumeral
	made.Faces[0].Dial.Stroke = 0
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	for _, code := range []string{
		CodeNumeralSmall, CodeStrokeNone, CodeTicksCrowded, CodeTicksMany,
	} {
		instrumentTestNone(t, report, code)
	}
}

// TestTheSameDialWithTicksHasNumeralAndStrokeFindings
//
//	tests: InstrumentSuite
//	behaviour: the same dial with a major step of one is flagged for numerals and for stroke 0
//	anti-test of: TestADialWithNoTicksHasNoNumeralOrStrokeFinding
//	added: 2026-12-15
//
//	ft:id=assess.instrument.the_same_dial_with_ticks_has_numeral_and_stroke_findings
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameDialWithTicksHasNumeralAndStrokeFindings(t *testing.T) {
	made := instrumentTestTach()
	bands := instrumentTestScale()
	bands.Bands = []scale.Band{
		{From: 0, To: instrumentTestMost, Role: cluster.RoleNormal, Width: 2},
	}
	instrumentTestSetScale(&made, bands)
	made.Faces[0].Dial.NumeralTall = instrumentTestSmallNumeral
	made.Faces[0].Dial.Stroke = 0
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestOne(t, report, CodeNumeralSmall,
		sassess.SeverityWarning, instrumentTestFace)
	instrumentTestOne(t, report, CodeStrokeNone,
		sassess.SeverityWarning, instrumentTestFace)
}

// instrumentTestWordsFace is a face of words alone, with a dial that
// would be flagged three ways if it were read: it reaches 39, numerals
// 2 tall on it are a share of 0.051, and its stroke is nought. Picked by
// the cluster work, 2026-12-15.
func instrumentTestWordsFace() cluster.Face {
	return cluster.Face{
		Words: []cluster.Word{{
			Text: "rpm", Font: "plain", Tall: 3,
			At: artwork.Point{Y: -15}, Anchor: artwork.Middle,
		}},
		Dial: scale.Dial{
			Radius: 39, NumeralTall: instrumentTestSmallNumeral,
			WithNumerals: true,
		},
	}
}

// TestAFaceOfWordsAloneIsNotReadAsADial
//
//	tests: InstrumentSuite
//	behaviour: a face with words and no scale has no dial finding, whatever its unread dial says
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_face_of_words_alone_is_not_read_as_a_dial
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFaceOfWordsAloneIsNotReadAsADial(t *testing.T) {
	made := instrumentTestTach()
	made.Faces = append(made.Faces, instrumentTestWordsFace())
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	if got := report.Findings(); len(got) != 0 {
		t.Errorf("want no findings, got %+v", got)
	}
}

// TestTheSameFaceWithAScaleIsReadAsADial
//
//	tests: InstrumentSuite
//	behaviour: the same dial given a scale is flagged for reach, numerals and stroke on its own face
//	anti-test of: TestAFaceOfWordsAloneIsNotReadAsADial
//	added: 2026-12-15
//
//	ft:id=assess.instrument.the_same_face_with_a_scale_is_read_as_a_dial
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameFaceWithAScaleIsReadAsADial(t *testing.T) {
	made := instrumentTestTach()
	printed := instrumentTestWordsFace()
	printed.Scale = instrumentTestScale()
	made.Faces = append(made.Faces, printed)
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	for _, code := range []string{
		CodeMarkOffFace, CodeNumeralSmall, CodeStrokeNone,
	} {
		instrumentTestOne(t, report, code, sassess.SeverityWarning,
			"face-1")
	}
}

// instrumentTestTube is a readout of a screen of one dot that shows
// nothing, as the cluster tests have one. Picked by the cluster work,
// 2026-12-15.
func instrumentTestTube() cluster.Readout {
	return cluster.Readout{
		ID: "screen", Wide: 10, Tall: 5,
		Tube: &display.Tube{
			Screen: screen.Screen{Cols: 1, Rows: 1, Feed: screen.Still{}},
			Width:  10, Height: 5,
		},
	}
}

// TestAReadoutOfATubeIsPassedOver
//
//	tests: InstrumentSuite
//	behaviour: a readout that is a screen has no region finding, since it has no panel
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_readout_of_a_tube_is_passed_over
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAReadoutOfATubeIsPassedOver(t *testing.T) {
	made := instrumentTestReadouts(instrumentTestTube())
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	if got := report.Findings(); len(got) != 0 {
		t.Errorf("want no findings, got %+v", got)
	}
}

// TestAReadoutOfAPanelWithADeadRegionIsFlagged
//
//	tests: InstrumentSuite
//	behaviour: a readout that is a panel with a region no lamp lights is flagged, where a tube is not
//	anti-test of: TestAReadoutOfATubeIsPassedOver
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_readout_of_a_panel_with_a_dead_region_is_flagged
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAReadoutOfAPanelWithADeadRegionIsFlagged(t *testing.T) {
	lamps := instrumentTestLamps(map[string]segment.Value{
		"a": signal.Const(1),
	})
	made := instrumentTestReadouts(instrumentTestTwoRegions(lamps))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestOne(t, report, CodeRegionDead,
		sassess.SeverityAdvisory, "pair")
}

// TestEveryNameOfEveryKindOfPartIsToldWhenNothingIsBound
//
//	tests: InstrumentSuite
//	behaviour: with nothing bound, each part that reads a name is told once for each name, an inset's too
//	added: 2026-12-15
//
//	ft:id=assess.instrument.every_name_of_every_kind_of_part_is_told_when_nothing_is_bound
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEveryNameOfEveryKindOfPartIsToldWhenNothingIsBound(t *testing.T) {
	// The needle reads rpm, the card heading, the tape fuel, the counter
	// distance, the board s0, s1 and s2, the horizon pose and the inset's
	// needle map: nine names, the board's three on one part.
	opts := instrumentTestOptions()
	opts.Bound = cluster.Bound{}
	report := instrumentTestAssess(t, instrumentTestEverything(), opts)
	paths := instrumentTestPaths(report, CodeSignalUnbound)
	slices.Sort(paths)
	want := []string{
		"ball", "compass", "flip", "flip", "flip", "hand", "level",
		"manifold/needle", "odo",
	}
	if !slices.Equal(paths, want) {
		t.Errorf("unbound paths are %v, want %v", paths, want)
	}
}

// TestEveryNameOfEveryKindOfPartBoundIsNotTold
//
//	tests: InstrumentSuite
//	behaviour: with every name bound, no part of any kind is told as unbound
//	anti-test of: TestEveryNameOfEveryKindOfPartIsToldWhenNothingIsBound
//	added: 2026-12-15
//
//	ft:id=assess.instrument.every_name_of_every_kind_of_part_bound_is_not_told
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEveryNameOfEveryKindOfPartBoundIsNotTold(t *testing.T) {
	opts := instrumentTestOptions()
	opts.Bound = instrumentTestEverythingBound(0)
	report := instrumentTestAssess(t, instrumentTestEverything(), opts)
	instrumentTestNone(t, report, CodeSignalUnbound)
}

// TestATapeReadingPastTheTopOfItsScaleIsPegged
//
//	tests: InstrumentSuite
//	behaviour: a tape whose signal is 150 on a scale to 100 is one warning measuring 150 against 100
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_tape_reading_past_the_top_of_its_scale_is_pegged
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATapeReadingPastTheTopOfItsScaleIsPegged(t *testing.T) {
	const fuel = 150.0 // picked by the cluster work, 2026-12-15: over 100
	opts := instrumentTestOptions()
	opts.Bound = instrumentTestEverythingBound(fuel)
	report := instrumentTestAssess(t, instrumentTestEverything(), opts)
	found := instrumentTestOne(t, report, CodeNeedlePegged,
		sassess.SeverityWarning, "level")
	instrumentTestMeasure(t, found.Measurement, fuel, 100, false,
		instrumentTestTolerance)
}

// TestATapeReadingTheTopOfItsScaleIsNotPegged
//
//	tests: InstrumentSuite
//	behaviour: a tape whose signal is 100 on a scale to 100 reaches its end and is not pegged
//	anti-test of: TestATapeReadingPastTheTopOfItsScaleIsPegged
//	added: 2026-12-15
//
//	ft:id=assess.instrument.a_tape_reading_the_top_of_its_scale_is_not_pegged
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATapeReadingTheTopOfItsScaleIsNotPegged(t *testing.T) {
	opts := instrumentTestOptions()
	opts.Bound = instrumentTestEverythingBound(100)
	report := instrumentTestAssess(t, instrumentTestEverything(), opts)
	instrumentTestNone(t, report, CodeNeedlePegged)
}

// instrumentTestCodes is every finding code of the instrument suite.
var instrumentTestCodes = []string{
	CodeNumeralSmall, CodeTicksCrowded, CodeTicksMany, CodeStrokeNone,
	CodeMarkOffFace, CodeNeedleShort, CodeNeedleLong, CodeNeedlePegged,
	CodeSignalUnbound, CodePartOffFace, CodePartsCollide, CodeRegionDead,
	CodeRegionSmall, CodeDigitsOverflow, CodeContrastLow,
	CodeOpeningCrowded, CodeMarkInOpening, CodeBallProud, CodeHorizonBare,
	CodeOpeningPlain, CodeBallDeep,
}

// instrumentTestPromptsPath is where the prompt document for instruments
// is, from the package's directory. Picked by the cluster work,
// 2026-12-15: beside the vehicle assembly prompts.
const instrumentTestPromptsPath = "../doc/instrument-prompts.md"

// instrumentTestPrompts is the text of the prompt document, ending the
// test when it cannot be read.
func instrumentTestPrompts(t *testing.T) string {
	t.Helper()
	text, err := os.ReadFile(instrumentTestPromptsPath)
	if err != nil {
		t.Fatalf("reading the prompt document: %v", err)
	}
	return string(text)
}

// TestInstrumentPromptsNameEveryFindingCode
//
//	tests: InstrumentSuite
//	behaviour: the prompt document names every finding code the suite can give, in backticks
//	added: 2026-12-15
//
//	ft:id=assess.instrument.instrument_prompts_name_every_finding_code
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestInstrumentPromptsNameEveryFindingCode(t *testing.T) {
	text := instrumentTestPrompts(t)
	for _, code := range instrumentTestCodes {
		if !strings.Contains(text, "`"+code+"`") {
			t.Errorf("the prompt document does not name %q", code)
		}
	}
}

// TestInstrumentPromptsNameOnlyWhatExists
//
//	tests: InstrumentSuite
//	behaviour: every code in the prompt document's list of findings is a code the suite can give
//	anti-test of: TestInstrumentPromptsNameEveryFindingCode
//	added: 2026-12-15
//
//	ft:id=assess.instrument.instrument_prompts_name_only_what_exists
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestInstrumentPromptsNameOnlyWhatExists(t *testing.T) {
	// A code is lower case words joined by hyphens, and in the list of
	// findings it opens an item, in backticks, before its severity.
	row := regexp.MustCompile(
		"^- `([a-z]+(-[a-z]+)+)`, (warning|advisory):")
	rows := 0
	for _, line := range strings.Split(instrumentTestPrompts(t), "\n") {
		match := row.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		rows++
		if !slices.Contains(instrumentTestCodes, match[1]) {
			t.Errorf("the list names %q, which is not a finding code",
				match[1])
		}
	}
	if rows != len(instrumentTestCodes) {
		t.Errorf("the list has %d items of codes, want %d", rows,
			len(instrumentTestCodes))
	}
}
