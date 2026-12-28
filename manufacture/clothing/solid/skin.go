package solid

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// skinCell is the side of the cells a skin's triangles are found by, in
// metres.
const skinCell = .008

// Skin is somebody's skin, or the part of it that something sits on.
type Skin struct {
	points []maths.Vec
	faces  [][3]int
	out    []maths.Vec
	cells  map[[3]int][]int
}

// NewSkin keeps the triangles that have a corner a place is wanted near.
func NewSkin(points []maths.Vec, faces [][3]int, wanted func(maths.Vec) bool) *Skin {
	made := &Skin{points: points, out: make([]maths.Vec, len(points)), cells: map[[3]int][]int{}}
	for _, face := range faces {
		a, b, c := points[face[0]], points[face[1]], points[face[2]]
		if !wanted(a) && !wanted(b) && !wanted(c) {
			continue
		}
		across := b.Sub(a).Cross(c.Sub(a))
		if across.Len() == 0 {
			continue
		}
		// each corner's way out is the mean of its triangles', by angle
		for k, id := range face {
			one := points[face[(k+1)%3]].Sub(points[id]).Unit()
			two := points[face[(k+2)%3]].Sub(points[id]).Unit()
			made.out[id] = made.out[id].Add(across.Unit().Scale(math.Acos(min(max(one.Dot(two), -1), 1))))
		}
		made.keep(face, [3]maths.Vec{a, b, c})
	}
	return made
}

// keep puts a triangle in every cell its box is in.
func (skin *Skin) keep(face [3]int, corners [3]maths.Vec) {
	low, high := cellOf(corners[0]), cellOf(corners[0])
	for _, at := range corners[1:] {
		for axis, value := range cellOf(at) {
			low[axis], high[axis] = min(low[axis], value), max(high[axis], value)
		}
	}
	for i := low[0]; i <= high[0]; i++ {
		for j := low[1]; j <= high[1]; j++ {
			for k := low[2]; k <= high[2]; k++ {
				cell := [3]int{i, j, k}
				skin.cells[cell] = append(skin.cells[cell], len(skin.faces))
			}
		}
	}
	skin.faces = append(skin.faces, face)
}

// cellOf is the cell a place is in.
func cellOf(at maths.Vec) [3]int {
	return [3]int{int(math.Floor(at.X / skinCell)), int(math.Floor(at.Y / skinCell)), int(math.Floor(at.Z / skinCell))}
}

// Off is how far a place is out of the skin, less than nought inside, and
// the way out there. A place with no skin within a reach is given the reach.
func (skin *Skin) Off(at maths.Vec, reach float64) (float64, maths.Vec) {
	room := maths.V(reach, reach, reach)
	low, high := cellOf(at.Sub(room)), cellOf(at.Add(room))
	best, way := reach, maths.Vec{}
	for i := low[0]; i <= high[0]; i++ {
		for j := low[1]; j <= high[1]; j++ {
			for k := low[2]; k <= high[2]; k++ {
				for _, id := range skin.cells[[3]int{i, j, k}] {
					face := skin.faces[id]
					near, share := Nearest(at, skin.points[face[0]], skin.points[face[1]], skin.points[face[2]])
					far := at.Sub(near).Len()
					if far >= math.Abs(best) {
						continue
					}
					way = skin.out[face[0]].Scale(share[0]).Add(skin.out[face[1]].Scale(share[1])).
						Add(skin.out[face[2]].Scale(share[2])).Unit()
					best = math.Copysign(far, at.Sub(near).Dot(way))
				}
			}
		}
	}
	return best, way
}

// Meets is where a line from a place, going a way, first comes to the skin.
func (skin *Skin) Meets(from, way maths.Vec) (maths.Vec, bool) {
	best := math.Inf(1)
	for _, face := range skin.faces {
		a := skin.points[face[0]]
		ab, ac := skin.points[face[1]].Sub(a), skin.points[face[2]].Sub(a)
		// (Moeller and Trumbore 1997)
		p := way.Cross(ac)
		whole := ab.Dot(p)
		if whole == 0 {
			continue
		}
		s := from.Sub(a)
		u := s.Dot(p) / whole
		q := s.Cross(ab)
		v := way.Dot(q) / whole
		if far := ac.Dot(q) / whole; u >= 0 && v >= 0 && u+v <= 1 && far > 0 {
			best = min(best, far)
		}
	}
	if math.IsInf(best, 1) {
		return maths.Vec{}, false
	}
	return from.Add(way.Scale(best)), true
}

// Points are the corners of the triangles that were kept, each once.
func (skin *Skin) Points() []maths.Vec {
	seen := make([]bool, len(skin.points))
	var all []maths.Vec
	for _, face := range skin.faces {
		for _, id := range face {
			if !seen[id] {
				seen[id] = true
				all = append(all, skin.points[id])
			}
		}
	}
	return all
}

// Nearest is the place on a triangle nearest another, and its shares of the
// three corners. (Ericson 2005, 5.1.5.)
func Nearest(at, a, b, c maths.Vec) (maths.Vec, [3]float64) {
	ab, ac, ap := b.Sub(a), c.Sub(a), at.Sub(a)
	d1, d2 := ab.Dot(ap), ac.Dot(ap)
	if d1 <= 0 && d2 <= 0 {
		return a, [3]float64{1, 0, 0}
	}
	bp := at.Sub(b)
	d3, d4 := ab.Dot(bp), ac.Dot(bp)
	if d3 >= 0 && d4 <= d3 {
		return b, [3]float64{0, 1, 0}
	}
	if vc := d1*d4 - d3*d2; vc <= 0 && d1 >= 0 && d3 <= 0 {
		v := d1 / (d1 - d3)
		return a.Add(ab.Scale(v)), [3]float64{1 - v, v, 0}
	}
	cp := at.Sub(c)
	d5, d6 := ab.Dot(cp), ac.Dot(cp)
	if d6 >= 0 && d5 <= d6 {
		return c, [3]float64{0, 0, 1}
	}
	if vb := d5*d2 - d1*d6; vb <= 0 && d2 >= 0 && d6 <= 0 {
		w := d2 / (d2 - d6)
		return a.Add(ac.Scale(w)), [3]float64{1 - w, 0, w}
	}
	if va := d3*d6 - d5*d4; va <= 0 && d4 >= d3 && d5 >= d6 {
		w := (d4 - d3) / ((d4 - d3) + (d5 - d6))
		return b.Add(c.Sub(b).Scale(w)), [3]float64{0, 1 - w, w}
	}
	va, vb, vc := d3*d6-d5*d4, d5*d2-d1*d6, d1*d4-d3*d2
	whole := 1 / (va + vb + vc)
	v, w := vb*whole, vc*whole
	return a.Add(ab.Scale(v)).Add(ac.Scale(w)), [3]float64{1 - v - w, v, w}
}
