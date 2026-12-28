// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package skeleton

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// within is how near two places are for a test to call them one.
const within = 1e-9

// testArm is a root bone and a child along x, each one long.
func testArm(test *testing.T) *Skeleton {
	test.Helper()
	bones := New()
	if err := bones.Add("upper", "", maths.V(0, 0, 0), maths.V(1, 0, 0),
		.1, .1); err != nil {
		test.Fatal(err)
	}
	if err := bones.Add("lower", "upper", maths.V(1, 0, 0),
		maths.V(2, 0, 0), .1, .1); err != nil {
		test.Fatal(err)
	}
	return bones
}

// TestTheRestPoseMovesNothing
//
//	tests: Skeleton.Frames, Frame.Apply
//	behaviour: in the rest pose no bone moves a point
//	ft:id=bioforms.skeleton.skeleton.the_rest_pose_moves_nothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestTheRestPoseMovesNothing(test *testing.T) {
	bones := testArm(test)
	for _, frame := range bones.Frames(Pose{}) {
		p := maths.V(.3, .2, -.4)
		if !frame.Apply(p).Near(p, within) {
			test.Fatalf("rest moved %v to %v", p, frame.Apply(p))
		}
	}
}

// TestATurnMovesTheChildAndNotTheParent
//
//	tests: NewTurn, Pose.With, Skeleton.Frames, Frame.Apply
//	behaviour: a quarter turn of the lower joint takes its tip to (1, 1, 0) and leaves the parent
//	ft:id=bioforms.skeleton.skeleton.a_turn_moves_the_child_and_not_the_parent
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestATurnMovesTheChildAndNotTheParent(test *testing.T) {
	bones := testArm(test)
	turn := NewTurn(maths.V(0, 0, 1), math.Pi/2)
	pose := Pose{}.With("lower", turn)
	frames := bones.Frames(pose)
	tip := frames[1].Apply(maths.V(2, 0, 0))
	if !tip.Near(maths.V(1, 1, 0), within) {
		test.Fatalf("the child's tip went to %v", tip)
	}
	if !frames[0].Apply(maths.V(1, 0, 0)).Near(maths.V(1, 0, 0), within) {
		test.Fatal("the parent moved")
	}
}

// TestAParentsTurnCarriesTheChild
//
//	tests: NewTurn, Pose.With, Frame.Apply, Skeleton.Frames
//	behaviour: a quarter turn of the upper joint carries the child's tip to (0, 2, 0)
//	ft:id=bioforms.skeleton.skeleton.a_parents_turn_carries_the_child
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAParentsTurnCarriesTheChild(test *testing.T) {
	bones := testArm(test)
	turn := NewTurn(maths.V(0, 0, 1), math.Pi/2)
	pose := Pose{}.With("upper", turn)
	tip := bones.Frames(pose)[1].Apply(maths.V(2, 0, 0))
	if !tip.Near(maths.V(0, 2, 0), within) {
		test.Fatalf("the child's tip went to %v", tip)
	}
}

// TestATurnKeepsABonesLength
//
//	tests: Pose.With, Skeleton.Frames, Frame.Apply
//	behaviour: after turns on both joints the lower bone is still 1 long
//	ft:id=bioforms.skeleton.skeleton.a_turn_keeps_a_bones_length
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestATurnKeepsABonesLength(test *testing.T) {
	bones := testArm(test)
	upperTurn := NewTurn(maths.V(1, 2, 3), .7)
	lowerTurn := NewTurn(maths.V(-2, 1, 0), 1.1)
	pose := Pose{}.With("upper", upperTurn).With("lower", lowerTurn)
	frames := bones.Frames(pose)
	head := frames[1].Apply(bones.Bone(1).Head())
	tail := frames[1].Apply(bones.Bone(1).Tail())
	if math.Abs(tail.Sub(head).Len()-1) > within {
		test.Fatalf("length %v", tail.Sub(head).Len())
	}
}

// TestCarryBlendsByWeight
//
//	tests: Carry
//	behaviour: a point weighted evenly goes halfway between two bones, and one with no weights stays
//	ft:id=bioforms.skeleton.skeleton.carry_blends_by_weight
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestCarryBlendsByWeight(test *testing.T) {
	bones := testArm(test)
	turn := NewTurn(maths.V(0, 0, 1), math.Pi/2)
	pose := Pose{}.With("lower", turn)
	frames := bones.Frames(pose)
	p := maths.V(2, 0, 0)
	half := Carry(p, frames, []Influence{NewInfluence(0, 1),
		NewInfluence(1, 1)})
	if !half.Near(maths.V(1.5, .5, 0), within) {
		test.Fatalf("half and half went to %v", half)
	}
	if !Carry(p, frames, nil).Near(p, within) {
		test.Fatal("a point no bone moves was moved")
	}
}

// TestAColumnNamesAndCountsItsVertebrae
//
//	tests: Skeleton.Column, NewRegion, Skeleton.Count
//	behaviour: a column names 7 C and 10 T vertebrae, joins T1 to C7 and ends where its path ends
//	ft:id=bioforms.skeleton.skeleton.a_column_names_and_counts_its_vertebrae
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAColumnNamesAndCountsItsVertebrae(test *testing.T) {
	bones := New()
	path := func(share float64) (maths.Vec, float64) {
		return maths.V(-share*4, 0, 0), .05
	}
	err := bones.Column("", []Region{NewRegion("C", 7, .2, .2),
		NewRegion("T", 10, 1, 1)}, path)
	if err != nil {
		test.Fatal(err)
	}
	if bones.Count("C") != 7 || bones.Count("T") != 10 {
		test.Fatalf("counts %d and %d", bones.Count("C"), bones.Count("T"))
	}
	t1, _ := bones.Find("T1")
	c7, _ := bones.Find("C7")
	if bones.Bone(t1).Parent() != c7 ||
		!bones.Bone(t1).Head().Near(bones.Bone(c7).Tail(), within) {
		test.Fatal("T1 does not follow C7")
	}
	if last, _ := bones.Find("T10"); math.Abs(
		bones.Bone(last).Tail().X+4) > within {
		test.Fatal("the column does not end at the path's end")
	}
}

// TestAHandHasItsDigitsBones
//
//	tests: NewHand, Hand.Arm, Hand.Digit, Skeleton.Hand
//	behaviour: a hand with two digits gets arm, carpal and finger bones, with no phalanx it was not given
//	ft:id=bioforms.skeleton.skeleton.a_hand_has_its_digits_bones
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAHandHasItsDigitsBones(test *testing.T) {
	bones := New()
	hand := NewHand(maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0),
		.05).Arm(.2, .2, .05).Digit(.1, .2, .1, .1).Digit(-.1, -.2, .1)
	if err := bones.Hand("right-", "", hand); err != nil {
		test.Fatal(err)
	}
	for _, name := range []string{"right-humerus", "right-radius",
		"right-ulna", "right-carpal1", "right-metacarpal1",
		"right-phalanx1-1", "right-carpal2", "right-metacarpal2"} {
		if _, ok := bones.Find(name); !ok {
			test.Fatalf("no %s", name)
		}
	}
	if bones.Count("right-phalanx2") != 0 {
		test.Fatal("the second digit has a phalanx it was not given")
	}
}

// TestEachBoneIsDrawnClosed
//
//	tests: Skeleton.Mesh, Skeleton.Frames
//	behaviour: the one mesh drawn for an arm's two bones has no open edge
//	ft:id=bioforms.skeleton.skeleton.each_bone_is_drawn_closed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestEachBoneIsDrawnClosed(test *testing.T) {
	bones := testArm(test)
	points, faces := bones.Mesh(bones.Frames(Pose{}))
	made, err := mesh.New(points, faces, nil, false)
	if err != nil {
		test.Fatal(err)
	}
	if !made.Closed() {
		test.Fatal("the bones are not closed")
	}
}

// Anti-tests: what a skeleton refuses.

// TestABoneOfNoLengthIsRefused
//
//	tests: Skeleton.Add, New
//	behaviour: a bone whose head and tail are one point is refused as too short
//	ft:id=bioforms.skeleton.skeleton.a_bone_of_no_length_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestABoneOfNoLengthIsRefused(test *testing.T) {
	err := New().Add("a", "", maths.V(1, 1, 1), maths.V(1, 1, 1), .1, .1)
	if !errors.Is(err, errShortBone) {
		test.Fatalf("got %v", err)
	}
}

// TestABoneOfNoThicknessIsRefused
//
//	tests: Skeleton.Add, New
//	behaviour: a radius of 0 at one end gets a bone refused
//	ft:id=bioforms.skeleton.skeleton.a_bone_of_no_thickness_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestABoneOfNoThicknessIsRefused(test *testing.T) {
	err := New().Add("a", "", maths.V(0, 0, 0), maths.V(1, 0, 0), 0, .1)
	if !errors.Is(err, errThickness) {
		test.Fatalf("got %v", err)
	}
}

// TestAMissingParentIsRefused
//
//	tests: Skeleton.Add, New
//	behaviour: a bone naming a parent that was never added is refused
//	ft:id=bioforms.skeleton.skeleton.a_missing_parent_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAMissingParentIsRefused(test *testing.T) {
	err := New().Add("a", "b", maths.V(0, 0, 0), maths.V(1, 0, 0), .1, .1)
	if !errors.Is(err, errNoParent) {
		test.Fatalf("got %v", err)
	}
}

// TestANameUsedTwiceIsRefused
//
//	tests: Skeleton.Add
//	behaviour: adding a second bone named lower is refused
//	ft:id=bioforms.skeleton.skeleton.a_name_used_twice_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestANameUsedTwiceIsRefused(test *testing.T) {
	bones := testArm(test)
	err := bones.Add("lower", "", maths.V(0, 0, 0), maths.V(1, 0, 0), .1, .1)
	if !errors.Is(err, errSameName) {
		test.Fatalf("got %v", err)
	}
}

// TestAnEmptyRegionIsRefused
//
//	tests: Skeleton.Column, New, NewRegion
//	behaviour: a column with a region of 0 vertebrae, or with no regions, is refused
//	ft:id=bioforms.skeleton.skeleton.an_empty_region_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAnEmptyRegionIsRefused(test *testing.T) {
	path := func(float64) (maths.Vec, float64) { return maths.Vec{}, .1 }
	err := New().Column("", []Region{NewRegion("L", 0, 1, 1)}, path)
	if !errors.Is(err, errRegion) {
		test.Fatalf("got %v", err)
	}
	if err := New().Column("", nil, path); !errors.Is(err, errNoVertebrae) {
		test.Fatalf("got %v", err)
	}
}

// TestADigitWithNoBonesIsRefused
//
//	tests: Skeleton.Hand, NewHand, Hand.Digit
//	behaviour: a hand whose digit has only zero lengths is refused
//	ft:id=bioforms.skeleton.skeleton.a_digit_with_no_bones_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestADigitWithNoBonesIsRefused(test *testing.T) {
	hand := NewHand(maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0),
		.05).Arm(.2, .2, .05).Digit(0, 0)
	if err := New().Hand("", "", hand); !errors.Is(err, errNoDigit) {
		test.Fatalf("got %v", err)
	}
}
