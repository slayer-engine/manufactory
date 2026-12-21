// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package primates

import (
	"reflect"
	"slices"
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/ocular"
	"github.com/slayer-engine/scrith/maths"
)

// TestStudyMakesSkinEyesAndGroom checks that the neutral study is a skin,
// two eyes and fibres, and that it keeps the pose it stands in.
//
//	tests: study
//	behaviour: study makes skin eyes and groom
//	ft:id=manufacture.study.study_makes_skin_eyes_and_groom
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestStudyMakesSkinEyesAndGroom(t *testing.T) {
	made, err := (Study{}).Make(1, Gaze{})
	if err != nil {
		t.Fatal(err)
	}
	if made.Pose == nil || len(made.Things) <= 3 {
		t.Fatalf("%d things, pose %v; want a groom after the skin and eyes", len(made.Things), made.Pose)
	}
}

// TestBareScalpStudyHasNoFibres is the anti-test of the one above: a bare
// scalp, and nothing else asked, is the skin and the two eyes only.
//
//	tests: study
//	behaviour: bare scalp study has no fibres
//	ft:id=manufacture.study.bare_scalp_study_has_no_fibres
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestBareScalpStudyHasNoFibres(t *testing.T) {
	made, err := (Study{BareScalp: true}).Make(1, Gaze{})
	if err != nil {
		t.Fatal(err)
	}
	if len(made.Things) != 3 {
		t.Fatalf("%d things, want the skin and two eyes", len(made.Things))
	}
}

// TestStudyExtentGrowsWithTheMediumGroom checks that the medium groom is
// given more room than the short one, on every side.
//
//	tests: study
//	behaviour: study extent grows with the medium groom
//	ft:id=manufacture.study.study_extent_grows_with_the_medium_groom
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestStudyExtentGrowsWithTheMediumGroom(t *testing.T) {
	short, err := (Study{}).Extent(1)
	if err != nil {
		t.Fatal(err)
	}
	medium, err := (Study{MediumScalp: true}).Extent(1)
	if err != nil {
		t.Fatal(err)
	}
	if medium.Min.X >= short.Min.X || medium.Max.X <= short.Max.X {
		t.Fatalf("medium %v does not hold short %v with room", medium, short)
	}
}

// TestStudyRigPosesTheBody checks that the rig makes the skin and two eyes
// at a pose, with the frames the bones stand in.
//
//	tests: study
//	behaviour: study rig poses the body
//	ft:id=manufacture.study.study_rig_poses_the_body
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestStudyRigPosesTheBody(t *testing.T) {
	rig, err := (Study{BareScalp: true}).Rig(2)
	if err != nil {
		t.Fatal(err)
	}
	made, frames, err := rig.Pose(ReachPose())
	if err != nil || frames == nil || len(made.Things) != 3 {
		t.Fatalf("rig made %d things, frames %v, %v", len(made.Things), frames, err)
	}
}

// TestIrisGazeMakesBothEyes checks that each colour gives a pair of eyes
// from a seed, and that the eyes look through a study as it is made.
//
//	tests: study
//	behaviour: iris gaze makes both eyes
//	ft:id=manufacture.study.iris_gaze_makes_both_eyes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestIrisGazeMakesBothEyes(t *testing.T) {
	for _, colour := range []ocular.Colour{ocular.Brown, ocular.Hazel, ocular.Blue} {
		gaze, err := IrisGaze(colour, 3)
		if err != nil {
			t.Fatal(err)
		}
		made, err := (Study{BareScalp: true}).Make(3, gaze)
		if err != nil || len(made.Things) != 3 {
			t.Fatalf("colour %v: %d things, %v", colour, len(made.Things), err)
		}
	}
}

// TestChestStudiesAreNamedAndDistinct checks the three forms and the nine
// pigments are all there, and no two of the pigments are the same skin.
//
//	tests: study
//	behaviour: chest studies are named and distinct
//	ft:id=manufacture.study.chest_studies_are_named_and_distinct
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestChestStudiesAreNamedAndDistinct(t *testing.T) {
	forms := ChestForms()
	for _, name := range []string{"adult-chest-study-broad", "adult-chest-study-long", "adult-chest-study-asymmetric"} {
		if _, found := forms[name]; !found {
			t.Errorf("no chest form %q", name)
		}
	}
	materials := ChestMaterials()
	if len(materials) != 9 {
		t.Fatalf("%d chest pigments, want nine", len(materials))
	}
	if _, found := materials["adult-chest-medium-high-chroma"]; !found {
		t.Fatal("no medium high-chroma pigment")
	}
	for first, one := range materials {
		for second, other := range materials {
			if first < second && reflect.DeepEqual(one, other) {
				t.Errorf("%s and %s are the same pigment study", first, second)
			}
		}
	}
}

// TestTheSamePigmentStudyIsCaught is the anti-test of the check above: a
// study compared with a copy of itself is equal, and with another is not.
//
//	tests: study
//	behaviour: the same pigment study is caught
//	ft:id=manufacture.study.the_same_pigment_study_is_caught
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestTheSamePigmentStudyIsCaught(t *testing.T) {
	materials := ChestMaterials()
	one := materials["adult-chest-medium-high-chroma"]
	if !reflect.DeepEqual(one, ChestStudy{one.Spec}) {
		t.Error("a copy of a study differs from it")
	}
	if reflect.DeepEqual(one, materials["adult-chest-medium-low-contrast"]) {
		t.Error("two different pigments compare as the same")
	}
}

// TestChestSkinIsOneThing checks that a chest study makes one skin, and
// that its box has volume.
//
//	tests: study
//	behaviour: chest skin is one thing
//	ft:id=manufacture.study.chest_skin_is_one_thing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestChestSkinIsOneThing(t *testing.T) {
	study := ChestForms()["adult-chest-study-broad"]
	skin, err := study.Skin(1)
	if err != nil || len(skin) != 1 {
		t.Fatalf("%d things, %v", len(skin), err)
	}
	box, err := study.Extent(1)
	if err != nil || box.Max.Y <= box.Min.Y {
		t.Fatalf("box %v, %v", box, err)
	}
}

// TestSkinMarksNeedNothingBeyondASeed checks the paint is made with and
// without the scratches, and that the field of freckles is nothing away
// from the face and arms.
//
//	tests: study
//	behaviour: skin marks need nothing beyond a seed
//	ft:id=manufacture.study.skin_marks_need_nothing_beyond_a_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestSkinMarksNeedNothingBeyondASeed(t *testing.T) {
	for _, scarRake := range []bool{false, true} {
		if _, err := SkinMarks(5, scarRake); err != nil {
			t.Errorf("scarRake %v: %v", scarRake, err)
		}
	}
	outside := maths.V(5, 5, 5)
	if (freckleRegion{}).Coverage(outside, 0) != 0 || (blemishRegion{}).Coverage(outside, 0) != 0 {
		t.Fatal("marks lie away from the body")
	}
}

// TestReachClipMovesTheArm checks the clip at its start and at the reach:
// the skin points are not the same.
//
//	tests: study
//	behaviour: reach clip moves the arm
//	ft:id=manufacture.study.reach_clip_moves_the_arm
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestReachClipMovesTheArm(t *testing.T) {
	frame, err := ReachClip(1)
	if err != nil {
		t.Fatal(err)
	}
	start, err := frame(0)
	if err != nil {
		t.Fatal(err)
	}
	reached, err := frame(reachArrives)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Equal(start.Pose.Points(), reached.Pose.Points()) {
		t.Fatal("the arm did not move")
	}
}
