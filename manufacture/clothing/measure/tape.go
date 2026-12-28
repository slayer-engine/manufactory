package measure

import (
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// flat is a place on a cut across the body.
type flat struct{ x, y float64 }

// cut is a plane through the body, and two ways across it.
type cut struct{ at, out, right, ahead maths.Vec }

// level is the flat cut at a height.
func level(height float64) cut {
	return cut{at: maths.V(0, height, 0), out: maths.V(0, 1, 0),
		right: maths.V(1, 0, 0), ahead: maths.V(0, 0, 1)}
}

// across is the cut square to a run at a place on it.
func across(at, along maths.Vec) cut {
	out := along.Unit()
	aside := maths.V(0, 0, 1)
	if math.Abs(out.Z) > .9 {
		aside = maths.V(1, 0, 0)
	}
	right := out.Cross(aside).Unit()
	return cut{at: at, out: out, right: right, ahead: right.Cross(out)}
}

// flat is a place seen in the cut.
func (plane cut) flat(at maths.Vec) flat {
	from := at.Sub(plane.at)
	return flat{from.Dot(plane.right), from.Dot(plane.ahead)}
}

// side is an edge of the skin, the lesser end first.
type side struct{ a, b int }

// loops are the closed lines a plane cuts the resting skin in.
func (body *Body) loops(plane cut) [][]flat {
	next := map[side][]side{}
	var order []side
	link := func(one, other side) {
		if len(next[one]) == 0 {
			order = append(order, one)
		}
		next[one] = append(next[one], other)
	}
	for _, face := range body.Faces {
		var met []side
		for k := range face {
			a, b := face[k], face[(k+1)%len(face)]
			if a > b {
				a, b = b, a
			}
			up := body.Rest[a].Sub(plane.at).Dot(plane.out) > 0
			if up != (body.Rest[b].Sub(plane.at).Dot(plane.out) > 0) {
				met = append(met, side{a, b})
			}
		}
		if len(met) == 2 {
			link(met[0], met[1])
			link(met[1], met[0])
		}
	}
	return body.walked(plane, next, order)
}

// walked follows the links of a cut round into lines.
func (body *Body) walked(plane cut, next map[side][]side, order []side) [][]flat {
	seen := map[side]bool{}
	var found [][]flat
	for _, start := range order {
		var line []flat
		for at, more := start, !seen[start]; more; {
			seen[at] = true
			line = append(line, plane.flat(body.crossing(plane, at)))
			more = false
			for _, other := range next[at] {
				if !seen[other] {
					at, more = other, true
					break
				}
			}
		}
		if len(line) > 2 {
			found = append(found, line)
		}
	}
	return found
}

// crossing is where an edge of the skin meets the plane.
func (body *Body) crossing(plane cut, edge side) maths.Vec {
	a, b := body.Rest[edge.a], body.Rest[edge.b]
	from := a.Sub(plane.at).Dot(plane.out)
	to := b.Sub(plane.at).Dot(plane.out)
	return a.Add(b.Sub(a).Scale(from / (from - to)))
}

// holds is whether a place is inside a line.
func holds(line []flat, at flat) bool {
	in := false
	for k, one := range line {
		two := line[(k+1)%len(line)]
		if (one.y > at.y) != (two.y > at.y) &&
			at.x < one.x+(at.y-one.y)/(two.y-one.y)*(two.x-one.x) {
			in = !in
		}
	}
	return in
}

// taut is the line a tape takes round some places: their hull.
func taut(places []flat) []flat {
	sorted := slices.Clone(places)
	slices.SortFunc(sorted, func(one, two flat) int {
		switch {
		case one.x < two.x || one.x == two.x && one.y < two.y:
			return -1
		case one == two:
			return 0
		}
		return 1
	})
	turn := func(o, a, b flat) float64 {
		return (a.x-o.x)*(b.y-o.y) - (a.y-o.y)*(b.x-o.x)
	}
	var hull []flat
	pass := func() {
		from := len(hull)
		for _, at := range sorted {
			for len(hull) >= from+2 && turn(hull[len(hull)-2], hull[len(hull)-1], at) <= 0 {
				hull = hull[:len(hull)-1]
			}
			hull = append(hull, at)
		}
		hull = hull[:len(hull)-1]
	}
	pass()
	slices.Reverse(sorted)
	pass()
	return hull
}

// round is how long a closed line is.
func round(line []flat) float64 {
	total := 0.0
	for k, one := range line {
		two := line[(k+1)%len(line)]
		total += math.Hypot(two.x-one.x, two.y-one.y)
	}
	return total
}

// girth is a tape round whatever the plane cuts about the plane's own place,
// or nought where it cuts nothing there.
func (body *Body) girth(plane cut) float64 {
	var whole []flat
	for _, line := range body.loops(plane) {
		if holds(line, flat{}) {
			whole = append(whole, line...)
		}
	}
	if len(whole) == 0 {
		return 0
	}
	return round(taut(whole))
}

// limb is a tape round a bone, a share of the way along it.
func (body *Body) limb(name string, share float64) float64 {
	bone := body.Bones[name]
	along := bone.To.Sub(bone.From)
	return body.girth(across(bone.From.Add(along.Scale(share)), along))
}
