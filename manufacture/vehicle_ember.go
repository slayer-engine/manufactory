package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/thing"
)

// An ember is a body lit from inside, as a coal is and a wasp's belly is not:
// slow clouds of light with darker skin between them, hottest at chosen places
// along it. It gives no light to what is round it: a lamp near by does that.

// vehicleEmber is how a body glows.
type vehicleEmber struct {
	// Hot is the light at its brightest and Low where it is nearly out, as
	// linear light. Over 2 in any colour goes white in a picture.
	Hot [3]float64 `yaml:"hot"`
	Low [3]float64 `yaml:"low"`
	// At are the places along z where it is hottest, and Wide how far to
	// either side of them the heat reaches.
	At   []float64 `yaml:"at"`
	Wide float64   `yaml:"wide"`
	// Grain is how large its clouds are, in metres.
	Grain float64 `yaml:"grain"`
	// Sinks is how much brighter it is at the bottom than at its middle, as a
	// share: at 1 the bottom is twice as bright. Its top is never dimmed.
	Sinks float64 `yaml:"sinks,omitempty"`
	// Follows is a reading, which is how many times as bright it is.
	Follows string `yaml:"follows,omitempty"`
}

// The numbers an ember is painted with, picked by eye.
const (
	emberCloud = .45  // how much of its heat the clouds decide
	emberVein  = .055 // how wide the dark skin's cracks are, in the noise
	emberSkin  = .55  // how dark the skin between two cracks gets
	// emberMostSinks is the most its bottom may outshine its middle.
	emberMostSinks = 4
)

// checkEmber refuses a glow that is no light, or is on what is not a body.
func (spec vehiclePartSpec) checkEmber() error {
	e := spec.Ember
	if e == nil {
		return nil
	}
	fits := (spec.Shape == "body" || spec.Shape == "turned") &&
		vehicleDims(e.Wide, e.Grain) && vehicleValues(e.At, 10000) &&
		e.Sinks >= 0 && e.Sinks <= emberMostSinks
	for i := range e.Hot {
		fits = fits && e.Hot[i] >= 0 && e.Hot[i] <= 100 && e.Low[i] >= 0 && e.Low[i] <= 100
	}
	if !fits {
		return fmt.Errorf("an ember is a body or a turned part, with hot and low as " +
			"light from 0 to 100, wide and grain in metres, and sinks from 0 to 4")
	}
	return nil
}

// emberSkinLight is an ember's light at a place in the part's own space.
type emberSkinLight struct {
	vehicleEmber
	seed uint64
}

// At is the light a place on the ember gives.
func (skin emberSkinLight) At(point maths.Vec) maths.Light {
	heat := 0.0
	for _, at := range skin.vehicleEmber.At {
		off := (point.Z - at) / skin.Wide
		heat = max(heat, math.Exp(-off*off))
	}
	x, y, z := point.X/skin.Grain, point.Y/skin.Grain, point.Z/skin.Grain
	cloud := noise.Fractal(skin.seed+11, x, y, z, 4)
	crack := math.Abs(noise.Fractal(skin.seed+12, 1.7*x, 1.7*y, 1.7*z, 3))
	dark := emberSkin * (1 - math.Exp(-crack/emberVein)) * (1 - heat*heat)
	share := min(max(heat*(1-emberCloud+emberCloud*(1+cloud))-dark, 0), 1)
	low, hot := skin.Low, skin.Hot
	return maths.RGB(low[0]+(hot[0]-low[0])*share, low[1]+(hot[1]-low[1])*share*share,
		low[2]+(hot[2]-low[2])*share*share*share).Scale(1 + skin.Sinks*emberDepth(point))
}

// emberDepth is how far down a place is round the z axis: nought at the middle
// and above it, one at the bottom.
func emberDepth(point maths.Vec) float64 {
	round := math.Hypot(point.X, point.Y)
	if point.Y >= 0 || round == 0 {
		return 0
	}
	return -point.Y / round
}

// kindled gives an ember's pieces their light, which breathes where it
// follows a reading.
func (item vehiclePart) kindled(pieces []thing.Thing, index int) {
	skin := emberSkinLight{vehicleEmber: *item.spec.Ember, seed: item.spec.Seed}
	look := thing.Material{Name: fmt.Sprintf("ember %d", index),
		Colour: maths.RGB(.05, .02, .01), Gloss: .3, Index: 1.45, Satin: .5,
		Shine: skin}
	if item.level != nil {
		look.Shine = emberBreath{emberSkinLight: skin, level: item.level}
	}
	for i := range pieces {
		pieces[i].Material = &look
	}
}
