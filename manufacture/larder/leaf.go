package larder

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// A leaf of napa cabbage: a thick pale rib up the middle, a thin blade, and an
// edge that has grown longer than the leaf and so stands in frills. Salted it
// goes limp, and is folded over on itself and laid against the glass.
//
// Its Size is [across, long, the rib's thickness], Bend is the share of its
// length before the fold, and Rough how far the frills stand.

// blade is a place on a leaf laid flat: across it, along it from its foot, and
// off its plane.
func (one piece) blade(u, v float64) (across, along, off float64) {
	const least = .05 // the blade's thickness, of the rib's
	side, c := math.Sincos(fullTurn * u)
	wide := one.half.X * ended(v, .03, .20) *
		(.44 + .56*maths.Smooth(0, .55, v))
	thick := one.half.Z * squarer(side, .5) * ended(v, .03, .20) *
		(least + (1-least)*ribbed(c, v))
	edge := math.Abs(c * c * c)
	stands := one.frill(c, v) * edge * ended(v, .10, .20)
	// where it stands up it reaches less far across
	across = wide * c * (1 - .10*math.Abs(stands))
	along = 2 * one.half.Y * v
	bulge := .16 * one.half.X * (1 - c*c) * (1 - v) * ended(v, .03, .20)
	return across, along, thick + one.Rough*one.half.X*stands - bulge
}

// ribbed is how much of a place is rib, from nought to one. The rib is half
// the leaf at its foot and a vein at its tip.
func ribbed(c, v float64) float64 {
	wide := .52*(1-v)*(1-v) + .07
	return math.Exp(-c*c/(wide*wide)) * (1 - .72*v)
}

// frill is how far up or down the edge has been thrown at a place.
func (one piece) frill(c, v float64) float64 {
	hand := math.Copysign(1, c)
	slow := noise.Fractal(one.seed+7, v*3, hand, 0, 2)
	turn := fullTurn * (5.2*v + .5*slow + .25*hand + one.drawn[0])
	return (.35 + .65*v) * (.72*math.Sin(turn) + .34*math.Sin(2.6*turn+c*3))
}

// folded takes a place along a leaf, and off it, round its fold: down the
// glass, round, and back behind itself. Deep is in from the glass.
func (one piece) folded(along, off float64) (down, deep float64) {
	long := 2 * one.half.Y
	turn := 2.1 * one.half.Z // how tight a limp rib will go
	before := one.Bend * long
	middle := before / 2
	past := along - before
	switch {
	case one.Bend <= 0 || past <= 0:
		return along - middle, off
	case past < math.Pi*turn:
		sine, cosine := math.Sincos(past / turn)
		return before + (turn-off)*sine - middle, turn - (turn-off)*cosine
	}
	return before - (past - math.Pi*turn) - middle, 2*turn - off
}

// leafAlone is a leaf by itself, across x and along y, its fold behind it.
func leafAlone(one piece) Spot {
	return func(u, v float64) maths.Vec {
		across, along, off := one.blade(u, v)
		down, deep := one.folded(along, off)
		return maths.V(across, down, -deep)
	}
}

// leafPose is where a leaf lies on the glass: how far round, how high, how it
// is turned there, and how far in.
type leafPose struct{ round, up, spin, deep float64 }

// leafPoses lays leaves over the whole of the glass, in tiers. Most lie on
// their sides, as a bundle pushed down into a jar does.
func leafPoses(cell Cell, bit Bit, seed uint64) []leafPose {
	const golden, tiers, tier = 2.39996, 3, .0032
	drawn := chance{seed: seed + 11}
	poses := make([]leafPose, bit.Count)
	for i := range poses {
		share := (float64(i) + drawn.next()) / float64(bit.Count)
		low := cell.Floor + .40*bit.Size[0]
		high := max(low, cell.Level-.42*bit.Size[0])
		spin := math.Pi/2 + .55*drawn.either()
		if drawn.next() < .5 {
			spin = -spin
		}
		poses[i] = leafPose{round: golden * float64(i*5),
			up: low + (high-low)*share, spin: spin,
			deep: .5*bit.Size[2] + tier*(float64(i%tiers)+drawn.next())}
	}
	return poses
}

// leafOn is a leaf bent round the inside of the glass.
func (cell Cell) leafOn(one piece, pose leafPose) Spot {
	round := cell.Half[0]
	sine, cosine := math.Sincos(pose.spin)
	return func(u, v float64) maths.Vec {
		across, along, off := one.blade(u, v)
		down, deep := one.folded(along, off)
		aside := across*cosine - down*sine
		up := across*sine + down*cosine
		out := max(round-pose.deep-deep, .05*round)
		s, c := math.Sincos(pose.round + aside/round)
		return cell.Press(maths.V(out*s, pose.up+up, out*c))
	}
}
