// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package lightrig_test

import (
	"errors"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/cluster/signal"
	"github.com/slayer-engine/manufactory/manufacture/lightrig"
)

// loop is the period the contact tests run the pattern at. Picked
// 2026-12-22.
const loop = 8 * time.Second

// goldenNear is how far a moved level may be from the old function's: a
// few last bits, for a compiler that fuses differently.
const goldenNear = 1e-12

// contactsAt is one cell's contacts at a place and starting phase.
func contactsAt(u, v, start float64) lightrig.Contacts {
	return lightrig.Contacts{Cells: 1, Start: start, Period: loop,
		Place: func(int) (float64, float64) { return u, v }}
}

// golden is one value of the old evalPorcupineArrayRig.
type golden struct {
	u, v, t float64
	want    [lightrig.ContactChannels]float64
}

// goldens were printed by evalPorcupineArrayRig at commit 93e05483,
// before it was moved, on 2026-12-22.
var goldens = []golden{
	{0.05, 0.05, 0, [4]float64{0.01, 0.015,
		0.035, 0.1424724024165092}},
	{0.28, 0.67, 0, [4]float64{1, 0.92, 0.9, 1}},
	{0.33, 0.67, 0, [4]float64{0.6590909090909092, 0.015,
		0.035, 0.10921463413440896}},
	{0.66, 0.56, 0, [4]float64{0.01, 0.6958077535429605,
		0.5582061630726096, 0.13679133974894978}},
	{0.7, 0.6, 0, [4]float64{0.01, 0.6841218187553302,
		0.5489173431132112, 0.11000000000000003}},
	{0.52, 0.33, 0, [4]float64{0.01, 0.5808715339382864,
		0.9701117717785724, 0.11859645501397051}},
	{0.6, 0.3, 0, [4]float64{0.01, 0.015,
		0.035, 0.14535533905932738}},
	{0.9, 0.1, 0, [4]float64{0.01, 0.015,
		0.035, 0.13269952498697732}},
	{0.95, 0.95, 0, [4]float64{0.01, 0.015,
		0.035, 0.14802029828000146}},
	{0.38, 0.62, 0.25, [4]float64{1, 0.92, 0.9, 1}},
	{0.55, 0.56, 0.25, [4]float64{0.01, 0.5731882467398268,
		0.4607393756137085, 0.10842946204609362}},
	{0.52, 0.34, 0.25, [4]float64{0.01, 0.5995869014552375,
		0.9993545335238085, 0.06120416190306263}},
	{0.2, 0.3, 0.25, [4]float64{0.01, 0.015, 0.035, 1}},
	{0.18, 0.62, 0.75, [4]float64{1, 0.92, 0.9, 1}},
	{0.77, 0.56, 0.75, [4]float64{0.01, 0.8686567280559192,
		0.6955989376854742, 0.06544967379058161}},
	{0.5, 0.5, 0.5, [4]float64{0.01, 0.015, 0.035, 1}},
	{0.1, 0.9, 0.9, [4]float64{0.01, 0.015,
		0.035, 0.08730047501302265}},
}

// TestContactsKeepTheOldFunctionsValues
//
//	tests: Contacts.Fill
//	behaviour: the moved pattern gives the old function's levels
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.contacts_keep_the_old_functions_values
//	ft:role=regression
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestContactsKeepTheOldFunctionsValues(test *testing.T) {
	levels := make([]float64, lightrig.ContactChannels)
	for _, each := range goldens {
		contactsAt(each.u, each.v, each.t).Fill(levels, 0)
		for channel, want := range each.want {
			if math.Abs(levels[channel]-want) > goldenNear {
				test.Errorf("(%v, %v, %v) channel %d is %v, not %v",
					each.u, each.v, each.t, channel, levels[channel], want)
			}
		}
	}
}

// TestContactsRunOnWithTheTime
//
//	tests: Contacts.Fill, Contacts.Phase
//	behaviour: a quarter loop on is a quarter phase on, and a loop is whole
//	anti-test of: TestContactsKeepTheOldFunctionsValues
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.contacts_run_on_with_the_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestContactsRunOnWithTheTime(test *testing.T) {
	contacts := contactsAt(0.55, 0.56, 0)
	start := make([]float64, lightrig.ContactChannels)
	later := make([]float64, lightrig.ContactChannels)
	contacts.Fill(start, 0)
	contacts.Fill(later, loop/4)
	if slices.Equal(start, later) {
		test.Error("a quarter loop changed nothing")
	}
	if want := goldens[10].want; math.Abs(later[1]-want[1]) > goldenNear {
		test.Errorf("a quarter loop on green is %v, not %v", later[1],
			want[1])
	}
	if phase := contacts.Phase(loop + loop/4); phase != 0.25 {
		test.Errorf("a loop and a quarter is phase %v", phase)
	}
}

// ramp lights each lamp by its number, a different level for each.
type ramp struct{}

// Fill gives lamp n the level n+1 over one more than the count, run down
// by the seconds.
func (ramp) Fill(levels []float64, at time.Duration) {
	for number := range levels {
		levels[number] = float64(number+1) /
			float64(len(levels)+1) / (1 + at.Seconds())
	}
}

// boardOf is a driver on a rig.
func boardOf(test testing.TB, rig lightrig.Rig,
	driver lightrig.Driver) *lightrig.Board {
	test.Helper()
	board, err := lightrig.NewBoard(rig, driver)
	if err != nil {
		test.Fatal(err)
	}
	return board
}

// drivers is a signal driver and a contact driver over one rig's halves.
func drivers(test *testing.T, rig lightrig.Rig) lightrig.Joined {
	test.Helper()
	signals, err := lightrig.NewSignals(rig, map[string]signal.Signal{
		"r0c0/red": signal.Ramp{To: 1, Over: loop}})
	if err != nil {
		test.Fatal(err)
	}
	half := rig.Len() / 2
	joined, err := lightrig.NewJoined(rig.Len(),
		lightrig.Part{Count: half, Driver: signals},
		lightrig.Part{First: half, Count: half,
			Driver: contactsAt(0.55, 0.56, 0)})
	if err != nil {
		test.Fatal(err)
	}
	return joined
}

// TestTheSameTimeGivesTheSameTableInEitherOrder
//
//	tests: Board.Levels, Joined.Fill
//	behaviour: a time's table is the same whichever time was asked first
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.the_same_time_gives_the_same_table
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameTimeGivesTheSameTableInEitherOrder(test *testing.T) {
	array := anArray(test, 2, 2)
	forward := boardOf(test, array, drivers(test, array))
	backward := boardOf(test, array, drivers(test, array))
	early := slices.Clone(forward.Levels(time.Second))
	late := slices.Clone(forward.Levels(3 * time.Second))
	if !slices.Equal(late, backward.Levels(3*time.Second)) ||
		!slices.Equal(early, backward.Levels(time.Second)) {
		test.Error("the order of asking changed a table")
	}
	if !slices.Equal(early, forward.Levels(time.Second)) {
		test.Error("asking again changed a table")
	}
}

// TestAnotherTimeGivesAnotherTable
//
//	tests: Board.Levels
//	behaviour: a different time gives a new table and leaves the old one
//	anti-test of: TestTheSameTimeGivesTheSameTableInEitherOrder
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.another_time_gives_another_table
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnotherTimeGivesAnotherTable(test *testing.T) {
	array := anArray(test, 2, 2)
	board := boardOf(test, array, drivers(test, array))
	early := board.Levels(time.Second)
	kept := slices.Clone(early)
	if slices.Equal(kept, board.Levels(3*time.Second)) {
		test.Error("two times gave one table")
	}
	if !slices.Equal(kept, early) {
		test.Error("a table handed out was written over")
	}
}

// TestASignalLightsTheLampItNames
//
//	tests: NewSignals, Signals.Fill
//	behaviour: the named lamp takes its signal's value and no other does
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.a_signal_lights_the_lamp_it_names
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASignalLightsTheLampItNames(test *testing.T) {
	array := anArray(test, 2, 2)
	driver, err := lightrig.NewSignals(array,
		map[string]signal.Signal{"r1c0/blue": signal.Const(0.5)})
	if err != nil {
		test.Fatal(err)
	}
	levels := slices.Repeat([]float64{1}, array.Len())
	driver.Fill(levels, time.Second)
	want := make([]float64, array.Len())
	want[5] = 0.5
	if !slices.Equal(levels, want) {
		test.Errorf("levels %v, not %v", levels, want)
	}
}

// TestASignalForNoLampIsRefused
//
//	tests: NewSignals
//	behaviour: a name the rig lacks, or a nil signal, is an error
//	anti-test of: TestASignalLightsTheLampItNames
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.a_signal_for_no_lamp_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASignalForNoLampIsRefused(test *testing.T) {
	array := anArray(test, 2, 2)
	for _, named := range []map[string]signal.Signal{
		{"r9c9/red": signal.Const(1)}, {"r0c0/red": nil}} {
		if _, err := lightrig.NewSignals(array,
			named); !errors.Is(err, lightrig.ErrRig) {
			test.Errorf("%v gave %v", named, err)
		}
	}
}

// TestJoinedDriversFillTheirOwnParts
//
//	tests: NewJoined, Joined.Fill
//	behaviour: each part is filled by its driver, and the rest is dark
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.joined_drivers_fill_their_own_parts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestJoinedDriversFillTheirOwnParts(test *testing.T) {
	joined, err := lightrig.NewJoined(6,
		lightrig.Part{First: 3, Count: 1, Driver: ramp{}},
		lightrig.Part{Count: 2, Driver: ramp{}})
	if err != nil {
		test.Fatal(err)
	}
	levels := slices.Repeat([]float64{1}, 6)
	joined.Fill(levels, 0)
	want := []float64{1.0 / 3, 2.0 / 3, 0, 0.5, 0, 0}
	if !slices.Equal(levels, want) {
		test.Errorf("levels %v, not %v", levels, want)
	}
}

// TestJoinedPartsThatDoNotFitAreRefused
//
//	tests: NewJoined
//	behaviour: overlapping, overrunning, empty or driverless parts error
//	anti-test of: TestJoinedDriversFillTheirOwnParts
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.joined_parts_that_do_not_fit_are_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestJoinedPartsThatDoNotFitAreRefused(test *testing.T) {
	for _, parts := range [][]lightrig.Part{
		{{Count: 3, Driver: ramp{}}, {First: 2, Count: 1, Driver: ramp{}}},
		{{First: 4, Count: 3, Driver: ramp{}}},
		{{First: -1, Count: 2, Driver: ramp{}}},
		{{Count: 0, Driver: ramp{}}},
		{{Count: 2}},
	} {
		if _, err := lightrig.NewJoined(6,
			parts...); !errors.Is(err, lightrig.ErrRig) {
			test.Errorf("%v gave %v", parts, err)
		}
	}
}
