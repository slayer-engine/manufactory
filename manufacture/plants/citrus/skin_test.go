// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package citrus

import (
	"math"
	"os"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// volume is what a skin holds: over nought when its faces look outward.
func volume(sewn skin) float64 {
	sum := 0.0
	for _, one := range sewn.faces {
		a, b, c := sewn.corners[one[0]], sewn.corners[one[1]],
			sewn.corners[one[2]]
		sum += a.Dot(b.Cross(c)) / 6
	}
	return sum
}

// open is how many of a skin's edges have a face on one side only, or two
// faces that go the same way along them.
func open(sewn skin) int {
	edges := map[[2]int]int{}
	for _, one := range sewn.faces {
		for k := range 3 {
			edges[[2]int{one[k], one[(k+1)%3]}]++
		}
	}
	loose := 0
	for edge, count := range edges {
		if count != 1 || edges[[2]int{edge[1], edge[0]}] != 1 {
			loose++
		}
	}
	return loose
}

// pieces are one of each closed thing a tree is made of.
func pieces(made *tree) map[string]skin {
	all := map[string]skin{}
	var fruit, button, twig, bud skin
	made.fruits[0].draw(&fruit, 0)
	made.fruits[0].button(&button)
	one := made.shoots[1]
	twig.draw(tube{path: one.path, sides: thinSides,
		girth: func(step int, _ float64) float64 { return one.girth[step] }})
	made.flowers[0].bud(&bud, made.row.Flower)
	all["fruit"], all["button"], all["twig"], all["bud"] = fruit, button,
		twig, bud
	return all
}

// TestEveryPieceIsClosedAndFacesOut
//
//	tests: skin.draw, skin.turned
//	behaviour: fruit, button, twig and bud have no hole and face outward
//	ft:id=manufacture.plants.citrus.skin.closed_and_faces_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEveryPieceIsClosedAndFacesOut(t *testing.T) {
	for name, sewn := range pieces(grown(t, lemon(t), 3)) {
		held, loose := volume(sewn), open(sewn)
		t.Logf("%s holds %.3g ml, %d loose edges", name, 1e6*held, loose)
		if held <= 0 || loose > 0 {
			t.Errorf("%s holds %g and has %d loose edges", name, held, loose)
		}
	}
}

// TestASkinInsideOutHoldsLessThanNothing
//
//	tests: volume, open
//	behaviour: the measure tells a skin turned inside out, and one with a hole
//	anti-test of: TestEveryPieceIsClosedAndFacesOut
//	ft:id=manufacture.plants.citrus.skin.inside_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASkinInsideOutHoldsLessThanNothing(t *testing.T) {
	sewn := pieces(grown(t, lemon(t), 3))["fruit"]
	holed := skin{corners: sewn.corners, faces: sewn.faces[1:]}
	if open(holed) == 0 {
		t.Error("a hole is not seen")
	}
	for i, one := range sewn.faces {
		sewn.faces[i] = [3]int{one[0], one[2], one[1]}
	}
	if volume(sewn) >= 0 {
		t.Error("a fruit inside out is not seen")
	}
}

// facesUp is how much of a leaf's upper skin faces the way the leaf does.
func facesUp(one leaf, row Leaf) float64 {
	var upper, lower skin
	one.blade(row, 0).lay(&upper, &lower)
	sum, all := 0.0, 0.0
	for _, face := range upper.faces {
		a := upper.corners[face[0]]
		across := upper.corners[face[1]].Sub(a).
			Cross(upper.corners[face[2]].Sub(a))
		sum += across.Dot(one.facing)
		all += across.Len()
	}
	return sum / all
}

// flatLeaf is a leaf that lies flat with its upper face to the sky.
func flatLeaf() leaf {
	return leaf{along: maths.XAxis, facing: maths.Up, long: .08, wide: .04,
		age: leafGrown}
}

// TestALeafsUpperFaceLooksTheWayTheLeafDoes
//
//	tests: blade.lay, leaf.blade
//	behaviour: the glossy face is on the side the leaf was told to turn up
//	ft:id=manufacture.plants.citrus.skin.upper_face_looks_up
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALeafsUpperFaceLooksTheWayTheLeafDoes(t *testing.T) {
	if share := facesUp(flatLeaf(), lemon(t).Leaf); share < .9 {
		t.Errorf("its upper face looks up by %.2f", share)
	}
}

// TestALeafTurnedOverLooksDown
//
//	tests: blade.lay, leaf.blade
//	behaviour: a leaf told to face down has its glossy face down
//	anti-test of: TestALeafsUpperFaceLooksTheWayTheLeafDoes
//	ft:id=manufacture.plants.citrus.skin.turned_over_looks_down
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALeafTurnedOverLooksDown(t *testing.T) {
	over := flatLeaf()
	over.facing = maths.Up.Neg()
	var upper, lower skin
	over.blade(lemon(t).Leaf, 0).lay(&upper, &lower)
	sum := 0.0
	for _, face := range upper.faces {
		a := upper.corners[face[0]]
		sum += upper.corners[face[1]].Sub(a).
			Cross(upper.corners[face[2]].Sub(a)).Y
	}
	if sum >= 0 {
		t.Error("its glossy face still looks up")
	}
}

// The light that comes through a head: a picture from one side, cut in small
// squares. The shares it should show are picked from hedges and bare trees.
const (
	gapSquare = .004
	gapInside = .80 // of the clipped head is looked at
	gapLeast  = .10
	gapMost   = .60
)

// gaps is the share of a tree's head, seen from one side, with no leaf over
// it, and the share where wood shows in such a gap.
func gaps(made *tree) (clear, wooded float64) {
	all := made.sewn()
	leaves, wood := shade(leafy(made, true)), shade(all.bark)
	middle := made.row.crown()
	seen, empty, woody := 0, 0, 0
	for x := -made.row.Head.Wide; x < made.row.Head.Wide; x += gapSquare {
		for y := -made.row.Head.Tall; y < made.row.Head.Tall; y += gapSquare {
			if math.Hypot(x/made.row.Head.Wide, y/made.row.Head.Tall) >
				gapInside {
				continue
			}
			seen++
			at := square(maths.V(x, y+middle.Y, 0))
			if !leaves[at] {
				empty++
				if wood[at] {
					woody++
				}
			}
		}
	}
	return float64(empty) / float64(seen), float64(woody) / float64(seen)
}

// square is the square of the picture a place is in.
func square(at maths.Vec) [2]int {
	return [2]int{int(math.Floor(at.X / gapSquare)),
		int(math.Floor(at.Y / gapSquare))}
}

// shade is every square a skin covers, by points close enough together over
// each of its faces.
func shade(sewn skin) map[[2]int]bool {
	covered := map[[2]int]bool{}
	for _, face := range sewn.faces {
		a := sewn.corners[face[0]]
		one, two := sewn.corners[face[1]].Sub(a), sewn.corners[face[2]].Sub(a)
		fine := int(max(one.Len(), two.Len())/(gapSquare/2)) + 1
		for i := range fine + 1 {
			for j := range fine + 1 - i {
				covered[square(a.Add(one.Scale(float64(i)/float64(fine))).
					Add(two.Scale(float64(j)/float64(fine))))] = true
			}
		}
	}
	return covered
}

// TestOneSeesBranchesThroughTheHead
//
//	tests: tree.crowded, tree.leaf
//	behaviour: a lemon's head has gaps, and wood shows in some of them
//	ft:id=manufacture.plants.citrus.skin.branches_through_the_head
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestOneSeesBranchesThroughTheHead(t *testing.T) {
	for seed := range uint64(4) {
		clear, wooded := gaps(grown(t, lemon(t), seed))
		t.Logf("seed %d: %.0f%% is gap, and wood shows in %.1f%%", seed,
			100*clear, 100*wooded)
		if clear < gapLeast || clear > gapMost || wooded <= .005 {
			t.Errorf("seed %d: %.2f is gap and %.3f wood", seed, clear, wooded)
		}
	}
}

// TestAHedgeHasFewerGaps
//
//	tests: tree.crowded, tree.leaf
//	behaviour: leaves twice as close, on twigs that never crowd, shut the gaps
//	anti-test of: TestOneSeesBranchesThroughTheHead
//	ft:id=manufacture.plants.citrus.skin.a_hedge_has_fewer_gaps
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAHedgeHasFewerGaps(t *testing.T) {
	row := lemon(t)
	open, _ := gaps(grown(t, row, 3))
	row.Head.Crowding, row.Leaf.Internode = 0, row.Leaf.Internode/2
	shut, _ := gaps(grown(t, row, 3))
	t.Logf("a hedge is %.2f gap and a tree %.2f", shut, open)
	if shut > open*.8 {
		t.Errorf("a hedge is %.2f gap and a tree %.2f", shut, open)
	}
}

// TestTheExampleGrows
//
//	tests: Read, Make
//	behaviour: the example the guide points to loads and makes a tree with
//	rounder and more fruit than the lemon
//	ft:id=manufacture.plants.citrus.skin.the_example_grows
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheExampleGrows(t *testing.T) {
	raw, err := os.ReadFile("../../../doc/examples/citrus-calamondin.yaml")
	if err != nil {
		t.Fatal(err)
	}
	book, err := Read("citrus-calamondin.yaml", raw)
	if err != nil {
		t.Fatal(err)
	}
	row, _ := book.Get("calamondin")
	made, err := Make(row, 1)
	if err != nil || len(made) == 0 {
		t.Fatalf("%d things, %v", len(made), err)
	}
	if one := grown(t, row, 1).fruits; len(one) <=
		len(grown(t, lemon(t), 1).fruits) || one[0].wide*2 < one[0].long*.9 {
		t.Errorf("%d fruit, the first %.3f by %.3f m", len(one),
			2*one[0].wide, one[0].long)
	}
}
