package geometry

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// ErrPierce is the error of a flat region that cannot be cut: every
// error Pierced and PiercedPlate give wraps it.
var ErrPierce = errors.New("geometry: region cannot be pierced")

// The limits of a pierced region. Each was picked by the cockpit
// work, 2026-12-15, to hold an instrument panel of some sixty gauges
// with round holes cut finely, and none is measured.
const (
	// PierceMostHoles is the most holes one region may have.
	PierceMostHoles = 256
	// PierceMostPoints is the most corners the outline and all the
	// holes may have between them.
	PierceMostPoints = 16384
)

// PierceMostReach is how far a corner may lie from the origin, along x or
// along y. It was picked by the cockpit work, 2026-12-15: a million
// metres, so that the products Pierced forms of two differences, at most
// 4e12, and their sums stay far inside float64, which holds to 1e308,
// and no check meets an overflow.
const PierceMostReach = 1e6

// pierceLeastCorners is the fewest corners a ring can have and enclose
// an area. It is defined: a triangle is the plainest ring.
const pierceLeastCorners = 3

// pierceHalf is a half. It is defined: a plate's middle is on the plane,
// so its front and back are each half its thickness away.
const pierceHalf = .5

// pierceStuck is what Pierced says when the cutting finds no ear.
const pierceStuck = "the region could not be cut"

// pierceSides is how many faces a plate has for each triangle of its
// region: its front and its back. It is defined.
const pierceSides = 2

// corner is a place on the plane, x then y.
type corner = [2]float64

// refusal is an error wrapping ErrPierce that gives its reason.
func refusal(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrPierce, fmt.Sprintf(format, args...))
}

// ringName is how a ring is called in a refusal: ring nought is the
// outline, and the rest are holes counted from one.
func ringName(index int) string {
	if index == 0 {
		return "the outline"
	}
	return fmt.Sprintf("hole %d", index)
}

// ringsOf is the outline and then the holes, as one list of rings.
func ringsOf(outline [][2]float64, holes [][][2]float64) [][]corner {
	rings := make([][]corner, 0, len(holes)+1)
	rings = append(rings, outline)
	return append(rings, holes...)
}

// Pierced is a flat region cut into triangles: the inside of an
// outline, less the inside of each hole. The outline and each hole
// are rings of corners, each a place on the plane, x then y, closed
// from the last corner to the first, and wound either way.
//
// Every triangle's corners are corners of the rings, and no other
// place is made. Each triangle is wound anticlockwise, seen with x to
// the right and y up, and has area. No two triangles overlap, and
// together they cover the region exactly: their areas add up to the
// outline's less the holes'.
//
// There are as many triangles as the rings have corners between
// them, plus twice the number of holes, less two. The same rings
// give the same triangles in the same order.
//
// It is an error, wrapping ErrPierce, when a ring has fewer than
// three corners, when a corner is not finite or is further than
// PierceMostReach from the origin along x or y, when a ring encloses no
// area, when there are more holes or corners than the limits above,
// or when two edges, of one ring or of two, touch or cross anywhere
// but at the corner two neighbouring edges share.
//
// It is also an error when a hole is not wholly inside the outline,
// or is inside another hole, or when the cutting finds no corner it can
// take off: rings that pass the checks above never do.
func Pierced(outline [][2]float64,
	holes [][][2]float64) ([][3][2]float64, error) {
	rings := ringsOf(outline, holes)
	for _, check := range []func([][]corner) error{
		checkRings, checkEdges, checkNesting} {
		if err := check(rings); err != nil {
			return nil, err
		}
	}
	return earCut(joined(wound(rings)))
}

// checkRings is nil when every ring has three corners, all finite, and
// an area, and the holes and corners are no more than the limits.
func checkRings(rings [][]corner) error {
	if len(rings)-1 > PierceMostHoles {
		return refusal("%d holes, more than the most, %d",
			len(rings)-1, PierceMostHoles)
	}
	total := 0
	for index, ring := range rings {
		total += len(ring)
		if len(ring) < pierceLeastCorners {
			return refusal("%s has %d corners, fewer than %d",
				ringName(index), len(ring), pierceLeastCorners)
		}
		for _, at := range ring {
			if !reachable(at[0]) || !reachable(at[1]) {
				return refusal("%s has the corner %v",
					ringName(index), at)
			}
		}
		if ringArea(ring) == 0 {
			return refusal("%s encloses no area", ringName(index))
		}
	}
	if total > PierceMostPoints {
		return refusal("%d corners, more than the most, %d", total,
			PierceMostPoints)
	}
	return nil
}

// reachable is whether a number is finite and no further from nought than
// PierceMostReach.
func reachable(value float64) bool {
	return math.Abs(value) <= PierceMostReach
}

// ringArea is the area a ring encloses by the shoelace sum, positive
// when it is wound anticlockwise and negative when clockwise.
func ringArea(ring []corner) float64 {
	sum := 0.0
	for index, from := range ring {
		to := ring[(index+1)%len(ring)]
		sum += from[0]*to[1] - to[0]*from[1]
	}
	return sum * pierceHalf
}

// orient is the cross product of the way from a to b with the way from
// a to c: positive when c is to the left of the way from a to b.
func orient(a, b, c corner) float64 {
	return (b[0]-a[0])*(c[1]-a[1]) - (b[1]-a[1])*(c[0]-a[0])
}

// onSegment is whether a place known to lie on the line through a and b
// is between them, or on one of them.
func onSegment(a, b, at corner) bool {
	return at[0] >= min(a[0], b[0]) && at[0] <= max(a[0], b[0]) &&
		at[1] >= min(a[1], b[1]) && at[1] <= max(a[1], b[1])
}

// segmentsTouch is whether two closed segments share a place, at their
// ends or anywhere between.
func segmentsTouch(p, q, r, s corner) bool {
	pqr, pqs := orient(p, q, r), orient(p, q, s)
	rsp, rsq := orient(r, s, p), orient(r, s, q)
	if pqr*pqs < 0 && rsp*rsq < 0 {
		return true
	}
	return pqr == 0 && onSegment(p, q, r) ||
		pqs == 0 && onSegment(p, q, s) ||
		rsp == 0 && onSegment(r, s, p) ||
		rsq == 0 && onSegment(r, s, q)
}

// edge is one side of a ring: its two ends, the ring it is of, its place
// in that ring, and how many sides the ring has.
type edge struct {
	from, to   corner
	ring, slot int
	sides      int
}

// neighbours is whether two edges are neighbours: of one ring, and one
// follows the other, the last one being followed by the first.
func (one edge) neighbours(other edge) bool {
	return one.ring == other.ring && (other.slot-one.slot == 1 ||
		one.slot == 0 && other.slot == one.sides-1)
}

// touches is whether two edges that are not neighbours share a place.
func (one edge) touches(other edge) bool {
	return !one.neighbours(other) &&
		segmentsTouch(one.from, one.to, other.from, other.to)
}

// edgesOf is every side of every ring.
func edgesOf(rings [][]corner) []edge {
	var edges []edge
	for index, ring := range rings {
		for slot, from := range ring {
			edges = append(edges, edge{from: from,
				to:   ring[(slot+1)%len(ring)],
				ring: index, slot: slot, sides: len(ring)})
		}
	}
	return edges
}

// checkEdges is nil when no two edges touch or cross, but at the corner
// neighbouring edges share, and no edge is a point.
func checkEdges(rings [][]corner) error {
	edges := edgesOf(rings)
	for index, one := range edges {
		if one.from == one.to {
			return refusal("%s repeats the corner %v",
				ringName(one.ring), one.from)
		}
		for _, other := range edges[index+1:] {
			if one.touches(other) {
				return refusal("%s edge %d meets %s edge %d",
					ringName(one.ring), one.slot,
					ringName(other.ring), other.slot)
			}
		}
	}
	return nil
}

// within is whether a place is inside a ring, by counting the edges a
// ray to its right crosses: odd is inside. It serves a ring wound either
// way, and a place clear of the ring's edges.
func within(ring []corner, at corner) bool {
	inside := false
	for index, from := range ring {
		to := ring[(index+1)%len(ring)]
		if (from[1] > at[1]) == (to[1] > at[1]) {
			continue
		}
		slope := (to[0] - from[0]) / (to[1] - from[1])
		cross := from[0] + (at[1]-from[1])*slope
		if cross > at[0] {
			inside = !inside
		}
	}
	return inside
}

// checkNesting is nil when every hole is inside the outline and inside
// no other hole. The edges do not touch, so a hole is wholly in or out of
// a ring, and its first corner says which.
func checkNesting(rings [][]corner) error {
	for index := 1; index < len(rings); index++ {
		first := rings[index][0]
		if !within(rings[0], first) {
			return refusal("%s is outside the outline",
				ringName(index))
		}
		for other := 1; other < len(rings); other++ {
			if other != index && within(rings[other], first) {
				return refusal("%s is in %s", ringName(index),
					ringName(other))
			}
		}
	}
	return nil
}

// reversed is a ring wound the other way.
func reversed(ring []corner) []corner {
	other := make([]corner, len(ring))
	for index, at := range ring {
		other[len(ring)-1-index] = at
	}
	return other
}

// wound is the rings with the outline wound anticlockwise and each hole
// clockwise: the region is on the left of every edge.
func wound(rings [][]corner) [][]corner {
	turned := make([][]corner, len(rings))
	for index, ring := range rings {
		turned[index] = ring
		if (ringArea(ring) > 0) != (index == 0) {
			turned[index] = reversed(ring)
		}
	}
	return turned
}

// rightmost is the place in a ring of its corner furthest along x, the
// lowest of them when two are as far.
func rightmost(ring []corner) int {
	best := 0
	for index, at := range ring {
		if at[0] > ring[best][0] ||
			at[0] == ring[best][0] && at[1] < ring[best][1] {
			best = index
		}
	}
	return best
}

// joined is the outline and its holes as one ring, with each hole bridged
// to it by a pair of edges that lie on one another, so one ring goes
// round the region. Holes are joined from the one reaching furthest along
// x to the one reaching the least, so that no hole still to be joined
// lies in the way of a bridge.
func joined(rings [][]corner) ([]corner, error) {
	merged := slices.Clone(rings[0])
	holes := slices.Clone(rings[1:])
	slices.SortStableFunc(holes, func(a, b []corner) int {
		return cmp.Compare(b[rightmost(b)][0], a[rightmost(a)][0])
	})
	for _, hole := range holes {
		var err error
		if merged, err = bridged(merged, hole); err != nil {
			return nil, err
		}
	}
	return merged, nil
}

// bridged is a ring with a hole joined to it, from the hole's rightmost
// corner to the nearest corner of the ring that it can see, so that the
// joining edges cross nothing.
func bridged(ring, hole []corner) ([]corner, error) {
	from := rightmost(hole)
	order := make([]int, len(ring))
	for index := range order {
		order[index] = index
	}
	distance := func(index int) float64 {
		return math.Hypot(ring[index][0]-hole[from][0],
			ring[index][1]-hole[from][1])
	}
	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Compare(distance(a), distance(b))
	})
	seen := slices.IndexFunc(order, func(index int) bool {
		return sees(ring, index, hole[from])
	})
	if seen < 0 {
		return nil, refusal("no corner sees the hole at %v",
			hole[from])
	}
	to := order[seen]
	out := make([]corner, 0, len(ring)+len(hole)+2)
	out = append(out, ring[:to+1]...)
	for step := range hole {
		out = append(out, hole[(from+step)%len(hole)])
	}
	out = append(out, hole[from], ring[to])
	return append(out, ring[to+1:]...), nil
}

// sees is whether a place inside a ring can be joined to the ring's
// corner at an index by a straight edge that lies inside the ring, runs
// to the right, and touches no other edge.
func sees(ring []corner, index int, at corner) bool {
	to := ring[index]
	if to[0] <= at[0] {
		return false
	}
	sides := len(ring)
	if !opens(ring[(index+sides-1)%sides], to, ring[(index+1)%sides], at) {
		return false
	}
	for slot, from := range ring {
		end := ring[(slot+1)%sides]
		if from != to && end != to && segmentsTouch(at, to, from, end) {
			return false
		}
	}
	return true
}

// opens is whether a place lies in the angle a ring's corner opens to the
// inside, between the edge before it and the edge after, the ring being
// wound so that its inside is on the left.
func opens(before, at, after, place corner) bool {
	left := orient(before, at, place) > 0
	ahead := orient(at, after, place) > 0
	if orient(before, at, after) >= 0 {
		return left && ahead
	}
	return left || ahead
}

// earCut is a ring wound anticlockwise cut into triangles, by taking off
// one ear at a time: a corner that turns left, with no other corner of
// the ring in the triangle it makes with its neighbours. It is an error,
// wrapping ErrPierce, when a whole pass round the ring finds no ear.
// It takes what joined gives, an error and all: a fault is passed on.
func earCut(ring []corner, fault error) ([][3]corner, error) {
	if fault != nil {
		return nil, fault
	}
	count := len(ring)
	next, before := make([]int, count), make([]int, count)
	for index := range ring {
		next[index] = (index + 1) % count
		before[index] = (index + count - 1) % count
	}
	triangles := make([][3]corner, 0, count-pierceLeastCorners+1)
	at := 0
	for left := count; left > pierceLeastCorners; left-- {
		first := at
		for !isEar(ring, next, before, at) {
			at = next[at]
			if at == first {
				return nil, refusal(pierceStuck)
			}
		}
		triangles = append(triangles, [3]corner{ring[before[at]],
			ring[at], ring[next[at]]})
		after := next[at]
		next[before[at]], before[after] = after, before[at]
		at = after
	}
	return append(triangles, [3]corner{ring[before[at]], ring[at],
		ring[next[at]]}), nil
}

// isEar is whether the corner at an index turns left and has no other
// corner of the ring on or in the triangle it makes with its neighbours,
// corners the same place as one of the three not counting.
func isEar(ring []corner, next, before []int, at int) bool {
	a, b, c := ring[before[at]], ring[at], ring[next[at]]
	if orient(a, b, c) <= 0 {
		return false
	}
	for index := next[next[at]]; index != before[at]; index = next[index] {
		p := ring[index]
		if p != a && p != b && p != c && orient(a, b, p) >= 0 &&
			orient(b, c, p) >= 0 && orient(c, a, p) >= 0 {
			return false
		}
	}
	return true
}

// PiercedPlate is the closed skin of a plate: the region Pierced cuts,
// as thick as asked, with its middle on the plane z nought. Its front
// is the region's triangles at half the thickness in front, facing
// z's way, and its back the same triangles at half behind, facing
// the other way.
//
// Each edge of the outline and of each hole has a wall of two
// triangles from back to front, facing out of the plate: away from
// the region on the outline, and into the hole on a hole. The skin
// has no other face, so its volume, as Volume counts it, is the
// region's area times the thickness.
//
// It is an error, wrapping ErrPierce, when Pierced refuses the rings,
// or when the thickness is not finite and above nought.
func PiercedPlate[F Triangle](outline [][2]float64,
	holes [][][2]float64, thick float64) ([]F, error) {
	if !(thick > 0) || math.IsInf(thick, 1) {
		return nil, refusal("the thickness %g is not above nought",
			thick)
	}
	triangles, err := Pierced(outline, holes)
	if err != nil {
		return nil, err
	}
	front, back := thick*pierceHalf, -thick*pierceHalf
	skin := make([]F, 0, pierceSides*len(triangles))
	for _, one := range triangles {
		skin = append(skin,
			F{lifted(one[0], front), lifted(one[1], front),
				lifted(one[2], front)},
			F{lifted(one[0], back), lifted(one[2], back),
				lifted(one[1], back)})
	}
	for _, ring := range wound(ringsOf(outline, holes)) {
		for index, from := range ring {
			to := ring[(index+1)%len(ring)]
			skin = append(skin,
				F{lifted(from, back), lifted(to, back),
					lifted(to, front)},
				F{lifted(from, back), lifted(to, front),
					lifted(from, front)})
		}
	}
	return skin, nil
}

// lifted is a place on the plane put at a height, as a point in space.
func lifted(at corner, height float64) maths.Vec {
	return maths.V(at[0], at[1], height)
}
