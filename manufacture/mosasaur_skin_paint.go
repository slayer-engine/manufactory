package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
	"github.com/janearc/slayer/scene/thing"
)

// mosasaurPaint reads the same rest point on every posed frame. The
// reference countershading and mouth mask come from the source material.
// Three scales of variation give an individual a tint, broad flank
// markings and restrained close-range mottling.
type mosasaurPaint struct {
	base *thing.Material
	seed uint64
	tint maths.Light
}

func (paint mosasaurPaint) At(point maths.Vec) maths.Light {
	base := paint.base.Colour
	if paint.base.Texture != nil {
		base = paint.base.Texture.At(point)
	}
	if base == skinLiningColour {
		return base
	}
	field := noise.Gradient(paint.seed, .68*point.X, 2.4*point.Y, 2.1*point.Z)
	drift := noise.Gradient(paint.seed+11, .36*point.X, 1.2*point.Y, 1.7*point.Z)
	bands := math.Sin(6*(point.X+.7*point.Y) + 3*drift)
	speckle := noise.Gradient(paint.seed+19, 36*point.X, 30*point.Y, 30*point.Z)
	// Light belly and pale jaw tissue retain most of their base colour.
	flank := 1 - maths.Smooth(.34, .69, (base.R+base.G+base.B)/3)
	pattern := .49*field + .13*bands + .11*speckle
	return base.Times(paint.tint).Scale(1 + flank*pattern)
}

func paintedMosasaurMaterial(base *thing.Material, seed uint64) *thing.Material {
	if seed == 0 {
		return base
	}
	switch base {
	case skinBodyMaterial, skinSkullMaterial, skinJawMaterial, skinPaddleMaterial, skinFlukeMaterial, skinSculptMaterial:
		individual := func(offset uint64) float64 { return .90 + .18*noise.Stirred(seed+offset) }
		result := *base
		result.Texture = mosasaurPaint{
			base: base, seed: seed, tint: maths.RGB(individual(13), individual(17), individual(23)),
		}
		return &result
	default:
		return base
	}
}
