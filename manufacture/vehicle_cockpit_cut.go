package manufacture

import (
	"math"
	"sort"

	"github.com/slayer-engine/scrith/maths"
)

// cockpitCut is the hole a cockpit makes in the skin under its glass. It is
// a line along each side of the vehicle, in the vehicle's own frame: how far
// out the hole goes, and how high the skin is there.
type cockpitCut struct {
	z, wide, sill []float64
	// glass says the part is the canopy, which loses what lies under the
	// sill, and not the body, which loses what lies under the glass.
	glass bool
}

// at is the hole's half width and the sill's height at a place along. Past
// either end it is the end's own.
func (hole cockpitCut) at(z float64) (wide, sill float64) {
	last := len(hole.z) - 1
	i := sort.SearchFloat64s(hole.z, z)
	switch {
	case i == 0:
		return hole.wide[0], hole.sill[0]
	case i > last:
		return hole.wide[last], hole.sill[last]
	}
	share := (z - hole.z[i-1]) / (hole.z[i] - hole.z[i-1])
	return hole.wide[i-1] + share*(hole.wide[i]-hole.wide[i-1]),
		hole.sill[i-1] + share*(hole.sill[i]-hole.sill[i-1])
}

// cutCorner is a corner of a piece of skin: where, and its normal.
type cutCorner struct{ at, normal maths.Vec }

// parted is a flat piece of skin in two, by a measure that is even over it:
// what lies where the measure is over nought, and what lies under.
func parted(piece []cutCorner, measure func(maths.Vec) float64) (
	over, under []cutCorner) {
	for i, here := range piece {
		next := piece[(i+1)%len(piece)]
		a, b := measure(here.at), measure(next.at)
		if a >= 0 {
			over = append(over, here)
		}
		if a <= 0 {
			under = append(under, here)
		}
		if a*b < 0 {
			share := a / (a - b)
			mid := cutCorner{panelMix(here.at, next.at, share),
				panelMix(here.normal, next.normal, share)}
			over, under = append(over, mid), append(under, mid)
		}
	}
	return over, under
}

// kept is what a triangle has left outside the hole, in flat pieces. It is
// cut across at each place the hole's line turns, so that the line is
// straight in each piece.
func (hole cockpitCut) kept(piece []cutCorner) [][]cutCorner {
	var left [][]cutCorner
	keep := func(one []cutCorner) {
		if len(one) > 2 {
			left = append(left, one)
		}
	}
	for i := range hole.z {
		z := hole.z[i]
		before, rest := parted(piece,
			func(p maths.Vec) float64 { return z - p.Z })
		piece = rest
		if len(before) > 2 {
			if i == 0 {
				keep(before)
			} else {
				turn := (hole.wide[i] - hole.wide[i-1]) / (z - hole.z[i-1])
				along := (hole.z[i-1] + z) / 2
				middle := (hole.wide[i-1] + hole.wide[i]) / 2
				edge := func(p maths.Vec) float64 { return middle + turn*(p.Z-along) }
				right, inner := parted(before,
					func(p maths.Vec) float64 { return p.X - edge(p) })
				keep(right)
				port, _ := parted(inner,
					func(p maths.Vec) float64 { return -p.X - edge(p) })
				keep(port)
			}
		}
		if len(piece) < 3 {
			return left
		}
	}
	keep(piece)
	return left
}

// opened is a skin with the hole cut in it. A body keeps its belly: only
// what is within reach of the sill is cut.
func (hole cockpitCut) opened(made bentSkin, frame maths.Subspace) bentSkin {
	var out bentSkin
	add := func(piece []cutCorner) {
		for i := 2; i < len(piece); i++ {
			one := face{piece[0].at, piece[i-1].at, piece[i].at}
			if one[1].Sub(one[0]).Cross(one[2].Sub(one[0])).Len() <= 1e-12 {
				continue
			}
			out.surface = append(out.surface, one)
			out.corners = append(out.corners, [3]maths.Vec{
				piece[0].normal, piece[i-1].normal, piece[i].normal})
		}
	}
	first, last := hole.z[0], hole.z[len(hole.z)-1]
	for i, one := range made.surface {
		piece := make([]cutCorner, 3)
		low, high, top := math.Inf(1), math.Inf(-1), math.Inf(-1)
		for c := range one {
			at := frame.Out(one[c])
			piece[c] = cutCorner{at, frame.Orientation.Out(made.corners[i][c])}
			low, high = min(low, at.Z), max(high, at.Z)
			_, sill := hole.at(at.Z)
			top = max(top, at.Y-sill)
		}
		switch {
		case hole.glass:
			above, _ := parted(piece, func(p maths.Vec) float64 {
				_, sill := hole.at(p.Z)
				return p.Y - sill + glassUnder
			})
			add(above)
		case high <= first || low >= last || top < -cutReach:
			add(piece)
		default:
			for _, left := range hole.kept(piece) {
				add(left)
			}
		}
	}
	for i, one := range out.surface {
		for c := range one {
			out.surface[i][c] = frame.In(one[c])
			out.corners[i][c] = frame.Orientation.In(out.corners[i][c]).Unit()
		}
	}
	return out
}

const (
	// glassUnder is how far the glass goes on under the sill, into the
	// strip that holds it.
	glassUnder = .012
	// cutReach is how far under the sill the skin is still the deck.
	cutReach = .30
)

// cutOpen cuts a part's own hole in what has been drawn of it, and cuts it off
// at the hull it is let into.
func (item vehiclePart) cutOpen(b *showcaseBuild) {
	if item.hole == nil && item.spec.LetIn == nil {
		return
	}
	whole := b.object.parts
	b.object.parts = nil
	for _, piece := range whole {
		skin := piece.shape.skin(piece.fine)
		made := bentSkin{surface: skin}
		if round, bent := piece.shape.(bentForm); bent {
			made.corners = round.normals(skin)
		} else {
			for _, one := range skin {
				own := one.normal()
				made.corners = append(made.corners, [3]maths.Vec{own, own, own})
			}
		}
		frame := piece.space.Within(item.frame)
		if item.hole != nil {
			made = item.hole.opened(made, frame)
		}
		if item.spec.LetIn != nil {
			made = item.spec.LetIn.outside(made, frame)
		}
		if len(made.surface) > 0 {
			piece.shape = made
			b.object.parts = append(b.object.parts, piece)
		}
	}
}

// openings is where a hole in a body lets the eye in: all of the room under
// it.
func (hole *cockpitCut) openings() []maths.Box {
	if hole == nil || hole.glass {
		return nil
	}
	wide, low, high := 0.0, math.Inf(1), math.Inf(-1)
	for i := range hole.z {
		wide = max(wide, hole.wide[i])
		low, high = min(low, hole.sill[i]), max(high, hole.sill[i])
	}
	return []maths.Box{maths.NewBox(maths.V(-wide, low-roomDeep, hole.z[0]),
		maths.V(wide, high+cutReach, hole.z[len(hole.z)-1]))}
}

// roomDeep is how far under the sill a room may go: a person sitting.
const roomDeep = 1.2
