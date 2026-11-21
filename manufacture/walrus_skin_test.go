package manufacture

import (
	"errors"
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
)

// walrusStrandFaces is the faces in one bristle: two for each flat side of
// each segment, and a fan at each end.
const walrusStrandFaces = 2*walrusStrandSides*walrusStrandSegments + 2*walrusStrandSides

// testWalrusSkin is the hide's binding and the head's motion in a pose,
// bent and stroked, failing the test on an error.
func testWalrusSkin(t *testing.T, pose walrusPose, yaw, phase float64) (func(maths.Vec) maths.Vec,
	func(maths.Vec) maths.Vec) {
	t.Helper()
	hide, head, err := walrusSkin(pose, yaw, phase)
	if err != nil {
		t.Fatal(err)
	}
	return hide, head
}

func TestWalrusSkinWeightsAddToOne(t *testing.T) {
	// Turn the root, which carries every bone alike: if the weights add to
	// one, every point of the hide goes exactly where the root takes it.
	body := walrusRest
	turn := []jointTurn{{bone: "thoracic 14", axis: maths.V(0, 1, 0), angle: .7}}
	motions, err := body.posed(turn)
	if err != nil {
		t.Fatal(err)
	}
	drivers, err := body.skinDrivers(walrusSkinReach(body))
	if err != nil {
		t.Fatal(err)
	}
	skin := skinBound(drivers, motions)
	for _, p := range []maths.Vec{maths.V(1.6, .1, .14), maths.V(-1.2, -.1, 0), maths.V(.4, -.3, .8)} {
		if off := skin(p).Sub(motions[0].Out(p)).Len(); off > 1e-9 {
			t.Fatalf("%v is %g off where the whole body takes it", p, off)
		}
	}
}

func TestWalrusSkinRestIsIdentity(t *testing.T) {
	skin, head := testWalrusSkin(t, walrusLying, 0, 0)
	for _, p := range []maths.Vec{maths.V(1.6, .1, .14), maths.V(-1.2, -.1, 0), maths.V(.4, -.3, .8)} {
		if moved := skin(p).Sub(p).Len(); moved > 1e-12 {
			t.Fatalf("rest pose moves %v by %g", p, moved)
		}
		if moved := head(p).Sub(p).Len(); moved > 1e-12 {
			t.Fatalf("rest pose moves the head at %v by %g", p, moved)
		}
	}
}

func TestWalrusSkinHeadIsRigid(t *testing.T) {
	_, bent := testWalrusSkin(t, walrusLying, .8, 0)
	_, stroked := testWalrusSkin(t, walrusLying, 0, math.Pi/2)
	for _, p := range []maths.Vec{maths.V(1.6, .1, .14), maths.V(1.7, .2, -.1)} {
		if bent(p).Sub(p).Len() > 1e-12 || stroked(p).Sub(p).Len() > 1e-12 {
			t.Fatalf("head point %v moved", p)
		}
	}
	_, raised := testWalrusSkin(t, walrusHauledOut, 0, 0)
	a, b := maths.V(1.6, .1, .14), maths.V(1.7, .2, -.1)
	if gap := raised(a).Sub(raised(b)).Len() - a.Sub(b).Len(); math.Abs(gap) > 1e-9 {
		t.Fatalf("a raised head stretches by %g", gap)
	}
}

func TestWalrusSkinTailAndFlippersMove(t *testing.T) {
	tail := maths.V(-1.25, -.02, 0)
	bent, _ := testWalrusSkin(t, walrusLying, .8, 0)
	if bent(tail).Sub(tail).Len() < .2 {
		t.Fatal("a bent spine leaves the tail where it was")
	}
	hind := walrusRayLines[3][2]
	tip := hind[len(hind)-2]
	stroked, _ := testWalrusSkin(t, walrusLying, 0, math.Pi/2)
	if stroked(tip).Sub(tip).Len() < .02 {
		t.Fatal("a stroke leaves the hind flipper where it was")
	}
}

func TestWalrusSkinKeepsLengthsAcrossAJoint(t *testing.T) {
	// Two points a short distance apart on either side of a joint must stay
	// about as far apart when the spine bends: skin is blended, not torn.
	skin, _ := testWalrusSkin(t, walrusLying, .8, 0)
	for _, name := range walrusBendJoints {
		joint := walrusRest.bones[walrusRest.index[name]].joint
		a, b := joint.Add(maths.V(.05, 0, .3)), joint.Add(maths.V(-.05, 0, .3))
		before, after := a.Sub(b).Len(), skin(a).Sub(skin(b)).Len()
		if math.Abs(after-before) > .5*before {
			t.Fatalf("joint %s: %.3f becomes %.3f", name, before, after)
		}
	}
}

func TestWalrusPosesKeepTheAnkleInItsReach(t *testing.T) {
	for _, pose := range []walrusPose{walrusLying, walrusHauledOut, walrusSwimming} {
		if _, _, err := walrusSkin(pose, 0, 0); err != nil {
			t.Fatalf("pose %d: %v", pose, err)
		}
	}
	turn := []jointTurn{{bone: "astragalus right", axis: maths.V(0, 0, 1), angle: 1.5}}
	if _, err := walrusPosedTurns(walrusRest, turn); !errors.Is(err, errWalrusAnkle) {
		t.Fatalf("an ankle turned past its reach gave %v", err)
	}
}

func TestWalrusSwimmingTrailsTheHindFlippers(t *testing.T) {
	turns, err := walrusPoseTurns(walrusRest, walrusSwimming)
	if err != nil {
		t.Fatal(err)
	}
	motions, err := walrusPosedTurns(walrusRest, turns)
	if err != nil {
		t.Fatal(err)
	}
	for _, side := range []string{"left", "right"} {
		turn, err := walrusAnkleTurn(walrusRest, motions, side)
		if err != nil {
			t.Fatal(err)
		}
		if turn > 1 {
			t.Fatalf("%s sole turned %.2f rad from the shank in the water", side, turn)
		}
	}
}

func TestWalrusHauledOutRestsOnItsForeFlippers(t *testing.T) {
	turns, err := walrusPoseTurns(walrusRest, walrusHauledOut)
	if err != nil {
		t.Fatal(err)
	}
	motions, err := walrusRest.posed(turns)
	if err != nil {
		t.Fatal(err)
	}
	for _, side := range []string{"left", "right"} {
		name := "metacarpal 3 " + side
		at, _ := walrusRest.motion(motions, name)
		height := at.Out(walrusRest.bones[walrusRest.index[name]].joint).Y
		if math.Abs(height-walrusFloor-.05) > .01 {
			t.Fatalf("%s fore flipper at %.3f, not on the ground", side, height)
		}
	}
	skull, _ := walrusRest.motion(motions, "skull")
	if lift := skull.Out(walrusFrame.condyle).Y - walrusFrame.condyle.Y; lift < .1 {
		t.Fatalf("the head rose only %.3f m", lift)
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
		mouth := walrusTuskPath(side, .28)
		if gap := nearest(mouth); gap > .06 {
			t.Fatalf("side %v: tusk leaves the jaw %.3f m from any hide", side, gap)
		}
	}
}

func TestWalrusFoldsFollowTheBody(t *testing.T) {
	neck := maths.V(1.05, .35, 0)
	deepest := 0.
	for x := .80; x < 1.25; x += .002 {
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
	for x := .65; x < 1.15; x += .004 {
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
	fin := texture.At(walrusRayLines[2][2][2])
	if fin.R >= back.R {
		t.Fatalf("flipper %v is not darker than back %v", fin, back)
	}
}

func TestWalrusIvoryPaleAtTheTip(t *testing.T) {
	root, tip := walrusIvoryTexture{}.At(maths.V(1.6, .16, .1)), walrusIvoryTexture{}.At(maths.V(1.6, -.3, .1))
	if tip.B <= root.B {
		t.Fatalf("tip %v is not paler than root %v", tip, root)
	}
}
