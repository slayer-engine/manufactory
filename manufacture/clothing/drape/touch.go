package drape

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// How cloth touches. All picked, by what keeps cloth out of cloth without
// making it stick.
const (
	firm     = 3.5e7 // newtons a metre in, over each square metre touching
	flesh    = 4     // times as hard is the wearer, so that no pile of folds is pressed into them
	airGap   = .0008 // metres of air between a cloth and what it lies on
	feltAt   = 2.5   // times the gap at which two cloths are watched
	rub      = .35   // the share of a push that friction can hold against
	slip     = .08   // and while the wearer moves: a sleeve slides, it is not dragged into a crease
	creeping = 3e-5  // metres a step under which cloth is held still
	facesAs  = .15   // how alike two layers must face to be over one another
	putBack  = .030  // metres out of order a layer can be put back from
	eased    = .003  // and how far of that it is pushed in a step
)

// touch is a point of cloth near a triangle of cloth: how the point's move
// against the triangle is resisted. A side's end to end has two points, the
// second last; a point alone is there again with no share.
type touch struct {
	at    [5]int32 // the point, then the triangle's corners
	share [5]float64
	out   maths.Vec
	hard  float64 // along out
	drag  float64 // and across it
	push  float64 // now, along out
	felt  maths.Vec
}

// feel is the force of the touch against a move of all the points.
func (one *touch) feel(move []maths.Vec) maths.Vec {
	var apart maths.Vec
	for k, id := range one.at {
		apart = apart.Add(move[id].Scale(one.share[k]))
	}
	along := one.out.Dot(apart)
	return apart.Scale(one.drag).Add(one.out.Scale(along * (one.hard - one.drag)))
}

// press adds what was felt to the points.
func (one *touch) press(into []maths.Vec, by float64) {
	for k, id := range one.at {
		into[id] = into[id].Add(one.felt.Scale(by * one.share[k]))
	}
}

// onBody holds the cloth off the body, at each point that touches it.
func (made *fabric) onBody(shell *Shell, right []maths.Vec) {
	batched(len(made.at), func(from, to int) {
		for id := from; id < to; id++ {
			far, out := shell.At(made.at[id])
			deep := made.thick[id] + airGap + made.sag - far
			if deep <= 0 {
				continue
			}
			hard := flesh * firm * made.area[id]
			slid := made.moved[id].Sub(out.Scale(made.moved[id].Dot(out))).Len()
			drag := made.grip * hard * deep / max(slid, creeping)
			self := &made.matrix.value[made.matrix.self[id]]
			self.even(drag)
			self.along(out, out, hard-drag)
			right[id] = right[id].Add(out.Scale(hard * deep))
		}
	})
}

// finder finds the triangles near a place. It keeps them in cells, by a
// hash, and is made again as the cloth moves.
type finder struct {
	cell  float64
	first []int32
	item  []int32
	mask  uint32
}

// hashed is a cell's list.
func (find *finder) hashed(i, j, k int32) uint32 {
	return (uint32(i)*73856093 ^ uint32(j)*19349663 ^ uint32(k)*83492791) & find.mask
}

// cellOf is the cell a place is in.
func (find *finder) cellOf(at maths.Vec) (i, j, k int32) {
	return int32(math.Floor(at.X / find.cell)), int32(math.Floor(at.Y / find.cell)), int32(math.Floor(at.Z / find.cell))
}

// cells runs over every cell a triangle's box, grown by a reach, is in.
func (find *finder) cells(low, high maths.Vec, job func(uint32)) {
	a, b, c := find.cellOf(low)
	d, e, f := find.cellOf(high)
	for i := a; i <= d; i++ {
		for j := b; j <= e; j++ {
			for k := c; k <= f; k++ {
				job(find.hashed(i, j, k))
			}
		}
	}
}

// newFinder keeps triangles in cells about as big as they are.
func newFinder(at []maths.Vec, count int, face func(int) [3]int32, cell, reach float64) *finder {
	size := uint32(1)
	for size < uint32(2*count) {
		size *= 2
	}
	find := &finder{cell: cell, first: make([]int32, size+1), mask: size - 1}
	room := maths.V(reach, reach, reach)
	boxed := func(i int, job func(uint32)) {
		one := face(i)
		a, b, c := at[one[0]], at[one[1]], at[one[2]]
		low := maths.V(min(a.X, b.X, c.X), min(a.Y, b.Y, c.Y), min(a.Z, b.Z, c.Z))
		high := maths.V(max(a.X, b.X, c.X), max(a.Y, b.Y, c.Y), max(a.Z, b.Z, c.Z))
		find.cells(low.Sub(room), high.Add(room), job)
	}
	for i := range count {
		boxed(i, func(cell uint32) { find.first[cell+1]++ })
	}
	for i := range size {
		find.first[i+1] += find.first[i]
	}
	next := append([]int32(nil), find.first[:size]...)
	find.item = make([]int32, find.first[size])
	for i := range count {
		boxed(i, func(cell uint32) {
			find.item[next[cell]] = int32(i)
			next[cell]++
		})
	}
	return find
}

// near is the triangles kept in a place's cell. One may come twice.
func (find *finder) near(at maths.Vec) []int32 {
	cell := find.hashed(find.cellOf(at))
	return find.item[find.first[cell]:find.first[cell+1]]
}

// outward is each point's own way out, the mean of its triangles'.
func (made *fabric) outward() []maths.Vec {
	out := make([]maths.Vec, len(made.at))
	batched(len(made.at), func(from, to int) {
		for id := from; id < to; id++ {
			var sum maths.Vec
			for n := made.tileOf.start[id]; n < made.tileOf.start[id+1]; n++ {
				one := &made.tiles[made.tileOf.item[n]/3]
				a, b, c := made.at[one.at[0]], made.at[one.at[1]], made.at[one.at[2]]
				sum = sum.Add(b.Sub(a).Cross(c.Sub(a)))
			}
			if sum.Len() > 0 {
				out[id] = sum.Unit()
			}
		}
	})
	return out
}

// touches finds every point of cloth that is up against other cloth: its own
// garment's, which it is held to the side of that it is on, and another
// layer's, which it is held to its own side of whatever side it is on.
func (made *fabric) touches(grain float64) []touch {
	reach := .004
	if len(made.sheets) > 1 {
		reach = max(reach, putBack)
	}
	cell := max(1.5*grain, .012)
	near := newFinder(made.at, len(made.tiles), func(i int) [3]int32 { return made.tiles[i].at }, cell, .004)
	far := near
	if len(made.sheets) > 1 {
		far = newFinder(made.at, len(made.tiles), func(i int) [3]int32 { return made.tiles[i].at }, 2*cell, reach)
	}
	out := made.outward()
	all, tangled := made.untie(made.snags(grain, out))
	parts := make([][]touch, (len(made.at)+batch-1)/batch)
	batched(len(made.at), func(from, to int) {
		var found []touch
		for id := from; id < to; id++ {
			if !tangled[id] {
				found = made.ownTouches(id, near, found)
			}
			if len(made.sheets) > 1 {
				found = made.layerTouches(id, far, out, found)
			}
		}
		parts[from/batch] = found
	})
	for _, found := range parts {
		all = append(all, found...)
	}
	return all
}

// ownTouches adds a point's touches with its own garment.
func (made *fabric) ownTouches(id int, find *finder, found []touch) []touch {
	at := made.at[id]
	for _, item := range find.near(at) {
		one := &made.tiles[item]
		if made.layer[one.at[0]] != made.layer[id] || one.has(int32(id)) {
			continue
		}
		gap := made.thick[id] + made.thick[one.at[0]] + airGap/2
		a, b, c := made.at[one.at[0]], made.at[one.at[1]], made.at[one.at[2]]
		spot, share := onFace(at, a, b, c)
		away := at.Sub(spot)
		far := away.Len()
		if far > feltAt*gap || min(share[0], share[1], share[2]) <= 0 {
			continue
		}
		way := b.Sub(a).Cross(c.Sub(a)).Unit()
		if way.Dot(away) < 0 {
			way = way.Neg()
		}
		if far < gap {
			found = append(found, made.touch(id, one, share, way, gap-far))
		}
	}
	return found
}

// has is whether a point is one of a triangle's corners.
func (one *tile) has(id int32) bool { return one.at[0] == id || one.at[1] == id || one.at[2] == id }

// layerTouches adds a point's one touch with each other layer it is over or
// under: the nearest triangle that faces as it does.
func (made *fabric) layerTouches(id int, find *finder, out []maths.Vec, found []touch) []touch {
	at := made.at[id]
	type best struct {
		item  int32
		far   float64
		share [3]float64
	}
	nearest := make([]best, len(made.sheets))
	for i := range nearest {
		nearest[i] = best{item: -1, far: putBack}
	}
	for _, item := range find.near(at) {
		one := &made.tiles[item]
		other := made.layer[one.at[0]]
		if other == made.layer[id] {
			continue
		}
		a, b, c := made.at[one.at[0]], made.at[one.at[1]], made.at[one.at[2]]
		spot, share := onFace(at, a, b, c)
		far := at.Sub(spot).Len()
		if far > nearest[other].far || far == nearest[other].far && item >= nearest[other].item {
			continue
		}
		if across := b.Sub(a).Cross(c.Sub(a)); across.Unit().Dot(out[id]) < facesAs {
			continue
		}
		nearest[other] = best{item, far, share}
	}
	for other, one := range nearest {
		if one.item >= 0 {
			found = made.ordered(id, int32(other), one.item, one.share, found)
		}
	}
	return found
}

// ordered adds a touch where a point is on the wrong side of another layer,
// or too near it. A point past the other's edge is let alone.
func (made *fabric) ordered(id int, other, item int32, share [3]float64, found []touch) []touch {
	one := &made.tiles[item]
	a, b, c := made.at[one.at[0]], made.at[one.at[1]], made.at[one.at[2]]
	way := b.Sub(a).Cross(c.Sub(a)).Unit()
	if other > made.layer[id] {
		way = way.Neg() // it is under the other
	}
	spot := a.Scale(share[0]).Add(b.Scale(share[1])).Add(c.Scale(share[2]))
	away := made.at[id].Sub(spot)
	high := away.Dot(way)
	if aside := away.Sub(way.Scale(high)).Len(); aside > .5*math.Abs(high)+.001 {
		return found
	}
	gap := made.thick[id] + made.thick[one.at[0]] + airGap + made.sag
	if high >= gap {
		return found
	}
	return append(found, made.touch(id, one, share, way, gap-high))
}

// touch is one point held off one triangle.
func (made *fabric) touch(id int, one *tile, share [3]float64, way maths.Vec, deep float64) touch {
	hard := firm * made.area[id]
	made1 := touch{at: [5]int32{int32(id), one.at[0], one.at[1], one.at[2], int32(id)},
		share: [5]float64{1, -share[0], -share[1], -share[2], 0}, out: way, hard: hard}
	var slid maths.Vec
	for k, at := range made1.at {
		slid = slid.Add(made.moved[at].Scale(made1.share[k]))
	}
	slid = slid.Sub(way.Scale(slid.Dot(way)))
	// a layer far out of order is eased back, not thrown
	made1.push = hard * min(deep, eased)
	made1.drag = made.grip * made1.push / max(slid.Len(), creeping)
	return made1
}
