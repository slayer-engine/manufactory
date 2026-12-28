// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cereals_test

import (
	"math"
	"testing"
	"time"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/manufactory/manufacture/plants/cereals"
	"github.com/slayer-engine/manufactory/manufacture/plants/cereals/mocks"
	"github.com/slayer-engine/scrith/elements/earth/titan/terrace"
	"github.com/slayer-engine/scrith/maths"
)

// the numbers the field over a flight of terraces is tested with, as
// terrace's own tests lay that flight
const (
	// terraceSamples and terraceSpacing are the test map's samples each
	// way and metres apart: eighty metres square. Picked.
	terraceSamples = 41
	terraceSpacing = 2.0
	// terraceRiseEast and terraceRiseSouth are how far the plane rises a
	// metre east and a metre south: a slope of 0.36. Picked.
	terraceRiseEast, terraceRiseSouth = 0.3, 0.2
	// flightRise, flightBatter, flightStone and flightCope are the test
	// flight's rise, batter, stone and cope. Picked, as a hillside's.
	flightRise, flightBatter, flightStone, flightCope = 1.5, 0.2, 0.4, 0.6
	// flightGrade is the test flight's grade, one in two. Picked.
	flightGrade = 0.5
	// terraceRows and terracePlaces are the field's rows and places apart:
	// maize's thirty inches and a plant every fifth of a metre. Picked.
	terraceRows, terracePlaces = 0.76, 0.2
	// terraceNear and terraceFar are the field's levels' reaches, metres.
	// Picked: small, so the plants are cheap.
	terraceNear, terraceFar = 1, 2
	// levelTolerance is how near a plant stands to its tread's level,
	// metres. Picked: the rounding of the arithmetic.
	levelTolerance = 1e-9
	// terraceEye is how high over the floor the field is seen from,
	// metres. Picked: over the test map.
	terraceEye = 100
	// waterWidth, waterDepth, waterFlow and waterSpout are the test
	// channels' width, depth and flow, and the spouts' reach past the
	// wall, metres. Picked: the study's.
	waterWidth, waterDepth, waterFlow, waterSpout = 0.3, 0.15, 0.08, 0.2
	// waterFall is the test channels' fall, rise over run. Picked: the
	// study's, one in two hundred.
	waterFall = 0.005
	// fewestRuns is the fewest runs the watered flight must have for the
	// test to ask anything of them. Defined: as terrace's own tests ask.
	fewestRuns = 3
	// halfWidth is the share of a channel's width either side of its line.
	halfWidth = 0.5 // defined: the middle of a span
)

// waterHead is the test's head, past the outline's highest corner, and
// waterOutfall its outfall, past its lowest.
var waterHead, waterOutfall = [2]float64{70, 75}, [2]float64{5, 5}

// terraceMap is a map of heights made from a function of a place.
type terraceMap struct {
	height func(x, z float64) float64
}

// Size is the map's samples across and down and how far apart they are.
func (made terraceMap) Size() (int, int, float64) {
	return terraceSamples, terraceSamples, terraceSpacing
}

// At is the height of a sample.
func (made terraceMap) At(column, row int) float64 {
	return made.height(float64(column)*terraceSpacing,
		float64(row)*terraceSpacing)
}

// terracePlane is a map of ground rising evenly east and south.
func terracePlane() terraceMap {
	return terraceMap{height: func(x, z float64) float64 {
		return terraceRiseEast*x + terraceRiseSouth*z
	}}
}

// terraceOutline is a convex outline of four corners, none square to the
// map.
var terraceOutline = [][2]float64{{10, 10}, {70, 14}, {66, 70}, {12, 64}}

// testFlight is the test's flight over the outline.
func testFlight() terrace.Flight {
	return terrace.Flight{Outline: terraceOutline, Rise: flightRise,
		Batter: flightBatter, Stone: flightStone, Cope: flightCope,
		Grade: flightGrade}
}

// laidFlight is the test flight laid on the plane, or the test stops.
func laidFlight(t *testing.T) terrace.Laid {
	t.Helper()
	laid, err := terrace.Lay(testFlight(), terracePlane(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(laid.Treads) < 2 {
		t.Fatalf("the flight has %d treads: nothing to test", len(laid.Treads))
	}
	return laid
}

// wateredFlight is the test flight carrying the test's water laid on the
// plane, or the test stops.
func wateredFlight(t *testing.T) terrace.Laid {
	t.Helper()
	flight := testFlight()
	flight.Water = &terrace.Water{Head: waterHead, Outfall: waterOutfall,
		Width: waterWidth, Depth: waterDepth, Flow: waterFlow,
		Fall: waterFall, Spout: waterSpout}
	laid, err := terrace.Lay(flight, terracePlane(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(laid.Runs) < fewestRuns {
		t.Fatalf("the water has %d runs: nothing to test", len(laid.Runs))
	}
	return laid
}

// A field over a watered flight, sown along its rows, stands no plant in
// a channel: every one is further from every run than half its width.
//
//	tests: Lay, Laid.Plants, Laid.Places
//	behaviour: no corn planted on watered terraces stands within a water channel
//	ft:id=manufacture.terrace_field.no_corn_stands_in_a_channel
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestNoCornStandsInAChannel(t *testing.T) {
	laid := wateredFlight(t)
	field := terraceField(t, laid.Rows(terraceRows))
	planted, err := cereals.Lay(field, treadGround(t, laid),
		maths.V(0, terraceEye, 0))
	if err != nil {
		t.Fatal(err)
	}
	if planted.Plants() == 0 {
		t.Fatal("no plant stands on the terraces")
	}
	for _, place := range planted.Places() {
		at := [2]float64{place.X, place.Z}
		for index, run := range laid.Runs {
			if distanceTo(at, [][][2]float64{run.Line}) <
				halfWidth*waterWidth {
				t.Fatalf("a plant at %v stands in run %d", place, index)
			}
		}
	}
}

// A field over a flight, sown along its rows, stands no plant on a wall
// or the margin: every plant is on a tread past the margin, at its level,
// and further from the riser over it than that riser's wall stands out.
//
//	tests: Lay, Laid.Plants, Laid.Places
//	behaviour: terrace corn stands on the treads at their level, clear of riser walls and the margin
//	ft:id=manufacture.terrace_field.a_field_plants_no_row_on_a_wall
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestAFieldPlantsNoRowOnAWall(t *testing.T) {
	laid := laidFlight(t)
	field := terraceField(t, laid.Rows(terraceRows))
	planted, err := cereals.Lay(field, treadGround(t, laid),
		maths.V(0, terraceEye, 0))
	if err != nil {
		t.Fatal(err)
	}
	if planted.Plants() == 0 {
		t.Fatal("no plant stands on the terraces")
	}
	for _, place := range planted.Places() {
		at := [2]float64{place.X, place.Z}
		tread, inside := laid.TreadUnder(place.X, place.Z)
		level, _ := laid.Level(place.X, place.Z)
		if !inside || math.Abs(place.Y-level) > levelTolerance {
			t.Fatalf("a plant at %v stands off the treads", place)
		}
		if tread < len(laid.Risers) && distanceTo(at,
			laid.Risers[tread].Lines) < laid.Footprint(laid.Risers[tread]) {
			t.Fatalf("a plant at %v stands on the wall of riser %d",
				place, tread)
		}
		if depthInside(terraceOutline, at) < laid.Margin() {
			t.Fatalf("a plant at %v stands on the margin", place)
		}
	}
}

// terraceField is a field of the carried maize, ripe, over the outline,
// sown along lines.
func terraceField(t *testing.T, lines [][][2]float64) cereals.Field {
	t.Helper()
	book, err := cereals.Read(cereals.BookName, cereals.Embedded())
	if err != nil {
		t.Fatal(err)
	}
	profile, found := book.Get("zea-mays")
	if !found {
		t.Fatal("the carried book has no maize")
	}
	return cereals.Field{Profile: profile,
		Growth: profile.On(time.September, 23), Corners: terraceOutline,
		Along: [2]float64{1, 0}, Rows: terraceRows, Spacing: terracePlaces,
		Near: terraceNear, Far: terraceFar, Seed: 1, Lines: lines}
}

// treadGround is the generated mock of the ground a field stands on: the
// flight's treads, and nothing outside them.
func treadGround(t *testing.T, laid terrace.Laid) cereals.Ground {
	t.Helper()
	ground := mocks.NewMockGround(gomock.NewController(t))
	ground.EXPECT().Under(gomock.Any(), gomock.Any()).DoAndReturn(
		func(x, z float64) (maths.Vec, maths.Vec, bool) {
			height, inside := laid.Level(x, z)
			return maths.V(x, height, z), maths.YAxis, inside
		}).AnyTimes()
	return ground
}

// depthInside is how far a place is inside a convex outline, metres: how
// far past the side nearest it, below nought outside. It is terrace's own
// measure of a place's depth into the margin, worked from the outline.
func depthInside(outline [][2]float64, point [2]float64) float64 {
	turning := 0.0
	for at, one := range outline {
		other := outline[(at+1)%len(outline)]
		turning += one[0]*other[1] - other[0]*one[1]
	}
	turning = math.Copysign(1, turning)
	nearest := math.Inf(1)
	for at, from := range outline {
		to := outline[(at+1)%len(outline)]
		length := math.Hypot(to[0]-from[0], to[1]-from[1])
		inward := [2]float64{-(to[1] - from[1]) / length * turning,
			(to[0] - from[0]) / length * turning}
		nearest = min(nearest, (point[0]-from[0])*inward[0]+
			(point[1]-from[1])*inward[1])
	}
	return nearest
}

// distanceTo is how far a place is from the nearest run of some lines.
func distanceTo(point [2]float64, lines [][][2]float64) float64 {
	nearest := math.Inf(1)
	for _, line := range lines {
		for at := 1; at < len(line); at++ {
			from, to := line[at-1], line[at]
			east, south := to[0]-from[0], to[1]-from[1]
			share := ((point[0]-from[0])*east + (point[1]-from[1])*south) /
				(east*east + south*south)
			share = min(max(share, 0), 1)
			nearest = min(nearest, math.Hypot(from[0]+share*east-point[0],
				from[1]+share*south-point[1]))
		}
	}
	return nearest
}
