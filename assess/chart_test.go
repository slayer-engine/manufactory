// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/cluster"
	"github.com/slayer-engine/manufactory/cluster/signal"
	"github.com/slayer-engine/ninjafilm/display/artwork"
	sassess "github.com/slayer-engine/scrith/assess"
)

// The sizes the chart tests share, in millimetres. Each was picked by the
// cockpit work, 2026-12-15, unless it says it is defined.
const (
	// chartTestTall is the height of a chart's window. Picked: 4, so a
	// chart set on y nought stands from -2 to 2, like the lit readout.
	chartTestTall = 4.0
	// chartTestLong is a strip's length. Picked: 60, far longer than any
	// window, so that a box as long as the strip would be told from the
	// window's.
	chartTestLong = 60.0
	// chartTestWide is the width of the windows set by the edge or by one
	// another. Picked: 12, so half of it is 6, and the same as the lit
	// readouts the collision tests use.
	chartTestWide = 12.0
	// chartTestEdge is how far a chart 10 wide is centred from the middle
	// to reach the face's limit of 37. Worked by hand: 37 less half of 10.
	chartTestEdge = 32.0
	// chartTestWeb is the plate the suite leaves by default. Defined by
	// the specification of openingCriterion: one millimetre.
	chartTestWeb = 1.0
	// chartTestUnder is a gap just under the web. Picked: 0.9.
	chartTestUnder = 0.9
	// chartTestTen is a chart's width where a window of ten is wanted.
	// Picked: ten, so half of it is five.
	chartTestTen = 10.0
	// chartTestWindowHigh is a window's height in metres. Worked by hand:
	// four millimetres.
	chartTestWindowHigh = 0.004
)

// chartTestOf is a chart on the signal "route-signal", of the window
// size given, centred on x and y, with a strip chartTestLong long. It
// validates in the panel's case.
func chartTestOf(id string, x, y, wide float64) cluster.Chart {
	return cluster.Chart{ID: id, Signal: "route-signal", Per: 1,
		At: artwork.Point{X: x, Y: y}, Wide: wide, Tall: chartTestTall,
		Long: chartTestLong}
}

// chartTestPanel is the square panel of the readout tests, with the
// readouts given and the charts given.
func chartTestPanel(readouts []cluster.Readout,
	charts ...cluster.Chart) cluster.Instrument {
	made := instrumentTestReadouts(readouts...)
	made.Charts = charts
	return made
}

// TestAChartHangingOffTheFaceIsAWarning
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a chart 10 wide centred at x 34 reaches 39 against a limit of 37 and is a warning
//	added: 2026-12-15
//
//	ft:id=assess.chart.a_chart_hanging_off_the_face_is_a_warning
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartHangingOffTheFaceIsAWarning(t *testing.T) {
	// The case is 80 wide with a bezel of 3, so a part may reach 37 along
	// x. The chart's right edge is at 34 plus half of 10, 39.
	const edge = 39.0 // worked: 34 plus half of 10
	made := chartTestPanel(nil, chartTestOf("route", 34, 0, chartTestTen))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodePartOffFace,
		sassess.SeverityWarning, "route")
	instrumentTestMeasure(t, found.Measurement, edge,
		instrumentTestFaceLimit, false, instrumentTestTolerance)
}

// TestAChartWhoseEdgeJustReachesTheFaceIsNotAFinding
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a chart 10 wide centred at x 32 reaches 37, the face's limit, and is not flagged
//	anti-test of: TestAChartHangingOffTheFaceIsAWarning
//	added: 2026-12-15
//
//	ft:id=assess.chart.a_chart_whose_edge_just_reaches_the_face_is_not_a_finding
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartWhoseEdgeJustReachesTheFaceIsNotAFinding(t *testing.T) {
	made := chartTestPanel(nil,
		chartTestOf("route", chartTestEdge, 0, chartTestTen))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodePartOffFace)
}

// TestAChartOverAReadoutCollidesOnceOnTheReadout
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a readout spanning -16 to -4 and a chart -11 to 1 give one collision warning naming both
//	added: 2026-12-15
//
//	ft:id=assess.chart.a_chart_over_a_readout_collides_once_on_the_readout
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartOverAReadoutCollidesOnceOnTheReadout(t *testing.T) {
	// The readout is 12 wide centred at -10, x from -16 to -4, and 4 tall.
	// The chart is 12 wide centred at -5, x from -11 to 1, and 4 tall.
	// The readouts come first among the parts, so the finding is on it.
	made := chartTestPanel(
		[]cluster.Readout{instrumentTestLitReadout("ro-a", -10, 12)},
		chartTestOf("route", -5, 0, chartTestWide))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodePartsCollide,
		sassess.SeverityWarning, "ro-a")
	// The shared box is 7 across, from -11 to -4, and 4 up, from -2 to 2:
	// 28 square millimetres, against a limit of nought.
	instrumentTestMeasure(t, found.Measurement, 28, 0, false,
		instrumentTestTolerance)
	for _, name := range []string{"ro-a", "route"} {
		if !strings.Contains(found.Message, name) {
			t.Errorf("message %q does not name %q", found.Message, name)
		}
	}
}

// TestAChartSharingOnlyAnEdgeWithAReadoutDoesNotCollide
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a readout spanning -16 to -4 and a chart -4 to 8 meet at an edge and give no collision
//	anti-test of: TestAChartOverAReadoutCollidesOnceOnTheReadout
//	added: 2026-12-15
//
//	ft:id=assess.chart.a_chart_sharing_only_an_edge_with_a_readout_does_not_collide
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartSharingOnlyAnEdgeWithAReadoutDoesNotCollide(t *testing.T) {
	// The chart is 12 wide centred at 2, x from -4 to 8: it touches the
	// readout at x of -4 and shares nothing more.
	made := chartTestPanel(
		[]cluster.Readout{instrumentTestLitReadout("ro-a", -10, 12)},
		chartTestOf("route", 2, 0, chartTestWide))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodePartsCollide)
}

// TestAChartsOpeningJustUnderTheWebFromTheFacesEdgeIsCrowded
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a chart window reaching 36.1 on a face reaching 37 is one crowded warning at its middle
//	added: 2026-12-15
//
//	ft:id=assess.chart.a_charts_opening_just_under_the_web_from_the_faces_edge_is_crowded
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartsOpeningJustUnderTheWebFromTheFacesEdgeIsCrowded(
	t *testing.T) {
	// Worked by hand: the face reaches x 37. A window 10 wide about x 31.1
	// has its right edge at 36.1, 0.9 from the face's edge. It is the
	// only opening, so the finding is on it, by the chart's name.
	at := 37 - chartTestUnder - chartTestTen/2
	made := chartTestPanel(nil, chartTestOf("route", at, 0, chartTestTen))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeOpeningCrowded,
		sassess.SeverityWarning, "route")
	instrumentTestMeasure(t, found.Measurement, chartTestUnder,
		chartTestWeb, true, instrumentTestTolerance)
	openingTestFocus(t, found, at, 0)
}

// TestAChartsOpeningExactlyTheWebFromTheFacesEdgeIsNotCrowded
//
//	tests: InstrumentSuite, InstrumentSubject
//	behaviour: a chart window reaching 36 on a face reaching 37 has no crowded finding
//	anti-test of: TestAChartsOpeningJustUnderTheWebFromTheFacesEdgeIsCrowded
//	added: 2026-12-15
//
//	ft:id=assess.chart.a_charts_opening_exactly_the_web_from_the_faces_edge_is_not_crowded
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartsOpeningExactlyTheWebFromTheFacesEdgeIsNotCrowded(
	t *testing.T) {
	// Worked by hand: about x 31 the right edge is 36, and 37 - 36 = 1.
	made := chartTestPanel(nil, chartTestOf("route", 31, 0, chartTestTen))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	instrumentTestNone(t, report, CodeOpeningCrowded)
}

// TestAChartIsAPartAfterTheReadoutsWithTheWindowsBox
//
//	tests: InstrumentSubject
//	behaviour: the chart is a part by its name after the readouts, its box the window's, 10 by 4 at (20, 10)
//	added: 2026-12-15
//
//	ft:id=assess.chart.a_chart_is_a_part_after_the_readouts_with_the_windows_box
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartIsAPartAfterTheReadoutsWithTheWindowsBox(t *testing.T) {
	// Worked by hand: the window is 10 wide and 4 tall about (20, 10), so
	// x runs 15 to 25 and y 8 to 12, which is 0.015 to 0.025 and 0.008 to
	// 0.012 metres.
	made := chartTestPanel(
		[]cluster.Readout{instrumentTestLitReadout("lamp", 0, 6)},
		chartTestOf("route", 20, 10, chartTestTen))
	subject, paths := instrumentTestSubjectPaths(t, made)
	if want := []string{"case", "lamp", "route"}; !slices.Equal(paths,
		want) {
		t.Errorf("parts %v, want %v", paths, want)
	}
	part, _ := subject.Part("route")
	if _, isChart := part.Value.(cluster.Chart); !isChart {
		t.Errorf("the chart's value is a %T, want a Chart", part.Value)
	}
	want := instrumentTestBox(0.015, 0.008, 0.025, 0.012)
	if !instrumentTestSameBox(part.Bounds, want) {
		t.Errorf("route bounds are %v, want %v", part.Bounds, want)
	}
}

// TestAChartsBoxIsNotAsLongAsItsStrip
//
//	tests: InstrumentSubject
//	behaviour: a chart with a strip 60 long and a window 4 tall has a box 4 tall, not 60
//	anti-test of: TestAChartIsAPartAfterTheReadoutsWithTheWindowsBox
//	added: 2026-12-15
//
//	ft:id=assess.chart.a_charts_box_is_not_as_long_as_its_strip
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartsBoxIsNotAsLongAsItsStrip(t *testing.T) {
	// Worked by hand: about y 10 a window 4 tall runs 8 to 12, and a box
	// as long as the strip, 60, would run -20 to 40, or 10 to 70.
	made := chartTestPanel(nil, chartTestOf("route", 20, 10, chartTestTen))
	subject, _ := instrumentTestSubjectPaths(t, made)
	part, _ := subject.Part("route")
	high := part.Bounds.Max.Y - part.Bounds.Min.Y
	if math.Abs(high-chartTestWindowHigh) > instrumentTestTolerance {
		t.Errorf("route box is %v m tall, want %v", high, chartTestWindowHigh)
	}
}

// TestAChartWhoseSignalIsNotBoundIsAnAdvisory
//
//	tests: InstrumentSuite
//	behaviour: a chart reading a signal the options do not bind is one unbound advisory on the chart
//	added: 2026-12-15
//
//	ft:id=assess.chart.a_chart_whose_signal_is_not_bound_is_an_advisory
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartWhoseSignalIsNotBoundIsAnAdvisory(t *testing.T) {
	made := chartTestPanel(nil, chartTestOf("route", 0, 0, chartTestTen))
	report := instrumentTestAssess(t, made, instrumentTestOptions())
	found := instrumentTestOne(t, report, CodeSignalUnbound,
		sassess.SeverityAdvisory, "route")
	if !strings.Contains(found.Message, "route-signal") {
		t.Errorf("message %q does not name the signal", found.Message)
	}
}

// TestAChartWhoseSignalIsBoundIsNotUnbound
//
//	tests: InstrumentSuite
//	behaviour: the same chart with its signal bound to a ramp has no unbound finding
//	anti-test of: TestAChartWhoseSignalIsNotBoundIsAnAdvisory
//	added: 2026-12-15
//
//	ft:id=assess.chart.a_chart_whose_signal_is_bound_is_not_unbound
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartWhoseSignalIsBoundIsNotUnbound(t *testing.T) {
	made := chartTestPanel(nil, chartTestOf("route", 0, 0, chartTestTen))
	opts := instrumentTestOptions()
	opts.Bound = instrumentTestBound(0, 1)
	opts.Bound.Signals["route-signal"] = signal.Const(0)
	report := instrumentTestAssess(t, made, opts)
	instrumentTestNone(t, report, CodeSignalUnbound)
}
