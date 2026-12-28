// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package lightrig_test

import (
	"errors"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/lightrig"
	"github.com/slayer-engine/scrith/maths"
)

// The made-up rigs below. Picked 2026-12-22.
const (
	// pitch is the space between cells, in metres.
	pitch = 1.0
	// size is how far a lamp reaches: well short of half the pitch.
	size = 0.1
	// aside is how far the second lamp of a cell stands from the first.
	aside = 0.4
)

// plainKinds is one kind whose colour and glow are the level itself, so
// a lamp's light says which level it was given.
func plainKinds() []lightrig.Kind {
	white := maths.RGB(1, 1, 1)
	return []lightrig.Kind{{Name: "plain", Size: size,
		Curve: lightrig.Curve{{Level: 0},
			{Level: 1, Colour: white, Glow: white}}}}
}

// anArray is rows by columns cells of two lamps, red and blue.
func anArray(test testing.TB, rows, columns int) *lightrig.Array {
	test.Helper()
	blue := maths.V(aside, 0, 0)
	array, err := lightrig.NewArray(lightrig.Grid{Rows: rows,
		Columns: columns, Column: maths.V(pitch, 0, 0),
		Row: maths.V(0, pitch, 0), Facing: maths.V(0, 0, 1)},
		plainKinds(), []lightrig.Channel{{Name: "red"},
			{Name: "blue", Even: blue, Odd: blue}})
	if err != nil {
		test.Fatal(err)
	}
	return array
}

// aList is lamps in a row, a pitch apart, with the names given.
func aList(named ...string) (*lightrig.List, error) {
	lamps := make([]lightrig.Lamp, len(named))
	for number := range lamps {
		lamps[number] = lightrig.Lamp{
			At: maths.V(float64(number)*pitch, 0, 0)}
	}
	return lightrig.NewList(plainKinds(), lamps, named)
}

// TestANameFindsItsNumberAndBack
//
//	tests: CellNames.Name, CellNames.Number, List.Number
//	behaviour: every lamp's name finds its number, in an array and a list
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.a_name_finds_its_number_and_back
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANameFindsItsNumberAndBack(test *testing.T) {
	list, err := aList("port", "starboard", "stern")
	if err != nil {
		test.Fatal(err)
	}
	for _, rig := range []lightrig.Rig{anArray(test, 7, 13), list} {
		for number := range rig.Len() {
			name := rig.Name(number)
			got, found := rig.Number(name)
			if !found || got != number {
				test.Fatalf("lamp %d is %q, which finds %d %v", number,
					name, got, found)
			}
		}
	}
	if got := anArray(test, 7, 13).Name(29); got != "r1c1/blue" {
		test.Errorf("lamp 29 is %q, not r1c1/blue", got)
	}
}

// TestANameNoLampHasFindsNoNumber
//
//	tests: CellNames.Number, CellNames.Name
//	behaviour: a name off the array, or spelled another way, finds nothing
//	anti-test of: TestANameFindsItsNumberAndBack
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.a_name_no_lamp_has_finds_no_number
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANameNoLampHasFindsNoNumber(test *testing.T) {
	array := anArray(test, 7, 13)
	for _, name := range []string{"", "red", "r7c0/red", "r0c13/red",
		"r01c1/red", "r1c1/green", "p3/red", "r-1c13/red"} {
		if number, found := array.Number(name); found {
			test.Errorf("%q found lamp %d", name, number)
		}
	}
	if name := array.Name(array.Len()); name != "" {
		test.Errorf("a lamp past the end is %q", name)
	}
}

// TestTwoLampsWithOneNameAreRefused
//
//	tests: NewList, NewArray
//	behaviour: a repeated lamp name or channel name is an error
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.two_lamps_with_one_name_are_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoLampsWithOneNameAreRefused(test *testing.T) {
	if _, err := aList("port", "stern", "port"); !errors.Is(err,
		lightrig.ErrRig) {
		test.Errorf("two lamps named port gave %v", err)
	}
	_, err := lightrig.NewArray(lightrig.Grid{Rows: 1, Columns: 1,
		Column: maths.XAxis, Row: maths.YAxis}, plainKinds(),
		[]lightrig.Channel{{Name: "red"}, {Name: "red"}})
	if !errors.Is(err, lightrig.ErrRig) {
		test.Errorf("two channels named red gave %v", err)
	}
}

// TestLampsWithDifferentNamesAreTaken
//
//	tests: NewList
//	behaviour: names that differ, if only in case, are all taken
//	anti-test of: TestTwoLampsWithOneNameAreRefused
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.lamps_with_different_names_are_taken
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestLampsWithDifferentNamesAreTaken(test *testing.T) {
	list, err := aList("port", "Port", "port ")
	if err != nil || list.Len() != 3 {
		test.Errorf("three names gave %v", err)
	}
}

// outboard is where the lamps of a mirror rig stand: a metre further
// out along Z, facing the other way.
func outboard(_ int, lamp lightrig.Lamp) (at, facing maths.Vec) {
	return lamp.At.Add(maths.V(0, 0, 1)), lamp.Facing.Neg()
}

// TestTheMirrorRigHasTheSameNumbers
//
//	tests: Mirror, Board.On
//	behaviour: a mirror has the same count, names and numbers, and one table
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.the_mirror_rig_has_the_same_numbers
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheMirrorRigHasTheSameNumbers(test *testing.T) {
	array := anArray(test, 3, 4)
	mirror, err := lightrig.Mirror(array, outboard)
	if err != nil || mirror.Len() != array.Len() {
		test.Fatalf("mirror of %d lamps: %v", array.Len(), err)
	}
	for number := range array.Len() {
		name := array.Name(number)
		got, found := mirror.Number(name)
		if mirror.Name(number) != name || !found || got != number {
			test.Fatalf("lamp %d %q is not the same outside", number, name)
		}
	}
	inside := boardOf(test, array, ramp{})
	outside, err := inside.On(mirror)
	if err != nil {
		test.Fatal(err)
	}
	if &inside.Levels(0)[0] != &outside.Levels(0)[0] {
		test.Error("the mirror has a table of its own")
	}
}

// TestTheMirrorRigStandsElsewhere
//
//	tests: Mirror, List.Find
//	behaviour: a mirror's lamps are found where they were put, not inside
//	anti-test of: TestTheMirrorRigHasTheSameNumbers
//	added: 2026-12-22
//
//	ft:id=manufacture.lightrig.the_mirror_rig_stands_elsewhere
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheMirrorRigStandsElsewhere(test *testing.T) {
	array := anArray(test, 3, 4)
	mirror, err := lightrig.Mirror(array, outboard)
	if err != nil {
		test.Fatal(err)
	}
	for number := range array.Len() {
		at := mirror.Lamp(number).At
		if got, found := mirror.Find(0, at); !found || got != number {
			test.Fatalf("outside lamp %d found as %d %v", number, got, found)
		}
		if _, found := array.Find(0, at); found {
			test.Fatalf("outside lamp %d is on an inside lamp", number)
		}
	}
	if _, err := boardOf(test, array, ramp{}).On(anArray(test, 1, 1)); err == nil {
		test.Error("a rig of another length took the table")
	}
}
