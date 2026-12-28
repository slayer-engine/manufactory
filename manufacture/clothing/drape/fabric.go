package drape

import (
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
	"github.com/slayer-engine/manufactory/manufacture/textiles"
)

// The cloth's numbers that are not one cloth's own.
const (
	stopped   = 16.  // how many times harder cloth pulls once it has given
	stiffest  = 9000 // newtons a metre: past this the solving is only slower
	slackness = .25  // how hard cloth pushes back, of how hard it pulls: it buckles
	gravity   = 9.81 // metres a second, each second
	elastic   = 30   // newtons: what a held edge pulls with, stretched to twice its length
)

// tile is one triangle of cloth and how it is stretched now.
type tile struct {
	at [3]int32
	// by is how much each corner's place says of the cloth's stretch along
	// the weft, x on the flat, and along the warp, y.
	by    [3][2]float64
	area  float64
	cloth int32
	// weft and warp are the cloth's two ways in space, one long on the flat.
	weft, warp maths.Vec
	// pull and hard are, for each way, the tension over the length and the
	// stiffness; skew is how far the ways are from square.
	pull, hard [2]float64
	skew       float64
}

// hinge is two triangles that share a side, and how hard it is to fold them.
// The four are the side's two ends, then the two corners off it.
type hinge struct {
	at [4]int32
	by [4]float64
	// hard is the stiffness, over the area it is shared by, and now is the
	// same with what a sharp fold adds.
	hard, now float64
	// left is the share of the stiffness left once it has broken along the
	// fold, and past is how sharp a fold that is: one less its cosine.
	left, past float64
}

// line is a held edge's one step.
type line struct {
	at   [2]int32
	long float64
	pull float64
	way  maths.Vec
	hard float64
}

// fabric is every garment somebody wears, as one thing to be solved.
type fabric struct {
	sheets []*Sheet
	first  []int // where each sheet's points begin
	at     []maths.Vec
	moved  []maths.Vec // in the last step
	mass   []float64
	area   []float64
	layer  []int32
	firm   []float64 // times stiffer than its cloth a point is
	thick  []float64 // half the cloth's thickness, at a point
	sag    float64   // how much farther off big triangles are held
	grip   float64   // the share of a push that friction holds against
	loose  bool      // cloth is let through itself
	falls  float64   // how fast it comes to fall, metres a second each second
	cloths []textiles.Cloth
	tiles  []tile
	hinges []hinge
	lines  []line
	matrix *net
	// tileOf and the rest say which tiles, hinges and lines a point is in,
	// and which corner of each it is.
	tileOf, hingeOf, lineOf rows
	slots                   slots
}

// rows are lists of numbers, one list to a point.
type rows struct{ start, item []int32 }

// slots are where in the matrix each corner's part of a thing goes.
type slots struct {
	tile  [][3]int32
	hinge [][4]int32
	line  [][2]int32
}

// newFabric is some sheets as one fabric, the inmost first.
func newFabric(sheets []*Sheet) *fabric {
	made := &fabric{sheets: sheets, falls: gravity}
	for index, sheet := range sheets {
		first := len(made.at)
		made.first = append(made.first, first)
		made.at = append(made.at, sheet.Points...)
		for range sheet.Points {
			made.layer = append(made.layer, int32(index))
		}
		for i, panel := range sheet.Panels {
			made.cloths = append(made.cloths, sheet.Cloths[i])
			made.panel(panel, first, int32(len(made.cloths)-1))
		}
		made.hold(sheet, first)
		made.firm = append(made.firm, sheet.firmness()...)
	}
	made.moved = make([]maths.Vec, len(made.at))
	made.weigh()
	made.fold()
	made.wire()
	return made
}

// panel adds one panel's triangles.
func (made *fabric) panel(panel Panel, first int, cloth int32) {
	for _, face := range panel.Faces {
		a, b, c := panel.Flat[face[0]], panel.Flat[face[1]], panel.Flat[face[2]]
		x1, y1, x2, y2 := b[0]-a[0], b[1]-a[1], c[0]-a[0], c[1]-a[1]
		twice := x1*y2 - x2*y1
		one := tile{cloth: cloth, area: math.Abs(twice) / 2}
		for k, id := range face {
			one.at[k] = int32(first + panel.ID[id])
		}
		one.by[1] = [2]float64{y2 / twice, -x2 / twice}
		one.by[2] = [2]float64{-y1 / twice, x1 / twice}
		one.by[0] = [2]float64{-one.by[1][0] - one.by[2][0], -one.by[1][1] - one.by[2][1]}
		made.tiles = append(made.tiles, one)
	}
}

// hold adds the held edges of a sheet.
func (made *fabric) hold(sheet *Sheet, first int) {
	for i, panel := range sheet.Panels {
		for name, run := range ordered(panel.Edges) {
			share, held := sheet.Cut.Held[pattern.End{Panel: i, Edge: name}]
			for k := 0; held && k < len(run)-1; k++ {
				a, b := panel.Flat[run[k]], panel.Flat[run[k+1]]
				made.lines = append(made.lines, line{long: share * math.Hypot(b[0]-a[0], b[1]-a[1]),
					at: [2]int32{int32(first + panel.ID[run[k]]), int32(first + panel.ID[run[k+1]])}})
			}
		}
	}
}

// weigh shares each triangle's weight and area among its corners.
func (made *fabric) weigh() {
	made.mass, made.area = make([]float64, len(made.at)), make([]float64, len(made.at))
	made.thick = make([]float64, len(made.at))
	for _, one := range made.tiles {
		cloth := made.cloths[one.cloth]
		for _, id := range one.at {
			made.mass[id] += one.area * cloth.Weight / 3
			made.area[id] += one.area / 3
			made.thick[id] = max(made.thick[id], cloth.Thick/2)
		}
	}
}

// fold finds the hinges: each side that two triangles share. The stiffness
// is of a sheet that keeps its size as it bends. (Bergou and others 2006.)
func (made *fabric) fold() {
	type half struct{ tile, corner int32 }
	open := map[pair]half{}
	for i, one := range made.tiles {
		for k := range one.at {
			a, b := one.at[k], one.at[(k+1)%3]
			side := paired(int(a), int(b))
			first, met := open[side]
			if !met {
				open[side] = half{int32(i), int32(k)}
				continue
			}
			delete(open, side)
			made.hinges = append(made.hinges, made.hinged(first.tile, first.corner, int32(i), int32(k)))
		}
	}
}

// corner is a triangle's corner's size on the flat: its cotangent.
func (one *tile) corner(at int32) float64 {
	// the gradients of the other two corners' shares meet at this angle
	p, q := one.by[(at+1)%3], one.by[(at+2)%3]
	return -2 * one.area * (p[0]*q[0] + p[1]*q[1])
}

// long is how long a triangle's side is on the flat, and which way it runs,
// as shares of the weft and the warp.
func (one *tile) long(k int32) (long, weft, warp float64) {
	// a side is square to its far corner's gradient, over twice the area
	far := one.by[(k+2)%3]
	height := 1 / math.Hypot(far[0], far[1])
	return 2 * one.area / height, math.Abs(far[1]) * height, math.Abs(far[0]) * height
}

// hinged is one hinge, from the side k of each of two triangles.
func (made *fabric) hinged(one, k, two, m int32) hinge {
	a, b := &made.tiles[one], &made.tiles[two]
	from, to := a.at[k], a.at[(k+1)%3]
	here := hinge{at: [4]int32{from, to, a.at[(k+2)%3], b.at[(m+2)%3]}}
	// cotangents at the side's two ends, in each triangle
	af, at := a.corner(k), a.corner((k+1)%3)
	bf, bt := b.corner(m), b.corner((m+1)%3)
	if b.at[m] != from {
		bf, bt = bt, bf
	}
	here.by = [4]float64{at + bt, af + bf, -(af + at), -(bf + bt)}
	_, weft, warp := a.long(k)
	stiff := 0.0
	for _, cloth := range [2]textiles.Cloth{made.cloths[a.cloth], made.cloths[b.cloth]} {
		// bending over a side is across it: a side along the weft bends the warp
		stiff += .5 * (cloth.Bend[0]*weft*weft + cloth.Bend[1]*warp*warp)
	}
	here.hard = 3 * stiff / (a.area + b.area) * (made.firm[from] + made.firm[to]) / 2
	here.left = 1
	if one, two := made.cloths[a.cloth].Breaks, made.cloths[b.cloth].Breaks; min(one, two) > 0 {
		long, _, _ := a.long(k)
		// the cloth across the hinge, over the radius it can turn on
		turn := (a.area + b.area) / long / breakRound
		here.left, here.past = (one+two)/2, turn*turn/2
	}
	return here
}

// breakRound is the radius stiff cloth can be bent round before it breaks to
// a line, in metres; picked.
const breakRound = .030

// wire makes the matrix and says where everything goes in it.
func (made *fabric) wire() {
	var pairs [][2]int32
	add := func(at []int32) {
		for i, one := range at {
			for _, two := range at[i+1:] {
				pairs = append(pairs, [2]int32{one, two})
			}
		}
	}
	for i := range made.tiles {
		add(made.tiles[i].at[:])
	}
	for i := range made.hinges {
		add(made.hinges[i].at[:])
	}
	for i := range made.lines {
		add(made.lines[i].at[:])
	}
	made.matrix = newNet(len(made.at), pairs)
	made.tileOf = listed(len(made.at), len(made.tiles), 3, func(i, k int) int32 { return made.tiles[i].at[k] })
	made.hingeOf = listed(len(made.at), len(made.hinges), 4, func(i, k int) int32 { return made.hinges[i].at[k] })
	made.lineOf = listed(len(made.at), len(made.lines), 2, func(i, k int) int32 { return made.lines[i].at[k] })
	made.slots.tile = slotted[[3]int32](made, made.tileOf, 3, func(i int32) []int32 { return made.tiles[i].at[:] })
	made.slots.hinge = slotted[[4]int32](made, made.hingeOf, 4, func(i int32) []int32 { return made.hinges[i].at[:] })
	made.slots.line = slotted[[2]int32](made, made.lineOf, 2, func(i int32) []int32 { return made.lines[i].at[:] })
}

// listed turns things that each name some points into points that each name
// their things, as thing times corners plus corner.
func listed(points, things, corners int, at func(thing, corner int) int32) rows {
	made := rows{start: make([]int32, points+1), item: make([]int32, things*corners)}
	for i := range things {
		for k := range corners {
			made.start[at(i, k)+1]++
		}
	}
	for i := range points {
		made.start[i+1] += made.start[i]
	}
	next := append([]int32(nil), made.start[:points]...)
	for i := range things {
		for k := range corners {
			id := at(i, k)
			made.item[next[id]] = int32(i*corners + k)
			next[id]++
		}
	}
	return made
}

// slotted is, for each item of each point's list, where the item's corners
// are in that point's row of the matrix.
func slotted[Few [2]int32 | [3]int32 | [4]int32](made *fabric, of rows, corners int32,
	at func(int32) []int32,
) []Few {
	slots := make([]Few, len(of.item))
	for id := range made.at {
		for n := of.start[id]; n < of.start[id+1]; n++ {
			var few Few
			for k, other := range at(of.item[n] / corners) {
				few[k] = made.matrix.slot(int32(id), other)
			}
			slots[n] = few
		}
	}
	return slots
}

// tension is how hard cloth pulls for a stretch, and how much harder for a
// little more: easily until it has given all it will, then not at all.
func tension(stretch, give, pull float64) (force, hard float64) {
	switch {
	case stretch < 0:
		return slackness * pull * stretch, slackness * pull
	case stretch <= give:
		return pull * stretch, pull
	}
	hard = max(min(stopped*pull, stiffest), pull)
	return pull*give + hard*(stretch-give), hard
}

// stretch works out how each triangle is stretched where its points are.
func (made *fabric) stretch() {
	batched(len(made.tiles), func(from, to int) {
		for i := from; i < to; i++ {
			one := &made.tiles[i]
			cloth := &made.cloths[one.cloth]
			one.weft, one.warp = maths.Vec{}, maths.Vec{}
			for k, id := range one.at {
				one.weft = one.weft.Add(made.at[id].Scale(one.by[k][0]))
				one.warp = one.warp.Add(made.at[id].Scale(one.by[k][1]))
			}
			for way, along := range [2]maths.Vec{one.weft, one.warp} {
				long := max(along.Len(), 1e-3)
				force, hard := tension(long-1, cloth.Give[1-way], cloth.Pull[1-way])
				one.pull[way], one.hard[way] = force/long, hard
			}
			one.skew = one.weft.Dot(one.warp)
		}
	})
	batched(len(made.hinges), func(from, to int) {
		for i := from; i < to; i++ {
			made.hinges[i].now = made.hinges[i].hard * made.creased(&made.hinges[i])
		}
	})
	for i := range made.lines {
		one := &made.lines[i]
		apart := made.at[one.at[1]].Sub(made.at[one.at[0]])
		long := max(apart.Len(), 1e-6)
		one.way, one.hard = apart.Scale(1/long), elastic/one.long
		one.pull = one.hard * (long - one.long)
		if one.pull < 0 {
			one.pull, one.hard = 0, 0 // elastic does not push
		}
	}
}

// How much stiffer a side is for being folded past what triangles can draw.
// Cloth is thick, and cannot turn on a line; a net without this crumples as
// small as its own triangles, and gets through itself. Picked.
const (
	creaseFrom = .20 // one less the cosine of the fold it begins at
	creaseHard = 25.
)

// creased is how many times stiffer a hinge is than when it is flat.
func (made *fabric) creased(one *hinge) float64 {
	a := made.at[one.at[0]]
	ab, ac, ad := made.at[one.at[1]].Sub(a), made.at[one.at[2]].Sub(a), made.at[one.at[3]].Sub(a)
	first, second := ab.Cross(ac), ad.Cross(ab)
	size := first.Len() * second.Len()
	if size == 0 {
		return 1 + creaseHard
	}
	fold := 1 - first.Dot(second)/size
	hold := 1.0
	if one.left < 1 {
		hold = one.left + (1-one.left)/(1+math.Pow(fold/one.past, 2))
	}
	return hold + creaseHard*max(fold-creaseFrom, 0)
}

// assemble fills the matrix and the right hand side for a step of so long:
// what moves each point, and how much harder it gets as it goes.
func (made *fabric) assemble(long float64, right []maths.Vec) {
	made.stretch()
	batched(len(made.at), func(from, to int) {
		for id := from; id < to; id++ {
			row := made.matrix.value[made.matrix.start[id]:made.matrix.start[id+1]]
			clear(row)
			slow := made.mass[id] / (long * long)
			made.matrix.value[made.matrix.self[id]].even(slow)
			force := made.moved[id].Scale(slow).Add(maths.V(0, -made.falls*made.mass[id], 0))
			force = force.Sub(made.tilesAt(id)).Sub(made.hingesAt(id)).Sub(made.linesAt(id))
			right[id] = force
		}
	})
}

// tilesAt adds a point's triangles to its row, and is the force against them.
func (made *fabric) tilesAt(id int) maths.Vec {
	var force maths.Vec
	for n := made.tileOf.start[id]; n < made.tileOf.start[id+1]; n++ {
		item := made.tileOf.item[n]
		one := &made.tiles[item/3]
		mine := one.by[item%3]
		shear := made.cloths[one.cloth].Shear
		force = force.Add(one.weft.Scale(one.area * (one.pull[0]*mine[0] + shear*one.skew*mine[1]))).
			Add(one.warp.Scale(one.area * (one.pull[1]*mine[1] + shear*one.skew*mine[0])))
		aslant := one.warp.Scale(mine[0]).Add(one.weft.Scale(mine[1]))
		for k, slot := range made.slots.tile[n] {
			other := one.by[k]
			into := &made.matrix.value[slot]
			for way, along := range [2]maths.Vec{one.weft, one.warp} {
				by := one.area * mine[way] * other[way]
				across := max(one.pull[way], 0)
				into.even(by * across)
				long := max(along.Dot(along), 1e-6)
				into.along(along, along, by*(one.hard[way]-across)/long)
			}
			also := one.warp.Scale(other[0]).Add(one.weft.Scale(other[1]))
			into.along(aslant, also, one.area*shear)
		}
	}
	return force
}

// hingesAt adds a point's hinges to its row, and is the force against them.
func (made *fabric) hingesAt(id int) maths.Vec {
	var force maths.Vec
	for n := made.hingeOf.start[id]; n < made.hingeOf.start[id+1]; n++ {
		item := made.hingeOf.item[n]
		one := &made.hinges[item/4]
		mine := one.now * one.by[item%4]
		for k, slot := range made.slots.hinge[n] {
			by := mine * one.by[k]
			made.matrix.value[slot].even(by)
			force = force.Add(made.at[one.at[k]].Scale(by))
		}
	}
	return force
}

// linesAt adds a point's held steps to its row, and is the force of them.
func (made *fabric) linesAt(id int) maths.Vec {
	var force maths.Vec
	for n := made.lineOf.start[id]; n < made.lineOf.start[id+1]; n++ {
		item := made.lineOf.item[n]
		one := &made.lines[item/2]
		sign := float64(2*(item%2) - 1)
		force = force.Add(one.way.Scale(sign * one.pull))
		for k, slot := range made.slots.line[n] {
			by := sign * float64(2*k-1) * one.hard
			made.matrix.value[slot].along(one.way, one.way, by)
		}
	}
	return force
}
