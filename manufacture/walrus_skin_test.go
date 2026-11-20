package manufacture

import (
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
)

// walrusStrandFaces is the faces in one bristle: two for each flat side of
// each segment, and a fan at each end.
const walrusStrandFaces = 2*walrusStrandSides*walrusStrandSegments + 2*walrusStrandSides

func TestWalrusBoneWeightsAddToOne(t *testing.T) {
	for x := -2.0; x <= 2; x += .01 {
		sum := 0.
		for bone, weight := range walrusBoneWeights(x) {
			if weight < -1e-12 || weight > 1+1e-12 {
				t.Fatalf("x %.2f bone %d weight %g", x, bone, weight)
			}
			sum += weight
		}
		if math.Abs(sum-1) > 1e-12 {
			t.Fatalf("x %.2f weights add to %g", x, sum)
		}
	}
}

func TestWalrusSkinRestIsIdentity(t *testing.T) {
	skin := walrusSkin(0, 0)
	for _, p := range []maths.Vec{maths.V(1.6, .1, .14), maths.V(-1.7, -.1, 0), maths.V(.4, -.3, .9)} {
		if moved := skin(p).Sub(p).Len(); moved > 1e-12 {
			t.Fatalf("rest pose moves %v by %g", p, moved)
		}
	}
}

func TestWalrusSkinHeadIsRigid(t *testing.T) {
	bent, stroked := walrusSkin(.8, 0), walrusSkin(0, math.Pi/2)
	for _, p := range []maths.Vec{maths.V(1.6, .1, .14), maths.V(1.7, .2, -.1)} {
		if bent(p).Sub(p).Len() > 1e-12 || stroked(p).Sub(p).Len() > 1e-12 {
			t.Fatalf("head point %v moved", p)
		}
	}
}

func TestWalrusSkinTailAndFlippersMove(t *testing.T) {
	tail := maths.V(-1.7, -.14, 0)
	if walrusSkin(.8, 0)(tail).Sub(tail).Len() < .3 {
		t.Fatal("a bent spine leaves the tail where it was")
	}
	tip := maths.V(-.80, -.34, .60)
	if walrusSkin(0, math.Pi/2)(tip).Sub(tip).Len() < .02 {
		t.Fatal("a stroke leaves the hind flipper where it was")
	}
}

func TestWalrusSkinKeepsLengthsAcrossAJoint(t *testing.T) {
	// Two points a short distance apart on either side of a joint must stay
	// about as far apart when the spine bends: skin is blended, not torn.
	skin := walrusSkin(.8, 0)
	for _, joint := range walrusJoints {
		a, b := maths.V(joint+.05, 0, .3), maths.V(joint-.05, 0, .3)
		before, after := a.Sub(b).Len(), skin(a).Sub(skin(b)).Len()
		if math.Abs(after-before) > .5*before {
			t.Fatalf("joint at %.2f: %.3f becomes %.3f", joint, before, after)
		}
	}
}

func TestWalrusUndersideIsFlat(t *testing.T) {
	parts, err := WalrusFresh5(0, 0)
	if err != nil {
		t.Fatal(err)
	}
	hide := parts[0].Shape.(*shape.Mesh)
	lowest, resting := math.Inf(1), 0
	for _, v := range hide.Vertices {
		lowest = math.Min(lowest, v.Y)
		if v.Y < walrusFloor+.005 {
			resting++
		}
	}
	if lowest < walrusFloor-.01 {
		t.Fatalf("hide sinks %.3f below the floor", walrusFloor-lowest)
	}
	if resting < 1000 {
		t.Fatalf("only %d vertices lie on the floor", resting)
	}
}

func TestWalrusVibrissaeInRows(t *testing.T) {
	parts, err := WalrusFresh5(0, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, index := range []int{4, 8} {
		whiskers := parts[index].Shape.(*shape.Mesh)
		strands := len(whiskers.Faces) / walrusStrandFaces
		if strands < 200 || len(whiskers.Faces)%walrusStrandFaces != 0 {
			t.Fatalf("part %d: %d faces make %d strands", index, len(whiskers.Faces), strands)
		}
	}
}

func TestWalrusTuskStandsInItsSocket(t *testing.T) {
	parts, err := WalrusFresh5(0, 0)
	if err != nil {
		t.Fatal(err)
	}
	hide := parts[0].Shape.(*shape.Mesh)
	nearest := func(p maths.Vec) float64 {
		best := math.Inf(1)
		for _, v := range hide.Vertices {
			best = math.Min(best, v.Sub(p).Len())
		}
		return best
	}
	for _, side := range []float64{-1, 1} {
		mouth := walrusTuskPath(side, .2)
		if gap := nearest(mouth); gap > .06 {
			t.Fatalf("side %v: tusk leaves the jaw %.3f m from any hide", side, gap)
		}
	}
}

func TestWalrusFoldsFollowTheBody(t *testing.T) {
	neck := maths.V(.85, .30, 0)
	deepest := 0.
	for x := .60; x < 1.0; x += .002 {
		deepest = math.Max(deepest, walrusNeckFolds(maths.V(x, neck.Y, neck.Z)))
	}
	if deepest < .5*walrusNeckFoldDepth {
		t.Fatalf("neck folds reach only %.4f", deepest)
	}
	if walrusNeckFolds(maths.V(-1, .3, 0)) != 0 || walrusNeckFolds(maths.V(1.5, .3, 0)) != 0 {
		t.Fatal("neck folds run past the neck")
	}
	if walrusCrease(maths.V(-1.2, 0, 0)) > 1 {
		t.Fatal("crease share above one")
	}
}

func TestWalrusBossesOnlyOnNeckAndShoulder(t *testing.T) {
	highest := 0.
	for x := .4; x < 1.0; x += .004 {
		for z := -.3; z < .3; z += .01 {
			highest = math.Max(highest, walrusBoss(maths.V(x, .3, z)))
		}
	}
	if highest < .5 {
		t.Fatalf("bosses reach only %.2f", highest)
	}
	if walrusBoss(maths.V(-.8, .3, 0)) != 0 || walrusBoss(maths.V(1.5, .3, 0)) != 0 {
		t.Fatal("bosses on the rump or the face")
	}
	if walrusBoss(maths.V(.7, -.35, 0)) != 0 {
		t.Fatal("bosses on the belly")
	}
}

func TestWalrusFollicleLattice(t *testing.T) {
	y, z := walrusFollicle(3, 7, -1)
	if z >= 0 || walrusFollicleDistance(y, z) > 1e-9 {
		t.Fatalf("follicle at %g,%g is not on the lattice", y, z)
	}
	if walrusFollicleDistance(y+.004, z) < .003 {
		t.Fatal("a point off the lattice counts as a follicle")
	}
}

func TestWalrusHideColoursAreReflectances(t *testing.T) {
	texture := walrusHideTexture{}
	for x := -1.8; x < 1.8; x += .07 {
		for y := -.4; y < .4; y += .07 {
			for z := -.9; z < .9; z += .07 {
				c := texture.At(maths.V(x, y, z))
				for _, part := range []float64{c.R, c.G, c.B} {
					if part < 0 || part > 1 || math.IsNaN(part) {
						t.Fatalf("colour %v at %g,%g,%g", c, x, y, z)
					}
				}
			}
		}
	}
}

func TestWalrusHideDiffersByRegion(t *testing.T) {
	texture := walrusHideTexture{}
	back, belly := texture.At(maths.V(-.3, .38, 0)), texture.At(maths.V(-.3, -.40, 0))
	if belly.R <= back.R {
		t.Fatalf("belly %v is not paler than back %v", belly, back)
	}
	fin := texture.At(maths.V(.2, -.37, .95))
	if fin.R >= back.R {
		t.Fatalf("flipper %v is not darker than back %v", fin, back)
	}
}

func TestWalrusIvoryPaleAtTheTip(t *testing.T) {
	root, tip := walrusIvoryTexture{}.At(maths.V(1.6, .02, .1)), walrusIvoryTexture{}.At(maths.V(1.6, -.4, .1))
	if tip.B <= root.B {
		t.Fatalf("tip %v is not paler than root %v", tip, root)
	}
}
