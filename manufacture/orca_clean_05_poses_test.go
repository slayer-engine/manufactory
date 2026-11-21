package manufacture

import (
	"testing"

	"github.com/janearc/slayer/bioforms/skeleton"
	"github.com/janearc/slayer/maths"
)

// orcaTestCarry is rest point p carried in pose by the bones it is
// bound to.
func orcaTestCarry(test *testing.T, pose skeleton.Pose,
	p maths.Vec,
) maths.Vec {
	test.Helper()
	bones := orcaTestSkeleton(test)
	return skeleton.Carry(p, bones.Frames(pose),
		orcaBind(bones, orcaAxis(bones), p))
}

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

func TestTheSpyHopRaisesTheHeadAboveTheFlukes(test *testing.T) {
	pose := orcaSpyHopPose(orcaTestSkeleton(test))
	snout := orcaTestCarry(test, pose, maths.V(3, 0, 0))
	flukes := orcaTestCarry(test, pose, maths.V(-2.8, 0, 0))
	if snout.Y-flukes.Y < 4 {
		test.Fatalf("snout at %v, flukes at %v: not upright", snout, flukes)
	}
}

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

func TestTheRestPoseMovesNoSkin(test *testing.T) {
	for _, p := range orcaRest().points[:500] {
		if moved := orcaTestCarry(test, skeleton.Pose{}, p); !moved.Near(p,
			1e-9) {
			test.Fatalf("%v moved to %v at rest", p, moved)
		}
	}
}

func TestTheSwimDoesNotMoveTheSkull(test *testing.T) {
	bones := orcaTestSkeleton(test)
	frames := bones.Frames(orcaSwimPose(bones, .8))
	cranium := orcaMust(bones, "cranium")
	tip := bones.Bone(cranium).Tail()
	if !frames[cranium].Apply(tip).Near(tip, 1e-9) {
		test.Fatal("the swim moved the skull")
	}
}

func TestTheSwimKeepsTheBonesLengths(test *testing.T) {
	bones := orcaTestSkeleton(test)
	frames := bones.Frames(orcaSwimPose(bones, 2.1))
	for i := 0; i < bones.Len(); i++ {
		bone := bones.Bone(i)
		head := frames[i].Apply(bone.Head())
		tail := frames[i].Apply(bone.Tail())
		if d := tail.Sub(head).Len() - bone.Length(); d*d > 1e-18 {
			test.Fatalf("%s changed length by %v", bone.Name(), d)
		}
	}
}
