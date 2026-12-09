package manufacture

import (
	"math"

	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/maths/noise"
	"github.com/janearc/slayer/kernel/scene/thing"
)

// mosasaurFinish carries small overlapping scales and larger leathery
// relief in the rest chart. The geometric scale-size controls are from
// the Platecarpus and Ectenosaurus notes in mosasaur_skin_relief.go.
// Thickness, wet-skin sheen and folds are authored.
type mosasaurFinish struct {
	seed uint64
	base *thing.Material
}

// FinishAt returns the scale, grain and socket-fold surface normal perturbation and satin at point.
func (finish mosasaurFinish) FinishAt(point maths.Vec, footprint float64) (maths.Vec, float64) {
	if skinOralAt(finish.base.Texture, point) {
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
	scaleCover := leather * (1 - maths.Smooth(.23*width, .63*width, footprint))
	grainCover := 1 - maths.Smooth(.017, .060, footprint)
	foldCover := leather * (1 - maths.Smooth(.012, .037, footprint))
	pattern := func(p maths.Vec) float64 {
		grain := noise.Gradient(finish.seed+6703, p.X*24, p.Y*44, p.Z*44)
		relief := (.00060+.00015*head)*leather*grainCover*grain +
			foldCover*finish.socketFurrows(p)
		if scaleCover == 0 {
			return relief
		}
		if head > 0 {
			cell := noise.Cellular(finish.seed+8821, p.X/.012, p.Y/.010, p.Z/.010)
			plate := maths.Smooth(.012, .16, cell.Border) * (.72 + .28*cell.Identity)
			relief += .00027 * head * plate * scaleCover
			if head == 1 {
				return relief
			}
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
		return relief + .00038*(1-head)*ventral*scaleCover*patch*scale
	}
	satin := .41 + .12*head + .13*noise.Gradient(finish.seed+7919, 5*point.X, 11*point.Y, 11*point.Z)
	const step = .00065
	if scaleCover == 0 && grainCover == 0 && foldCover == 0 {
		return maths.Vec{}, satin
	}
	gradient := func(axis maths.Vec) float64 {
		d := axis.Scale(step)
		return (pattern(point.Add(d)) - pattern(point.Sub(d))) / (2 * step)
	}
	slope := maths.V(gradient(maths.XAxis), gradient(maths.YAxis), gradient(maths.ZAxis))
	if span := slope.Len(); span > .29 {
		slope = slope.Scale(.29 / span)
	}
	return slope, satin
}

// socketFurrows adds asymmetric folds on either side of the paddle sockets.
// They taper off into the smooth flank and move with the same binding.
func (finish mosasaurFinish) socketFurrows(point maths.Vec) float64 {
	fold := 0.
	for _, limb := range skinLimbs {
		gap := maths.V(point.X-limb.skin.X, point.Y-limb.skin.Y, math.Abs(point.Z)-limb.skin.Z)
		if gap.Len() > .66*limb.scale {
			continue
		}
		radius := math.Hypot(.73*(gap.X+.085), gap.Y-.15*gap.X) / limb.scale
		near := maths.Smooth(.07, .15, radius) * (1 - maths.Smooth(.31, .47, radius))
		flank := 1 - maths.Smooth(.12, .25, math.Abs(gap.Z)/limb.scale)
		bias := maths.Smooth(-.24, .08, -.30*gap.X-gap.Y)
		wear := noise.Gradient(finish.seed+9067, 9*point.X, 10*point.Y, 11*point.Z)
		ripple := math.Pow(.5+.5*math.Sin(2*math.Pi*(radius/.039+.28*wear)), 4)
		fold -= .0024 * flank * near * bias * ripple
	}
	return fold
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

// mosasaurSurfaceMaterial layers paint, scale finish, battle marks and exposed margin onto base.
func mosasaurSurfaceMaterial(base *thing.Material, options MosasaurSkinOptions) *thing.Material {
	painted := paintedMosasaurMaterial(base, options.PaintSeed)
	if options.BattleSkin && (base == skinToothMaterial || base == skinLowerToothMaterial) {
		look := *base
		look.Texture = battleEnamel{jaw: base == skinLowerToothMaterial, seed: options.PaintSeed}
		look.Gloss = .19
		return &look
	}
	if !options.SkinFinish && !options.BattleSkin && !options.ExposedDentition {
		return painted
	}
	switch base {
	case skinBodyMaterial, skinSkullMaterial, skinJawMaterial, skinPaddleMaterial, skinFlukeMaterial, skinSculptMaterial:
		look := *painted
		if options.SkinFinish {
			look.Finish = mosasaurFinish{seed: options.PaintSeed, base: base}
			look.Gloss = .18
		}
		if options.BattleSkin && (base == skinSculptMaterial || base == skinSkullMaterial || base == skinBodyMaterial) {
			undercoat := look
			battle := battleSkin{base: base, painted: &undercoat, seed: options.PaintSeed}
			look.Texture, look.Finish = battle, battle
		}
		if options.ExposedDentition && (base == skinSculptMaterial || base == skinSkullMaterial || base == skinJawMaterial) {
			look.Texture = exposedMarginCoat{base: look.Texture, jaw: base == skinJawMaterial}
		}
		return &look
	default:
		return painted
	}
}
