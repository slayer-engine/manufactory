package assess

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// area is a triangle's area.
func area(face [3]maths.Vec) float64 {
	return face[1].Sub(face[0]).Cross(face[2].Sub(face[0])).Len() / 2
}

// between is the least distance between two triangles: nought where an
// edge of one goes through the other.
func between(a, b [3]maths.Vec) float64 {
	best := math.MaxFloat64
	for i := range 3 {
		from, to := a[i], a[(i+1)%3]
		if pierces(from, to, b) || pierces(b[i], b[(i+1)%3], a) {
			return 0
		}
		best = min(best, offFace(a[i], b), offFace(b[i], a))
		for j := range 3 {
			best = min(best, edges(from, to, b[j], b[(j+1)%3]))
		}
	}
	return best
}

// pierces is whether the line from one point to another goes through a
// triangle.
func pierces(from, to maths.Vec, face [3]maths.Vec) bool {
	far, _, met := meet(from, to.Sub(from), face)
	return met && far <= 1
}

// offFace is a point's distance from a triangle.
func offFace(p maths.Vec, face [3]maths.Vec) float64 {
	normal := face[1].Sub(face[0]).Cross(face[2].Sub(face[0]))
	over := normal.Len() > 0
	best := math.MaxFloat64
	for i := range 3 {
		from, to := face[i], face[(i+1)%3]
		over = over && to.Sub(from).Cross(p.Sub(from)).Dot(normal) >= 0
		best = min(best, edges(p, p, from, to))
	}
	if over {
		return math.Abs(p.Sub(face[0]).Dot(normal.Unit()))
	}
	return best
}

// edges is the least distance between two lines with ends, after Ericson,
// Real-Time Collision Detection, 5.1.9; recalled, not read this session.
func edges(a, b, c, d maths.Vec) float64 {
	one, two, out := b.Sub(a), d.Sub(c), a.Sub(c)
	long, wide := one.Dot(one), two.Dot(two)
	f := two.Dot(out)
	unit := func(v float64) float64 { return min(1, max(0, v)) }
	var s, t float64
	switch {
	case long == 0 && wide == 0:
	case long == 0:
		t = unit(f / wide)
	case wide == 0:
		s = unit(-one.Dot(out) / long)
	default:
		c1, b1 := one.Dot(out), one.Dot(two)
		if turned := long*wide - b1*b1; turned > 0 {
			s = unit((b1*f - c1*wide) / turned)
		}
		t = (b1*s + f) / wide
		if t < 0 {
			t, s = 0, unit(-c1/long)
		} else if t > 1 {
			t, s = 1, unit((b1-c1)/long)
		}
	}
	return a.Add(one.Scale(s)).Sub(c.Add(two.Scale(t))).Len()
}
