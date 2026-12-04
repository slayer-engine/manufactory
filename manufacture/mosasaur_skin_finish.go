package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
	"github.com/janearc/slayer/scene/thing"
)

// mosasaurFinish carries small overlapping scales and larger leathery
// relief in the rest chart. The geometric scale-size controls are from
// the Platecarpus and Ectenosaurus notes in mosasaur_skin_relief.go.
// Thickness, wet-skin sheen and folds are authored.
type mosasaurFinish struct {
	seed uint64
	base *thing.Material
}

func (finish mosasaurFinish) FinishAt(point maths.Vec, footprint float64) (maths.Vec, float64) {
	if finish.base.Texture != nil && finish.base.Texture.At(point) == skinLiningColour {
		return maths.Vec{}, .22
	}
	head := 0.
	if finish.base == skinSculptMaterial || finish.base == skinJawMaterial || finish.base == skinSkullMaterial {
		head = maths.Smooth(skinSkullBack-.28, skinSkullBack+.32, point.X)
	}
	leather := 1.
	if finish.base == skinPaddleMaterial || finish.base == skinFlukeMaterial {
		leather = .42
	}
	length, width := skinBodyScale(point.X)
	length = length*(1-head) + .013*head
	width = width*(1-head) + .009*head
	scaleCover := leather * (1 - maths.Smooth(.40*width, 1.10*width, footprint))
	grainCover := 1 - maths.Smooth(.017, .060, footprint)
	pattern := func(p maths.Vec) float64 {
		grain := noise.Gradient(finish.seed+6703, p.X*24, p.Y*44, p.Z*44)
		relief := (.00095 + .00065*head) * leather * grainCover * grain
		if scaleCover == 0 {
			return relief
		}
		section := skinBlend(skinBodyKeys, p.X)
		y := p.Y - section[skinKeyCentre]
		// A chart seam goes along the lowest part of the belly, where
		// the overlapping scale relief tapers away.
		arc := math.Atan2(p.Z, y) * math.Hypot(p.Z, y)
		ventral := 1 - maths.Smooth(.81, .99, -y/math.Max(.01, math.Hypot(p.Z, y)))
		xJitter := length * 1.35 * noise.Gradient(finish.seed+7901, 35*p.X, 37*p.Y, 37*p.Z)
		sJitter := width * 1.45 * noise.Gradient(finish.seed+8173, 38*p.X, 32*p.Y, 32*p.Z)
		patch := .67 + .54*noise.Gradient(finish.seed+8539, 5*p.X, 9*p.Y, 9*p.Z)
		scale := skinScaleCrown(p.X+xJitter, arc+sJitter, length, width)
		return relief + ventral*scaleCover*patch*scale*(.00044+.00068*head)
	}
	satin := .41 + .12*head + .13*noise.Gradient(finish.seed+7919, 5*point.X, 11*point.Y, 11*point.Z)
	const step = .00065
	if scaleCover == 0 && grainCover == 0 {
		return maths.Vec{}, satin
	}
	gradient := func(axis maths.Vec) float64 {
		d := axis.Scale(step)
		return (pattern(point.Add(d)) - pattern(point.Sub(d))) / (2 * step)
	}
	slope := maths.V(gradient(maths.XAxis), gradient(maths.YAxis), gradient(maths.ZAxis))
	if span := slope.Len(); span > .42 {
		slope = slope.Scale(.42 / span)
	}
	return slope, satin
}

// skinScaleCrown is a rounded imbricated plate with a softened free edge.
// The wrapped position alternates between rows, as in the fossil examples.
func skinScaleCrown(along, arc, length, width float64) float64 {
	axial := along / length
	row := math.Floor(axial)
	u := axial - row
	wrapped := arc/width + .5*float64(int64(row)&1)
	column := math.Floor(wrapped)
	v := wrapped - column
	crown := math.Sin(math.Pi * v)
	ramp := maths.Smooth(0, .15, u) * (1 - maths.Smooth(.59, 1, u))
	return crown * crown * ramp * (.72 + .28*skinHash(row, column))
}

func mosasaurSurfaceMaterial(base *thing.Material, options MosasaurSkinOptions) *thing.Material {
	painted := paintedMosasaurMaterial(base, options.PaintSeed)
	if !options.SkinFinish {
		return painted
	}
	switch base {
	case skinBodyMaterial, skinSkullMaterial, skinJawMaterial, skinPaddleMaterial, skinFlukeMaterial, skinSculptMaterial:
		look := *painted
		look.Finish = mosasaurFinish{seed: options.PaintSeed, base: base}
		look.Gloss = .18
		return &look
	default:
		return painted
	}
}
