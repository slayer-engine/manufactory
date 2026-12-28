// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import (
	"math"
	"strings"
	"testing"
)

// The hillsides the contour tests lay terraces on, and the room each run
// takes. The numbers are the tests' own: a slope of three in ten, a run
// forty metres long and ten deep, a lane of four.
const (
	hillRise   = 0.3
	runLength  = 40.0
	runDepth   = 10.0
	laneWidth  = 4.0
	townReach  = 500.0
	closeTo    = 1e-6
	westward   = 270.0
	eastward   = 90.0
	coneSlope  = 0.4
	coneHeight = 100.0
	conePeak   = 200.0
)

// climbsEast is a hillside that climbs hillRise for each metre east, so
// that it falls west and its contours run north and south.
func climbsEast(east, _ float64) float64 { return hillRise * east }

// cone is a hill with its peak conePeak metres east of the origin, and the
// contours of it are circles about the peak.
func cone(east, north float64) float64 {
	return coneHeight - coneSlope*math.Hypot(east-conePeak, north)
}

// sized is the room every run of the tests takes.
func sized(int) (Run, error) {
	return Run{Length: runLength, Depth: runDepth}, nil
}

// climbing is a contour ground at the origin on a height, with the rows
// and runs said and the doors looking down the slope or up it.
func climbing(height func(float64, float64) float64, rows, runs int,
	uphill bool) Ground {
	return Ground{Far: townReach, Height: height, Climb: &Climb{Rows: rows,
		Runs: runs, Lane: laneWidth, Uphill: uphill}}
}

// contourOf is the sites a contour lays, or the test's end.
func contourOf(t *testing.T, ground Ground) Laid {
	t.Helper()
	return sitesOf(t, contour{}, ground, Item{Run: sized}, 1, 0)
}

// TestARowDownASlopeRunsAlongItsContourWithItsFrontToTheFall
//
//	tests: contour.Sites
//	behaviour: two rows of three runs lie along the contour a lane apart, facing downhill
//	ft:id=manufacture.contour.a_row_down_a_slope_runs_along_its_contour_with_its_front_to_the_fall
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestARowDownASlopeRunsAlongItsContourWithItsFrontToTheFall(t *testing.T) {
	laid := contourOf(t, climbing(climbsEast, 2, 3, false))
	if len(laid.Sites) != 6 {
		t.Fatalf("two rows of three runs laid %d", len(laid.Sites))
	}
	for index, site := range laid.Sites {
		if !site.Faced || math.Abs(site.Heading-westward) > closeTo {
			t.Errorf("run %d faces %v, and the ground falls west", index,
				site.Heading)
		}
		row, run := index/3, index%3
		wantEast := float64(row) * (runDepth + laneWidth)
		wantNorth := -float64(run) * runLength
		if math.Abs(site.East-wantEast) > closeTo ||
			math.Abs(site.North-wantNorth) > closeTo {
			t.Errorf("run %d starts at %v e, %v n, not %v e, %v n", index,
				site.East, site.North, wantEast, wantNorth)
		}
	}
}

// TestARowThatLooksUpTheSlopeRunsTheOtherWayAndLeavesItsOwnDepth
//
//	tests: contour.Sites
//	behaviour: rows facing uphill run north, the upper one a depth and a lane higher
//	ft:id=manufacture.contour.a_row_that_looks_up_the_slope_runs_the_other_way_and_leaves_its_own_depth
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestARowThatLooksUpTheSlopeRunsTheOtherWayAndLeavesItsOwnDepth(t *testing.T) {
	laid := contourOf(t, climbing(climbsEast, 2, 2, true))
	for index, site := range laid.Sites {
		if math.Abs(site.Heading-eastward) > closeTo {
			t.Errorf("run %d faces %v, and its doors look uphill", index,
				site.Heading)
		}
	}
	second := laid.Sites[1]
	if math.Abs(second.North-runLength) > closeTo {
		t.Errorf("the second run starts %v n, and an uphill row runs north",
			second.North)
	}
	above := laid.Sites[2]
	if math.Abs(above.East-(runDepth+laneWidth)) > closeTo {
		t.Errorf("the row above starts %v e, not a depth and a lane up",
			above.East)
	}
}

// TestTheLaneBetweenTwoRowsIsTheWidthTheStandSays
//
//	tests: contour.Sites
//	behaviour: the upper row's front stands exactly one lane width behind the lower row's back
//	ft:id=manufacture.contour.the_lane_between_two_rows_is_the_width_the_stand_says
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestTheLaneBetweenTwoRowsIsTheWidthTheStandSays(t *testing.T) {
	laid := contourOf(t, climbing(climbsEast, 2, 1, false))
	backOfFirst := laid.Sites[0].East
	frontOfSecond := laid.Sites[1].East - runDepth
	if math.Abs(frontOfSecond-backOfFirst-laneWidth) > closeTo {
		t.Errorf("the lane is %v m wide, not %v", frontOfSecond-backOfFirst,
			laneWidth)
	}
}

// TestARowOnAHillThatBendsIsTurnedToTheContourWhereEachRunStands
//
//	tests: contour.Sites
//	behaviour: round a cone each run of a row turns further to follow the fall
//	ft:id=manufacture.contour.a_row_on_a_hill_that_bends_is_turned_to_the_contour_where_each_run_stands
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestARowOnAHillThatBendsIsTurnedToTheContourWhereEachRunStands(t *testing.T) {
	laid := contourOf(t, climbing(cone, 1, 3, false))
	first, last := laid.Sites[0].Heading, laid.Sites[2].Heading
	if !(first-last > 5) || last < 180 {
		t.Errorf("the runs of a row round a cone face %v then %v, and the "+
			"fall turns away from the peak as the row goes south", first,
			last)
	}
	for index := 1; index < len(laid.Sites); index++ {
		if laid.Sites[index].Heading >= laid.Sites[index-1].Heading {
			t.Errorf("run %d does not turn on from the one before it", index)
		}
	}
}

// TestAContourLaysNoMoreThanItIsAskedForAndNoneBeyondItsReach
//
//	tests: contour.Sites
//	behaviour: a contour lays only the runs asked for and none past its reach, saying so
//	ft:id=manufacture.contour.a_contour_lays_no_more_than_it_is_asked_for_and_none_beyond_its_reach
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAContourLaysNoMoreThanItIsAskedForAndNoneBeyondItsReach(t *testing.T) {
	ground := climbing(climbsEast, 3, 4, false)
	few := sitesOf(t, contour{}, ground, Item{Run: sized}, 1, 5)
	if len(few.Sites) != 5 {
		t.Errorf("a contour asked for five laid %d", len(few.Sites))
	}
	ground.Far = 100
	near := contourOf(t, ground)
	for index, site := range near.Sites {
		if math.Hypot(site.East, site.North) > ground.Far {
			t.Errorf("run %d starts %v e, %v n, beyond %v m", index,
				site.East, site.North, ground.Far)
		}
	}
	if !strings.Contains(near.Said, "past its reach") {
		t.Errorf("a contour that left runs out said %q", near.Said)
	}
}

// TestTheSameGroundMakesTheSameContour
//
//	tests: contour.Sites
//	behaviour: one ground lays the same contour sites twice
//	ft:id=manufacture.contour.the_same_ground_makes_the_same_contour
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestTheSameGroundMakesTheSameContour(t *testing.T) {
	ground := climbing(cone, 2, 2, false)
	first, again := contourOf(t, ground), contourOf(t, ground)
	if len(first.Sites) != len(again.Sites) {
		t.Fatalf("a contour laid %d then %d", len(first.Sites),
			len(again.Sites))
	}
	for index := range first.Sites {
		if first.Sites[index] != again.Sites[index] {
			t.Errorf("run %d is %+v then %+v", index, first.Sites[index],
				again.Sites[index])
		}
	}
}

// TestAContourOnGroundThatIsFlatIsRefused
//
//	tests: contour
//	behaviour: asked to lay runs where height never changes, a contour returns an error saying so
//	ft:id=manufacture.contour.a_contour_on_ground_that_is_flat_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAContourOnGroundThatIsFlatIsRefused(t *testing.T) {
	flat := func(float64, float64) float64 { return 0 }
	_, err := contour{}.Sites(climbing(flat, 1, 1, false),
		Item{Run: sized}, 1, 0)
	if err == nil || !strings.Contains(err.Error(), "contour") {
		t.Errorf("a contour on flat ground was laid, or refused as %v", err)
	}
}

// TestAContourThatIsNotToldWhatItNeedsIsRefused
//
//	tests: contour
//	behaviour: a contour with no height, climb, rows, runs or run size is refused
//	ft:id=manufacture.contour.a_contour_that_is_not_told_what_it_needs_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAContourThatIsNotToldWhatItNeedsIsRefused(t *testing.T) {
	whole := climbing(climbsEast, 1, 1, false)
	for name, ground := range map[string]Ground{
		"no height": {Far: townReach, Climb: whole.Climb},
		"no climb":  {Far: townReach, Height: climbsEast},
		"no rows": {Far: townReach, Height: climbsEast,
			Climb: &Climb{Rows: 0, Runs: 1}},
		"no runs": {Far: townReach, Height: climbsEast,
			Climb: &Climb{Rows: 1, Runs: 0}},
	} {
		if _, err := (contour{}).Sites(ground, Item{Run: sized}, 1, 0); err == nil {
			t.Errorf("a contour with %s was laid", name)
		}
	}
	if _, err := (contour{}).Sites(whole, Item{}, 1, 0); err == nil {
		t.Error("a contour that is not told the room a run takes was laid")
	}
}

// TestTheContourIsAHabitAStandMayName
//
//	tests: HabitNamed
//	behaviour: HabitNamed gives a contour for HabitContour
//	ft:id=manufacture.contour.the_contour_is_a_habit_a_stand_may_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestTheContourIsAHabitAStandMayName(t *testing.T) {
	habit, err := HabitNamed(HabitContour)
	if err != nil {
		t.Fatal(err)
	}
	if _, isContour := habit.(contour); !isContour {
		t.Errorf("the habit %q is a %T", HabitContour, habit)
	}
}
