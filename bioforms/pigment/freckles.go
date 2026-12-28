package pigment

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// Freckles are small marks strewn through a lattice in rest space, and no two
// are alike: each has a size, a darkness and a wavering edge of its own.
// Spacing is the cell's width, with at most one mark to a cell. Least and Most
// are the smallest and the largest radius, and most marks are near the least.
// Waver is how far an edge comes and goes, as a share of the radius.
//
// A mark finer than a pixel does not go out. It spreads, and is as much fainter
// as it is wider, so that skin has the same tone from near and from far.
type Freckles struct {
	Seed                        uint64
	Spacing, Least, Most, Waver float64
}

const (
	// freckleRim is the share of a mark's radius that is its soft edge.
	freckleRim = .6
	// freckleFaint is how dark the faintest mark is beside the darkest.
	freckleFaint = .35
	// freckleComes is how much more than a mark's own chance there must be for
	// it to have come up whole. Under that it is faint, and never cut in two
	// where the chance runs out.
	freckleComes = .12
)

// Valid reports whether the numbers can describe marks.
func (all Freckles) Valid() bool {
	return positive(all.Spacing) && positive(all.Least) && all.Most >= all.Least &&
		all.Most <= all.Spacing && share(all.Waver)
}

// At is how much freckle there is at a place, from nought to one. Chance is how
// thickly they stand there: at one, every cell has its mark.
func (all Freckles) At(rest maths.Vec, footprint, chance float64) float64 {
	const gridLimit = 1 << 50 // past this a cell's number loses its last place
	point := rest.Scale(1 / all.Spacing)
	if !(chance > 0) || !all.Valid() || !finite(point) ||
		max(math.Abs(point.X), math.Abs(point.Y), math.Abs(point.Z)) > gridLimit {
		return 0
	}
	chance, footprint = min(1, chance), max(0, footprint)
	far := maths.Smooth(.5, 1.2, footprint/all.Spacing)
	if far == 1 {
		return all.mean(chance)
	}
	return (1-far)*all.near(point, footprint/2, chance) + far*all.mean(chance)
}

// near is the marks themselves, at a place in cells, each spread by so many
// metres.
func (all Freckles) near(point maths.Vec, spread, chance float64) float64 {
	reach := (all.Most*(1+all.Waver) + spread) / all.Spacing
	covered := 0.0
	for x := math.Floor(point.X - reach); x <= math.Floor(point.X+reach); x++ {
		for y := math.Floor(point.Y - reach); y <= math.Floor(point.Y+reach); y++ {
			for z := math.Floor(point.Z - reach); z <= math.Floor(point.Z+reach); z++ {
				h := scramble(all.Seed ^ uint64(int64(x))*73856093 ^
					uint64(int64(y))*19349663 ^ uint64(int64(z))*83492791)
				if comes := maths.Smooth(0, freckleComes, chance-fraction(h)); comes > 0 {
					at := point.Sub(maths.V(x, y, z)).Scale(all.Spacing)
					covered += comes * all.mark(h, at, spread)
				}
			}
		}
	}
	return min(1, covered)
}

// mark is one freckle at a place, in metres from its cell's corner. Its own
// numbers come of its cell's.
func (all Freckles) mark(h uint64, at maths.Vec, spread float64) float64 {
	sample := func() float64 {
		h = scramble(h + 1)
		return fraction(h)
	}
	x, y, z, large := sample(), sample(), sample(), sample()
	size := all.Least + (all.Most-all.Least)*large*large
	off := at.Sub(maths.V(x, y, z).Scale(all.Spacing))
	if off.Len() >= size*(1+all.Waver)+spread {
		return 0
	}
	deep := sample()
	const turns = 1.3 // of the noise to a radius: a few bays to an edge
	on := off.Scale(turns / size).Add(maths.V(.5, .5, .5))
	edge := size * (1 + all.Waver*noise.Gradient(h, on.X, on.Y, on.Z))
	inner, outer := max(0, edge*(1-freckleRim)-spread), edge+spread
	kept := freckleBody(edge*(1-freckleRim), edge) / freckleBody(inner, outer)
	return (freckleFaint + (1-freckleFaint)*deep*deep) * kept *
		(1 - maths.Smooth(inner, outer, off.Len()))
}

// freckleBody is how much there is of a round mark in all, whole as far as its
// inner radius and gone at its outer.
func freckleBody(inner, outer float64) float64 {
	rim := outer - inner
	// what is left of one, and of one and two times the way out, across a rim
	const flat, once, twice = 1. / 2, 3. / 20, 1. / 15
	return 4 * math.Pi * (inner*inner*inner/3 +
		rim*(inner*inner*flat+2*inner*rim*once+rim*rim*twice))
}

// mean is how much freckle there is on the whole where the chance is so much.
func (all Freckles) mean(chance float64) float64 {
	come := chance - freckleComes/2
	if chance < freckleComes {
		part := chance / freckleComes
		come = freckleComes * part * part * part * (1 - part/2)
	}
	// the third power of the size, and the darkness, over all marks
	low, more := all.Least, all.Most-all.Least
	size := low*low*low + low*low*more + 3*low*more*more/5 + more*more*more/7
	dark := freckleFaint + (1-freckleFaint)/3
	cell := all.Spacing * all.Spacing * all.Spacing
	return min(1, come*dark*size*freckleBody(1-freckleRim, 1)/cell)
}
