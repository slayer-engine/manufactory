package solid_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"

	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// blockGrain is the side of the cells the block is found in, in metres.
const blockGrain = .002

// blockBox is a box the block is well inside.
var blockBox = maths.NewBox(maths.V(-.02, -.02, -.02), maths.V(.02, .02, .02))

// block is a box standing askew to every axis, as a field.
func block(at maths.Vec) float64 {
	turn := maths.Rotation(maths.V(1, 2, 3).Unit(), .5)
	off := turn.In(at)
	return max(math.Abs(off.X)-.012, math.Abs(off.Y)-.009, math.Abs(off.Z)-.006)
}

// blockSkin is the block's skin as the grid finds it.
func blockSkin() (points []maths.Vec, faces [][3]int) {
	return solid.Contour(func(x, y float64) solid.Column {
		return func(z float64) float64 { return block(maths.V(x, y, z)) }
	}, blockBox, blockGrain)
}

// sawn is how the middles of the triangles' sides lie: the share of them that
// are off the block by more than a cell's so much, the farthest off any is,
// in cells, and where that is.
func sawn(points []maths.Vec, faces [][3]int, much float64) (share, most float64, where [2]maths.Vec) {
	over, all := 0., 0.
	for _, face := range faces {
		for k := range face {
			from, to := points[face[k]], points[face[(k+1)%3]]
			off := math.Abs(block(from.Add(to).Scale(.5))) / blockGrain
			if all++; off > much {
				over++
			}
			if off > most {
				most, where = off, [2]maths.Vec{from, to}
			}
		}
	}
	return over / all, most, where
}

// A saw is seen where many sides are off by more than sawDeep of a cell; one
// in two hundred is a nick at a corner.
const sawDeep, sawFew = .10, .005

// TestACutEdgeIsStraight
//
//	tests: Creased, Sharpened
//	behaviour: all but a nick of an askew block's sides lie on it; it is closed, and each flat faces its own way
//	added: 2026-12-24
func TestACutEdgeIsStraight(test *testing.T) {
	const turned = .97  // the cosine of the most that a way out is off its triangle's
	const sliver = .025 // of a cell's side, squared: a triangle too small to be seen
	raw, faces := blockSkin()
	points, out, faces := solid.Creased(block, raw, faces, blockBox, blockGrain)
	if share, most, where := sawn(points, faces, sawDeep); share > sawFew {
		test.Errorf("%.4f of its sides are off it, the worst %.2f of a cell, from %v (%.4f) to %v (%.4f)",
			share, most, where[0], block(where[0])/blockGrain, where[1], block(where[1])/blockGrain)
	}
	made := solid.Sharpened(&solid.Shape{Points: points, Out: out, Faces: faces}, .9)
	skin, err := mesh.New(made.Points, made.Faces, made.Out, true)
	if err != nil {
		test.Fatal(err)
	}
	if !skin.Closed() {
		test.Error("the block is open")
	}
	wrong, seen := 0, 0
	for _, face := range made.Faces {
		a, b, c := made.Points[face[0]], made.Points[face[1]], made.Points[face[2]]
		way := b.Sub(a).Cross(c.Sub(a))
		if way.Len() < 2*sliver*blockGrain*blockGrain {
			continue
		}
		for _, id := range face {
			if seen++; way.Unit().Dot(made.Out[id]) < turned {
				wrong++
			}
		}
	}
	if share := float64(wrong) / float64(seen); share > sawFew {
		test.Errorf("%.4f of the corners are said to face another way than their flat", share)
	}
}

// TestAGridAloneSawsAnEdge
//
//	tests: Contour, Polished
//	behaviour: the same block as the grid leaves it has ten times as many sides off its edges
//	anti-test of: TestACutEdgeIsStraight
//	added: 2026-12-24
func TestAGridAloneSawsAnEdge(test *testing.T) {
	raw, faces := blockSkin()
	points, _ := solid.Polished(block, raw, blockGrain/8)
	if share, _, _ := sawn(points, faces, sawDeep); share < 10*sawFew {
		test.Errorf("only %.4f of its sides are off the block", share)
	}
}
