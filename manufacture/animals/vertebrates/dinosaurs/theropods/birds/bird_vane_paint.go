package birds

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// birdUnderside is added to a corner's place down its shaft on a feather's
// underside, so that one paint can colour both faces.
const birdUnderside = 2

// birdVaneColour is how one feather is painted: its vane, the paler fringe
// at its edge, its underside, and its length and half width in metres, which
// set how fine its barbs are.
type birdVaneColour struct {
	vane, edge, under maths.Light
	fringe            float64
	long, half        float64
	// mark is what is drawn over the plain colour; nil is nothing
	mark *birdVaneMark
}

// birdVanePaint paints feathers by place: x down the shaft, from nought at
// the root to one at the tip, y across the vane from -1 to 1, z the
// feather's number.
type birdVanePaint struct {
	seed  uint64
	vanes []birdVaneColour
}

// The barbs of a vane; picked. A barb leaves the shaft slanting to the tip.
const (
	birdBarbPitch  = .0011 // metres between the bands barbs clump into
	birdBarbSlant  = .9    // metres toward the tip for a metre outward
	birdBarbDepth  = .22   // how much darker the gaps between them are
	birdShaftHalf  = .0005 // metres either side of the middle
	birdShaftPale  = 1.7
	birdVaneSpread = .30 // the most one feather differs from the next
)

// At is the colour at place p.
func (paint birdVanePaint) At(p maths.Vec) maths.Light {
	number := int(math.Round(p.Z))
	if number < 0 || number >= len(paint.vanes) {
		return maths.Light{}
	}
	vane := paint.vanes[number]
	t, s, colour := p.X, p.Y, vane.vane
	under := t >= birdUnderside-.5
	if under {
		t -= birdUnderside
		colour = vane.under
	}
	own := noise.Hash2(paint.seed, int64(number), 1)
	shade := 1 + birdVaneSpread*(own-.5)
	out := math.Abs(s) * vane.half
	run := t*vane.long - birdBarbSlant*out
	wave := noise.Gradient(paint.seed, run/birdBarbPitch, out*90,
		float64(number)*7.3)
	shade *= 1 - birdBarbDepth*math.Max(0, .5+wave)
	shade *= .72 + .28*math.Min(1, t/.45) // the root lies in shadow
	if vane.mark != nil {
		colour = vane.mark.over(colour, vane, paint.seed, number, t, s, under)
	} else if out < birdShaftHalf {
		shade *= birdShaftPale
	}
	if vane.fringe > 0 && !under {
		rim := math.Max(math.Abs(s), (t-.80)/.20)
		ragged := .06 * noise.Gradient(paint.seed+1, run*700, s*2,
			float64(number))
		edge := math.Min(math.Max((rim-1+vane.fringe+ragged)/vane.fringe,
			0), 1) * math.Min(1, t/.5)
		colour = colour.Scale(1 - edge).Add(vane.edge.Scale(edge))
	}
	return colour.Scale(shade)
}
