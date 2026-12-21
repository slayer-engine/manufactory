// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package whales

import (
	"errors"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
)

// orcaTestCarry is rest point p carried in pose by the bones it is
// bound to.
func orcaTestCarry(test *testing.T, pose skeleton.Pose,
	p maths.Vec,
) maths.Vec {
	test.Helper()
	bones := orcaTestSkeleton(test)
	frames := bones.Frames(pose)
	axis := orcaAxis(bones)
	return skeleton.Carry(p, frames,
		orcaBind(bones, axis, p))
}

// TestEveryPointOfTheSkinIsBound
//
//	tests: orca_clean_05_poses
//	behaviour: every point of the skin is bound
//	ft:id=manufacture.orca_clean_05_poses.every_point_of_the_skin_is_bound
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestEveryPointOfTheSkinIsBound(test *testing.T) {
	binding, err := orcaBinding()
	if err != nil {
		test.Fatal(err)
	}
	for i, hold := range binding {
		total := 0.
		for _, each := range hold {
			total += each.Weight()
		}
		if total <= 0 {
			test.Fatalf("point %d is bound to no bone", i)
		}
	}
}

// TestTheFlipperTipFollowsTheHumerus
//
//	tests: orca_clean_05_poses
//	behaviour: the flipper tip follows the humerus
//	ft:id=manufacture.orca_clean_05_poses.the_flipper_tip_follows_the_humerus
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestTheFlipperTipFollowsTheHumerus(test *testing.T) {
	bones := orcaTestSkeleton(test)
	tip := maths.V(orcaFlipperRootX, orcaFlipperRootY, orcaFlipperRootZ).
		Add(orcaFlipperSpan.Scale(orcaFlipperAt + orcaFlipperReach/2))
	hold := orcaBind(bones, orcaAxis(bones), tip)
	humerus := orcaMust(bones, "right-humerus")
	last := hold[len(hold)-1]
	if last.Bone() != humerus || last.Weight() < .99 {
		test.Fatalf("the flipper's tip is held by %v", hold)
	}
}

// TestTheSpyHopRaisesTheHeadAboveTheFlukes
//
//	tests: orca_clean_05_poses
//	behaviour: the spy hop raises the head above the flukes
//	ft:id=manufacture.orca_clean_05_poses.the_spy_hop_raises_the_head_above_the_flukes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestTheSpyHopRaisesTheHeadAboveTheFlukes(test *testing.T) {
	pose := orcaSpyHopPose(orcaTestSkeleton(test))
	snout := orcaTestCarry(test, pose, maths.V(3, 0, 0))
	flukes := orcaTestCarry(test, pose, maths.V(-2.8, 0, 0))
	if snout.Y-flukes.Y < 4 {
		test.Fatalf("snout at %v, flukes at %v: not upright", snout, flukes)
	}
}

// TestTheSpyHopTurnsTheFlippersOut
//
//	tests: orca_clean_05_poses
//	behaviour: the spy hop turns the flippers out
//	ft:id=manufacture.orca_clean_05_poses.the_spy_hop_turns_the_flippers_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestTheSpyHopTurnsTheFlippersOut(test *testing.T) {
	pose := orcaSpyHopPose(orcaTestSkeleton(test))
	upright := skeleton.Pose{}.Carried(skeleton.TurnAbout(orcaSpyHopPivot,
		orcaAcross, orcaSpyHopTilt))
	tip := maths.V(orcaFlipperRootX, orcaFlipperRootY, orcaFlipperRootZ).
		Add(orcaFlipperSpan.Scale(orcaFlipperAt + orcaFlipperReach/2))
	out := orcaTestCarry(test, pose, tip)
	still := orcaTestCarry(test, upright, tip)
	if out.Z <= still.Z {
		test.Fatalf("the right flipper did not turn out: %v, %v", out, still)
	}
}

// Anti-tests: what a pose must not do.

// TestTheRestPoseMovesNoSkin
//
//	tests: orca_clean_05_poses
//	behaviour: the rest pose moves no skin
//	ft:id=manufacture.orca_clean_05_poses.the_rest_pose_moves_no_skin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestTheRestPoseMovesNoSkin(test *testing.T) {
	for _, p := range orcaRest().points[:500] {
		if moved := orcaTestCarry(test, skeleton.Pose{}, p); !moved.Near(p,
			1e-9) {
			test.Fatalf("%v moved to %v at rest", p, moved)
		}
	}
}

// TestTheSwimDoesNotMoveTheSkull
//
//	tests: orca_clean_05_poses
//	behaviour: the swim does not move the skull
//	ft:id=manufacture.orca_clean_05_poses.the_swim_does_not_move_the_skull
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestTheSwimDoesNotMoveTheSkull(test *testing.T) {
	bones := orcaTestSkeleton(test)
	frames := bones.Frames(orcaSwimPose(bones, .8))
	cranium := orcaMust(bones, "cranium")
	tip := bones.Bone(cranium).Tail()
	if !frames[cranium].Apply(tip).Near(tip, 1e-9) {
		test.Fatal("the swim moved the skull")
	}
}

// orcaTestMoved is how far frames carry the tail of the bone named name.
func orcaTestMoved(bones *skeleton.Skeleton, frames []skeleton.Frame,
	name string) float64 {
	at := orcaMust(bones, name)
	tail := bones.Bone(at).Tail()
	return frames[at].Apply(tail).Sub(tail).Len()
}

// TestTheSwimBendsOnlyBehindTheChest checks what the swim pose decides:
// the thoracics, which lie ahead of where the bending begins, stay
// where they are, and the last caudal's tail moves further than the
// first lumbar's, as the stroke grows toward the flukes.
//
//	tests: orca_clean_05_poses
//	behaviour: the swim bends only behind the chest
//	ft:id=manufacture.orca_clean_05_poses.the_swim_bends_only_behind_the_chest
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestTheSwimBendsOnlyBehindTheChest(test *testing.T) {
	bones := orcaTestSkeleton(test)
	frames := bones.Frames(orcaSwimPose(bones, 2.1))
	if d := orcaTestMoved(bones, frames, "T10"); !(d < 1e-9) {
		test.Fatalf("the last thoracic moved %v", d)
	}
	lumbar := orcaTestMoved(bones, frames, "L1")
	caudal := orcaTestMoved(bones, frames, "Ca24")
	if !(caudal > lumbar) {
		test.Fatalf("the last caudal moved %v, the first lumbar %v", caudal,
			lumbar)
	}
}

// Anti-test: a pose that names a joint the skeleton lacks is refused,
// naming it, and is not drawn as if the joint had turned.

// TestAPoseOfAMissingJointIsRefused
//
//	tests: orca_clean_05_poses
//	behaviour: a pose of a missing joint is refused
//	ft:id=manufacture.orca_clean_05_poses.a_pose_of_a_missing_joint_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestAPoseOfAMissingJointIsRefused(test *testing.T) {
	bones := orcaTestSkeleton(test)
	pose := orcaSpyHopPose(bones).With("right-humerous",
		skeleton.NewTurn(orcaAlong, 1))
	_, err := orcaPosed(bones, pose, maths.Local())
	if !errors.Is(err, errOrcaPose) ||
		!strings.Contains(err.Error(), "right-humerous") {
		test.Fatalf("a mistyped joint gave %v", err)
	}
}
