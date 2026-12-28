// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package skeleton

import (
	"errors"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestTheSkeletonsErrorsMatchTheirSentinels holds that each refusal
// wraps its exported value and keeps its message, and the anti-test, that
// it matches no other.
//
//	tests: Skeleton.Holders, Joints.Turned
//	behaviour: a missing bone and a bone with no range give errors that match only their own sentinel
//	ft:id=bioforms.skeleton.seams.the_skeletons_errors_match_their_sentinels
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-08
func TestTheSkeletonsErrorsMatchTheirSentinels(test *testing.T) {
	bones := testArm(test)
	_, err := bones.Holders([]string{"wing"}, nil, .1)
	if !errors.Is(err, ErrNoBone) || err.Error() != "skeleton: no such bone: wing" {
		test.Fatalf("a bone not here gave %q", err)
	}
	if errors.Is(err, ErrUnjointed) || errors.Is(err, ErrPastJoint) {
		test.Error("no such bone matched a joint's sentinel")
	}
	_, err = (Joints{}).Turned(bones, Pose{}, "upper", 0, 0, 0)
	if !errors.Is(err, ErrUnjointed) || errors.Is(err, ErrNoBone) {
		test.Errorf("a bone with no range gave %v", err)
	}
}

// TestAWeighingByRestBindsAsASkinInputWeighs holds that a weighing of
// rest points alone binds a skin, and is asked each point's place and
// not its index; the anti-test is that a weighing that holds nothing is
// still refused by the binding.
//
//	tests: WeighByRest, Skeleton.BindSkin
//	behaviour: a skin weighed by rest position binds each point to its bone, and no weights are refused
//	ft:id=bioforms.skeleton.seams.a_weighing_by_rest_binds_as_a_skin_input_weighs
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-08
func TestAWeighingByRestBindsAsASkinInputWeighs(test *testing.T) {
	bones := testArm(test)
	points := []maths.Vec{maths.V(.5, 0, 0), maths.V(1.5, 0, 0)}
	byPlace := func(rest maths.Vec) []Influence {
		return []Influence{NewInfluence(int(rest.X), 1)}
	}
	skin, err := bones.BindSkin(SkinInput{Points: points, Weigh: WeighByRest(byPlace)})
	if err != nil {
		test.Fatal(err)
	}
	if skin.Influences(0)[0].Bone() != 0 || skin.Influences(1)[0].Bone() != 1 {
		test.Error("a point was not weighed by where it rests")
	}
	none := func(maths.Vec) []Influence { return nil }
	if _, err := bones.BindSkin(SkinInput{Points: points, Weigh: WeighByRest(none)}); err == nil {
		test.Error("a weighing that holds nothing was bound")
	}
}
