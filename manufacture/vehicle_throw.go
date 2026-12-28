package manufacture

import (
	"errors"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// A throw is a thick soft cloth laid over something, as a blanket over the arm
// of a chair. It is flat where it is held up, and the further it hangs the
// deeper it folds. Its length lies along z, and what it goes over is a line in
// x and y.

// vehicleThrow is one throw.
type vehicleThrow struct {
	// Over is the line it goes over, [across, up], from one hem to the other.
	Over [][2]float64 `yaml:"over"`
	// Wide is how long it is along z, and Thick how thick, both in metres.
	Wide  float64 `yaml:"wide"`
	Thick float64 `yaml:"thick"`
	// Folds is how deep its folds are at a hem.
	Folds float64 `yaml:"folds"`
	// Band draws only a stripe of it, from and to along z from its middle, a
	// little proud of the cloth, so that a stripe goes wherever the cloth does.
	Band *[2]float64 `yaml:"band"`
}

// How a throw hangs, in metres; picked by eye from wool blankets.
const (
	throwStep   = .006
	throwFlat   = .045 // either side of its top, that has no folds
	throwHang   = .20  // below which its folds are as deep as they get
	throwFold   = .082 // from one fold to the next
	throwWander = .55  // how far a fold wanders sideways, of that
	throwHem    = .012 // how uneven a hem is
	throwProud  = .0006
)

// checkThrow refuses a throw that cannot hang, and says where it is.
func (spec vehiclePartSpec) checkThrow() (maths.Box, error) {
	if err := spec.Throw.check(); err != nil {
		return maths.Box{}, err
	}
	throw := *spec.Throw
	room := throw.Thick + throw.Folds + throwHem
	box := maths.Box{}
	for i, at := range curvedLine(throw.Over, false) {
		one := maths.NewBox(maths.V(at[0]-room, at[1]-room, -throw.Wide/2),
			maths.V(at[0]+room, at[1]+room, throw.Wide/2))
		if i > 0 {
			one = enclosing(box, one)
		}
		box = one
	}
	return box, nil
}

// check refuses a throw that cannot hang.
func (throw *vehicleThrow) check() error {
	switch {
	case throw == nil:
		return errors.New("a throw wants throw: over, wide and thick")
	case len(throw.Over) < 3 || len(throw.Over) > 40:
		return errors.New("a throw goes over 3 to 40 points")
	case !(throw.Wide >= .05 && throw.Wide <= 3) ||
		!(throw.Thick >= .001 && throw.Thick <= .05):
		return errors.New("a throw is from 0.05 to 3 wide and from 0.001 to 0.05 thick")
	case !(throw.Folds >= 0 && throw.Folds <= .08):
		return errors.New("folds are at most 0.08 deep")
	case throw.Band != nil && !(throw.Band[0] >= -throw.Wide/2 &&
		throw.Band[1] <= throw.Wide/2 && throw.Band[1]-throw.Band[0] > .004):
		return errors.New("a band is from and to, within the cloth's width")
	}
	for _, at := range throw.Over {
		if !vehicleValues(at[:], 100) {
			return errors.New("a throw's points are in metres")
		}
	}
	return nil
}

// hung is a throw with its line cut into even steps.
type hung struct {
	vehicleThrow
	line [][2]float64
	top  int // the highest place on the line
	seed uint64
}

// hang makes the line even and finds its top.
func (throw vehicleThrow) hang(seed uint64) hung {
	made := hung{vehicleThrow: throw, seed: seed,
		line: evenSteps(curvedLine(throw.Over, false), throwStep)}
	for i, at := range made.line {
		if at[1] > made.line[made.top][1] {
			made.top = i
		}
	}
	return made
}

// fall is how much of its folds the cloth has at a place on the line.
func (cloth hung) fall(i int) float64 {
	far := math.Abs(float64(i-cloth.top)) * throwStep
	return eases(min(1, max(0, far-throwFlat)/throwHang))
}

// place is the middle of the cloth at a place on the line and along z, and the
// way out of it before it folds.
func (cloth hung) place(i int, z float64) (at, out maths.Vec) {
	way := lineWay(cloth.line, i)
	out = maths.V(-way[1], way[0], 0)
	if !cloth.outward() {
		out = out.Scale(-1)
	}
	side := 1.0
	if i < cloth.top {
		side = -1
	}
	fall := cloth.fall(i)
	wander := throwWander * noise.Fractal(cloth.seed+1, side*3, float64(i)*throwStep/.10, z/.25, 2)
	turn := 2 * math.Pi * (z/throwFold + wander + .3*side)
	fold := cloth.Folds * fall * (.5 + .36*math.Sin(turn) + .14*math.Sin(2.3*turn+1))
	// a hem hangs lower in one place than another
	drop := throwHem * fall * fall * noise.Fractal(cloth.seed+2, z/.12, side*5, 0, 2)
	p := cloth.line[i]
	return maths.V(p[0], p[1]+drop, z).Add(out.Scale(fold)), out
}

// outward is whether the left of the line, going from its first hem to its
// last, is the outside.
func (cloth hung) outward() bool {
	return cloth.line[len(cloth.line)-1][0] > cloth.line[0][0]
}

// ring is the cloth's outline at one place along z: its outside from hem to
// hem, and its inside back again.
func (cloth hung) ring(z, low, high float64) []maths.Vec {
	count := len(cloth.line)
	ring := make([]maths.Vec, 0, 2*count+2)
	inside := make([]maths.Vec, count)
	for i := range count {
		at, out := cloth.place(i, z)
		ring = append(ring, at.Add(out.Scale(high)))
		inside[count-1-i] = at.Add(out.Scale(low))
	}
	hem := func(outer, inner, next maths.Vec) maths.Vec {
		middle := outer.Add(inner).Scale(.5)
		return middle.Add(outer.Sub(next).Unit().Scale(.4 * (high - low)))
	}
	last := hem(ring[count-1], inside[0], ring[count-2])
	first := hem(ring[0], inside[count-1], ring[1])
	ring = append(append(ring, last), inside...)
	return append(ring, first)
}

// rows are the places along z that the cloth is drawn at, and how thick it is
// at each: thinner at its two edges, which rounds them.
func (cloth hung) rows() (at, share []float64) {
	from, to, thin := -cloth.Wide/2, cloth.Wide/2, []float64{.35, .8}
	if cloth.Band != nil {
		from, to, thin = cloth.Band[0], cloth.Band[1], []float64{1, 1}
	}
	count := max(4, int((to-from)/throwStep))
	for j := range count + 1 {
		at = append(at, from+(to-from)*float64(j)/float64(count))
		share = append(share, 1)
	}
	for k, by := range thin {
		share[k], share[count-k] = by, by
	}
	return at, share
}

// draped is the whole cloth, or its band.
func (cloth hung) draped() shell {
	at, share := cloth.rows()
	rings := make([][]maths.Vec, len(at))
	for j, z := range at {
		half := cloth.Thick / 2 * share[j]
		if cloth.Band != nil {
			rings[j] = cloth.ring(z, half, half+throwProud)
			continue
		}
		rings[j] = cloth.ring(z, -half, half)
	}
	size := len(rings[0])
	normal := func(j, k int) maths.Vec {
		round := rings[j][(k+1)%size].Sub(rings[j][(k+size-1)%size])
		along := rings[min(j+1, len(rings)-1)][k].Sub(rings[max(j-1, 0)][k])
		return round.Cross(along).Unit()
	}
	var made shell
	for j := 1; j < len(rings); j++ {
		for k := range size {
			next := (k + 1) % size
			made.quad([4]maths.Vec{rings[j-1][k], rings[j-1][next], rings[j][next], rings[j][k]},
				[4]maths.Vec{normal(j-1, k), normal(j-1, next), normal(j, next), normal(j, k)})
		}
	}
	made.closeEdge(rings[0], false)
	made.closeEdge(rings[len(rings)-1], true)
	return made
}

// closeEdge fills an end ring of a cloth, whose second half is its first gone
// back along the inside.
func (made *shell) closeEdge(ring []maths.Vec, far bool) {
	count := len(ring)/2 - 1
	face := func(a, b, c, d maths.Vec) {
		if far {
			a, b, c, d = d, c, b, a
		}
		made.flat(a, b, c, d)
	}
	inner := func(i int) maths.Vec { return ring[2*count-i] }
	for i := 1; i < count; i++ {
		face(ring[i-1], inner(i-1), inner(i), ring[i])
	}
	face(ring[count-1], inner(count-1), ring[count], ring[count-1])
	face(ring[0], ring[2*count+1], inner(0), ring[0])
}

// throw draws the cloth.
func (spec vehiclePartSpec) throw(b *showcaseBuild, finish slot) {
	b.add(spec.Throw.hang(spec.Seed).draped().form(), maths.Local(), finish)
}
