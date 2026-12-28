package solid

import (
	"cmp"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// How creases are found, as shares of a cell and cosines. All picked.
const (
	creaseReach = .03  // the step a way out is measured by: small, to be on one flat
	creaseTurn  = .94  // ways out nearer to each other than this are one flat's
	creaseHold  = .004 // how hard a point holds to where it was
	creasePast  = .45  // how far past its own cell a point may go, where an edge only clips it
	creaseOff   = .05  // and how far off the skin it may end
	creaseFold  = -.3  // the cosine past which a triangle is turned over
	creaseThin  = 1e-4 // the least a triangle may keep of a cell's own size
)

// flat is some of the places round a point that face one way.
type flat struct {
	out    maths.Vec
	places []maths.Vec
}

// Creased is Polished for the skin of a field with sharp edges, as Contour
// found it in a box: it also puts the points by an edge onto the edge, and
// turns the triangles to run along it. A grid leaves them on either side, so
// that a cut edge comes out as a saw. (Ju and others 2002, dual contouring.)
// A side that still goes from flat to flat over an edge is cut in two there.
//
// The points and faces must be Contour's own: a point is in the cell it was
// found in, and faces come two to a square.
func Creased(field func(maths.Vec) float64, raw []maths.Vec, faces [][3]int, box maths.Box, grain float64) (points, out []maths.Vec, turned [][3]int) {
	points, out = Polished(field, raw, creaseReach*grain)
	middles := make([]maths.Vec, len(faces))
	for i, face := range faces {
		middles[i] = middleOf(points, face)
	}
	on, ways := Polished(field, middles, creaseReach*grain)
	near := make([][]flat, len(points))
	for i, face := range faces {
		for _, id := range face {
			near[id] = facedWith(near[id], on[i], ways[i])
		}
	}
	before, sharp := slices.Clone(points), make([]bool, len(points))
	for id, at := range before {
		held := func(to maths.Vec) bool {
			return besideCell(raw[id], to, box.Min, grain) && math.Abs(field(to)) < creaseOff*grain
		}
		if to, ok := creaseBy(at, near[id], held); ok {
			points[id], sharp[id] = to, true
		}
	}
	turned = alongside(field, points, faces, sharp)
	unfolded(field, before, points, turned, grain)
	return split(field, points, out, turned, grain)
}

// middleOf is the middle of a triangle.
func middleOf(points []maths.Vec, face [3]int) maths.Vec {
	return points[face[0]].Add(points[face[1]]).Add(points[face[2]]).Scale(1. / 3)
}

// facedWith puts one more place with the flat it faces as, or by itself.
func facedWith(all []flat, at, out maths.Vec) []flat {
	for k := range all {
		if all[k].out.Dot(out) > creaseTurn {
			all[k].places = append(all[k].places, at)
			return all
		}
	}
	return append(all, flat{out: out, places: []maths.Vec{at}})
}

// creaseBy is where a point goes that has more than one flat round it: to
// where all of them meet, or, where that is too far for it to go, to where the
// two do that have the most places. By a corner a point on one edge sees the
// flat across the corner too, and must not be sent to it.
func creaseBy(at maths.Vec, all []flat, held func(maths.Vec) bool) (maths.Vec, bool) {
	if len(all) < 2 {
		return at, false
	}
	slices.SortStableFunc(all, func(a, b flat) int { return cmp.Compare(len(b.places), len(a.places)) })
	if to := meeting(at, all); held(to) {
		return to, true
	}
	for two := 1; two < len(all); two++ {
		for one := range two {
			if to := meeting(at, []flat{all[one], all[two]}); held(to) {
				return to, true
			}
		}
	}
	return at, false
}

// besideCell is whether a place is in the cell that another is in, or little
// past it.
func besideCell(from, to, low maths.Vec, grain float64) bool {
	one, two := from.Sub(low).Scale(1/grain), to.Sub(low).Scale(1/grain)
	in := func(a, b float64) bool {
		cell := math.Floor(a)
		return b > cell-creasePast && b < cell+1+creasePast
	}
	return in(one.X, two.X) && in(one.Y, two.Y) && in(one.Z, two.Z)
}

// meeting is the place nearest a point that is on all of some flats, or as
// near to all as can be: the least of the squares, held to the point a little.
func meeting(from maths.Vec, all []flat) maths.Vec {
	rows := [3]maths.Vec{maths.V(creaseHold, 0, 0), maths.V(0, creaseHold, 0), maths.V(0, 0, creaseHold)}
	var want maths.Vec
	for _, one := range all {
		out, off := one.out, 0.
		for _, at := range one.places {
			off += out.Dot(at.Sub(from)) / float64(len(one.places))
		}
		rows[0] = rows[0].Add(out.Scale(out.X))
		rows[1] = rows[1].Add(out.Scale(out.Y))
		rows[2] = rows[2].Add(out.Scale(out.Z))
		want = want.Add(out.Scale(off))
	}
	// three planes meet where Cramer's rule says; holding keeps it from nought
	a, b, c := rows[1].Cross(rows[2]), rows[2].Cross(rows[0]), rows[0].Cross(rows[1])
	return from.Add(a.Scale(want.X).Add(b.Scale(want.Y)).Add(c.Scale(want.Z)).Scale(1 / rows[0].Dot(a)))
}

// alongside is the triangles again, each square by an edge cut from corner to
// corner the way whose middle is nearer the skin, which is along the edge.
func alongside(field func(maths.Vec) float64, points []maths.Vec, faces [][3]int, sharp []bool) [][3]int {
	made := make([][3]int, 0, len(faces))
	off := func(one, two int) float64 {
		return math.Abs(field(points[one].Add(points[two]).Scale(.5)))
	}
	for i := 0; i < len(faces); i += 2 {
		a, b, c, d := faces[i][0], faces[i][1], faces[i][2], faces[i+1][2]
		if (sharp[a] || sharp[b] || sharp[c] || sharp[d]) && off(b, d) < off(a, c) {
			made = append(made, [3]int{a, b, d}, [3]int{b, c, d})
			continue
		}
		made = append(made, faces[i], faces[i+1])
	}
	return made
}

// unfolded puts back the points of any triangle that moving them turned over,
// or made next to nothing of. Which way it should face is asked of the field
// where the triangle now is, for it may have gone to the next flat.
func unfolded(field func(maths.Vec) float64, before, points []maths.Vec, faces [][3]int, grain float64) {
	const rounds = 6
	for range rounds {
		found := false
		for _, face := range faces {
			if points[face[0]] == before[face[0]] && points[face[1]] == before[face[1]] && points[face[2]] == before[face[2]] {
				continue
			}
			a, b, c := points[face[0]], points[face[1]], points[face[2]]
			across := b.Sub(a).Cross(c.Sub(a))
			if size := across.Len(); size > creaseThin*grain*grain &&
				across.Dot(sloping(field, middleOf(points, face), creaseReach*grain)) > creaseFold*size {
				continue
			}
			for _, id := range face {
				points[id] = before[id]
			}
			found = true
		}
		if !found {
			return
		}
	}
}

// sloping is the way out of a field at a place, by a step so long.
func sloping(field func(maths.Vec) float64, at maths.Vec, by float64) maths.Vec {
	along := func(step maths.Vec) float64 { return field(at.Add(step)) - field(at.Sub(step)) }
	return maths.V(along(maths.V(by, 0, 0)), along(maths.V(0, by, 0)), along(maths.V(0, 0, by))).Unit()
}

// Sharpened is a shape whose flats each have a way out of their own where
// they meet at an edge, so that light turns at the edge and not before it.
// Turn is the cosine of the least angle that is an edge.
func Sharpened(shape *Shape, turn float64) *Shape {
	made := &Shape{Points: shape.Points, Out: shape.Out, Faces: make([][3]int, len(shape.Faces))}
	outs, round := make([]maths.Vec, len(shape.Faces)), make([][]int, len(shape.Points))
	for i, face := range shape.Faces {
		a, b, c := shape.Points[face[0]], shape.Points[face[1]], shape.Points[face[2]]
		outs[i] = b.Sub(a).Cross(c.Sub(a))
		made.Faces[i] = face
		for _, id := range face {
			round[id] = append(round[id], i)
		}
	}
	for id, all := range round {
		flats := flatsOf(outs, all, turn)
		if len(flats) == 1 {
			continue // it is smooth here, and has the field's own way out
		}
		for n, one := range flats {
			var sum maths.Vec
			for _, i := range one {
				sum = sum.Add(outs[i])
			}
			if n == 0 {
				made.Out[id] = sum.Unit()
				continue
			}
			now := made.add(shape.Points[id], sum.Unit())
			for _, i := range one {
				for k := range 3 {
					if shape.Faces[i][k] == id {
						made.Faces[i][k] = now
					}
				}
			}
		}
	}
	return made
}

// flatsOf puts the triangles round a point together by which way they face,
// the largest first, for a sliver says little.
func flatsOf(outs []maths.Vec, all []int, turn float64) [][]int {
	sorted := slices.Clone(all)
	slices.SortStableFunc(sorted, func(a, b int) int { return cmp.Compare(outs[b].Len(), outs[a].Len()) })
	var flats [][]int
	for _, i := range sorted {
		put := false
		for n, one := range flats {
			if outs[i].Unit().Dot(outs[one[0]].Unit()) > turn {
				flats[n], put = append(one, i), true
				break
			}
		}
		if !put {
			flats = append(flats, []int{i})
		}
	}
	return flats
}
