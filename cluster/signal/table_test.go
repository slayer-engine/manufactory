// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package signal_test

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/cluster/signal"
)

// theTable is the table the table tests use: three points, at one, three
// and seven seconds, valued 10, 20 and 0. Picked by the cluster work,
// 2026-12-14: the gaps (two seconds and four) differ, so a table that
// took the gaps to be even would show, and the values rise then fall, so
// the two lines slope opposite ways.
func theTable() signal.Table {
	return signal.Table{
		Times: []time.Duration{time.Second, 3 * time.Second,
			7 * time.Second},
		Values: []float64{10, 20, 0},
	}
}

// TestATableRunsStraightFromEachPointToTheNext
//
//	tests: Table.At
//	behaviour: between two points a table is on the straight line joining them
//	added: 2026-12-14
//
//	ft:id=cluster.signal.table.a_table_runs_straight_from_each_point_to_the_next
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATableRunsStraightFromEachPointToTheNext(test *testing.T) {
	// Worked: from (1s, 10) to (3s, 20) the line is 10 + 10*(t-1s)/2s.
	//   2s: 10 + 10*0.5 = 15
	// From (3s, 20) to (7s, 0) the line is 20 - 20*(t-3s)/4s.
	//   4s: 20 - 20*0.25 = 15
	//   5s: 20 - 20*0.5  = 10
	//   6s: 20 - 20*0.75 = 5
	table := theTable()
	expectAt(test, "table", table, 2*time.Second, 15)
	expectAt(test, "table", table, 4*time.Second, 15)
	expectAt(test, "table", table, 5*time.Second, 10)
	expectAt(test, "table", table, 6*time.Second, 5)
}

// TestATableIsExactlyItsValuesAtItsTimesAndMovesBesideThem
//
//	tests: Table.At
//	behaviour: a table gives its value at each point and is on the line a millisecond inside
//	anti-test of: TestATableRunsStraightFromEachPointToTheNext
//	added: 2026-12-14
//
//	ft:id=cluster.signal.table.a_table_is_exactly_its_values_at_its_times_and_moves_beside_them
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATableIsExactlyItsValuesAtItsTimesAndMovesBesideThem(
	test *testing.T) {
	// Worked: at the three times the values are 10, 20 and 0. A
	// millisecond inside the first line the value is 10 + 10*0.001/2 =
	// 10.005. A millisecond before the end of the second line it is
	// 0 + 20*0.001/4 = 0.005. It does not hold the nearer point.
	table := theTable()
	expectAt(test, "table", table, 1*time.Second, 10)
	expectAt(test, "table", table, 3*time.Second, 20)
	expectAt(test, "table", table, 7*time.Second, 0)
	expectAt(test, "table", table, 1*time.Second+aMoment, 10.005)
	expectAt(test, "table", table, 7*time.Second-aMoment, 0.005)
}

// onePoint is the single point of the one-point table. Picked by the
// cluster work, 2026-12-14: 42 is far from nought and from the values of
// the other tables.
const onePoint = 42.0

// TestATableOfOnePointIsThatValueAtEveryTime
//
//	tests: Table.At
//	behaviour: a table of one point is constant, before, at and after its time
//	added: 2026-12-14
//
//	ft:id=cluster.signal.table.a_table_of_one_point_is_that_value_at_every_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATableOfOnePointIsThatValueAtEveryTime(test *testing.T) {
	// Worked: with one point there is no line, only the first value
	// before the time and the last (the same) after it, so 42 throughout.
	table := signal.Table{Times: []time.Duration{5 * time.Second},
		Values: []float64{onePoint}}
	for _, at := range constantTimes {
		expectAt(test, "one point", table, at, onePoint)
	}
	expectAt(test, "one point", table, 5*time.Second, onePoint)
}

// TestATableOfTwoPointsIsNotConstant
//
//	tests: Table.At
//	behaviour: a table of two points differs from the first value after its first time
//	anti-test of: TestATableOfOnePointIsThatValueAtEveryTime
//	added: 2026-12-14
//
//	ft:id=cluster.signal.table.a_table_of_two_points_is_not_constant
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATableOfTwoPointsIsNotConstant(test *testing.T) {
	// Worked: points (1s, 5) and (2s, 6). Before 1s it is 5, at 1.5s the
	// line is 5 + 1*0.5 = 5.5, and from 2s it is 6.
	table := signal.Table{
		Times:  []time.Duration{time.Second, 2 * time.Second},
		Values: []float64{5, 6},
	}
	expectAt(test, "two points", table, 0, 5)
	expectAt(test, "two points", table, 1500*time.Millisecond, 5.5)
	expectAt(test, "two points", table, 2*time.Second, 6)
	expectAt(test, "two points", table, 1000*time.Hour, 6)
}

// TestATableIsHeldFlatOutsideItsPoints
//
//	tests: Table.At
//	behaviour: a table is its first value before its first time and its last after its last
//	added: 2026-12-14
//
//	ft:id=cluster.signal.table.a_table_is_held_flat_outside_its_points
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATableIsHeldFlatOutsideItsPoints(test *testing.T) {
	// Worked: before 1s the value is the first, 10. After 7s it is the
	// last, 0. Both hold at times far out, and before the scene starts.
	table := theTable()
	for _, at := range []time.Duration{-1000 * time.Hour, -time.Second, 0,
		1*time.Second - aMoment} {
		expectAt(test, "table", table, at, 10)
	}
	for _, at := range []time.Duration{7*time.Second + aMoment,
		100 * time.Second, 1000 * time.Hour} {
		expectAt(test, "table", table, at, 0)
	}
}

// TestATableIsNotHeldFlatBetweenItsFirstAndLastTimes
//
//	tests: Table.At
//	behaviour: strictly inside its points a table is neither its first nor its last value
//	anti-test of: TestATableIsHeldFlatOutsideItsPoints
//	added: 2026-12-14
//
//	ft:id=cluster.signal.table.a_table_is_not_held_flat_between_its_first_and_last_times
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATableIsNotHeldFlatBetweenItsFirstAndLastTimes(test *testing.T) {
	// Worked: on (1s, 10) to (3s, 20) the line is 10 + 10*(t-1s)/2s, so a
	// millisecond in it is 10.005 and at 2s it is 15. On (3s, 20) to
	// (7s, 0) the line is 20 - 20*(t-3s)/4s, so at 6s it is 20 - 15 = 5
	// and a millisecond before 7s it is 0.005. None of these four is the
	// first value, 10, or the last, 0.
	table := theTable()
	expectAt(test, "table", table, 1*time.Second+aMoment, 10.005)
	expectAt(test, "table", table, 2*time.Second, 15)
	expectAt(test, "table", table, 6*time.Second, 5)
	expectAt(test, "table", table, 7*time.Second-aMoment, 0.005)
}

// badTables are tables that do not validate, with what is wrong. Picked
// by the cluster work, 2026-12-14: each has values that, were it read
// anyway, would not be nought at one, so a table that answered from them
// would show.
var badTables = []struct {
	name  string
	table signal.Table
}{
	{"no points at all", signal.Table{}},
	{"empty, not nil, lists", signal.Table{Times: []time.Duration{},
		Values: []float64{}}},
	{"more times than values", signal.Table{
		Times:  []time.Duration{time.Second, 2 * time.Second},
		Values: []float64{5}}},
	{"more values than times", signal.Table{
		Times:  []time.Duration{time.Second},
		Values: []float64{5, 6}}},
	{"two equal times", signal.Table{
		Times:  []time.Duration{time.Second, time.Second},
		Values: []float64{5, 6}}},
	{"falling times", signal.Table{
		Times:  []time.Duration{2 * time.Second, time.Second},
		Values: []float64{5, 6}}},
	{"a NaN value", signal.Table{
		Times:  []time.Duration{time.Second, 2 * time.Second},
		Values: []float64{5, math.NaN()}}},
	{"a +Inf value", signal.Table{
		Times:  []time.Duration{time.Second, 2 * time.Second},
		Values: []float64{math.Inf(1), 6}}},
	{"a -Inf value", signal.Table{
		Times:  []time.Duration{time.Second, 2 * time.Second},
		Values: []float64{5, math.Inf(-1)}}},
}

// TestAnInvalidTableIsNoughtAtEveryTime
//
//	tests: Table.At
//	behaviour: a table that does not validate answers nought at every time
//	added: 2026-12-14
//
//	ft:id=cluster.signal.table.an_invalid_table_is_nought_at_every_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInvalidTableIsNoughtAtEveryTime(test *testing.T) {
	// Worked: the doc says a table that does not validate is nought
	// everywhere, so every answer is 0 whatever its values.
	for _, each := range badTables {
		for _, at := range []time.Duration{-time.Hour, 0, time.Second,
			1500 * time.Millisecond, 2 * time.Second, time.Hour} {
			expectAt(test, each.name, each.table, at, 0)
		}
	}
}

// TestATableOneTickFromInvalidIsNotNought
//
//	tests: Table.At
//	behaviour: tables one tick from invalid, in order and matched, answer from their values
//	anti-test of: TestAnInvalidTableIsNoughtAtEveryTime
//	added: 2026-12-14
//
//	ft:id=cluster.signal.table.a_table_one_tick_from_invalid_is_not_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATableOneTickFromInvalidIsNotNought(test *testing.T) {
	// Worked: times one nanosecond apart are strictly rising, so valid.
	// Points (1s, 5) and (1s+1ns, 6): before 1s the value is 5, after
	// 1s+1ns it is 6. Neither is nought. Matched lists of one point
	// (1s, 5) give 5.
	rising := signal.Table{
		Times:  []time.Duration{time.Second, time.Second + time.Nanosecond},
		Values: []float64{5, 6},
	}
	expectAt(test, "rising by a tick", rising, 0, 5)
	expectAt(test, "rising by a tick", rising, 2*time.Second, 6)
	matched := signal.Table{Times: []time.Duration{time.Second},
		Values: []float64{5}}
	expectAt(test, "matched", matched, 0, 5)
	finite := signal.Table{Times: []time.Duration{time.Second},
		Values: []float64{math.MaxFloat64}}
	expectAt(test, "finite", finite, 0, math.MaxFloat64)
}

// TestATableWithPointsInOrderAndFiniteValuesIsAccepted
//
//	tests: Table.Validate
//	behaviour: matched lists of strictly rising times and finite values validate
//	added: 2026-12-14
//
//	ft:id=cluster.signal.table.a_table_with_points_in_order_and_finite_values_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATableWithPointsInOrderAndFiniteValuesIsAccepted(test *testing.T) {
	// Worked: each case has as many times as values, at least one point,
	// strictly rising times and finite values, which is all that is asked.
	cases := map[string]signal.Table{
		"three points": theTable(),
		"one point":    {Times: []time.Duration{0}, Values: []float64{0}},
		"times before start": {Times: []time.Duration{-2 * time.Second,
			-time.Second}, Values: []float64{-1, -2}},
		"rising by a tick": {Times: []time.Duration{0, time.Nanosecond},
			Values: []float64{0, 0}},
	}
	for name, table := range cases {
		expectAccepted(test, name, table.Validate())
	}
}

// TestATableWithNoPointsOrBadPointsIsRefused
//
//	tests: Table.Validate
//	behaviour: no points, uneven lists, times not rising and non-finite values are each refused
//	anti-test of: TestATableWithPointsInOrderAndFiniteValuesIsAccepted
//	added: 2026-12-14
//
//	ft:id=cluster.signal.table.a_table_with_no_points_or_bad_points_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATableWithNoPointsOrBadPointsIsRefused(test *testing.T) {
	// Worked: the bad tables are the accepted ones with one thing undone:
	// no point, a time short or a value short, a time equal to the one
	// before it (not strictly rising) or below it, or a value not finite.
	for _, each := range badTables {
		expectRefused(test, each.name, each.table.Validate(), "")
	}
}
