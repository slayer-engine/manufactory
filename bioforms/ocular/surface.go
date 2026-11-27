// Package ocular builds procedural reflectance in an eye's rest chart.
package ocular

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
)

// Pupil gives the half axes as fractions of the iris radius. Rotation is
// counterclockwise in the chart plane, in radians. Unequal axes produce
// an elliptical slit approximation.
type Pupil struct {
	HalfWidth, HalfHeight float64
	Rotation              float64
}

// Palette gives linear RGB reflectance. Inner is the peripupillary pigment.
type Palette struct {
	Stroma, Inner, Pupil, Sclera maths.Light
}

// Morphology sets the strength of each mark from zero to one.
type Morphology struct {
	Fibres, Crypts, Furrows, Limbus, InnerPigment, ScleralVessels float64
}

// Spec describes an anterior iris in a chart centred on the globe.
// X and Y lie across the visible iris, +Z points forward, and Radius is
// the limbus radius in chart units. Seed varies the marks within a profile.
type Spec struct {
	Radius     float64
	Pupil      Pupil
	Palette    Palette
	Morphology Morphology
	Seed       uint64
}

const cryptSectors = 23

type crypt struct {
	centre, width, depth, length, strength float64
}

// Surface holds an immutable eye texture for concurrent sampling.
type Surface struct {
	spec         Spec
	sine, cosine float64
	crypts       [cryptSectors]crypt
}

// NewSurface validates and constructs a texture for a single globe.
func NewSurface(spec Spec) (*Surface, error) {
	if !finite(spec.Radius) || spec.Radius <= 0 {
		return nil, fmt.Errorf("ocular: iris radius must be positive and finite")
	}
	pupil := spec.Pupil
	if !(pupil.HalfWidth >= .015 && pupil.HalfWidth <= .79 &&
		pupil.HalfHeight >= .015 && pupil.HalfHeight <= .79 && finite(pupil.Rotation)) {
		return nil, fmt.Errorf("ocular: pupil half axes must lie in [0.015, 0.79] with finite rotation")
	}
	palette := spec.Palette
	for _, colour := range [...]maths.Light{palette.Stroma, palette.Inner, palette.Pupil, palette.Sclera} {
		if !unit(colour.R) || !unit(colour.G) || !unit(colour.B) {
			return nil, fmt.Errorf("ocular: reflectance channels must lie in [0, 1]")
		}
	}
	morph := spec.Morphology
	for _, strength := range [...]float64{morph.Fibres, morph.Crypts, morph.Furrows,
		morph.Limbus, morph.InnerPigment, morph.ScleralVessels} {
		if !unit(strength) {
			return nil, fmt.Errorf("ocular: feature strengths must lie in [0, 1]")
		}
	}
	return newSurface(spec), nil
}

func newSurface(spec Spec) *Surface {
	sine, cosine := math.Sincos(spec.Pupil.Rotation)
	surface := &Surface{spec: spec, sine: sine, cosine: cosine}
	for sector := range surface.crypts {
		i := int64(sector)
		surface.crypts[sector] = crypt{
			centre:   .37 + .26*noise.Hash2(spec.Seed, i, 0),
			width:    .10 + .18*noise.Hash2(spec.Seed, i, 1),
			depth:    -.07 + .17*noise.Hash2(spec.Seed, i, 2),
			length:   .06 + .15*noise.Hash2(spec.Seed, i, 3),
			strength: maths.Smooth(.43, .82, noise.Hash2(spec.Seed, i, 4)),
		}
	}
	return surface
}

// At gives the eye's reflectance at a point in the chart.
func (surface *Surface) At(point maths.Vec) maths.Light {
	return surface.Within(point, 0)
}

// Within softens marks finer than the given footprint in chart units.
func (surface *Surface) Within(point maths.Vec, footprint float64) maths.Light {
	palette := surface.spec.Palette
	if surface.spec.Radius == 0 || !(point.Z > 0) || !finite(point.X) || !finite(point.Y) {
		return palette.Sclera
	}
	radius := math.Hypot(point.X, point.Y) / surface.spec.Radius
	width := math.Min(.6, math.Max(0, footprint)/surface.spec.Radius)
	soften := .35 * width
	if radius >= 2 || math.IsNaN(width) {
		return palette.Sclera
	}
	if radius == 0 {
		return palette.Pupil
	}
	angle := math.Atan2(point.Y, point.X) / (2 * math.Pi)
	sclera := surface.sclera(angle, radius, width)
	irisShare := 1 - maths.Smooth(.978-soften, 1.017+soften, radius)
	if irisShare == 0 {
		return sclera
	}
	pupil := surface.spec.Pupil
	x := point.X / surface.spec.Radius
	y := point.Y / surface.spec.Radius
	u := surface.cosine*x + surface.sine*y
	v := surface.cosine*y - surface.sine*x
	edge := radius / math.Hypot(u/pupil.HalfWidth, v/pupil.HalfHeight)
	edge += .008 * (field(surface.spec.Seed, angle, 18, 0) - .5)
	pupilSoftness := math.Min(soften, .45*math.Min(pupil.HalfWidth, pupil.HalfHeight))
	irisFromPupil := maths.Smooth(-.004-pupilSoftness, .009+pupilSoftness, radius-edge)
	if irisFromPupil == 0 {
		return mix(sclera, palette.Pupil, irisShare)
	}
	progress := math.Max(0, math.Min(1, (radius-edge)/(1-edge)))
	iris := surface.stroma(angle, progress, radius, width)
	pupilRuff := 1 - maths.Smooth(.006, .029, radius-edge)
	ruffStrength := .27 * pupilRuff * (1 - maths.Smooth(.02, .09, width))
	iris = mix(iris, palette.Pupil, ruffStrength)
	return mix(sclera, mix(palette.Pupil, iris, irisFromPupil), irisShare)
}

func (surface *Surface) sclera(angle, radius, width float64) maths.Light {
	colour := surface.spec.Palette.Sclera
	strength := surface.spec.Morphology.ScleralVessels * (1 - maths.Smooth(.012, .12, width))
	fade := maths.Smooth(1.03, 1.37, radius) * (1 - maths.Smooth(1.70, 2, radius))
	if strength*fade == 0 {
		return colour
	}
	seed := surface.spec.Seed
	bend := .04 * (field(seed, angle+.16*radius, 7, 1) - .5)
	line := field(seed, angle+bend, 30, 2)
	vessels := strength * fade * maths.Smooth(.85, .99, line)
	return colour.Times(maths.RGB(1, 1-.25*vessels, 1-.21*vessels))
}

func (surface *Surface) stroma(angle, progress, radius, width float64) maths.Light {
	seed, palette, morph := surface.spec.Seed, surface.spec.Palette, surface.spec.Morphology
	collarette := .32 + .24*(field(seed, angle, 9, 3)-.5)
	fine := 1 - maths.Smooth(.013, .052, width)
	middle := 1 - maths.Smooth(.031, .13, width)
	coarse := 1 - maths.Smooth(.085, .30, width)
	inner := (1 - maths.Smooth(collarette*.52, collarette*1.42, progress)) * morph.InnerPigment
	colour := mix(palette.Stroma, palette.Inner, inner)
	braid := angle + .024*(field(seed, angle+.035*progress, 11, 4)-.5)
	bundle := field(seed, braid, 24, 5) - .5
	strand := field(seed, braid+.018*progress*bundle, 53, 6) - .5
	filament := field(seed, braid+.006*progress*strand, 119, 7) - .5
	fibres := morph.Fibres * (.44*coarse*bundle + .56*middle*strand + .36*fine*filament)
	collarRidge := (1 - maths.Smooth(.016, .065, math.Abs(progress-collarette))) *
		morph.Fibres * middle * (.09 + .13*bundle)
	cryptRelief := surface.cryptRelief(angle, progress-collarette) * morph.Crypts * middle
	furrow := surface.furrows(angle, progress) * morph.Furrows * middle
	rim := morph.Limbus * maths.Smooth(.79, .99, radius) * (.58 + .18*bundle)
	reflectance := (1 + fibres + collarRidge + cryptRelief - .34*furrow) * (1 - rim)
	return capColour(colour.Scale(reflectance))
}

func (surface *Surface) cryptRelief(angle, progressFromCollarette float64) float64 {
	at := angle * cryptSectors
	sector := int(math.Floor(at))
	mark := surface.crypts[(sector+cryptSectors)%cryptSectors]
	along := (progressFromCollarette - mark.depth) / mark.length
	across := (at - float64(sector) - mark.centre) / mark.width
	across += .22 * along
	opening := along*along + across*across
	shadow := 1 - maths.Smooth(.14, .75, opening)
	rim := maths.Smooth(.48, .78, opening) * (1 - maths.Smooth(.83, 1.14, opening))
	return mark.strength * (.21*rim - .63*shadow)
}

func (surface *Surface) furrows(angle, progress float64) float64 {
	var deepest float64
	for fold := range int64(3) {
		a := angle + .071*float64(fold)
		contour := .69 + .10*float64(fold) + .081*(field(surface.spec.Seed, a, 8, 8)-.5)
		length := maths.Smooth(.36, .69, field(surface.spec.Seed, a, 6, 9))
		groove := 1 - maths.Smooth(.007, .026, math.Abs(progress-contour))
		deepest = math.Max(deepest, length*groove)
	}
	return deepest
}

// field is a smooth, periodic angular field. The seam wraps the lattice
// indices as well as the evaluation angle.
func field(seed uint64, turn float64, sectors, layer int64) float64 {
	turn -= math.Floor(turn)
	position := turn * float64(sectors)
	index := int64(math.Floor(position))
	first := noise.Hash2(seed, index%sectors, layer)
	last := noise.Hash2(seed, (index+1)%sectors, layer)
	blend := maths.Smooth(0, 1, position-float64(index))
	return first + (last-first)*blend
}

func finite(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }

func unit(value float64) bool { return value >= 0 && value <= 1 }

func mix(first, last maths.Light, share float64) maths.Light {
	return first.Scale(1 - share).Add(last.Scale(share))
}

func capColour(colour maths.Light) maths.Light {
	return maths.RGB(math.Max(0, math.Min(1, colour.R)), math.Max(0, math.Min(1, colour.G)),
		math.Max(0, math.Min(1, colour.B)))
}
