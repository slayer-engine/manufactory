// Package solid makes the meshes of hard things worn: the skin round a field
// of distances, and a section drawn along a path. It also finds how far a
// place is from somebody's skin, for whatever has to sit on it.
package solid

import (
	"math"
	"sync"

	"github.com/slayer-engine/scrith/maths"
)

// Column is a field of distances down one line along z, at an x and a y. A
// place inside is less than nought.
type Column func(z float64) float64

// lattice is a box of cells, with the field at every corner.
type lattice struct {
	low        maths.Vec
	grain      float64
	nx, ny, nz int
	value      []float64
}

// corner is a corner's place in the lattice's values.
func (net *lattice) corner(i, j, k int) int { return (j*net.nx+i)*net.nz + k }

// at is where a corner is.
func (net *lattice) at(i, j, k int) maths.Vec {
	return net.low.Add(maths.V(float64(i), float64(j), float64(k)).Scale(net.grain))
}

// sampled is the field at every corner of a box, each layer by a worker of
// its own. What a layer holds does not depend on who made it.
func sampled(field func(x, y float64) Column, box maths.Box, grain float64) *lattice {
	size := box.Max.Sub(box.Min)
	net := &lattice{low: box.Min, grain: grain,
		nx: int(size.X/grain) + 2, ny: int(size.Y/grain) + 2, nz: int(size.Z/grain) + 2}
	net.value = make([]float64, net.nx*net.ny*net.nz)
	var group sync.WaitGroup
	for j := range net.ny {
		group.Go(func() {
			for i := range net.nx {
				at := net.at(i, j, 0)
				column := field(at.X, at.Y)
				for k := range net.nz {
					net.value[net.corner(i, j, k)] = column(net.at(i, j, k).Z)
				}
			}
		})
	}
	group.Wait()
	return net
}

// Contour is the skin where a field is nought: one point in each cell of a
// box the skin goes through, at the mean of where it crosses the cell's
// edges, and two triangles over each edge it crosses. (Gibson 1998, surface
// nets.) Grain is the side of a cell.
//
// Where a skin all but touches itself between two cells, four faces can come
// to one edge. The field is then turned over at the corner there that is
// nearest nought anyway, and the skin is found again.
func Contour(field func(x, y float64) Column, box maths.Box, grain float64) (points []maths.Vec, faces [][3]int) {
	const healings = 40
	net := sampled(field, box, grain)
	for range healings {
		var cells []int
		if points, faces, cells = net.skin(); !net.healed(faces, cells) {
			break
		}
	}
	return points, faces
}

// healed turns over a corner by every edge that more than two faces share,
// and is whether there were any. Cells is each point's.
func (net *lattice) healed(faces [][3]int, cells []int) bool {
	seen := make(map[[2]int]bool, 3*len(faces))
	turned := map[int]bool{}
	for _, face := range faces {
		for k := range face {
			side := [2]int{face[k], face[(k+1)%3]}
			if seen[side] {
				turned[net.nearest(cells[side[0]], cells[side[1]])] = true
			}
			seen[side] = true
		}
	}
	for corner := range turned {
		if net.value[corner] = -net.value[corner]; net.value[corner] == 0 {
			net.value[corner] = -1e-12 // nought is outside, and its other side is not
		}
	}
	return len(turned) > 0
}

// nearest is whichever corner that two cells share is nearest the skin.
func (net *lattice) nearest(one, two int) int {
	place := func(cell int) [3]int {
		return [3]int{cell / net.nz % net.nx, cell / net.nz / net.nx, cell % net.nz}
	}
	a, b := place(one), place(two)
	best := -1
	for i := max(a[0], b[0]); i <= min(a[0], b[0])+1; i++ {
		for j := max(a[1], b[1]); j <= min(a[1], b[1])+1; j++ {
			for k := max(a[2], b[2]); k <= min(a[2], b[2])+1; k++ {
				if at := net.corner(i, j, k); best < 0 || math.Abs(net.value[at]) < math.Abs(net.value[best]) {
					best = at
				}
			}
		}
	}
	return best
}

// skin is the skin as the lattice finds it: its points, its triangles, and
// which cell each point is in.
func (net *lattice) skin() ([]maths.Vec, [][3]int, []int) {
	points, cells := net.points()
	where := make([]int, len(points))
	for at, one := range cells {
		if one.in != 0 {
			for n := range sheets[one.in].count {
				where[one.first+n] = at
			}
		}
	}
	var faces [][3]int
	step := [3][3]int{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	for j := 1; j < net.ny-1; j++ {
		for i := 1; i < net.nx-1; i++ {
			for k := 1; k < net.nz-1; k++ {
				in := net.value[net.corner(i, j, k)] < 0
				for axis, by := range step {
					if in == (net.value[net.corner(i+by[0], j+by[1], k+by[2])] < 0) {
						continue
					}
					u, v := step[(axis+1)%3], step[(axis+2)%3]
					cell := func(a, b int) int {
						one := cells[net.corner(i-a*u[0]-b*v[0], j-a*u[1]-b*v[1], k-a*u[2]-b*v[2])]
						// which of the cell's corners this edge runs from
						from := a<<((axis+1)%3) | b<<((axis+2)%3)
						return one.first + sheets[one.in].on[from][axis]
					}
					a, b, c, d := cell(0, 0), cell(1, 0), cell(1, 1), cell(0, 1)
					if !in {
						b, d = d, b
					}
					faces = append(faces, [3]int{a, b, c}, [3]int{a, c, d})
				}
			}
		}
	}
	return points, faces, where
}

// held is what a cell holds: its first point, and which of its corners are
// inside, a bit to each.
type held struct {
	first int
	in    uint8
}

// sheeted is how many sheets of skin go through a cell whose corners are in
// or out in one way, and which of them crosses each edge: the edge from a
// corner along an axis.
type sheeted struct {
	count int
	on    [8][3]int
}

// sheets are all the ways there are, so that skins which pass close in one
// cell are not joined there. (Nielson 2004, dual marching cubes.)
var sheets = func() (all [256]sheeted) {
	for in := range all {
		all[in] = sheetsOf(uint8(in))
	}
	return all
}()

// sheetsOf follows the skin round a cell from face to face. Where all four
// edges of a face are crossed it goes round the corners inside, and so says
// the same in the two cells the face is between.
func sheetsOf(in uint8) (made sheeted) {
	joined := make(joins, 8*3)
	for edge := range joined {
		joined[edge] = edge
	}
	for axis := range 3 {
		joined.face(in, axis, 0)
		joined.face(in, axis, 1<<axis)
	}
	number := map[int]int{}
	for edge := range joined {
		corner, axis := edge/3, edge%3
		other := corner | 1<<axis
		if other == corner || in>>corner&1 == in>>other&1 {
			continue
		}
		sheet := joined.root(edge)
		if _, known := number[sheet]; !known {
			number[sheet] = len(number)
		}
		made.on[corner][axis] = number[sheet]
	}
	made.count = len(number)
	return made
}

// joins says, for each edge of a cell, another that the same sheet crosses.
// An edge is its lower corner by three, and its axis.
type joins []int

// root is the one edge that stands for all that are joined to this.
func (joined joins) root(edge int) int {
	for joined[edge] != edge {
		joined[edge] = joined[joined[edge]] // so that a long chain is short next time
		edge = joined[edge]
	}
	return edge
}

// face joins the crossed edges of one face of a cell: the two there are, or
// of four the two that meet at each corner inside.
func (joined joins) face(in uint8, axis, side int) {
	one, two := (axis+1)%3, (axis+2)%3
	u, v := 1<<one, 1<<two
	round := [4]int{side, side | u, side | u | v, side | v}
	// edges[k] runs from round[k] to the next
	edges := [4]int{
		side*3 + one, (side|u)*3 + two, (side|v)*3 + one, side*3 + two,
	}
	var crossed []int
	for k, corner := range round {
		if in>>corner&1 != in>>round[(k+1)%4]&1 {
			crossed = append(crossed, edges[k])
		}
	}
	if len(crossed) == 2 {
		joined[joined.root(crossed[0])] = joined.root(crossed[1])
	}
	for k, corner := range round {
		if len(crossed) == 4 && in>>corner&1 == 1 {
			joined[joined.root(edges[k])] = joined.root(edges[(k+3)%4])
		}
	}
}

// points are the skin's points, and those each cell holds.
func (net *lattice) points() ([]maths.Vec, []held) {
	var points []maths.Vec
	cells := make([]held, len(net.value))
	for j := range net.ny - 1 {
		for i := range net.nx - 1 {
			for k := range net.nz - 1 {
				in := uint8(0)
				for one := range 8 {
					if net.value[net.corner(i+one&1, j+one>>1&1, k+one>>2&1)] < 0 {
						in |= 1 << one
					}
				}
				if in == 0 || in == 255 {
					continue
				}
				cells[net.corner(i, j, k)] = held{first: len(points), in: in}
				points = append(points, net.middles(i, j, k, in)...)
			}
		}
	}
	return points, cells
}

// middles are the means of the places each sheet of skin crosses a cell's
// edges.
func (net *lattice) middles(i, j, k int, in uint8) []maths.Vec {
	through := &sheets[in]
	made, count := make([]maths.Vec, through.count), make([]float64, through.count)
	for one := range 8 {
		start := net.at(i+one&1, j+one>>1&1, k+one>>2&1)
		from := net.value[net.corner(i+one&1, j+one>>1&1, k+one>>2&1)]
		for bit := range 3 {
			other := one | 1<<bit
			if other == one || in>>one&1 == in>>other&1 {
				continue
			}
			a, b, c := i+other&1, j+other>>1&1, k+other>>2&1
			share := from / (from - net.value[net.corner(a, b, c)])
			sheet := through.on[one][bit]
			made[sheet] = made[sheet].Add(start.Add(net.at(a, b, c).Sub(start).Scale(share)))
			count[sheet]++
		}
	}
	for n := range made {
		made[n] = made[n].Scale(1 / count[n])
	}
	return made
}

// Polished puts points that are near a field's skin onto it, and gives the
// way out at each, which is the field's own. Reach is the step the way is
// measured over.
func Polished(field func(maths.Vec) float64, points []maths.Vec, reach float64) (on, out []maths.Vec) {
	on, out = make([]maths.Vec, len(points)), make([]maths.Vec, len(points))
	const rounds, share = 3, 512
	slope := func(at maths.Vec) maths.Vec {
		along := func(by maths.Vec) float64 { return field(at.Add(by)) - field(at.Sub(by)) }
		return maths.V(along(maths.V(reach, 0, 0)), along(maths.V(0, reach, 0)), along(maths.V(0, 0, reach))).
			Scale(1 / (2 * reach))
	}
	var group sync.WaitGroup
	for from := 0; from < len(points); from += share {
		group.Go(func() {
			for i := from; i < min(from+share, len(points)); i++ {
				at := points[i]
				for range rounds {
					way := slope(at)
					if steep := way.Dot(way); steep > 0 {
						at = at.Sub(way.Scale(field(at) / steep))
					}
				}
				on[i], out[i] = at, slope(at).Unit()
			}
		})
	}
	group.Wait()
	return on, out
}
