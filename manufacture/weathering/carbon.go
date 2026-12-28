package weathering

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Carbon is woven carbon cloth under clear resin: a two and two twill, whose
// steps make the slanting stripe it is known by. It is dark, and the clear coat
// over it is the material's own gloss. Tows seen from further off than their own
// width are one even dark.
//
// A tow really shines along its own way and not across it. That is a matter of
// light and not of paint; until a renderer can do it, the tows that run along are
// painted a little lighter than those that run across.
type Carbon struct {
	Base maths.Light
	// Along is the way one set of tows runs, and Across the other's.
	Along, Across maths.Vec
	// Round is for a tube or a hull: the second way goes round Along, in place
	// of straight across.
	Round bool
	// Tow is how wide one is, in metres.
	Tow float64
}

// The look of the cloth, picked by eye.
const (
	carbonLight = 1.75 // a tow that runs along, of the base
	carbonDark  = .45  // one that runs across
	carbonFall  = .45  // how much darker a tow is at its edges than its crown
	carbonStep  = 4    // tows before the pattern comes again
	// The weave begins to go when a pixel is a fifth of a tow wide, and is gone
	// before it is one tow wide. Any later, and rings crawl over the hull.
	carbonClear = .20
	carbonGone  = .75
)

// At is the cloth at a place, seen from no distance.
func (cloth Carbon) At(point maths.Vec) maths.Light { return cloth.Within(point, 0) }

// Within is the cloth under a pixel footprint metres wide.
func (cloth Carbon) Within(point maths.Vec, footprint float64) maths.Light {
	seen := ease(carbonGone*cloth.Tow, carbonClear*cloth.Tow, footprint)
	if seen == 0 {
		return cloth.Base
	}
	along, across := cloth.places(point)
	one, other := math.Floor(along/cloth.Tow), math.Floor(across/cloth.Tow)
	step := math.Mod(one+other, carbonStep)
	if step < 0 {
		step += carbonStep
	}
	tone, beside := carbonLight, across/cloth.Tow-other
	if step >= carbonStep/2 {
		tone, beside = carbonDark, along/cloth.Tow-one
	}
	crown := 4 * beside * (1 - beside)
	tone *= 1 - carbonFall*(1-crown)
	return cloth.Base.Scale(1 + (tone-1)*seen)
}

// places is how far along and across the cloth a place is. Round a hull or a
// tube, which are both much longer than they are round, across is how far up the
// side and out together: it grows all the way from the keel to the deck.
func (cloth Carbon) places(point maths.Vec) (along, across float64) {
	along = point.Dot(cloth.Along)
	across = point.Dot(cloth.Across)
	if cloth.Round {
		third := point.Dot(cloth.Along.Cross(cloth.Across))
		across = math.Abs(across) + third
	}
	return along, across
}
