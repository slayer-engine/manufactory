package manufacture

import (
	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/maths/noise"
	"github.com/janearc/slayer/kernel/scene/thing"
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

// At returns the individual painted coat colour at rest point.
func (paint mosasaurPaint) At(point maths.Vec) maths.Light {
	base := paint.base.Colour
	if paint.base.Texture != nil {
		base = paint.base.Texture.At(point)
	}
	if skinOralAt(paint.base.Texture, point) {
		return base
	}
	drift := noise.Gradient(paint.seed+11, .69*point.X, 1.4*point.Y, 1.8*point.Z)
	cloud := noise.Gradient(paint.seed, 2.1*point.X+.68*drift, 4.4*point.Y, 3.7*point.Z)
	breakup := noise.Gradient(paint.seed+29, 8.5*point.X, 10*point.Y, 11*point.Z)
	spots := maths.Smooth(.02, .35, cloud+.45*breakup+.28*drift)
	speckle := noise.Gradient(paint.seed+19, 36*point.X, 30*point.Y, 30*point.Z)
	// Dark, broken markings fade into the belly and pale jaw tissue.
	flank := 1 - maths.Smooth(.30, .68, (base.R+base.G+base.B)/3)
	pattern := .13 + .32*drift - .50*spots + .08*speckle
	return base.Times(paint.tint).Scale(1 + flank*pattern)
}

// paintedMosasaurMaterial wraps exterior skin materials with seeded individual coat variation.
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
