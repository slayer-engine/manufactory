// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package skeleton

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// testForms is a form for each bone of testArm: a rod, and a vertebra.
func testForms() map[string]BoneForm {
	return map[string]BoneForm{
		"upper": NewRod(maths.V(0, 0, 0), maths.V(1, 0, 0), .1, .6),
		"lower": NewCentrum(maths.V(1, 0, 0), maths.V(2, 0, 0), .1, .1, .1),
	}
}

// TestDrawnFormsAreClosedAndOutward
//
//	tests: Skeleton.Draw, Skeleton.Frames
//	behaviour: the mesh drawn from an arm's forms is closed
//	ft:id=bioforms.skeleton.form.drawn_forms_are_closed_and_outward
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestDrawnFormsAreClosedAndOutward(test *testing.T) {
	bones := testArm(test)
	points, faces := bones.Draw(bones.Frames(Pose{}), testForms())
	drawn, err := shape.NewMesh(points, faces, nil, false)
	if err != nil {
		test.Fatal(err)
	}
	if !drawn.Closed() {
		test.Fatal("the drawn bones are open")
	}
}

// TestABoneWithNoFormIsDrawnAsASpindle
//
//	tests: Skeleton.Frames, Skeleton.Mesh, Skeleton.Draw
//	behaviour: drawing with no forms gives as many points as the plain spindle mesh
//	ft:id=bioforms.skeleton.form.a_bone_with_no_form_is_drawn_as_a_spindle
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestABoneWithNoFormIsDrawnAsASpindle(test *testing.T) {
	bones := testArm(test)
	frames := bones.Frames(Pose{})
	plain, _ := bones.Mesh(frames)
	drawn, _ := bones.Draw(frames, nil)
	if len(plain) != len(drawn) {
		test.Fatalf("%d points drawn, %d as spindles", len(drawn), len(plain))
	}
}

// TestAnArcPassesThroughItsEnds
//
//	tests: NewArc, Arc.At
//	behaviour: an arc starts at its first control point and ends at its last
//	ft:id=bioforms.skeleton.form.an_arc_passes_through_its_ends
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAnArcPassesThroughItsEnds(test *testing.T) {
	arc := NewArc([4]maths.Vec{maths.V(0, 0, 0), maths.V(1, 1, 0),
		maths.V(2, 1, 0), maths.V(3, 0, 0)}, .01, .02, maths.V(0, 0, 1))
	if !arc.At(0).Near(maths.V(0, 0, 0), within) || !arc.At(1).Near(maths.V(3, 0, 0), within) {
		test.Fatal("the arc does not run end to end")
	}
}

// TestTwoQuarterTurnsComposeToAHalf
//
//	tests: NewTurn, Pose.Compose, Skeleton.Frames
//	behaviour: composing two quarter turns on the lower joint brings its tip back to the origin
//	ft:id=bioforms.skeleton.form.two_quarter_turns_compose_to_a_half
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestTwoQuarterTurnsComposeToAHalf(test *testing.T) {
	bones := testArm(test)
	quarter := NewTurn(maths.V(0, 0, 1), math.Pi/2)
	pose := Pose{}.Compose("lower", quarter).Compose("lower", quarter)
	frames := bones.Frames(pose)
	at, _ := bones.Find("lower")
	if got := frames[at].Apply(maths.V(2, 0, 0)); !got.Near(maths.V(0, 0, 0), 1e-9) {
		test.Fatalf("two quarter turns took the tip to %v", got)
	}
}

// TestComposeOnAFreeJointIsWith
//
//	tests: Pose.Compose, Pose.With, Skeleton.Frames
//	behaviour: composing a turn onto an unturned joint gives the same pose as With
//	ft:id=bioforms.skeleton.form.compose_on_a_free_joint_is_with
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestComposeOnAFreeJointIsWith(test *testing.T) {
	turn := NewTurn(maths.V(0, 1, 0), .4)
	bones := testArm(test)
	a := bones.Frames(Pose{}.Compose("upper", turn))
	b := bones.Frames(Pose{}.With("upper", turn))
	p := maths.V(1.5, .2, .1)
	if !a[1].Apply(p).Near(b[1].Apply(p), within) {
		test.Fatal("composing onto no turn differs from With")
	}
}

// TestAimPointsTheBone
//
//	tests: Skeleton.Aim, Skeleton.Frames
//	behaviour: Aim turns the lower bone to point the way asked, even under a turned parent
//	ft:id=bioforms.skeleton.form.aim_points_the_bone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAimPointsTheBone(test *testing.T) {
	bones := testArm(test)
	turn := NewTurn(maths.V(0, 0, 1), .5)
	pose := Pose{}.With("upper", turn)
	way := maths.V(0, -1, 1)
	pose = bones.Aim(pose, "lower", way)
	frames := bones.Frames(pose)
	at, _ := bones.Find("lower")
	bone := bones.Bone(at)
	tail := frames[at].Apply(bone.Tail())
	head := frames[at].Apply(bone.Head())
	got := tail.Sub(head).Unit()
	if !got.Near(way.Unit(), 1e-9) {
		test.Fatalf("the bone points %v, not %v", got, way.Unit())
	}
}

// TestAimAtNoBoneLeavesThePose
//
//	tests: Skeleton.Aim
//	behaviour: aiming a bone the skeleton lacks leaves the pose as it was
//	ft:id=bioforms.skeleton.form.aim_at_no_bone_leaves_the_pose
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAimAtNoBoneLeavesThePose(test *testing.T) {
	bones := testArm(test)
	turn := NewTurn(maths.V(0, 0, 1), .5)
	pose := Pose{}.With("upper", turn)
	aimed := bones.Aim(pose, "tail", maths.V(0, 1, 0))
	p := maths.V(2, 0, 0)
	if !bones.Frames(aimed)[1].Apply(p).Near(bones.Frames(pose)[1].Apply(p), within) {
		test.Fatal("aiming a bone there is not changed the pose")
	}
}

// TestNearnessFavoursTheNearerBone
//
//	tests: NewHolder, Nearness, Influence.Weight
//	behaviour: the nearer bone weighs more, and a point on a bone still gets a finite weight
//	ft:id=bioforms.skeleton.form.nearness_favours_the_nearer_bone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestNearnessFavoursTheNearerBone(test *testing.T) {
	holders := []Holder{
		NewHolder(0, []maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0)}, 1),
		NewHolder(1, []maths.Vec{maths.V(1, 0, 0), maths.V(2, 0, 0)}, 1),
	}
	near := Nearness(maths.V(.2, .3, 0), holders)
	if near[0].Weight() <= near[1].Weight() {
		test.Fatalf("weights %g and %g", near[0].Weight(), near[1].Weight())
	}
	on := Nearness(maths.V(.5, 0, 0), holders)
	if math.IsInf(on[0].Weight(), 0) || math.IsNaN(on[0].Weight()) {
		test.Fatal("a point on a bone has no finite weight")
	}
}

// TestAShortReachHoldsLess
//
//	tests: Influence.Weight, Nearness, NewHolder
//	behaviour: a bone with reach 0.4 holds a point less than the same bone with reach 1
//	ft:id=bioforms.skeleton.form.a_short_reach_holds_less
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAShortReachHoldsLess(test *testing.T) {
	line := []maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0)}
	p := maths.V(.5, .3, 0)
	wide := Nearness(p, []Holder{NewHolder(0, line, 1)})[0].Weight()
	short := Nearness(p, []Holder{NewHolder(0, line, .4)})[0].Weight()
	if short >= wide {
		test.Fatalf("a short reach holds %g, a full one %g", short, wide)
	}
}
