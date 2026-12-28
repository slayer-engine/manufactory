package citrus

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// Every paint here is looked up at a corner's flat place, which skin keeps:
// on a leaf x is out from the rib, y along it from the stalk's joint, and z
// says which leaf and which face; on a fruit x's whole metres say which fruit;
// on wood y is along it and x and z are where it is about the middle.

// leafTone is what one leaf's paint needs to know of it.
type leafTone struct {
	long, tone float64
	age        int
}

// leafPaint paints one face of all the leaves.
type leafPaint struct {
	colours Colours
	leaves  []leafTone
	under   bool
	seed    uint64
}

// How a leaf is marked, in metres and shares; picked.
const (
	ribWide     = .00085
	veinPairs   = 9.
	veinWide    = .00045
	veinSlant   = .62 // how far a vein climbs for each metre out
	veinShows   = .16
	veinUnder   = .28
	toneShows   = .20
	mottleShows = .16
	mottleFine  = 170 // to a metre
	stalkPale   = .55 // the winged stalk is about as pale as the rib
)

// At is the leaf's colour at a flat place, seen from no distance.
func (paint leafPaint) At(point maths.Vec) maths.Light {
	return paint.Within(point, 0)
}

// Within is the colour under a pixel footprint metres wide.
func (paint leafPaint) Within(point maths.Vec, footprint float64) maths.Light {
	number := int(math.Round(point.Z / numbersApart))
	if number < 0 || number >= len(paint.leaves) {
		return light(paint.colours.Above)
	}
	one := paint.leaves[number]
	mottle := noise.Fractal(paint.seed+uint64(number), point.X*mottleFine,
		point.Y*mottleFine, 0, 3) * near(1./mottleFine, footprint)
	colour := paint.ground(one).
		Scale(1 + toneShows*one.tone + mottleShows*mottle)
	rib := light(paint.colours.Rib)
	if paint.under {
		rib = rib.Scale(1.25)
	}
	return mix(colour, rib, paint.veins(point, one.long, footprint))
}

// ground is a leaf's colour between its veins.
func (paint leafPaint) ground(one leafTone) maths.Light {
	above, below := light(paint.colours.Above), light(paint.colours.Below)
	switch one.age {
	case leafFlush:
		above = light(paint.colours.Flush)
		below = mix(below, above, .5)
	case leafYoung:
		above = light(paint.colours.Young)
		below = mix(below, above, .45)
	case leafFallen:
		above = light(paint.colours.Old)
		below = above.Scale(.9)
	}
	if paint.under {
		return below
	}
	return above
}

// veins is how much of a place is rib or vein.
func (paint leafPaint) veins(point maths.Vec, long, footprint float64) float64 {
	if point.Y < 0 {
		return stalkPale
	}
	out := math.Abs(point.X)
	thin := 1 - .7*point.Y/long
	rib := ease(ribWide*thin, ribWide*thin*.45, out)
	apart := long / veinPairs
	up := (point.Y - out*veinSlant) / apart
	far := math.Abs(up-math.Round(up)) * apart
	shows := veinShows
	if paint.under {
		shows = veinUnder
	}
	vein := shows * ease(veinWide, veinWide*.3, far) *
		near(veinWide*2, footprint)
	return max(rib*.85, vein)
}

// fruitTone is what one fruit's paint needs to know of it.
type fruitTone struct {
	long, ripe float64
	seed       uint64
}

// rindPaint paints all the fruit.
type rindPaint struct {
	colours Colours
	fruits  []fruitTone
}

// How a fruit colours and is marked; picked.
const (
	ripensLast = .30   // how much greener it still is at its stalk
	ripensBlur = .30   // and in patches
	patchWide  = 38    // patches to a metre
	poreApart  = .0021 // metres
	poreShows  = .17
	scarFrom   = .47
	scarShows  = .30
)

// At is the rind's colour at a flat place, seen from no distance.
func (paint rindPaint) At(point maths.Vec) maths.Light {
	return paint.Within(point, 0)
}

// Within is the colour under a pixel footprint metres wide.
func (paint rindPaint) Within(point maths.Vec, footprint float64) maths.Light {
	number := int(math.Round(point.X))
	if number < 0 || number >= len(paint.fruits) {
		return light(paint.colours.Rind)
	}
	one := paint.fruits[number]
	at := maths.V(point.X-float64(number), point.Y, point.Z)
	patch := noise.Fractal(one.seed, at.X*patchWide, at.Y*patchWide,
		at.Z*patchWide, 3)
	// what is turning is not turning all over at once; the rest is one colour
	varies := 4 * one.ripe * (1 - one.ripe)
	ripe := one.ripe + varies*(ripensBlur*patch+
		ripensLast*(at.Y/one.long-.5))
	colour := paint.stage(ripe).Scale(1 + .10*patch)
	pores := noise.Cellular(one.seed+3, at.X/poreApart, at.Y/poreApart,
		at.Z/poreApart)
	colour = colour.Scale(1 - poreShows*ease(.42, .12, pores.First)*
		near(poreApart, footprint))
	scar := noise.Fractal(one.seed+5, at.X*70, at.Y*45, at.Z*70, 4)
	return mix(colour, light(paint.colours.Bark),
		scarShows*ease(scarFrom, scarFrom+.12, scar))
}

// stage is the rind's colour at a ripeness, through its turning.
func (paint rindPaint) stage(ripe float64) maths.Light {
	turning := light(paint.colours.Breaking)
	if ripe < .5 {
		return mix(light(paint.colours.Unripe), turning, ease(0, .5, ripe))
	}
	return mix(turning, light(paint.colours.Rind), ease(.5, 1, ripe))
}

// barkPaint paints the wood: green where it is fine and young, grey-brown and
// faintly streaked where it is old, and darker under the graft.
type barkPaint struct {
	colours Colours
	seed    uint64
	// graft is how far up the trunk's flat place the graft is.
	graft float64
}

// How wood ages; picked. The radii are metres.
const (
	greenUnder  = .0019
	brownOver   = .0036
	streakRound = 420 // streaks to a metre round it
	streakAlong = 34  // and along it
	streakShows = .30
	lichenShows = .35
	lichenGrey  = .27
	shootsApart = 4 // metres of flat place between one shoot and the next
)

// At is the wood's colour at a flat place, seen from no distance.
func (paint barkPaint) At(point maths.Vec) maths.Light {
	return paint.Within(point, 0)
}

// Within is the colour under a pixel footprint metres wide.
func (paint barkPaint) Within(point maths.Vec, footprint float64) maths.Light {
	old := ease(greenUnder, brownOver, math.Hypot(point.X, point.Z))
	streak := noise.Fractal(paint.seed, point.X*streakRound,
		point.Y*streakAlong, point.Z*streakRound, 3) *
		near(1./streakRound, footprint)
	lichen := ease(.16, .42, noise.Fractal(paint.seed+1, point.X*60,
		point.Y*42, point.Z*60, 4))
	bark := light(paint.colours.Bark).Scale(1 + streakShows*streak)
	bark = mix(bark, maths.Grey(lichenGrey), lichenShows*lichen)
	if point.Y < shootsApart/2. {
		bark = bark.Scale(.72 + .28*ease(paint.graft-graftHigh,
			paint.graft+graftHigh, point.Y))
	}
	return mix(light(paint.colours.Twig).Scale(1+.15*streak), bark, old)
}

// petalPaint paints one side of every petal: white within, and flushed with
// purple behind, most along the middle and at the tip.
type petalPaint struct {
	colours Colours
	long    float64
	behind  bool
}

// At is the petal's colour at a flat place.
func (paint petalPaint) At(point maths.Vec) maths.Light {
	white := light(paint.colours.Petal)
	if !paint.behind {
		return white
	}
	middle := ease(.0036, .0004, math.Abs(point.X))
	tip := ease(.25, .95, point.Y/paint.long)
	return mix(white, light(paint.colours.PetalBack),
		min(1, .30+.45*middle+.35*tip))
}

// budPaint paints a bud, whose flat place's y is how far up it a place is:
// purple, paling to its foot.
type budPaint struct{ colours Colours }

// At is the bud's colour at a flat place.
func (paint budPaint) At(point maths.Vec) maths.Light {
	return mix(light(paint.colours.Petal), light(paint.colours.PetalBack),
		.25+.65*ease(.1, .8, point.Y))
}

// near is how much of a mark of a size still shows under a footprint.
func near(size, footprint float64) float64 {
	return ease(1.5*size, .4*size, footprint)
}

// ease goes smoothly from nought at from to one at to, which may be the less.
func ease(from, to, at float64) float64 {
	t := min(max((at-from)/(to-from), 0), 1)
	return t * t * (3 - 2*t)
}

// mix is a share of the way from one colour to another.
func mix(from, to maths.Light, share float64) maths.Light {
	return from.Scale(1 - share).Add(to.Scale(share))
}
