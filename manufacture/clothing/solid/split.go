package solid

import (
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// How a side that goes over an edge is found and cut, as shares. All picked.
const (
	splitOff    = .05 // of a cell: a side whose middle is farther off the skin goes over an edge
	splitIn     = .1  // of the side, in from each end, where that end's flat is asked for
	splitRounds = 2   // by a corner a side can go over two edges
)

// split cuts in two, at the edge, each side that goes from one flat over an
// edge to another. Moving its ends cannot mend such a side: both are on the
// skin, and only what is between them is not.
func split(field func(maths.Vec) float64, points, out []maths.Vec, faces [][3]int, grain float64) ([]maths.Vec, []maths.Vec, [][3]int) {
	for range splitRounds {
		cuts, before := map[[2]int]int{}, slices.Clone(points)
		for _, face := range faces {
			for k := range face {
				side := sideOf(face[k], face[(k+1)%3])
				if _, known := cuts[side]; known {
					continue
				}
				from, to := points[side[0]], points[side[1]]
				at, way, over := overEdge(field, from, to, grain)
				if !over {
					continue
				}
				cuts[side] = len(points)
				points, out = append(points, at), append(out, way)
				before = append(before, from.Add(to).Scale(.5))
			}
		}
		if len(cuts) == 0 {
			break
		}
		var cut [][3]int
		for _, face := range faces {
			cut = append(cut, cutUp(face, cuts)...)
		}
		faces = cut
		// a point that turned a triangle over goes back to its side's middle
		unfolded(field, before, points, faces, grain)
	}
	return points, out, faces
}

// sideOf is a side by its two ends, the same from either triangle.
func sideOf(one, two int) [2]int { return [2]int{min(one, two), max(one, two)} }

// overEdge is where a side goes over an edge, and the way out there, if it
// does: where the flats that its two ends are on meet, nearest its middle.
func overEdge(field func(maths.Vec) float64, from, to maths.Vec, grain float64) (at, way maths.Vec, over bool) {
	middle := from.Add(to).Scale(.5)
	if math.Abs(field(middle)) <= splitOff*grain {
		return middle, way, false
	}
	beside := func(end, other maths.Vec) flat {
		on := end.Add(other.Sub(end).Scale(splitIn))
		out := sloping(field, on, creaseReach*grain)
		return flat{out: out, places: []maths.Vec{on.Sub(out.Scale(field(on)))}}
	}
	one, two := beside(from, to), beside(to, from)
	if one.out.Dot(two.out) > creaseTurn {
		return middle, way, false
	}
	at = meeting(middle, []flat{one, two})
	return at, one.out.Add(two.out).Unit(), math.Abs(field(at)) < creaseOff*grain && at.Sub(middle).Len() < grain
}

// cutUp is a triangle in as many as its cut sides make of it. The triangle
// across each side is cut at the same point, so the skin stays closed.
func cutUp(face [3]int, cuts map[[2]int]int) [][3]int {
	for k := range face {
		a, b, c := face[k], face[(k+1)%3], face[(k+2)%3]
		if on, cut := cuts[sideOf(a, b)]; cut {
			return append(cutUp([3]int{a, on, c}, cuts), cutUp([3]int{on, b, c}, cuts)...)
		}
	}
	return [][3]int{face}
}
