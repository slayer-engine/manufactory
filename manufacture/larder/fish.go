package larder

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// The fish. Each lies along y with its skin toward plus z, and bends through
// Bend radians along its length.

// slab is a fillet's cut: how wide it is along its length, how thick, and how
// its flesh parts into flakes.
type slab struct {
	wide, thick func(v float64) float64
	flakes      float64 // how many along it
	slant       float64 // how far a flake runs back to the edge
	stepped     bool    // laid like shingles, not parted by grooves
}

// ended is one along a piece and falls to nought at each end, sooner for a
// blunter one.
func ended(v, first, last float64) float64 {
	return math.Sqrt(min(1, v/first)) * math.Sqrt(min(1, (1-v)/last))
}

// side is the common cut of a fillet: skin that is one curve, and flesh with
// a seam down the middle and its flakes standing.
func (cut slab) side(one piece) Spot {
	const square, seam, narrow = .75, .30, .13
	return func(u, v float64) maths.Vec {
		deep, off := math.Sincos(fullTurn * u)
		x := squarer(off, square)
		thick := cut.thick(v) * (1 + .5*one.Rough*
			uneven(one.seed, maths.V(x, v*4, 0), 1.6))
		z := squarer(deep, square) * thick
		if deep < 0 {
			z *= 1 - seam*math.Exp(-x*x/(narrow*narrow)) -
				one.Rough*cut.parted(x, v)
		}
		p := one.sized(maths.V(x*cut.wide(v), 2*v-1, z))
		return curled(p, one.Bend, one.half.Y)
	}
}

// parted is how far the flesh is parted at a place, from nought to one.
func (cut slab) parted(x, v float64) float64 {
	const sharp = 5
	along := v*cut.flakes + cut.slant*math.Abs(x)
	along -= math.Floor(along)
	if cut.stepped {
		return along
	}
	return math.Pow(math.Abs(2*along-1), sharp)
}

// filletCut is a side of trout, salmon or herring: blunt at the shoulder and
// narrow at the tail.
var filletCut = slab{
	wide: func(v float64) float64 {
		return ended(v, .05, .10) * (1 - .52*maths.Smooth(.35, 1, v))
	},
	thick: func(v float64) float64 {
		return ended(v, .05, .10) * (1 - .55*maths.Smooth(.4, 1, v))
	},
	flakes: 13, slant: 1.5,
}

// fillet is a side of a fish.
func fillet(one piece) Spot { return filletCut.side(one) }

// bellyCut is ventresca, the belly of a tuna: thick on one edge and thin on
// the other, in leaves that lie over each other with fat between.
var bellyCut = slab{
	wide: func(v float64) float64 {
		return ended(v, .04, .06) * (1 - .38*v)
	},
	thick:  func(v float64) float64 { return ended(v, .04, .06) },
	flakes: 11, slant: .55, stepped: true,
}

// belly is a piece of ventresca.
func belly(one piece) Spot {
	flat := bellyCut.side(one)
	return func(u, v float64) maths.Vec {
		p := flat(u, v)
		// it thins toward the edge that was the belly
		p.Z *= 1 - .45*p.X/one.half.X
		return p
	}
}

// roll is a fillet rolled up, its skin outside: rollmops. It stands along y.
// Bend is how many times it goes round.
func roll(one piece) Spot {
	const apart, square, taper = 1.05, .45, .05
	thick := 2 * one.half.Z
	outer := one.half.X - one.half.Z
	inner := max(outer-one.Bend*thick*apart, .15*outer)
	return func(u, v float64) maths.Vec {
		deep, off := math.Sincos(fullTurn * u)
		end := ended(v, taper, taper)
		sine, cosine := math.Sincos(fullTurn * one.Bend * v)
		middle := inner + (outer-inner)*v
		out := middle + one.half.Z*squarer(deep, square)*end
		waved := 1 + one.Rough*uneven(one.seed, maths.V(v*9, off, 0), 1)
		return maths.V(out*cosine, one.half.Y*squarer(off, square)*end*waved,
			out*sine)
	}
}

// chunk is a length of eel cut through: a drum with its two cut faces up and
// down, a little flat from side to side.
func chunk(one piece) Spot {
	const corner = .07
	return func(u, v float64) maths.Vec {
		out, up, face := drum(v, corner)
		sine, cosine := math.Sincos(fullTurn * u)
		out *= 1 + one.Rough*uneven(one.seed, maths.V(cosine, up, sine), 1.5)
		if face {
			// the flesh swells and the backbone stands a hair proud
			up *= 1 + .12*(1-out*out)*one.half.X/one.half.Y
		}
		p := one.sized(maths.V(out*cosine, up, out*sine))
		return curled(p, one.Bend, one.half.Y)
	}
}

// fish is a sardine with its head off, its belly toward minus x and its tail
// up.
func fish(one piece) Spot {
	const tail = .88
	return func(u, v float64) maths.Vec {
		up, off := math.Sincos(fullTurn * u)
		body := math.Sqrt(min(1, v/.035)) *
			(1 - .84*maths.Smooth(.30, tail, v))
		high := body + 1.05*maths.Smooth(tail, .985, v)
		shut := math.Sqrt(min(1, (1-v)/.012))
		thick := body * (1 - .5*maths.Smooth(tail, 1, v))
		// its belly is keeled and its back is round
		keel := 1.0
		if off < 0 {
			keel = 1 + .35*off*off
		}
		p := one.sized(maths.V(off*high*shut, 2*v-1,
			squarer(up, 1/keel*.95)*thick*shut))
		return curled(p, one.Bend, one.half.Y)
	}
}
