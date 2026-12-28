package citrus

import (
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// skin is one surface sewn as it goes. Each corner also keeps where it would
// be on the thing laid flat or straight, which is where its paint is looked
// up, so a vein stays on its leaf however the leaf is turned.
type skin struct {
	corners, flat []maths.Vec
	faces         [][3]int
}

// put adds a corner and gives its number.
func (made *skin) put(at, flat maths.Vec) int {
	made.corners = append(made.corners, at)
	made.flat = append(made.flat, flat)
	return len(made.corners) - 1
}

// sew adds one face.
func (made *skin) sew(a, b, c int) {
	made.faces = append(made.faces, [3]int{a, b, c})
}

// strip sews two open rows of the same count together. Turned over, it faces
// the other way.
func (made *skin) strip(low, high []int, over bool) {
	for i := range len(low) - 1 {
		a, b, c, d := low[i], low[i+1], high[i], high[i+1]
		if over {
			made.sew(a, c, b)
			made.sew(b, c, d)
			continue
		}
		made.sew(a, b, c)
		made.sew(b, d, c)
	}
}

// fan sews an open row to one corner past it.
func (made *skin) fan(low []int, tip int, over bool) {
	for i := range len(low) - 1 {
		if over {
			made.sew(low[i], tip, low[i+1])
			continue
		}
		made.sew(low[i], low[i+1], tip)
	}
}

// around closes a row into a ring.
func around(row []int) []int { return append(row, row[0]) }

// mesh is the skin as the tracer takes it, shaded smooth over each piece.
func (made *skin) mesh() (*mesh.Mesh, error) {
	return mesh.NewWithRestPoints(made.corners, made.flat, made.faces,
		geometry.SmoothNormals(made.corners, made.faces), true)
}

// frame is a way and two ways square to it.
type frame struct{ along, side, over maths.Vec }

// framed is a frame about a way, its side the nearest to the one given.
func framed(along, side maths.Vec) frame {
	along = along.Unit()
	side = side.Sub(along.Scale(side.Dot(along)))
	if side.Len() < 1e-9 {
		side = maths.Upright(along).X
	}
	side = side.Unit()
	return frame{along: along, side: side, over: side.Cross(along)}
}

// rim is a place round a frame, an angle and a distance out.
func (at frame) rim(turn, out float64) maths.Vec {
	sin, cos := math.Sincos(turn)
	return at.side.Scale(out * cos).Add(at.over.Scale(out * sin))
}

// frames are the frames along a path, each turned as little as can be from
// the last, so that nothing drawn round it twists.
func frames(path []maths.Vec) []frame {
	made := make([]frame, len(path))
	side := maths.XAxis
	for i := range path {
		low, high := max(i-1, 0), min(i+1, len(path)-1)
		made[i] = framed(path[high].Sub(path[low]), side)
		side = made[i].side
	}
	return made
}

// tube is a round thing drawn along a path.
type tube struct {
	path  []maths.Vec
	girth func(step int, turn float64) float64
	sides int
	// far is where its paint begins, so that no two are painted alike.
	far float64
}

// The flat place of a tube's corner is the tube pulled straight: y is how far
// along it is, and x and z are where it is about the middle. So the paint
// knows how thick the wood is there.
func (made *skin) draw(one tube) {
	at := frames(one.path)
	long, last := one.far, len(one.path)-1
	var before []int
	first := made.put(one.path[0], maths.V(0, long, 0))
	for i, place := range one.path {
		if i > 0 {
			long += place.Sub(one.path[i-1]).Len()
		}
		row := make([]int, 0, one.sides+1)
		for k := range one.sides {
			turn := 2 * math.Pi * float64(k) / float64(one.sides)
			out := one.girth(i, turn)
			sin, cos := math.Sincos(turn)
			row = append(row, made.put(place.Add(at[i].rim(turn, out)),
				maths.V(out*cos, long, out*sin)))
		}
		row = around(row)
		if i == 0 {
			made.fan(row, first, false)
		} else {
			made.strip(before, row, true)
		}
		before = row
	}
	thick := one.girth(last, 0)
	tip := made.put(one.path[last].Add(at[last].along.Scale(thick*.8)),
		maths.V(0, long+thick, 0))
	made.fan(before, tip, true)
}

// blade is a thin thing with two faces: a leaf on its stalk, or a petal.
type blade struct {
	number int
	base   maths.Vec
	at     frame // along the blade, across it, and out of its upper face
	long   float64
	// stalk is how much of it, before the base of the blade, is stalk.
	stalk, wing float64
	// half is half its width a share of the way along, as a share of long.
	half func(share float64) float64
	// recurve bends it back over its length, fold lifts its halves, both in
	// radians, and wave lifts its edges by turns.
	recurve, fold, wave float64
	thick               float64
}

// The grid of a blade.
const (
	bladeRows = 26 // along the blade
	stalkRows = 4
	// numbersApart is how far one blade's flat place is from the next's, and
	// faceApart how far the upper face's is over the lower's.
	numbersApart = .25
	faceApart    = .05
)

// bladeColumns are the places across a blade, from edge to edge. The three in
// the middle carry the rib.
var bladeColumns = []float64{-1, -.55, -.075, 0, .075, .55, 1}

// lay sews the blade's two faces, the upper into one skin and the lower into
// another. They meet at the edge, and are a rib's thickness apart inside it.
func (one blade) lay(upper, lower *skin) {
	place, turned := one.base, one.at
	var tops, unders []int
	rows := stalkRows + bladeRows
	for row := range rows + 1 {
		share := float64(row-stalkRows) / bladeRows
		step := one.long / bladeRows
		half := one.long * one.half(share)
		if row < stalkRows {
			share = float64(row-stalkRows) / stalkRows
			step = one.stalk / stalkRows
			half = one.wing * (.45 + .55*math.Sin(math.Pi*(1+share)))
		} else {
			bend := maths.Rotation(turned.side,
				-one.recurve/bladeRows*(.4+1.2*max(share, 0)))
			turned.along = bend.Out(turned.along)
			turned.over = bend.Out(turned.over)
		}
		along := share * one.long
		if row < stalkRows {
			along = share * one.stalk
		}
		if row == rows {
			one.close(upper, lower, place, along, tops, unders)
			return
		}
		top, under := one.across(upper, lower, place, turned, share,
			max(half, .0004), along)
		if row > 0 {
			upper.strip(tops, top, false)
			lower.strip(unders, under, true)
		}
		tops, unders = top, under
		place = place.Add(turned.along.Scale(step))
	}
}

// across puts one row of corners on both faces.
func (one blade) across(upper, lower *skin, place maths.Vec, at frame,
	share, half, along float64) (top, under []int) {
	deep := numbersApart * float64(one.number)
	lift := math.Tan(one.fold)
	ripple := one.wave * math.Sin(2*math.Pi*(2.2*share+
		.37*float64(one.number%7)))
	for _, column := range bladeColumns {
		out := column * half
		up := math.Abs(out)*lift +
			ripple*column*column*max(share, 0)*half*2
		thick := one.thick * (1 - column*column)
		rib := one.thick * 1.6 * max(0, 1-math.Abs(column)/.08)
		middle := place.Add(at.side.Scale(out)).Add(at.over.Scale(up))
		top = append(top, upper.put(middle.Add(at.over.Scale(thick-rib*.35)),
			maths.V(out, along, deep+faceApart)))
		under = append(under, lower.put(
			middle.Sub(at.over.Scale(thick+rib)),
			maths.V(out, along, deep-faceApart)))
	}
	return top, under
}

// close brings both faces to the blade's point.
func (one blade) close(upper, lower *skin, tip maths.Vec, along float64,
	tops, unders []int) {
	deep := numbersApart * float64(one.number)
	upper.fan(tops, upper.put(tip, maths.V(0, along, deep+faceApart)), false)
	lower.fan(unders, lower.put(tip, maths.V(0, along, deep-faceApart)), true)
}
