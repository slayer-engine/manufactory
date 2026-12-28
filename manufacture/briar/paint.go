package briar

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// Grain is polished briar, painted by arithmetic on the place in the pipe.
type Grain struct {
	Seed   uint64
	Origin maths.Vec // the button's middle in the bowl's frame
	Tall   float64   // the bowl's height, m
}

// The colours of the wood; picked by eye from the photograph.
var (
	briarRed   = maths.RGB(.150, .045, .017)
	briarAmber = maths.RGB(.240, .090, .028)
	briarFlame = maths.RGB(.026, .009, .006)
	briarEye   = maths.RGB(.020, .007, .004)
)

// The grain's sizes, as waves to a metre or metres; picked.
const (
	flameAcross = 330 // fine around the bowl
	flameUp     = 34  // and long up it
	flameWide   = .30 // of the noise, how broad a flame is
	mottle      = 75
	eyeCell     = .0021
	eyeDot      = .00050
)

// At is the wood's colour at a place, seen from no distance.
func (grain Grain) At(point maths.Vec) maths.Light {
	return grain.Within(point, 0)
}

// Within is the colour under a pixel footprint metres wide. Marks finer than
// the pixel fade to their mean.
func (grain Grain) Within(point maths.Vec, footprint float64) maths.Light {
	at := point.Add(grain.Origin)
	broad := noise.Fractal(grain.Seed, at.X*mottle, at.Y*mottle*.6,
		at.Z*mottle, 4)
	colour := mix(briarRed, briarAmber, ease(.05, .45, broad))
	colour = mix(colour, briarFlame, ease(-.05, -.40, broad)*.8)
	colour = mix(colour, briarFlame, grain.flame(at)*near(.0024, footprint))
	colour = mix(colour, briarEye, grain.birdseye(at)*near(eyeCell, footprint))
	foot := .42 + .58*ease(0, .45*grain.Tall, at.Y)
	shank := 1 - .30*ease(.012, .040, at.Z)
	return colour.Scale(foot * shank)
}

// flame is how much of a dark flame of grain is at a place: thin streaks
// that climb the bowl and waver.
func (grain Grain) flame(at maths.Vec) float64 {
	sway := .0009 * noise.Fractal(grain.Seed+1, at.X*140, at.Y*140,
		at.Z*140, 2)
	streak := noise.Fractal(grain.Seed+2, (at.X+sway)*flameAcross,
		at.Y*flameUp, (at.Z+sway)*flameAcross, 3)
	thin := 1 - ease(0, flameWide, math.Abs(streak))
	reach := noise.Fractal(grain.Seed+3, at.X*110, at.Y*45, at.Z*110, 2)
	return thin * ease(-.25, .20, reach) * .92
}

// birdseye is the small rounds where the grain is cut across, in patches.
func (grain Grain) birdseye(at maths.Vec) float64 {
	patch := noise.Fractal(grain.Seed+4, at.X*55, at.Y*55, at.Z*55, 2)
	here := ease(-.02, .22, patch)
	if here == 0 {
		return 0
	}
	cellX := math.Floor(at.X / eyeCell)
	cellY, cellZ := math.Floor(at.Y/eyeCell), math.Floor(at.Z/eyeCell)
	most := 0.0
	for i := -1.0; i <= 1; i++ {
		for j := -1.0; j <= 1; j++ {
			for k := -1.0; k <= 1; k++ {
				far := grain.eye(at, cellX+i, cellY+j, cellZ+k)
				most = math.Max(most, ease(eyeDot*1.3, eyeDot*.6, far))
			}
		}
	}
	return most * here
}

// eye is how far a place is from the eye strewn in one cell.
func (grain Grain) eye(at maths.Vec, i, j, k float64) float64 {
	draw := func(use uint64) float64 {
		return noise.Hash3(grain.Seed+10+use, int64(i), int64(j), int64(k))
	}
	middle := maths.V(i+draw(0), j+draw(1), k+draw(2)).Scale(eyeCell)
	return at.Sub(middle).Len()
}

// Shreds is cut leaf, or the ash it burns to.
type Shreds struct {
	Seed       uint64
	Dark, Pale maths.Light
}

// The colours of tobacco and its ash; picked.
var (
	leafDark = maths.RGB(.022, .010, .004)
	leafPale = maths.RGB(.170, .085, .028)
	ashDark  = maths.RGB(.070, .064, .058)
	ashPale  = maths.RGB(.300, .285, .262)
)

// At is the colour of the shreds at a place.
func (shreds Shreds) At(point maths.Vec) maths.Light {
	at := point.Scale(1 / shredSize)
	coarse := noise.Fractal(shreds.Seed, at.X*1.4, at.Y*1.4, at.Z*1.4, 3)
	fine := noise.Fractal(shreds.Seed+1, at.X*5, at.Y*5, at.Z*5, 2)
	return mix(shreds.Dark, shreds.Pale, ease(-.30, .35, coarse+.5*fine))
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
