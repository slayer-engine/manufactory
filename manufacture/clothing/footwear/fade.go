package footwear

import (
	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/finish"
)

// Fade is a colour that goes over to others: along the foot from the heel, or
// up from the sole where Up is how high it goes, in millimetres. Its stops are
// in order, each at a share of the way.
type Fade struct {
	Up    float64 `yaml:"up"`
	Stops []Stop  `yaml:"stops"`
}

// Stop is a colour at a share of the way.
type Stop struct {
	At     float64    `yaml:"at"`
	Colour [3]float64 `yaml:"colour"`
}

// undyed is the grey a cloth is woven in before a fade dyes it, so that
// neither its light threads nor its dark ones are lost.
const undyed = .5

// faded paints a fade over a cloth, or over nothing.
type faded struct {
	fade  Fade
	long  float64       // of the way, in metres
	cloth *finish.Weave // or nil
}

// At is its colour at a place.
func (one faded) At(at maths.Vec) maths.Light { return one.Within(at, 0) }

// Within is its colour under a pixel so wide. A place is where unrolled puts
// it: along the foot is y, and up is z.
func (one faded) Within(at maths.Vec, footprint float64) maths.Light {
	share := at.Y / one.long
	if one.fade.Up > 0 {
		share = at.Z / one.long
	}
	dye := one.fade.at(share)
	if one.cloth == nil {
		return dye
	}
	thread := one.cloth.Within(at, footprint)
	return maths.RGB(dye.R*thread.R/undyed, dye.G*thread.G/undyed, dye.B*thread.B/undyed)
}

// at is a fade's colour a share of the way.
func (fade Fade) at(share float64) maths.Light {
	last := fade.Stops[0]
	share = max(share, last.At)
	for _, stop := range fade.Stops[1:] {
		if share < stop.At {
			between := maths.Smooth(last.At, stop.At, share)
			mix := func(k int) float64 { return last.Colour[k]*(1-between) + stop.Colour[k]*between }
			return maths.RGB(mix(0), mix(1), mix(2))
		}
		last = stop
	}
	return maths.RGB(last.Colour[0], last.Colour[1], last.Colour[2])
}
