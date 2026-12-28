package solid

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Shape is a mesh to be made a thing of: its places, the way out at each,
// and its triangles.
type Shape struct {
	Points, Out []maths.Vec
	Faces       [][3]int
}

// add puts in one point.
func (shape *Shape) add(at, out maths.Vec) int {
	shape.Points = append(shape.Points, at)
	shape.Out = append(shape.Out, out)
	return len(shape.Points) - 1
}

// Section is a cut across something drawn along a path: half its size along
// the side and along the up.
type Section struct{ Side, Up float64 }

// Sweep draws a section along a path. Side is about which way the section's
// side is, and at gives the section a share of the way along.
//
// Sharp is nought for a round section, or the share of its corners cut off
// for one of eight flat faces, each of which shines by itself.
func Sweep(path []maths.Vec, side maths.Vec, at func(share float64) Section, sharp float64) *Shape {
	return Laid(path, func(int) maths.Vec { return side }, at, sharp)
}

// Laid is Sweep with a side of its own at each place, for what turns as it
// goes, such as a flat lace over a round tongue.
func Laid(path []maths.Vec, side func(k int) maths.Vec, at func(share float64) Section, sharp float64) *Shape {
	made := &Shape{}
	rings := make([][]maths.Vec, len(path))
	gone := make([]float64, len(path))
	for k := 1; k < len(path); k++ {
		gone[k] = gone[k-1] + path[k].Sub(path[k-1]).Len()
	}
	last := len(path) - 1
	way := func(k int) maths.Vec { return path[min(k+1, last)].Sub(path[max(k-1, 0)]).Unit() }
	for k, middle := range path {
		along := way(k)
		aside := side(k).Sub(along.Scale(side(k).Dot(along))).Unit()
		up := along.Cross(aside)
		for _, one := range outlined(at(gone[k]/gone[last]), sharp) {
			rings[k] = append(rings[k], middle.Add(aside.Scale(one[0])).Add(up.Scale(one[1])))
		}
	}
	if sharp > 0 {
		made.faceted(rings)
	} else {
		made.round(rings)
	}
	made.cap(rings[0], path[0], way(0).Neg())
	made.cap(rings[last], path[last], way(last))
	return made
}

// Ribbon is a flat strip along a path, which way is out known at each place.
func Ribbon(path, out []maths.Vec, wide, thick float64) *Shape {
	made := &Shape{}
	rings := make([][]maths.Vec, len(path))
	last := len(path) - 1
	way := func(k int) maths.Vec { return path[min(k+1, last)].Sub(path[max(k-1, 0)]).Unit() }
	for k, middle := range path {
		along := way(k)
		up := out[k].Sub(along.Scale(out[k].Dot(along))).Unit()
		aside := up.Cross(along)
		for _, one := range outlined(Section{Side: wide / 2, Up: thick / 2}, .5) {
			rings[k] = append(rings[k], middle.Add(aside.Scale(one[0])).Add(up.Scale(one[1])))
		}
	}
	made.faceted(rings)
	made.cap(rings[0], path[0], way(0).Neg())
	made.cap(rings[last], path[last], way(last))
	return made
}

// Together is many shapes as one, for what is a hundred of a small thing.
func Together(all []*Shape) *Shape {
	made := &Shape{}
	for _, one := range all {
		first := len(made.Points)
		made.Points, made.Out = append(made.Points, one.Points...), append(made.Out, one.Out...)
		for _, face := range one.Faces {
			made.Faces = append(made.Faces, [3]int{first + face[0], first + face[1], first + face[2]})
		}
	}
	return made
}

// crumbMost is the share of the biggest piece under which another is a crumb.
const crumbMost = .02

// Tidied is a shape without the crumbs beside it and the bubbles in it that a
// thin skin found on a grid has. A bubble holds less than nothing.
func Tidied(shape *Shape) *Shape {
	joined := make(joins, len(shape.Points))
	for i := range joined {
		joined[i] = i
	}
	for _, face := range shape.Faces {
		for _, id := range face[1:] {
			joined[joined.root(id)] = joined.root(face[0])
		}
	}
	holds, most := map[int]float64{}, 0.0
	for _, face := range shape.Faces {
		root := joined.root(face[0])
		a, b, c := shape.Points[face[0]], shape.Points[face[1]], shape.Points[face[2]]
		from := shape.Points[root] // near by, so that nothing is lost in the sum
		holds[root] += a.Sub(from).Dot(b.Sub(from).Cross(c.Sub(from)))
	}
	for _, one := range holds {
		most = max(most, one)
	}
	made, now := &Shape{}, map[int]int{}
	for _, face := range shape.Faces {
		if holds[joined.root(face[0])] < crumbMost*most {
			continue
		}
		var kept [3]int
		for k, id := range face {
			if _, ok := now[id]; !ok {
				now[id] = made.add(shape.Points[id], shape.Out[id])
			}
			kept[k] = now[id]
		}
		made.Faces = append(made.Faces, kept)
	}
	made.unpinched()
	return made
}

// unpinched moves a corner of any triangle whose three are in a line, by a
// hundredth of its length along the skin, for a mesh wants every one of its
// triangles to face some way.
func (shape *Shape) unpinched() {
	const flat, moved = 1e-6, .01
	for _, face := range shape.Faces {
		longest := 0
		side := func(k int) maths.Vec { return shape.Points[face[(k+1)%3]].Sub(shape.Points[face[k]]) }
		for k := range face {
			if side(k).Len() > side(longest).Len() {
				longest = k
			}
		}
		along := side(longest)
		if along.Cross(side((longest+1)%3)).Len() > flat*along.Dot(along) {
			continue
		}
		id := face[(longest+2)%3]
		shape.Points[id] = shape.Points[id].Add(shape.Out[id].Cross(along).Scale(moved))
	}
}

// Curved is a smooth line through some places, so many steps between each
// two. (Catmull and Rom 1974.)
func Curved(run []maths.Vec, steps int) []maths.Vec {
	last := len(run) - 1
	made := []maths.Vec{run[0]}
	for k := range last {
		a, b, c, d := run[max(k-1, 0)], run[k], run[k+1], run[min(k+2, last)]
		for step := 1; step <= steps; step++ {
			t := float64(step) / float64(steps)
			made = append(made, b.Add(c.Sub(a).Scale(t/2)).
				Add(a.Scale(2).Sub(b.Scale(5)).Add(c.Scale(4)).Sub(d).Scale(t*t/2)).
				Add(b.Sub(c).Scale(3).Add(d).Sub(a).Scale(t*t*t/2)))
		}
	}
	return made
}

// Turned is a line of places, each a radius and a height, turned about the
// up axis: a cone, or a bead. The line must begin and end on the axis. Each
// step of it is a face of its own, smooth round and sharp at its edges.
func Turned(line [][2]float64, sides int) *Shape {
	made := &Shape{}
	for k := range len(line) - 1 {
		one, two := line[k], line[k+1]
		x, y := two[1]-one[1], one[0]-two[0] // out of the line, to its right
		long := math.Hypot(x, y)
		first := len(made.Points)
		for n := range sides {
			sine, cosine := math.Sincos(2 * math.Pi * float64(n) / float64(sides))
			out := maths.V(cosine*x/long, y/long, sine*x/long)
			made.add(maths.V(one[0]*cosine, one[1], one[0]*sine), out)
			made.add(maths.V(two[0]*cosine, two[1], two[0]*sine), out)
		}
		for n := range sides {
			a, b := first+2*n, first+2*((n+1)%sides)
			if one[0] > 0 {
				made.Faces = append(made.Faces, [3]int{a, a + 1, b})
			}
			if two[0] > 0 {
				made.Faces = append(made.Faces, [3]int{a + 1, b + 1, b})
			}
		}
	}
	return made
}

// roundSides is how many sides a round section has.
const roundSides = 20

// outlined is a section's outline, the way round that faces out.
func outlined(cut Section, sharp float64) [][2]float64 {
	if sharp > 0 {
		off := sharp * min(cut.Side, cut.Up)
		a, b := cut.Side, cut.Up
		return [][2]float64{{a, off - b}, {a, b - off}, {a - off, b}, {off - a, b},
			{-a, b - off}, {-a, off - b}, {off - a, -b}, {a - off, -b}}
	}
	var made [][2]float64
	// a rounded oblong, by a power between an oval's and a box's
	const power = 2 / 2.8
	bulged := func(share float64) float64 { return math.Copysign(math.Pow(math.Abs(share), power), share) }
	for k := range roundSides {
		sine, cosine := math.Sincos(2 * math.Pi * float64(k) / roundSides)
		made = append(made, [2]float64{cut.Side * bulged(cosine), cut.Up * bulged(sine)})
	}
	return made
}

// round joins rings into one smooth skin.
func (shape *Shape) round(rings [][]maths.Vec) {
	sides := len(rings[0])
	first := len(shape.Points)
	for k, ring := range rings {
		before, after := rings[max(k-1, 0)], rings[min(k+1, len(rings)-1)]
		for n, at := range ring {
			round := ring[(n+1)%sides].Sub(ring[(n+sides-1)%sides])
			shape.add(at, round.Cross(after[n].Sub(before[n])).Unit())
		}
	}
	for k := range len(rings) - 1 {
		for n := range sides {
			a, b := first+k*sides+n, first+k*sides+(n+1)%sides
			shape.Faces = append(shape.Faces, [3]int{a, b, b + sides}, [3]int{a, b + sides, a + sides})
		}
	}
}

// faceted joins rings with a flat skin to each side of them.
func (shape *Shape) faceted(rings [][]maths.Vec) {
	sides := len(rings[0])
	for n := range sides {
		first := len(shape.Points)
		for k, ring := range rings {
			before, after := rings[max(k-1, 0)], rings[min(k+1, len(rings)-1)]
			out := ring[(n+1)%sides].Sub(ring[n]).Cross(after[n].Sub(before[n])).Unit()
			shape.add(ring[n], out)
			shape.add(ring[(n+1)%sides], out)
		}
		for k := range len(rings) - 1 {
			a, b := first+2*k, first+2*k+1
			shape.Faces = append(shape.Faces, [3]int{a, b, b + 2}, [3]int{a, b + 2, a + 2})
		}
	}
}

// cap closes an end.
func (shape *Shape) cap(ring []maths.Vec, middle, out maths.Vec) {
	heart := shape.add(middle, out)
	first := len(shape.Points)
	for _, at := range ring {
		shape.add(at, out)
	}
	for n := range ring {
		a, b := first+n, first+(n+1)%len(ring)
		if shape.Points[a].Sub(middle).Cross(shape.Points[b].Sub(middle)).Dot(out) < 0 {
			a, b = b, a
		}
		shape.Faces = append(shape.Faces, [3]int{heart, a, b})
	}
}

// Ball is an oval ball with its three half sizes along three square ways.
func Ball(middle maths.Vec, ways [3]maths.Vec, half [3]float64) *Shape {
	const rows, sides = 14, 24
	made := &Shape{}
	ways[2] = ways[0].Cross(ways[1]) // so that it is never inside out
	place := func(round, turn, high float64) int {
		sine, cosine := math.Sincos(turn)
		at, out := middle, maths.Vec{}
		for n, share := range [3]float64{round * cosine, round * sine, high} {
			at = at.Add(ways[n].Scale(half[n] * share))
			out = out.Add(ways[n].Scale(share / half[n]))
		}
		return made.add(at, out.Unit())
	}
	low := place(0, 0, -1)
	for row := 1; row < rows; row++ {
		high, round := math.Sincos(math.Pi * (float64(row)/rows - .5))
		for k := range sides {
			place(round, 2*math.Pi*float64(k)/sides, high)
		}
	}
	top := place(0, 0, 1)
	for k := range sides {
		next := (k + 1) % sides
		made.Faces = append(made.Faces, [3]int{low, 1 + next, 1 + k})
		for row := range rows - 2 {
			a, b := 1+row*sides+k, 1+row*sides+next
			made.Faces = append(made.Faces, [3]int{a, b, b + sides}, [3]int{a, b + sides, a + sides})
		}
		final := 1 + (rows-2)*sides
		made.Faces = append(made.Faces, [3]int{top, final + k, final + next})
	}
	return made
}
