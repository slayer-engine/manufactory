package birds

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// birdVaneMark is what is drawn on a feather over its plain colour: a dark
// rim round its end, a dark line down its shaft, another colour on its outer
// web, a band near its tip, and pale bars on the inner web of its underside.
// Each is nothing at nought. Widths are metres, so that a big feather's rim
// is no wider than a small one's.
type birdVaneMark struct {
	rim              maths.Light
	rimWide, shaft   float64 // the rim's width, and the shaft line's half width
	outer            maths.Light
	outerWeb, toward float64 // how much of the outer web it takes, and its side
	band             float64 // how dark the band by the tip is
	bar              maths.Light
	bars             int     // how many bars
	barTo            float64 // how far down the feather they go
	bothWebs         bool    // whether the bars are on the outer web as well
}

// birdMarkEdge is how soft a mark's edge is, of the rim's width; picked.
const birdMarkEdge = .60

// over is the colour of a marked feather at t down its shaft and s across
// it, where it is colour unmarked.
func (mark birdVaneMark) over(colour maths.Light, vane birdVaneColour,
	seed uint64, number int, t, s float64, under bool) maths.Light {
	mix := func(to maths.Light, share float64) {
		share = math.Min(math.Max(share, 0), 1)
		colour = colour.Scale(1 - share).Add(to.Scale(share))
	}
	ragged := noise.Gradient(seed+21, t*vane.long*900, s*3, float64(number))
	if under {
		inner := -s * mark.toward
		if mark.bothWebs {
			inner = math.Abs(s)
		}
		if mark.bars > 0 && inner > 0 && t < mark.barTo {
			step := t / mark.barTo * float64(mark.bars)
			// a bar is a wedge, wide at the inner edge and gone at the shaft
			wide := .05 + .20*inner
			off := math.Abs(step - math.Floor(step) - .5)
			mix(mark.bar, maths.Smooth(-.06, .06, wide-off+.05*ragged)*
				maths.Smooth(.35, .60, inner))
		}
		return colour
	}
	if mark.outerWeb > 0 && s*mark.toward > 0 {
		mix(mark.outer, mark.outerWeb*maths.Smooth(0, .25, s*mark.toward))
	}
	if mark.band > 0 {
		mix(mark.rim, mark.band*maths.Smooth(.74, .82, t)*
			(1-maths.Smooth(.90, .97, t)))
	}
	if mark.rimWide > 0 {
		// how far in from the feather's own edge, at its side or its end
		away := math.Min((1-math.Abs(s))*vane.half*birdContourShape(t),
			(1-t)*vane.long)
		// a crescent: whole at the tip, gone halfway up the sides. A line of one
		// width all round is how a leaf is drawn, and not how a feather is
		wide := mark.rimWide * (1 + .45*ragged) * (.25 + .85*maths.Smooth(.45, .95, t))
		mix(mark.rim, .92*(1-maths.Smooth(wide*(1-birdMarkEdge),
			wide*(1+birdMarkEdge), away))*maths.Smooth(.40, .80, t))
	}
	if mark.shaft > 0 {
		out := math.Abs(s) * vane.half
		mix(mark.rim, .65*(1-maths.Smooth(mark.shaft*.5, mark.shaft*1.6, out))*
			maths.Smooth(0, .5, t))
	}
	return colour
}
