// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package skeleton

import (
	"errors"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// testCheckSkeleton is a skeleton of two bones, a root and one hung from
// it, failing the test if either is refused.
func testCheckSkeleton(t *testing.T) *Skeleton {
	t.Helper()
	bones := New()
	for _, row := range []struct{ name, parent string }{
		{"root", ""}, {"limb", "root"},
	} {
		err := bones.Add(row.name, row.parent, maths.V(0, 0, 0),
			maths.V(1, 0, 0), .1, .1)
		if err != nil {
			t.Fatal(err)
		}
	}
	return bones
}

// TestCheckPassesAPoseOfJointsTheSkeletonHas
//
//	tests: NewTurn, Pose.With, Pose.Compose, Skeleton.Check
//	behaviour: a pose of none, one or both of the skeleton's own joints passes Check
//	ft:id=bioforms.skeleton.check.check_passes_a_pose_of_joints_the_skeleton_has
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestCheckPassesAPoseOfJointsTheSkeletonHas(t *testing.T) {
	bones := testCheckSkeleton(t)
	turn := NewTurn(maths.V(0, 0, 1), .3)
	for name, pose := range map[string]Pose{
		"no turn": {}, "one": Pose{}.With("limb", turn),
		"both": Pose{}.With("root", turn).Compose("limb", turn),
	} {
		if err := bones.Check(pose); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// TestCheckNamesEveryJointWithNoBone
//
//	tests: NewTurn, Pose.Compose, Pose.With, Skeleton.Check
//	behaviour: Check refuses joints with no bone, naming antler and wing but not the real limb
//	ft:id=bioforms.skeleton.check.check_names_every_joint_with_no_bone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestCheckNamesEveryJointWithNoBone(t *testing.T) {
	bones := testCheckSkeleton(t)
	turn := NewTurn(maths.V(0, 0, 1), .3)
	pose := Pose{}.With("limb", turn).With("wing", turn).Compose("antler", turn)
	err := bones.Check(pose)
	if !errors.Is(err, ErrNoJoint) {
		t.Fatalf("a pose turning two joints with no bone gave %v", err)
	}
	said := err.Error()
	if !strings.Contains(said, "antler, wing") || strings.Contains(said, "limb") {
		t.Fatalf("the refusal names %q", said)
	}
}
