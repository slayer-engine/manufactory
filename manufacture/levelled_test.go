// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/cities"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies"
)

// TestEachKindIsLevelledByItsLadder
//
//	tests: LadderOf
//	behaviour: spruces take the tree ladder, buildings the building one and soho the kind ladder
//	ft:id=manufacture.levelled.each_kind_is_levelled_by_its_ladder
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestEachKindIsLevelledByItsLadder(t *testing.T) {
	for name, want := range map[string]string{"spruce": treeLadder,
		"norway": treeLadder, "terrace-portofino": buildingLadder,
		"tower": buildingLadder, "condominium": buildingLadder,
		"soho": kindLadder} {
		row, err := testKind(name)
		if err != nil {
			t.Fatal(err)
		}
		got, ladder, err := LadderOf(row)
		if err != nil || got != want || len(ladder) == 0 {
			t.Errorf("%s is levelled by %s, %v: %v", name, got, ladder, err)
		}
	}
}

// TestOnlyBuildingsAreDrawnPartByPart
//
//	tests: LevelsParts
//	behaviour: the terrace and tower are drawn part by part, the spruce and condominium are not
//	ft:id=manufacture.levelled.only_buildings_are_drawn_part_by_part
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestOnlyBuildingsAreDrawnPartByPart(t *testing.T) {
	for name, want := range map[string]bool{"terrace-groningen": true,
		"tower": true, "spruce": false, "condominium": false} {
		row, err := testKind(name)
		if err != nil {
			t.Fatal(err)
		}
		if LevelsParts(row) != want {
			t.Errorf("%s drawn part by part: %v", name, !want)
		}
	}
}

// TestAKindNotDrawnPartByPartIsRefusedALevelledMaking
//
//	tests: MakeLevelled, constantPass
//	behaviour: a levelled making of a spruce is an error
//	ft:id=manufacture.levelled.a_kind_not_drawn_part_by_part_is_refused_a_levelled_making
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAKindNotDrawnPartByPartIsRefusedALevelledMaking(t *testing.T) {
	row, err := testKind("spruce")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := MakeLevelled(row, sow(1), constantPass("quick"),
		maths.Subspace{}); err == nil {
		t.Error("a spruce was made part by part")
	}
}

// TestLevelledIsNotARepresentation
//
//	tests: Complexities, KindNamed, MakeWithComplexity
//	behaviour: levelled is not among the complexities, and a tower can't be made at it
//	ft:id=manufacture.levelled.levelled_is_not_a_representation
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestLevelledIsNotARepresentation(t *testing.T) {
	for _, name := range Complexities() {
		if name == Levelled {
			t.Error("levelled is named a representation")
		}
	}
	row, err := KindNamed("tower")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := MakeWithComplexity(row, sow(1), Levelled); err == nil {
		t.Error("a tower was made at the level levelled")
	}
}

// TestATerraceLevelledFromNearIsFinerThanFromFar
//
//	tests: KindNamed, MakeLevelled
//	behaviour: a terrace levelled for a near eye has more grouped parts than for one 4000 off
//	ft:id=manufacture.levelled.a_terrace_levelled_from_near_is_finer_than_from_far
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestATerraceLevelledFromNearIsFinerThanFromFar(t *testing.T) {
	row, err := KindNamed("terrace-portofino")
	if err != nil {
		t.Fatal(err)
	}
	ladder, err := cities.Ladder(buildingLadder)
	if err != nil {
		t.Fatal(err)
	}
	faces := func(from maths.Vec) int {
		eye := strategies.Eye{Place: maths.Subspace{Origin: from,
			Orientation: maths.LookAtUp(from, maths.V(20, 5, 0),
				maths.Up)}, Wide: 1, Across: 960, Down: 540}
		leveller, err := cities.NewLeveller(eye, ladder)
		if err != nil {
			t.Fatal(err)
		}
		made, err := MakeLevelled(row, sow(1), cities.Pass{
			Leveller: leveller, Sees: eye.Sees, Finest: "demo"},
			maths.Subspace{})
		if err != nil {
			t.Fatal(err)
		}
		parts := 0
		for _, count := range made.groupParts {
			parts += count
		}
		return parts
	}
	near, far := faces(maths.V(0, 2, 15)), faces(maths.V(0, 50, 4000))
	if !(near > far) {
		t.Errorf("a terrace near is %d parts, far %d", near, far)
	}
}
