// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package skeleton

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// jointedArm is a root bone along minus x and a hinged child beyond it,
// with joint ranges on both.
func jointedArm(t *testing.T) (*Skeleton, Joints) {
	t.Helper()
	made := New()
	if err := made.Add("upper", "", maths.Vec{}, maths.V(-1, 0, 0), .05,
		.04); err != nil {
		t.Fatal(err)
	}
	if err := made.Add("lower", "upper", maths.V(-1, 0, 0),
		maths.V(-2, 0, 0), .04, .03); err != nil {
		t.Fatal(err)
	}
	joints := Joints{}.With("upper", Hinge(-math.Pi/2, math.Pi/2)).
		With("lower", Hinge(0, 1))
	return made, joints
}

// TestAFlexLiftsABoneThatPointsBack
//
//	tests: Joints.Turned, Skeleton.Find, Frame.Apply, Skeleton.Frames
//	behaviour: a quarter flex of the upper bone takes an arm pointing back along -x up to y = 2
//	ft:id=bioforms.skeleton.joint.a_flex_lifts_a_bone_that_points_back
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAFlexLiftsABoneThatPointsBack(t *testing.T) {
	made, joints := jointedArm(t)
	pose, err := joints.Turned(made, Pose{}, "upper", math.Pi/2, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	at, _ := made.Find("lower")
	moved := made.Frames(pose)[at].Apply(maths.V(-2, 0, 0))
	if math.Abs(moved.Y-2) > 1e-9 || math.Abs(moved.X) > 1e-9 {
		t.Fatalf("a quarter flex left the tail at %v", moved)
	}
}

// TestATurnReplacesTheBonesEarlierTurn
//
//	tests: Joints.Turned, Skeleton.Find, Frame.Apply, Skeleton.Frames
//	behaviour: turning a bone again, by nothing, undoes its earlier turn instead of adding to it
//	ft:id=bioforms.skeleton.joint.a_turn_replaces_the_bones_earlier_turn
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestATurnReplacesTheBonesEarlierTurn(t *testing.T) {
	made, joints := jointedArm(t)
	pose, err := joints.Turned(made, Pose{}, "lower", 1, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	pose, err = joints.Turned(made, pose, "lower", 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	at, _ := made.Find("lower")
	if made.Frames(pose)[at].Apply(maths.V(-2, 0, 0)).
		Sub(maths.V(-2, 0, 0)).Len() > 1e-9 {
		t.Fatal("a turn of nothing kept the earlier turn")
	}
}

// TestATurnPastItsJointIsRefused
//
//	tests: Joints.Turned
//	behaviour: a flex below 0, past 1 or not a number, and a sideways bend of a hinge, are refused
//	ft:id=bioforms.skeleton.joint.a_turn_past_its_joint_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestATurnPastItsJointIsRefused(t *testing.T) {
	made, joints := jointedArm(t)
	for _, angle := range [...]float64{-.1, 1.1, math.NaN()} {
		_, err := joints.Turned(made, Pose{}, "lower", angle, 0, 0)
		if !errors.Is(err, ErrPastJoint) {
			t.Fatalf("flex %v gave %v", angle, err)
		}
	}
	if _, err := joints.Turned(made, Pose{}, "lower", 0, .1,
		0); !errors.Is(err, ErrPastJoint) {
		t.Fatalf("a hinge bent sideways: %v", err)
	}
}

// TestATurnOfABoneWithNoRangeOrNotHereIsRefused
//
//	tests: Joints.Turned
//	behaviour: turning a bone with no range gives ErrUnjointed, and a missing bone gives ErrNoBone
//	ft:id=bioforms.skeleton.joint.a_turn_of_a_bone_with_no_range_or_not_here_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestATurnOfABoneWithNoRangeOrNotHereIsRefused(t *testing.T) {
	made, _ := jointedArm(t)
	if _, err := (Joints{}).Turned(made, Pose{}, "upper", 0, 0,
		0); !errors.Is(err, ErrUnjointed) {
		t.Fatalf("a bone with no range gave %v", err)
	}
	if _, err := (Joints{}).Turned(made, Pose{}, "wing", 0, 0,
		0); !errors.Is(err, ErrNoBone) {
		t.Fatalf("a bone not here gave %v", err)
	}
}

// TestLimitIsTheJointsRange
//
//	tests: Joints.Limit
//	behaviour: the lower joint flexes from 0 to 1, and an axis past the last is not found
//	ft:id=bioforms.skeleton.joint.limit_is_the_joints_range
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestLimitIsTheJointsRange(t *testing.T) {
	_, joints := jointedArm(t)
	low, high, found := joints.Limit("lower", Flex)
	if !found || low != 0 || high != 1 {
		t.Fatalf("the elbow's range is %v to %v, found %v", low, high, found)
	}
	if _, _, found := joints.Limit("lower", jointAxes); found {
		t.Fatal("a fourth axis was found")
	}
}

// TestHoldersFollowTheirBonesAndRefuseStrangers
//
//	tests: Skeleton.Holders, Carry, Nearness
//	behaviour: skin near the elbow moves with it, and a missing bone or a reach of 0 is refused
//	ft:id=bioforms.skeleton.joint.holders_follow_their_bones_and_refuse_strangers
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestHoldersFollowTheirBonesAndRefuseStrangers(t *testing.T) {
	made, joints := jointedArm(t)
	holders, err := made.Holders([]string{"upper", "lower"}, nil, .1)
	if err != nil {
		t.Fatal(err)
	}
	point := maths.V(-1.9, .05, 0)
	pose, err := joints.Turned(made, Pose{}, "lower", 1, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	moved := Carry(point, made.Frames(pose), Nearness(point, holders))
	if moved.Sub(point).Len() < .3 {
		t.Fatalf("the elbow's turn left the skin at %v", moved)
	}
	if _, err := made.Holders([]string{"wing"}, nil,
		.1); !errors.Is(err, ErrNoBone) {
		t.Fatalf("a bone not here gave %v", err)
	}
	if _, err := made.Holders([]string{"upper"}, nil,
		0); !errors.Is(err, errReach) {
		t.Fatalf("no reach gave %v", err)
	}
}

// TestARayRunsItsLengthsEndToEnd
//
//	tests: Skeleton.Ray, Skeleton.Find, Bone.Tail, Skeleton.Bone
//	behaviour: a ray's three lengths run end to end to x = -2.1, and a ray with no lengths is refused
//	ft:id=bioforms.skeleton.joint.a_ray_runs_its_lengths_end_to_end
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestARayRunsItsLengthsEndToEnd(t *testing.T) {
	made, _ := jointedArm(t)
	names, err := made.Ray("digit", "lower", maths.V(-2, 0, 0),
		maths.V(-1, 0, 0), []float64{.05, .03, .02}, .005)
	if err != nil {
		t.Fatal(err)
	}
	at, found := made.Find(names[2])
	if !found || math.Abs(made.Bone(at).Tail().X+2.1) > 1e-9 {
		t.Fatalf("the ray ends at %v", made.Bone(at).Tail())
	}
	if _, err := made.Ray("toe", "lower", maths.Vec{}, maths.V(1, 0, 0),
		nil, .005); !errors.Is(err, errRay) {
		t.Fatalf("no lengths gave %v", err)
	}
}

// TestALoftIsClosedAndLiftedBetweenItsSections
//
//	tests: NewLoft, NewLoftSection, Loft.at, Loft.Build
//	behaviour: a loft is closed and eases width and lift between sections, and none draws no points
//	ft:id=bioforms.skeleton.joint.a_loft_is_closed_and_lifted_between_its_sections
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestALoftIsClosedAndLiftedBetweenItsSections(t *testing.T) {
	loft := NewLoft(maths.Vec{}, maths.V(1, 0, 0), maths.Up,
		NewLoftSection(.1, .1, .05, 0), NewLoftSection(.9, .02, .02, .1))
	if middle := loft.at(.5); math.Abs(middle.lift-.05) > 1e-9 ||
		math.Abs(middle.wide-.06) > 1e-9 {
		t.Fatalf("half way the loft is %+v", middle)
	}
	points, faces := loft.Build(nil, nil,
		func(point maths.Vec) maths.Vec { return point })
	built, err := mesh.New(points, faces, nil, false)
	if err != nil || !built.Closed() {
		t.Fatalf("the loft is not a closed piece: %v", err)
	}
	if points, _ := NewLoft(maths.Vec{}, maths.V(1, 0, 0),
		maths.Up).Build(nil, nil, func(p maths.Vec) maths.Vec {
		return p
	}); len(points) != 0 {
		t.Fatal("a loft of no sections added points")
	}
}
