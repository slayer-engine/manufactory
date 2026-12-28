package weathering

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// Burr is the wood of a burr, the swelling at a walnut's foot: the grain runs
// every way at once, and is crowded with small dark eyes that it flows round.
type Burr struct {
	// Base is the pale wood and Dark the figure in it.
	Base, Dark maths.Light
	Seed       uint64
}

// The figure of burr walnut veneer, in metres; picked by eye.
const (
	burrSwirl = .070 // from one turn of the grain to the next
	burrLine  = 4.5  // dark lines to a turn
	burrFaint = .15  // how much of a line is left where the figure is faint
	burrEye   = .017 // the squares an eye may be in
	burrEyes  = .42  // of the squares have one
	burrPore  = .0011
)

// At is the wood at a place, seen from no distance.
func (wood Burr) At(point maths.Vec) maths.Light { return wood.Within(point, 0) }

// Within is the wood under a pixel footprint metres wide.
func (wood Burr) Within(point maths.Vec, footprint float64) maths.Light {
	x, y, z := point.X/burrSwirl, point.Y/burrSwirl, point.Z/burrSwirl
	// the place is pushed about by one noise before another is read there
	push := .9
	dx := push * noise.Fractal(wood.Seed+1, x, y, z, 2)
	dy := push * noise.Fractal(wood.Seed+2, x, y, z, 2)
	dz := push * noise.Fractal(wood.Seed+3, x, y, z, 2)
	eye, ring := wood.eyes(point)
	flow := noise.Fractal(wood.Seed+4, x+dx, y+dy, z+dz, 3) + .22*ring
	line := .5 + .5*math.Sin(2*math.Pi*burrLine*flow)
	// the figure is strong in one place and all but gone in the next
	strong := ease(-.30, .40, noise.Fractal(wood.Seed+7, .8*x, .8*y, .8*z, 2))
	line = .5 + (line-.5)*(burrFaint+(1-burrFaint)*strong)*ease(.008, .002, footprint)
	cloud := .5 + .5*noise.Fractal(wood.Seed+5, 1.4*x+dx, 1.4*y+dy, 1.4*z+dz, 3)
	pore := ease(.15, .45, noise.Fractal(wood.Seed+6, point.X/burrPore,
		point.Y/burrPore, point.Z/burrPore, 2)) * ease(1.5*burrPore, .4*burrPore, footprint)
	dark := min(1, max(0, .30*line+.95*(cloud-.38)+.25*pore)+eye)
	return wood.Base.Scale(1 - dark).Add(wood.Dark.Scale(dark))
}

// eyes is how much of an eye a place is in, and how close to one it is, which
// bends the grain.
func (wood Burr) eyes(point maths.Vec) (eye, ring float64) {
	cell := [3]float64{math.Floor(point.X / burrEye), math.Floor(point.Y / burrEye),
		math.Floor(point.Z / burrEye)}
	for n := range 27 {
		i, j, k := cell[0]+float64(n%3-1), cell[1]+float64(n/3%3-1), cell[2]+float64(n/9-1)
		draw := func(of uint64) float64 {
			return noise.Hash3(wood.Seed+100+of, int64(i), int64(j), int64(k))
		}
		if draw(0) > burrEyes {
			continue
		}
		at := maths.V((i+draw(1))*burrEye, (j+draw(2))*burrEye, (k+draw(3))*burrEye)
		size := .0012 + .0022*draw(4)
		far := point.Sub(at).Len()
		eye = max(eye, .85*ease(size, .4*size, far))
		ring = max(ring, math.Exp(-far*far/(9*size*size)))
	}
	return eye, ring
}
