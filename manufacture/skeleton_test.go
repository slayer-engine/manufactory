package manufacture

import (
	"errors"
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
)

// testArm is a root, an upper arm and a forearm in a line along x, each a
// metre long, jointed at nought, one and two.
func testArm() *skeleton {
	body := newSkeleton()
	body.add("root", "", maths.V(0, 0, 0), longBone{from: maths.V(0, 0, 0),
		to: maths.V(1, 0, 0), radius: .1, shaft: .6})
	body.add("upper", "root", maths.V(1, 0, 0), longBone{from: maths.V(1, 0, 0),
		to: maths.V(2, 0, 0), radius: .1, shaft: .6})
	body.add("fore", "upper", maths.V(2, 0, 0), longBone{from: maths.V(2, 0, 0),
		to: maths.V(3, 0, 0), radius: .1, shaft: .6})
	return body
}

func TestRestPoseLeavesEveryBoneWhereItIs(t *testing.T) {
	motions, err := testArm().posed(nil)
	if err != nil {
		t.Fatal(err)
	}
	p := maths.V(2.5, .3, -.2)
	for i, motion := range motions {
		if moved := motion.Out(p).Sub(p).Len(); moved > 1e-12 {
			t.Fatalf("bone %d moves a point %g at rest", i, moved)
		}
	}
}

func TestTurningAJointCarriesWhatHangsFromIt(t *testing.T) {
	body := testArm()
	motions, err := body.posed([]jointTurn{
		{bone: "upper", axis: maths.V(0, 0, 1), angle: math.Pi / 2}})
	if err != nil {
		t.Fatal(err)
	}
	root, _ := body.motion(motions, "root")
	fore, _ := body.motion(motions, "fore")
	shoulder := maths.V(1, 0, 0)
	if moved := root.Out(shoulder).Sub(shoulder).Len(); moved > 1e-12 {
		t.Fatalf("the parent moved %g", moved)
	}
	if got := fore.Out(maths.V(3, 0, 0)); !got.Near(maths.V(1, 2, 0), 1e-9) {
		t.Fatalf("the hand is at %v, not straight up from the shoulder", got)
	}
}

func TestTurnsComposeDownTheChain(t *testing.T) {
	body := testArm()
	motions, err := body.posed([]jointTurn{
		{bone: "upper", axis: maths.V(0, 0, 1), angle: math.Pi / 2},
		{bone: "fore", axis: maths.V(0, 0, 1), angle: math.Pi / 2}})
	if err != nil {
		t.Fatal(err)
	}
	fore, _ := body.motion(motions, "fore")
	if got := fore.Out(maths.V(3, 0, 0)); !got.Near(maths.V(0, 1, 0), 1e-9) {
		t.Fatalf("the hand is at %v, not folded back over the root", got)
	}
}

func TestABoneMeshIsClosed(t *testing.T) {
	body := testArm()
	motions, _ := body.posed(nil)
	bones, err := body.mesh(motions)
	if err != nil {
		t.Fatal(err)
	}
	if !bones.Closed() {
		t.Fatal("the bones are open")
	}
}

func TestAPoseOfABoneThereIsNotIsRefused(t *testing.T) {
	_, err := testArm().posed([]jointTurn{
		{bone: "tail", axis: maths.V(0, 1, 0), angle: 1}})
	if !errors.Is(err, errBonePose) {
		t.Fatalf("got %v", err)
	}
}

func TestABoneHungFromNothingIsRefused(t *testing.T) {
	body := testArm()
	body.add("hand", "wrist", maths.V(3, 0, 0), longBone{from: maths.V(3, 0, 0),
		to: maths.V(3.2, 0, 0), radius: .05, shaft: .6})
	if _, err := body.posed(nil); !errors.Is(err, errBoneParent) {
		t.Fatalf("got %v", err)
	}
}

func TestTwoBonesOfOneNameAreRefused(t *testing.T) {
	body := testArm()
	body.add("fore", "upper", maths.V(2, 0, 0), longBone{from: maths.V(2, 0, 0),
		to: maths.V(3, 0, 0), radius: .1, shaft: .6})
	if _, err := body.posed(nil); !errors.Is(err, errBoneTwice) {
		t.Fatalf("got %v", err)
	}
}

func TestMotionsForAnotherSkeletonAreRefused(t *testing.T) {
	if _, err := testArm().mesh(nil); err == nil {
		t.Fatal("a mesh was made with no motions")
	}
}
