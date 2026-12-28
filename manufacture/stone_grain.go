package manufacture

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/texture"
)

// stoneGrain cuts a solid field through the rock, continuous across facets.
// Display choices in metres. Basalt has finer crystals than the granite.
type stoneGrain struct {
	base  maths.Light
	seed  uint64
	grain float64
}

// At shows the surface at full resolution.
func (g stoneGrain) At(p maths.Vec) maths.Light { return g.Within(p, 0) }

// Within lets the flecks disappear before the broader mineral patches.
func (g stoneGrain) Within(p maths.Vec, footprint float64) maths.Light {
	patch := g.grain * 12
	broad := texture.Detail(footprint, patch)
	if broad == 0 {
		return g.base
	}
	scale := 1 + .32*broad*noise.Gradient(g.seed, p.X/patch, p.Y/patch, p.Z/patch)
	if fine := texture.Detail(footprint, g.grain); fine > 0 {
		fleck := noise.Gradient(g.seed+1, p.X/g.grain, p.Y/g.grain, p.Z/g.grain)
		scale += .43 * fine * math.Tanh(4*fleck)
	}
	return g.base.Scale(scale)
}
