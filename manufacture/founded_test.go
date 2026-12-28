// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/cities"
)

// fallingToTheDoor is a ground that falls three in ten along z, toward the
// front wall of a terrace, which is at positive z.
func fallingToTheDoor(_, z float64) float64 { return -0.3 * z }

// TestATerraceFoundedAtItsDoorsStandsLowerThanOneOnTheHighestGround
//
//	tests: Founded, MakeWithComplexity
//	behaviour: on falling ground, founding a row at its doors tops out over 1 lower than at the high point
//	ft:id=manufacture.founded.a_terrace_founded_at_its_doors_stands_lower_than_one_on_the_highest_ground
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestATerraceFoundedAtItsDoorsStandsLowerThanOneOnTheHighestGround(t *testing.T) {
	row, err := KindNamed("terrace-portofino")
	if err != nil {
		t.Fatal(err)
	}
	highest, err := Founded(row, fallingToTheDoor, cities.FoundHighest)
	if err != nil {
		t.Fatal(err)
	}
	door, err := Founded(row, fallingToTheDoor, cities.FoundAtDoor)
	if err != nil {
		t.Fatal(err)
	}
	high, err := MakeWithComplexity(highest, sow(1), "hull")
	if err != nil {
		t.Fatal(err)
	}
	low, err := MakeWithComplexity(door, sow(1), "hull")
	if err != nil {
		t.Fatal(err)
	}
	if !(low.Bounds().Max.Y < high.Bounds().Max.Y-1) {
		t.Errorf("founded at its door a terrace is %v high, and %v on the "+
			"highest ground", low.Bounds().Max.Y, high.Bounds().Max.Y)
	}
}

// TestOnlyATerraceOnSomeGroundCanBeFoundedAtItsDoor
//
//	tests: KindNamed, Founded
//	behaviour: a yurt, a condominium or a terrace on no ground cannot be founded at its door
//	ft:id=manufacture.founded.only_a_terrace_on_some_ground_can_be_founded_at_its_door
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestOnlyATerraceOnSomeGroundCanBeFoundedAtItsDoor(t *testing.T) {
	yurt, err := KindNamed("yurt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Founded(yurt, fallingToTheDoor, cities.FoundAtDoor); err == nil {
		t.Error("a yurt was founded at its door")
	}
	condominium, err := KindNamed("condominium")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Founded(condominium, fallingToTheDoor,
		cities.FoundAtDoor); err == nil {
		t.Error("a condominium was founded at its door")
	}
	terrace, err := KindNamed("terrace-portofino")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Founded(terrace, nil, cities.FoundAtDoor); err == nil {
		t.Error("a terrace was founded on no ground")
	}
}

// TestTheRunOfATerraceIsTheLengthOfTheRowItsKindMakes
//
//	tests: RunOf, MakeWithComplexity
//	behaviour: a made terrace is at most a tenth shorter than its run says, and a yurt has no run
//	ft:id=manufacture.founded.the_run_of_a_terrace_is_the_length_of_the_row_its_kind_makes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestTheRunOfATerraceIsTheLengthOfTheRowItsKindMakes(t *testing.T) {
	const number = 42
	run, err := RunOf("terrace-portofino", number)
	if err != nil {
		t.Fatal(err)
	}
	row, err := KindNamed("terrace-portofino")
	if err != nil {
		t.Fatal(err)
	}
	made, err := MakeWithComplexity(row, sow(number), "hull")
	if err != nil {
		t.Fatal(err)
	}
	bounds := made.Bounds()
	if length := bounds.Max.X - bounds.Min.X; length > run.Length ||
		length < run.Length-run.Length/10 {
		t.Errorf("the row made is %v m long and its run says %v", length,
			run.Length)
	}
	if _, err := RunOf("yurt", number); err == nil {
		t.Error("the run of a yurt was given")
	}
}
