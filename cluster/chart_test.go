// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cluster_test

import (
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/cluster"
	"github.com/slayer-engine/manufactory/cluster/signal"
	"github.com/slayer-engine/ninjafilm/display/artwork"
	"github.com/slayer-engine/scrith/maths"
)

// The chart every chart test starts from, in millimetres. Each number was
// picked by the cockpit work, 2026-12-15, unless it says it is defined.
const (
	// chartPer is how many millimetres of strip one unit of the signal
	// is. Picked: two, so a value is not its own length.
	chartPer = 2.0
	// chartWide and chartTall are the window's size. Picked: 10 by 16,
	// so that the strip's half width is 5 and a window shows 16 mm.
	chartWide = 10.0
	chartTall = 16.0
	// chartLong is the strip's length. Picked: 60, longer than the
	// window by 44, which is as far as the strip may be run.
	chartLong = 60.0
	// chartHalfWide is half the strip's width. Defined: half of chartWide.
	chartHalfWide = 5.0
	// chartLast is how far the strip may be run, being its length less
	// the window's height. Worked by hand: 60 - 16 = 44.
	chartLast = 44.0
	// chartGrid and chartGridStroke are the good chart's grid. Picked:
	// every ten millimetres, and a full stroke of one.
	chartGrid       = 10.0
	chartGridStroke = 1.0
	// chartGlow is the good chart's glow. Picked: three, apart from the
	// one that would be taken for no multiple at all.
	chartGlow = 3.0
	// chartRunWithin is how far a run may be from the one worked by hand.
	// Picked: a picometre, far above rounding of a product of two small
	// numbers and far below any step tried.
	chartRunWithin = 1e-12
	// chartName is the good chart's name. Picked: any name without a
	// stroke, unlike every fixture part's.
	chartName = "route"
)

// chartAt is the place the good chart is set at. Picked by the cockpit
// work, 2026-12-15: off the middle both ways, and well inside the round
// case of 50 mm, 22.4 mm from its middle.
var chartAt = artwork.Point{X: 10, Y: 20}

// chartOver is a signal that runs from nought to ten units over ten
// seconds. Picked by the cockpit work, 2026-12-15: at 2.5 s it is at 2.5
// and at 10 s at ten, both exact in float64, so with a Per of two the
// strip has run 5 mm and 20 mm.
var chartOver = signal.Ramp{From: 0, To: 10, Over: 10 * time.Second}

// chartLine is a route's one line from the strip's start to 40 mm along.
// Picked by the cockpit work, 2026-12-15: it lies on the strip's middle,
// well inside it.
func chartLine() cluster.ChartLine {
	return cluster.ChartLine{From: artwork.Point{X: 0, Y: 0},
		To: artwork.Point{X: 0, Y: 40}, Stroke: 1, Role: cluster.RoleNeedle}
}

// chartGood is a chart that validates in the round case of the fixtures:
// a line, a mark and a word, all on the strip, and a grid and a glow.
func chartGood() cluster.Chart {
	return cluster.Chart{ID: chartName, Signal: instrumentDistance,
		Per: chartPer, At: chartAt, Wide: chartWide, Tall: chartTall,
		Long:  chartLong,
		Lines: []cluster.ChartLine{chartLine()},
		Marks: []cluster.ChartMark{{At: artwork.Point{X: 0, Y: 40},
			Radius: 2, Role: cluster.RoleDanger}},
		Words: []cluster.Word{{Text: "N", Font: instrumentFont,
			Tall: instrumentWordTall, At: artwork.Point{X: 3, Y: 50},
			Anchor: artwork.Start, Role: cluster.RoleInk}},
		Grid: chartGrid, GridStroke: chartGridStroke,
		Ground: cluster.RoleBezel, Ink: cluster.RoleInk, Glow: chartGlow}
}

// chartOn adds the good chart, changed by edit, to the instrument.
func chartOn(made *cluster.Instrument, edit func(*cluster.Chart)) {
	chart := chartGood()
	edit(&chart)
	made.Charts = append(made.Charts, chart)
}

// chartBare empties a chart of what is drawn on its strip, so that its
// size may be changed to a size the drawing would not fit.
func chartBare(chart *cluster.Chart) {
	chart.Lines, chart.Marks, chart.Words = nil, nil, nil
}

// chartNumberRow is a row where a number of the chart is the fault and a
// nearby number is the mending.
func chartNumberRow(name string, set func(*cluster.Chart, float64),
	bad, good float64) instrumentRow {
	return instrumentNumberRow(name,
		func(made *cluster.Instrument, v float64) {
			chartOn(made, func(c *cluster.Chart) { set(c, v) })
		}, bad, good)
}

// chartTextRow is a row where a text of the chart is the fault and a
// nearby text is the mending.
func chartTextRow(name string, set func(*cluster.Chart, string),
	bad, good string) instrumentRow {
	return instrumentTextRow(name,
		func(made *cluster.Instrument, v string) {
			chartOn(made, func(c *cluster.Chart) { set(c, v) })
		}, bad, good)
}

// chartBareRow is a row where a number of the chart that is wrongly
// nought, or too short, is mended, with nothing drawn on the strip.
func chartBareRow(name string, set func(*cluster.Chart, float64),
	bad, good float64) instrumentRow {
	return chartNumberRow(name, func(c *cluster.Chart, v float64) {
		chartBare(c)
		set(c, v)
	}, bad, good)
}

// chartRunTolerance fails the test when a run is not the one wanted.
func chartRunTolerance(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > chartRunWithin {
		t.Errorf("%s: Run is %v, want %v", name, got, want)
	}
}

// chartRunning is a chart of the good sizes, which is all Run reads.
func chartRunning() cluster.Chart {
	return cluster.Chart{Per: chartPer, Tall: chartTall, Long: chartLong}
}

// TestAChartMidStripIsRunByItsValueTimesPer
//
//	tests: Chart.Run
//	behaviour: a value of ten at two millimetres a unit has run twenty millimetres of strip
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_chart_mid_strip_is_run_by_its_value_times_per
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartMidStripIsRunByItsValueTimesPer(t *testing.T) {
	// Worked by hand: Per is 2, so a value of 10 is 20 mm, and 15 is 30
	// mm, and 22 is 44 mm, exactly as far as the strip may be run, 60 less
	// the window's 16.
	chart := chartRunning()
	chartRunTolerance(t, "value 10", chart.Run(10), 20)
	chartRunTolerance(t, "value 15", chart.Run(15), 30)
	chartRunTolerance(t, "value 22", chart.Run(22), chartLast)
}

// TestAChartIsHeldAtTheStartAndTheEndOfItsStrip
//
//	tests: Chart.Run
//	behaviour: a value below nought runs nothing and one past the end runs the strip less the window
//	anti-test of: TestAChartMidStripIsRunByItsValueTimesPer
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_chart_is_held_at_the_start_and_the_end_of_its_strip
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartIsHeldAtTheStartAndTheEndOfItsStrip(t *testing.T) {
	// Worked by hand: -5 times 2 is -10, held to 0. 23 times 2 is 46, held
	// to 44, and 100 times 2 is 200, held to 44.
	chart := chartRunning()
	chartRunTolerance(t, "value -5", chart.Run(-5), 0)
	chartRunTolerance(t, "value 23", chart.Run(23), chartLast)
	chartRunTolerance(t, "value 100", chart.Run(100), chartLast)
}

// TestAChartAtNoughtShowsTheStartOfItsStrip
//
//	tests: Chart.Run
//	behaviour: a value of nought has run nothing, whatever the Per is
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_chart_at_nought_shows_the_start_of_its_strip
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartAtNoughtShowsTheStartOfItsStrip(t *testing.T) {
	// Worked by hand: nought times any Per is nought.
	for _, per := range []float64{chartPer, 1, 100} {
		chart := cluster.Chart{Per: per, Tall: chartTall, Long: chartLong}
		chartRunTolerance(t, "value 0", chart.Run(0), 0)
	}
}

// TestAChartAHairPastNoughtHasStartedToRun
//
//	tests: Chart.Run
//	behaviour: a value of a half has run one millimetre and one of a thousandth two thousandths
//	anti-test of: TestAChartAtNoughtShowsTheStartOfItsStrip
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_chart_a_hair_past_nought_has_started_to_run
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartAHairPastNoughtHasStartedToRun(t *testing.T) {
	// Worked by hand: 0.5 times 2 is 1, and 0.001 times 2 is 0.002.
	chart := chartRunning()
	chartRunTolerance(t, "value 0.5", chart.Run(0.5), 1)
	chartRunTolerance(t, "value 0.001", chart.Run(0.001), 0.002)
}

// chartNameRows are faults of a chart's name.
func chartNameRows() []instrumentRow {
	set := func(c *cluster.Chart, v string) { c.ID = v }
	return []instrumentRow{
		chartTextRow("a chart with no name", set, "", chartName),
		chartTextRow("a chart with a stroke in its name", set, "ro/ute",
			chartName),
		chartTextRow("a chart with a needle's name", set, instrumentHand,
			chartName),
		{name: "two charts of one name",
			bad: func(made *cluster.Instrument) {
				chartOn(made, func(*cluster.Chart) {})
				chartOn(made, func(*cluster.Chart) {})
			},
			good: func(made *cluster.Instrument) {
				chartOn(made, func(*cluster.Chart) {})
				chartOn(made, func(c *cluster.Chart) { c.ID = "route-2" })
			}},
	}
}

// TestAChartWithNoNameOrASharedNameIsRefused
//
//	tests: Instrument.Validate
//	behaviour: a chart with no name, a stroke in it or a name a needle or another chart has is refused
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_chart_with_no_name_or_a_shared_name_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartWithNoNameOrASharedNameIsRefused(t *testing.T) {
	instrumentExpectRefused(t, chartNameRows())
}

// TestAChartWithAGoodUniqueNameIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: the same charts named without a stroke and each name once are accepted
//	anti-test of: TestAChartWithNoNameOrASharedNameIsRefused
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_chart_with_a_good_unique_name_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartWithAGoodUniqueNameIsAccepted(t *testing.T) {
	instrumentExpectAccepted(t, chartNameRows())
}

// chartPlaceRows are faults of a chart's place: just beyond the edge of
// the round case on the x axis, against exactly on the edge.
func chartPlaceRows() []instrumentRow {
	return []instrumentRow{chartNumberRow("a chart's place",
		func(c *cluster.Chart, v float64) {
			c.At = artwork.Point{X: v}
		}, instrumentBeyond, instrumentRadius)}
}

// TestAChartSetOutsideTheCaseIsRefused
//
//	tests: Instrument.Validate
//	behaviour: a chart whose place is just past the case's edge is refused
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_chart_set_outside_the_case_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartSetOutsideTheCaseIsRefused(t *testing.T) {
	instrumentExpectRefused(t, chartPlaceRows())
}

// TestAChartSetInsideTheCaseOrOnItsEdgeIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: a chart whose place is exactly on the case's edge is accepted
//	anti-test of: TestAChartSetOutsideTheCaseIsRefused
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_chart_set_inside_the_case_or_on_its_edge_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartSetInsideTheCaseOrOnItsEdgeIsAccepted(t *testing.T) {
	instrumentExpectAccepted(t, chartPlaceRows())
}

// chartSizeRows are faults of a chart's sizes. Each bad number is
// nought, below nought or not finite where it must be above nought, and
// each good one is the smallest size tried, or the window's height for a
// strip's length, which may not be shorter than that.
func chartSizeRows() []instrumentRow {
	wide := func(c *cluster.Chart, v float64) { c.Wide = v }
	tall := func(c *cluster.Chart, v float64) { c.Tall = v }
	long := func(c *cluster.Chart, v float64) { c.Long = v }
	per := func(c *cluster.Chart, v float64) { c.Per = v }
	return []instrumentRow{
		chartBareRow("a chart's Wide of nought", wide, 0, instrumentLeast),
		chartBareRow("a chart's Wide below nought", wide,
			instrumentNegative, instrumentLeast),
		chartBareRow("a chart's Wide that is not a number", wide,
			math.NaN(), instrumentLeast),
		chartBareRow("a chart's Wide that is infinite", wide,
			math.Inf(1), instrumentLeast),
		chartNumberRow("a chart's Tall of nought", tall, 0,
			instrumentLeast),
		chartNumberRow("a chart's Tall below nought", tall,
			instrumentNegative, instrumentLeast),
		chartNumberRow("a chart's Tall that is not a number", tall,
			math.NaN(), instrumentLeast),
		chartNumberRow("a chart's Tall that is infinite", tall,
			math.Inf(1), instrumentLeast),
		chartBareRow("a chart's Long of nought", long, 0, chartTall),
		chartBareRow("a chart's Long that is not a number", long,
			math.NaN(), chartTall),
		chartBareRow("a chart's Long that is infinite", long,
			math.Inf(1), chartLong),
		chartBareRow("a chart's Long just below its Tall", long,
			chartTall-instrumentOver, chartTall),
		chartNumberRow("a chart's Per of nought", per, 0, instrumentLeast),
		chartNumberRow("a chart's Per below nought", per,
			instrumentNegative, instrumentLeast),
		chartNumberRow("a chart's Per that is not a number", per,
			math.NaN(), instrumentLeast),
		chartNumberRow("a chart's Per that is infinite", per,
			math.Inf(1), instrumentLeast),
	}
}

// TestAChartWithASizeThatIsNotAboveNoughtOrALongShorterThanTallIsRefused
//
//	tests: Instrument.Validate
//	behaviour: a Wide, Tall, Long or Per not finite and above nought, or a Long under its Tall, is refused
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_chart_with_a_size_that_is_not_above_nought_or_a_long_shorter_than_tall_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartWithASizeThatIsNotAboveNoughtOrALongShorterThanTallIsRefused(
	t *testing.T) {
	instrumentExpectRefused(t, chartSizeRows())
}

// TestAChartOfAMicronOrOfALongEqualToItsTallIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: the same sizes at a micron, and a Long just as tall as the window, are accepted
//	anti-test of: TestAChartWithASizeThatIsNotAboveNoughtOrALongShorterThanTallIsRefused
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_chart_of_a_micron_or_of_a_long_equal_to_its_tall_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartOfAMicronOrOfALongEqualToItsTallIsAccepted(t *testing.T) {
	instrumentExpectAccepted(t, chartSizeRows())
}

// chartNonNegativeRows are faults of the numbers that may be nought: the
// glow, the grid, and the grid's stroke, which is only read with a grid.
func chartNonNegativeRows() []instrumentRow {
	glow := func(c *cluster.Chart, v float64) { c.Glow = v }
	grid := func(c *cluster.Chart, v float64) { c.Grid = v }
	stroke := func(c *cluster.Chart, v float64) { c.GridStroke = v }
	return []instrumentRow{
		chartNumberRow("a chart's Glow below nought", glow,
			instrumentNegative, 0),
		chartNumberRow("a chart's Glow that is not a number", glow,
			math.NaN(), 0),
		chartNumberRow("a chart's Glow that is infinite", glow,
			math.Inf(1), 0),
		chartNumberRow("a chart's Grid below nought", grid,
			instrumentNegative, 0),
		chartNumberRow("a chart's Grid that is not a number", grid,
			math.NaN(), 0),
		chartNumberRow("a chart's Grid that is infinite", grid,
			math.Inf(1), 0),
		chartNumberRow("a grid's stroke of nought", stroke, 0,
			instrumentLeast),
		chartNumberRow("a grid's stroke below nought", stroke,
			instrumentNegative, instrumentLeast),
		chartNumberRow("a grid's stroke that is not a number", stroke,
			math.NaN(), instrumentLeast),
		{name: "a grid's stroke below nought with a grid",
			bad: func(made *cluster.Instrument) {
				chartOn(made, func(c *cluster.Chart) {
					c.Grid, c.GridStroke = chartGrid, instrumentNegative
				})
			},
			good: func(made *cluster.Instrument) {
				chartOn(made, func(c *cluster.Chart) {
					c.Grid, c.GridStroke = 0, instrumentNegative
				})
			}},
	}
}

// TestAChartWithAGlowOrAGridBelowNoughtOrAGridWithNoStrokeIsRefused
//
//	tests: Instrument.Validate
//	behaviour: a Glow or a Grid below nought or not finite, or a grid with no stroke above nought, is refused
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_chart_with_a_glow_or_a_grid_below_nought_or_a_grid_with_no_stroke_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartWithAGlowOrAGridBelowNoughtOrAGridWithNoStrokeIsRefused(
	t *testing.T) {
	instrumentExpectRefused(t, chartNonNegativeRows())
}

// TestAChartWithNoGlowAndNoGridOrAGridWithAStrokeIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: a Glow or a Grid of nought, a grid with a micron of stroke, and a stroke with no grid, are accepted
//	anti-test of: TestAChartWithAGlowOrAGridBelowNoughtOrAGridWithNoStrokeIsRefused
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_chart_with_no_glow_and_no_grid_or_a_grid_with_a_stroke_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartWithNoGlowAndNoGridOrAGridWithAStrokeIsAccepted(
	t *testing.T) {
	instrumentExpectAccepted(t, chartNonNegativeRows())
}

// chartThickRows are faults of the stroke of a line and the radius of a
// mark, each of which must be above nought.
func chartThickRows() []instrumentRow {
	stroke := func(c *cluster.Chart, v float64) { c.Lines[0].Stroke = v }
	radius := func(c *cluster.Chart, v float64) { c.Marks[0].Radius = v }
	return []instrumentRow{
		chartNumberRow("a line's stroke of nought", stroke, 0,
			instrumentLeast),
		chartNumberRow("a line's stroke below nought", stroke,
			instrumentNegative, instrumentLeast),
		chartNumberRow("a line's stroke that is not a number", stroke,
			math.NaN(), instrumentLeast),
		chartNumberRow("a mark's radius of nought", radius, 0,
			instrumentLeast),
		chartNumberRow("a mark's radius below nought", radius,
			instrumentNegative, instrumentLeast),
		chartNumberRow("a mark's radius that is not a number", radius,
			math.NaN(), instrumentLeast),
	}
}

// TestALineWithNoStrokeOrAMarkWithNoRadiusIsRefused
//
//	tests: Instrument.Validate
//	behaviour: a line's Stroke or a mark's Radius that is not finite and above nought is refused
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_line_with_no_stroke_or_a_mark_with_no_radius_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALineWithNoStrokeOrAMarkWithNoRadiusIsRefused(t *testing.T) {
	instrumentExpectRefused(t, chartThickRows())
}

// TestALineOrAMarkOfAMicronIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: a line with a micron of Stroke and a mark with a micron of Radius are accepted
//	anti-test of: TestALineWithNoStrokeOrAMarkWithNoRadiusIsRefused
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_line_or_a_mark_of_a_micron_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALineOrAMarkOfAMicronIsAccepted(t *testing.T) {
	instrumentExpectAccepted(t, chartThickRows())
}

// chartStripRows are faults of where a thing is drawn: each line end,
// mark and word is tried just past the strip's side, past its start and
// past its end, and not finite, against a place exactly on the strip.
// The strip is 10 wide, so x is within 5 either side, and 60 long.
func chartStripRows() []instrumentRow {
	setters := []struct {
		name string
		set  func(*cluster.Chart, artwork.Point)
	}{
		{"a line's From", func(c *cluster.Chart, p artwork.Point) {
			c.Lines[0].From = p
		}},
		{"a line's To", func(c *cluster.Chart, p artwork.Point) {
			c.Lines[0].To = p
		}},
		{"a mark's place", func(c *cluster.Chart, p artwork.Point) {
			c.Marks[0].At = p
		}},
		{"a word's place", func(c *cluster.Chart, p artwork.Point) {
			c.Words[0].At = p
		}},
	}
	tries := []struct {
		name      string
		bad, good artwork.Point
	}{
		{"just past the right side", artwork.Point{X: chartHalfWide + 0.01, Y: 20},
			artwork.Point{X: chartHalfWide, Y: 20}},
		{"just past the left side", artwork.Point{X: -chartHalfWide - 0.01, Y: 20},
			artwork.Point{X: -chartHalfWide, Y: 20}},
		{"just before the start", artwork.Point{X: 0, Y: -0.01},
			artwork.Point{X: 0, Y: 0}},
		{"just past the end", artwork.Point{X: 0, Y: chartLong + 0.01},
			artwork.Point{X: 0, Y: chartLong}},
		{"at x not a number", artwork.Point{X: math.NaN(), Y: 20},
			artwork.Point{X: 0, Y: 20}},
		{"at y infinite", artwork.Point{X: 0, Y: math.Inf(1)},
			artwork.Point{X: 0, Y: chartLong}},
		{"at x infinite below", artwork.Point{X: math.Inf(-1), Y: 20},
			artwork.Point{X: 0, Y: 20}},
	}
	var rows []instrumentRow
	for _, thing := range setters {
		for _, try := range tries {
			rows = append(rows, instrumentRow{
				name: thing.name + " " + try.name,
				bad: func(made *cluster.Instrument) {
					chartOn(made, func(c *cluster.Chart) {
						thing.set(c, try.bad)
					})
				},
				good: func(made *cluster.Instrument) {
					chartOn(made, func(c *cluster.Chart) {
						thing.set(c, try.good)
					})
				}})
		}
	}
	return rows
}

// TestAThingDrawnOffTheStripOrNotFinitelyIsRefused
//
//	tests: Instrument.Validate
//	behaviour: a line end, mark or word placed off the strip, or not at a finite place, is refused
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_thing_drawn_off_the_strip_or_not_finitely_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAThingDrawnOffTheStripOrNotFinitelyIsRefused(t *testing.T) {
	instrumentExpectRefused(t, chartStripRows())
}

// TestAThingDrawnOnTheEdgeOfTheStripIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: the same line ends, marks and words exactly on the strip's sides, start and end are accepted
//	anti-test of: TestAThingDrawnOffTheStripOrNotFinitelyIsRefused
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_thing_drawn_on_the_edge_of_the_strip_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAThingDrawnOnTheEdgeOfTheStripIsAccepted(t *testing.T) {
	instrumentExpectAccepted(t, chartStripRows())
}

// chartRoleRows are faults of a role a chart asks for, against a role
// the fixture scheme has.
func chartRoleRows() []instrumentRow {
	return []instrumentRow{
		chartTextRow("a line's role", func(c *cluster.Chart, v string) {
			c.Lines[0].Role = v
		}, instrumentNoRole, cluster.RoleNeedle),
		chartTextRow("a mark's role", func(c *cluster.Chart, v string) {
			c.Marks[0].Role = v
		}, instrumentNoRole, cluster.RoleNeedle),
		chartTextRow("a word's role", func(c *cluster.Chart, v string) {
			c.Words[0].Role = v
		}, instrumentNoRole, cluster.RoleNeedle),
		chartTextRow("a chart's ground", func(c *cluster.Chart, v string) {
			c.Ground = v
		}, instrumentNoRole, cluster.RoleNeedle),
		chartTextRow("a chart's ink", func(c *cluster.Chart, v string) {
			c.Ink = v
		}, instrumentNoRole, cluster.RoleNeedle),
	}
}

// TestAChartThatAsksForARoleTheSchemeLacksIsRefused
//
//	tests: Instrument.Validate
//	behaviour: a chart's Ground or Ink, or a line's, mark's or word's role, that the scheme lacks is refused
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_chart_that_asks_for_a_role_the_scheme_lacks_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartThatAsksForARoleTheSchemeLacksIsRefused(t *testing.T) {
	instrumentExpectRefused(t, chartRoleRows())
}

// TestAChartThatAsksForARoleTheSchemeHasIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: the same chart asking for the needle role, which the scheme has, is accepted
//	anti-test of: TestAChartThatAsksForARoleTheSchemeLacksIsRefused
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_chart_that_asks_for_a_role_the_scheme_has_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartThatAsksForARoleTheSchemeHasIsAccepted(t *testing.T) {
	instrumentExpectAccepted(t, chartRoleRows())
}

// TestAChartThatNamesNoSignalIsRefused
//
//	tests: Instrument.Validate
//	behaviour: a chart with an empty Signal is refused
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_chart_that_names_no_signal_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartThatNamesNoSignalIsRefused(t *testing.T) {
	instrumentExpectRefused(t, []instrumentRow{chartTextRow(
		"a chart's signal", func(c *cluster.Chart, v string) { c.Signal = v },
		"", instrumentDistance)})
}

// TestAChartThatNamesItsSignalIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: the same chart naming the distance signal is accepted
//	anti-test of: TestAChartThatNamesNoSignalIsRefused
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_chart_that_names_its_signal_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartThatNamesItsSignalIsAccepted(t *testing.T) {
	instrumentExpectAccepted(t, []instrumentRow{chartTextRow(
		"a chart's signal", func(c *cluster.Chart, v string) { c.Signal = v },
		"", instrumentDistance)})
}

// chartWordRows are faults of a word on a chart, as a face's words are
// faulted: no text, no height above nought, an anchor artwork lacks.
func chartWordRows() []instrumentRow {
	text := func(c *cluster.Chart, v string) { c.Words[0].Text = v }
	tall := func(c *cluster.Chart, v float64) { c.Words[0].Tall = v }
	anchor := func(c *cluster.Chart, v float64) {
		c.Words[0].Anchor = artwork.Anchor(v)
	}
	return []instrumentRow{
		chartTextRow("a word with no text", text, "", "N"),
		chartNumberRow("a word's Tall of nought", tall, 0, instrumentLeast),
		chartNumberRow("a word's Tall that is not a number", tall,
			math.NaN(), instrumentLeast),
		chartNumberRow("a word's anchor of nought", anchor, 0,
			float64(artwork.Start)),
		chartNumberRow("a word's anchor past the end", anchor,
			float64(artwork.End)+1, float64(artwork.End)),
	}
}

// TestAWordOnAChartThatCannotBePrintedIsRefused
//
//	tests: Instrument.Validate
//	behaviour: a chart's word with no text, no height above nought or an anchor artwork lacks is refused
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_word_on_a_chart_that_cannot_be_printed_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWordOnAChartThatCannotBePrintedIsRefused(t *testing.T) {
	instrumentExpectRefused(t, chartWordRows())
}

// TestAWordOnAChartThatCanBePrintedIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: the same words with text, a micron of height and the first or last anchor are accepted
//	anti-test of: TestAWordOnAChartThatCannotBePrintedIsRefused
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_word_on_a_chart_that_can_be_printed_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWordOnAChartThatCanBePrintedIsAccepted(t *testing.T) {
	instrumentExpectAccepted(t, chartWordRows())
}

// chartAlone is the good chart, and nothing else on an instrument.
func chartAlone() cluster.Instrument {
	made := instrumentGood()
	made.Faces, made.Needles = nil, nil
	chartOn(&made, func(*cluster.Chart) {})
	return made
}

// TestAnInstrumentWithOnlyAChartOnItIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: an instrument with a chart and no face, moving part, readout or inset has something on it
//	added: 2026-12-15
//
//	ft:id=cluster.chart.an_instrument_with_only_a_chart_on_it_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentWithOnlyAChartOnItIsAccepted(t *testing.T) {
	instrumentAccepted(t, "a chart alone", chartAlone().Validate())
}

// TestAnInstrumentWithAnEmptyListOfChartsAndNothingElseIsRefused
//
//	tests: Instrument.Validate
//	behaviour: an instrument whose only chart list is empty has nothing on it
//	anti-test of: TestAnInstrumentWithOnlyAChartOnItIsAccepted
//	added: 2026-12-15
//
//	ft:id=cluster.chart.an_instrument_with_an_empty_list_of_charts_and_nothing_else_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentWithAnEmptyListOfChartsAndNothingElseIsRefused(
	t *testing.T) {
	made := chartAlone()
	made.Charts = []cluster.Chart{}
	instrumentRefused(t, "no chart", made.Validate())
}

// TestNeedsIncludesTheSignalOfAChart
//
//	tests: Instrument.Needs
//	behaviour: a chart's signal is listed with the needle's, each once, in the order of the alphabet
//	added: 2026-12-15
//
//	ft:id=cluster.chart.needs_includes_the_signal_of_a_chart
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNeedsIncludesTheSignalOfAChart(t *testing.T) {
	// Worked by hand: the tachometer's needle reads rpm and the chart
	// reads distance. A second chart on distance is the same name again.
	// In the order of the alphabet: distance, rpm.
	made := instrumentGood()
	chartOn(&made, func(*cluster.Chart) {})
	chartOn(&made, func(c *cluster.Chart) { c.ID = "route-2" })
	signals, attitudes := made.Needs()
	if want := []string{instrumentDistance, instrumentRPM}; !slices.Equal(
		signals, want) {
		t.Errorf("signals %v, want %v", signals, want)
	}
	if len(attitudes) != 0 {
		t.Errorf("attitudes %v, want none", attitudes)
	}
}

// TestNeedsLeavesOutTheSignalOfAChartThatIsNotThere
//
//	tests: Instrument.Needs
//	behaviour: without the chart the tachometer needs only the rpm
//	anti-test of: TestNeedsIncludesTheSignalOfAChart
//	added: 2026-12-15
//
//	ft:id=cluster.chart.needs_leaves_out_the_signal_of_a_chart_that_is_not_there
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNeedsLeavesOutTheSignalOfAChartThatIsNotThere(t *testing.T) {
	signals, _ := instrumentGood().Needs()
	if want := []string{instrumentRPM}; !slices.Equal(signals, want) {
		t.Errorf("signals %v, want %v", signals, want)
	}
}

// chartBound is the signals the good tachometer and its chart read: the
// needle's rpm held at nought and the distance as given.
func chartBound(distance signal.Signal) cluster.Bound {
	return cluster.Bound{Signals: map[string]signal.Signal{
		instrumentRPM: signal.Const(0), instrumentDistance: distance}}
}

// chartMade is the good tachometer with the good chart on it.
func chartMade() cluster.Instrument {
	made := instrumentGood()
	chartOn(&made, func(*cluster.Chart) {})
	return made
}

// chartPose is the pose of the chart's mover at a time, for the signal
// given, or a failed test.
func chartPose(t *testing.T, distance signal.Signal,
	at time.Duration) maths.Subspace {
	t.Helper()
	movers := instrumentJoints(t, chartMade(), chartBound(distance))
	return instrumentMover(t, movers, chartName).At(at)
}

// TestAChartHasAMoverUnderItsNameThatRunsTheStripAlongY
//
//	tests: Instrument.Joints
//	behaviour: the chart's mover is at its Run of the signal, in metres, up y, and is not turned
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_chart_has_a_mover_under_its_name_that_runs_the_strip_along_y
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartHasAMoverUnderItsNameThatRunsTheStripAlongY(t *testing.T) {
	// Worked by hand: the signal is 0 at the start, 2.5 at 2.5 s and 10 at
	// 10 s, and Per is 2 mm a unit, so the strip has run 0, 5 and 20 mm,
	// which is 0, 0.005 and 0.02 metres up y. The needle's joint is there
	// as well, so there are two movers.
	movers := instrumentJoints(t, chartMade(), chartBound(chartOver))
	if len(movers) != 2 {
		t.Errorf("there are %d joints, want the needle's and the chart's",
			len(movers))
	}
	for _, row := range []struct {
		at   time.Duration
		want float64
	}{{0, 0}, {2500 * time.Millisecond, 0.005}, {10 * time.Second, 0.02}} {
		pose := instrumentMover(t, movers, chartName).At(row.at)
		instrumentSends(t, "run", pose, instrumentOrigin,
			maths.Vec{Y: row.want}, instrumentSlideWithin)
		instrumentFaces(t, "run", pose, instrumentUp, instrumentUp,
			instrumentPoseWithin)
	}
}

// TestAChartsMoverHoldsTheStripAtItsStartAndItsEnd
//
//	tests: Instrument.Joints
//	behaviour: a signal below nought poses the chart at nothing, and one past the end at the strip less the window
//	anti-test of: TestAChartHasAMoverUnderItsNameThatRunsTheStripAlongY
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_charts_mover_holds_the_strip_at_its_start_and_its_end
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartsMoverHoldsTheStripAtItsStartAndItsEnd(t *testing.T) {
	// Worked by hand: a value of -5 is -10 mm, held to nought. A value of
	// 100 is 200 mm, held to 60 less 16, 44 mm, which is 0.044 metres.
	instrumentSends(t, "below nought",
		chartPose(t, signal.Const(-5), instrumentWhen), instrumentOrigin,
		maths.Vec{}, instrumentSlideWithin)
	instrumentSends(t, "past the end",
		chartPose(t, signal.Const(100), instrumentWhen), instrumentOrigin,
		maths.Vec{Y: 0.044}, instrumentSlideWithin)
}

// TestAChartWhoseSignalIsNotBoundIsRefusedByJoints
//
//	tests: Instrument.Joints
//	behaviour: a chart reading a signal that is not bound, or is bound to nil, is an ErrCluster naming it
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_chart_whose_signal_is_not_bound_is_refused_by_joints
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartWhoseSignalIsNotBoundIsRefusedByJoints(t *testing.T) {
	for name, bound := range map[string]cluster.Bound{
		"unbound": instrumentBind(map[string]float64{instrumentRPM: 0}),
		"nil":     chartBound(nil),
	} {
		_, err := chartMade().Joints(bound)
		instrumentRefused(t, name, err)
		if err != nil && !strings.Contains(err.Error(),
			`"`+instrumentDistance+`"`) {
			t.Errorf("%s: error %q does not name the signal", name, err)
		}
	}
}

// TestAChartWhoseSignalIsBoundHasItsJoints
//
//	tests: Instrument.Joints
//	behaviour: the same chart with its signal bound gives its joints and no error
//	anti-test of: TestAChartWhoseSignalIsNotBoundIsRefusedByJoints
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_chart_whose_signal_is_bound_has_its_joints
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartWhoseSignalIsBoundHasItsJoints(t *testing.T) {
	_, err := chartMade().Joints(chartBound(chartOver))
	instrumentAccepted(t, "bound", err)
}

// chartOpeningMade is the full instrument with the good chart on it.
func chartOpeningMade() cluster.Instrument {
	made := instrumentFull()
	chartOn(&made, func(*cluster.Chart) {})
	return made
}

// chartNames is the names of openings, in order.
func chartNames(holes []cluster.Opening) []string {
	names := make([]string, len(holes))
	for i, hole := range holes {
		names[i] = hole.ID
	}
	return names
}

// TestAChartsOpeningComesAfterTheReadoutsAndBeforeTheHorizons
//
//	tests: Instrument.Openings
//	behaviour: the openings run readout, chart, horizon, counter and inset
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_charts_opening_comes_after_the_readouts_and_before_the_horizons
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartsOpeningComesAfterTheReadoutsAndBeforeTheHorizons(
	t *testing.T) {
	// The full instrument has a readout "lamps", a horizon "horizon", a
	// counter "odo" and an inset "manifold"; the chart "route" comes
	// after the readout and before the horizon, as Openings says.
	got := chartNames(chartOpeningMade().Openings())
	want := []string{"lamps", chartName, "horizon", "odo", "manifold"}
	if !slices.Equal(got, want) {
		t.Errorf("openings %v, want %v", got, want)
	}
}

// TestWithNoChartThereIsNoOpeningForOne
//
//	tests: Instrument.Openings
//	behaviour: the same instrument with no chart has the other four openings in their order
//	anti-test of: TestAChartsOpeningComesAfterTheReadoutsAndBeforeTheHorizons
//	added: 2026-12-15
//
//	ft:id=cluster.chart.with_no_chart_there_is_no_opening_for_one
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestWithNoChartThereIsNoOpeningForOne(t *testing.T) {
	got := chartNames(instrumentFull().Openings())
	want := []string{"lamps", "horizon", "odo", "manifold"}
	if !slices.Equal(got, want) {
		t.Errorf("openings %v, want %v", got, want)
	}
}

// chartOpeningOf is the opening of the good chart, alone on an
// instrument, or a failed test.
func chartOpeningOf(t *testing.T) cluster.Opening {
	t.Helper()
	holes := chartAlone().Openings()
	if len(holes) != 1 {
		t.Fatalf("there are %d openings, want one", len(holes))
	}
	return holes[0]
}

// TestAChartsOpeningIsSquareAndAsBigAsItsWindowAtItsPlace
//
//	tests: Instrument.Openings
//	behaviour: a chart's opening has its name, its place, its Wide and Tall and no radius
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_charts_opening_is_square_and_as_big_as_its_window_at_its_place
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartsOpeningIsSquareAndAsBigAsItsWindowAtItsPlace(t *testing.T) {
	want := cluster.Opening{ID: chartName, At: chartAt, Wide: chartWide,
		Tall: chartTall}
	if got := chartOpeningOf(t); got != want {
		t.Errorf("opening %+v, want %+v", got, want)
	}
}

// TestAChartsOpeningIsNotAsLongAsItsStripOrRound
//
//	tests: Instrument.Openings
//	behaviour: a chart's opening covers its window's edge and corner and nothing past them or at the strip's length
//	anti-test of: TestAChartsOpeningIsSquareAndAsBigAsItsWindowAtItsPlace
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_charts_opening_is_not_as_long_as_its_strip_or_round
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartsOpeningIsNotAsLongAsItsStripOrRound(t *testing.T) {
	// Worked by hand: the opening is 10 by 16 about (10, 20), so its
	// edges are at x 5 and 15 and y 12 and 28. The corner (15, 28) is
	// covered, as a round opening of any radius that held the edge
	// middles would not hold it. A hundredth past the top, or 40 above
	// the middle, where a strip of 60 would reach, is not covered.
	hole := chartOpeningOf(t)
	at := func(x, y float64) artwork.Point { return artwork.Point{X: x, Y: y} }
	for _, place := range []artwork.Point{at(15, 28), at(5, 12), at(10, 28)} {
		if !hole.Covers(place) {
			t.Errorf("the opening does not cover %v", place)
		}
	}
	for _, place := range []artwork.Point{at(15.01, 20), at(10, 28.01),
		at(10, 50)} {
		if hole.Covers(place) {
			t.Errorf("the opening covers %v", place)
		}
	}
}

// chartYAML is a chart written as a profile writes it, with a line, a
// mark, a word and a grid. Picked by the cockpit work, 2026-12-15.
const chartYAML = `name: tach
charts:
  - id: route
    signal: distance
    per: 2
    at: {x: 10, y: 20}
    wide: 10
    tall: 16
    long: 60
    lines:
      - {from: {x: 0, y: 0}, to: {x: 0, y: 40}, stroke: 1, role: needle}
    marks:
      - {at: {x: 0, y: 40}, radius: 2, role: danger}
    words:
      - {text: N, font: plain, tall: 4, at: {x: 3, y: 50}, anchor: 1, role: ink}
    grid: 10
    grid-stroke: 1
    ground: bezel
    ink: ink
    glow: 3
`

// TestAChartIsReadFromItsKeys
//
//	tests: Chart
//	behaviour: yaml of a chart with a line, a mark, a word and a grid is read into its fields
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_chart_is_read_from_its_keys
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartIsReadFromItsKeys(t *testing.T) {
	made, err := lightingRead(chartYAML)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	want := []cluster.Chart{chartGood()}
	if !reflect.DeepEqual(made.Charts, want) {
		t.Errorf("Charts = %+v, want %+v", made.Charts, want)
	}
}

// TestAChartIsNotReadFromOtherKeys
//
//	tests: Chart
//	behaviour: yaml of a chart with a key of another name for a field, in the chart, a line or a mark, is refused
//	anti-test of: TestAChartIsReadFromItsKeys
//	added: 2026-12-15
//
//	ft:id=cluster.chart.a_chart_is_not_read_from_other_keys
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartIsNotReadFromOtherKeys(t *testing.T) {
	for _, swap := range [][2]string{
		{"charts:", "chart:"}, {"wide:", "width:"}, {"long:", "length:"},
		{"glow:", "gloss:"}, {"grid-stroke:", "grid_stroke:"},
		{"stroke: 1,", "width: 1,"}, {"radius: 2", "size: 2"},
		{"per:", "per-mm:"},
	} {
		if !strings.Contains(chartYAML, swap[0]) {
			t.Fatalf("the yaml has no %q to swap", swap[0])
		}
		raw := strings.Replace(chartYAML, swap[0], swap[1], 1)
		if _, err := lightingRead(raw); err == nil {
			t.Errorf("yaml with %q for %q was read", swap[1], swap[0])
		}
	}
}
