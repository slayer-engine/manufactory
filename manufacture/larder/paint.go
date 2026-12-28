package larder

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// Paint colours a row of pieces by where a place is on its piece: round it,
// along it, and which piece it is.
type Paint struct {
	bit  Bit
	seed uint64
}

// spotOn is a place on a piece that is to be coloured.
type spotOn struct {
	u, v, piece float64
	sine, off   float64 // of the way round
}

// paints are what each kind does with its colours. A kind not here is its
// first colour, mottled with its second.
var paints = map[string]func(*Paint, spotOn) maths.Light{
	"half": (*Paint).halved, "wheel": (*Paint).citrus,
	"shred": (*Paint).peeled, "fillet": (*Paint).filleted,
	"belly": (*Paint).marbled, "roll": (*Paint).rolled,
	"chunk": (*Paint).cut, "fish": (*Paint).silver,
	"leaf": (*Paint).leaved, "tube": (*Paint).hollow,
	"wedge": (*Paint).wedged, "ball": (*Paint).striped,
	"ham": (*Paint).legged, "flitch": (*Paint).streaked,
	"salami": (*Paint).bloomed, "egg": (*Paint).shelled,
	"bulb": (*Paint).striped,
}

// At is the colour at a place on the row's chart.
func (paint *Paint) At(p maths.Vec) maths.Light {
	sine, off := math.Sincos(fullTurn * p.X)
	at := spotOn{p.X, p.Y, math.Round(p.Z), sine, off}
	colour := paint.mottled(at)
	if by, known := paints[paint.bit.kind()]; known {
		colour = by(paint, at)
	}
	if paint.bit.Stained > 0 {
		colour = mixed(colour, light(paint.bit.Stain), paint.stained(at))
	}
	const least, most = .84, 1.10 // no two pieces are of one tone
	tone := least + (most-least)*noise.Hash(paint.seed+3, int64(at.piece))
	return clamped(colour.Scale(tone))
}

// clamped keeps a colour to what a surface can give back.
func clamped(colour maths.Light) maths.Light {
	return maths.RGB(min(max(colour.R, 0), 1), min(max(colour.G, 0), 1),
		min(max(colour.B, 0), 1))
}

// mixed is a share of the way from one colour to another.
func mixed(from, to maths.Light, share float64) maths.Light {
	share = min(max(share, 0), 1)
	return from.Scale(1 - share).Add(to.Scale(share))
}

// first, second and third are the row's colours; one it does not give is the
// one before it.
func (paint *Paint) first() maths.Light { return light(paint.bit.Colour) }

// second is the row's second colour.
func (paint *Paint) second() maths.Light {
	if paint.bit.Second == nil {
		return paint.first()
	}
	return light(*paint.bit.Second)
}

// third is the row's third colour.
func (paint *Paint) third() maths.Light {
	if paint.bit.Third == nil {
		return paint.second()
	}
	return light(*paint.bit.Third)
}

// noisy is noise over a piece, from about minus one to one, with no seam
// where the way round it closes.
func (paint *Paint) noisy(at spotOn, fine float64, which uint64) float64 {
	const apart = 17.3 // pieces are this far apart in the noise
	return noise.Fractal(paint.seed+which, at.off*fine+at.piece*apart,
		at.sine*fine, at.v*fine*2.4, 4)
}

// mottled is the first colour with the second in patches.
func (paint *Paint) mottled(at spotOn) maths.Light {
	return mixed(paint.first(), paint.second(),
		maths.Smooth(-.25, .45, paint.noisy(at, 1.6, 0)))
}

// stained is how much of the stain is on a place. On a leaf it keeps off the
// rib, and gathers in the fold and on the blade.
func (paint *Paint) stained(at spotOn) float64 {
	bias := 2*paint.bit.Stained - 1
	if paint.bit.kind() == "leaf" {
		fold := (at.v - paint.bit.Bend) / .10
		bias += .35 - .85*ribbed(at.off, at.v) + .55*math.Exp(-fold*fold)
	}
	const edge = .22 // how sharp a smear's edge is
	// it has coloured all of it a little
	thin := .16 * paint.bit.Stained
	return thin + (1-thin)*maths.Smooth(-edge, edge,
		paint.noisy(at, 2.1, 5)+.6*bias)
}

// striped is a ball's skin: gooseberry veins from end to end where it has a
// third colour, and otherwise patches.
func (paint *Paint) striped(at spotOn) maths.Light {
	colour := paint.mottled(at)
	if paint.bit.Third == nil {
		return colour
	}
	const veins, thin = 11, .16
	along := at.u*veins + .25*paint.noisy(at, 1.1, 2)
	near := math.Abs(along - math.Round(along))
	return mixed(paint.third(), colour, maths.Smooth(0, thin, near))
}

// halved is half an apricot: blushed skin, paler flesh where it is cut, and
// the stone's hollow in the third colour.
func (paint *Paint) halved(at spotOn) maths.Light {
	const rim, hollow, soft = .55, .79, .05
	if at.v < rim {
		return mixed(paint.first(), paint.second(),
			.6*maths.Smooth(-.1, .7, at.off+paint.noisy(at, 1.4, 1)))
	}
	flesh := mixed(paint.first(), maths.RGB(1, .86, .55), .16)
	return mixed(flesh, paint.third(), .75*maths.Smooth(hollow-soft,
		hollow+soft, at.v+.03*paint.noisy(at, 3, 1)))
}

// citrus is a slice of orange: rind, pith, and cells of flesh between walls.
func (paint *Paint) citrus(at spotOn) maths.Light {
	const corner, zest, soft = .12, .93, .02
	out, _, face := drum(at.v, corner)
	if !face {
		return paint.first()
	}
	flesh := mixed(paint.third(), paint.first(),
		.35+.4*paint.noisy(at, 5, 1))
	inside := mixed(paint.second(), flesh, pulp(at.u, out))
	return mixed(inside, paint.first(), maths.Smooth(zest-soft, zest, out))
}

// peeled is a strip of peel: zest on one side and pith on the other.
func (paint *Paint) peeled(at spotOn) maths.Light {
	return mixed(paint.second(), paint.first(),
		maths.Smooth(-.35, .10, at.sine))
}

// wedged is a slice of quince or lemon: skin on its back, flesh on its sides.
func (paint *Paint) wedged(at spotOn) maths.Light {
	const skin, soft = .5, .015
	edge := min(math.Abs(at.u-skin), at.u, 1-at.u)
	flesh := mixed(paint.second(), paint.third(),
		maths.Smooth(0, .6, paint.noisy(at, 2.2, 1)))
	if at.u > skin {
		return flesh
	}
	return mixed(flesh, paint.first(), maths.Smooth(0, soft, edge))
}

// flaked is the flesh side of a fillet: its first colour, with fat in the
// third where its flakes part.
func (paint *Paint) flaked(at spotOn, cut slab, fat float64) maths.Light {
	x := squarer(at.off, .75)
	line := cut.parted(x, at.v)
	flesh := mixed(paint.first(), paint.first().Scale(.8),
		maths.Smooth(-.2, .5, paint.noisy(at, 1.8, 1)))
	return mixed(flesh, paint.third(), maths.Smooth(1-fat, 1, line))
}

// skinned is a fish's skin: its second colour, with a sheen in bands and small
// dark scales' edges.
func (paint *Paint) skinned(at spotOn) maths.Light {
	const down, over = 46.0, 15.0
	row := math.Floor(at.v * down)
	along := at.u*over + .5*math.Mod(row, 2)
	near := math.Hypot(along-math.Round(along), at.v*down-row-.5)
	shade := .80 + .35*maths.Smooth(.62, .30, near) +
		.25*paint.noisy(at, 1.2, 4)
	return paint.second().Scale(max(shade, .3))
}

// filleted is a side of fish, skin toward plus z and flesh behind.
func (paint *Paint) filleted(at spotOn) maths.Light {
	const soft, fat = .12, .30
	return mixed(paint.flaked(at, filletCut, fat), paint.skinned(at),
		maths.Smooth(-soft, soft, at.sine))
}

// marbled is ventresca: flesh on both sides, in leaves with fat between, and
// its silver skin only at the thin edge.
func (paint *Paint) marbled(at spotOn) maths.Light {
	const fat, thin = .34, .90
	flesh := paint.flaked(at, bellyCut, fat)
	return mixed(flesh, paint.skinned(at),
		.8*maths.Smooth(thin, 1, at.off)*maths.Smooth(-.1, .1, at.sine))
}

// rolled is a rollmops: silver skin outside, pale flesh in.
func (paint *Paint) rolled(at spotOn) maths.Light {
	const soft = .10
	return mixed(paint.flaked(at, filletCut, .2), paint.skinned(at),
		maths.Smooth(-soft, soft, at.sine))
}

// cut is a length of smoked eel: dark skin that goes to gold at the belly, and
// two pale cut faces with the backbone in the middle.
func (paint *Paint) cut(at spotOn) maths.Light {
	const corner, bone, soft = .07, .13, .03
	out, _, face := drum(at.v, corner)
	if !face {
		belly := maths.Smooth(.35, .95, -at.sine+.3*paint.noisy(at, 1.3, 2))
		return mixed(paint.second(), paint.third(), belly)
	}
	flesh := mixed(paint.first(), paint.first().Scale(.72),
		maths.Smooth(0, .5, paint.noisy(at, 3.4, 1)))
	flesh = mixed(paint.second().Scale(.6), flesh,
		maths.Smooth(bone-soft, bone, out))
	return mixed(flesh, paint.second(), maths.Smooth(.90, .93, out))
}

// silver is a sardine: a blue back, silver sides with a row of dark spots, and
// a white belly.
func (paint *Paint) silver(at spotOn) maths.Light {
	side := mixed(paint.first(), paint.third(),
		maths.Smooth(-.25, -.8, at.off))
	colour := mixed(side, paint.second(), maths.Smooth(.30, .62,
		at.off+.10*paint.noisy(at, 2, 1)))
	const spots, from, to = 11, .10, .62
	along := at.v * spots / (to - from)
	near := math.Hypot(along-math.Round(along), (at.off-.30)*2.2)
	if at.v > from && at.v < to {
		colour = mixed(colour, paint.second().Scale(.5),
			.7*maths.Smooth(.34, .20, near))
	}
	return colour.Scale(.92 + .22*paint.noisy(at, 6, 3))
}

// leaved is a napa leaf: a cream rib, a yellow blade with veins, and a green
// edge.
func (paint *Paint) leaved(at spotOn) maths.Light {
	out := math.Abs(at.off)
	blade := mixed(paint.second(), paint.third(),
		maths.Smooth(.45, 1.0, out*(.55+.55*at.v)+
			.18*paint.noisy(at, 2, 1)))
	along := at.v*13 + out*2.2
	vein := math.Abs(along - math.Round(along))
	blade = mixed(paint.first(), blade, .55+.45*maths.Smooth(.03, .12, vein))
	return mixed(blade, paint.first(),
		maths.Smooth(.10, .42, ribbed(at.off, at.v)))
}

// hollow is a cut of scallion: green outside, pale in the hole and at the cut.
func (paint *Paint) hollow(at spotOn) maths.Light {
	_, out := math.Sincos(fullTurn * at.v)
	return mixed(paint.second(), paint.first(), maths.Smooth(-.2, .5, out))
}
