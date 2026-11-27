package primates

import (
	"math"

	"github.com/janearc/slayer/bioforms/pigment"
	"github.com/janearc/slayer/maths"
)

// SkinTone controls illustrative linear RGB skin reflectance. Melanin and
// Vascular are fractions. Each Undertone axis runs from -1 to 1.
type SkinTone struct {
	Melanin, Vascular float64
	Undertone         Chroma
}

// WithSkinTone sets the adult's overall pigment and undertone. NewHuman
// validates the fractions and chroma using the same bounds as the torso.
func (spec HumanSpec) WithSkinTone(tone SkinTone) HumanSpec {
	spec.Torso.Melanin = tone.Melanin
	spec.Torso.Vascular = tone.Vascular
	spec.Torso.Undertone = tone.Undertone
	return spec
}

// WithPaint places a validated pigment stack in the native human chart.
// It replaces the previously supplied stack. An empty stack clears it.
func (spec HumanSpec) WithPaint(paint pigment.Paint) HumanSpec {
	spec.Torso = spec.Torso.WithPaint(paint)
	return spec
}

type humanSkin struct {
	base  skin
	marks *pigment.Paint
}

func newHumanSkin(torso Torso) humanSkin {
	marks := torso.paint
	torso.Width, torso.Depth = 1, 1
	torso.paint = nil
	return humanSkin{base: skin{spec: torso}, marks: marks}
}

func (paint humanSkin) At(rest maths.Vec) maths.Light {
	return paint.Within(rest, 0)
}

// Within applies custom marks over the regional colour and forwards the
// footprint used by patch and stroke edges.
func (paint humanSkin) Within(rest maths.Vec, footprint float64) maths.Light {
	base := paint.base.At(rest)
	chroma := maths.RGB(1, 1, 1)
	x, y, z := math.Abs(rest.X), rest.Y, rest.Z
	if y > 1.48 && z > .035 {
		forward := maths.Smooth(.035, .069, z)
		lips := forward * (1 - maths.Smooth(.017, .028, x)) * bell((y-lipLine(x)+.0005)/.0062)
		lids := forward * lidMargin(x, y)
		seam := .09 * lips * bell((y-lipLine(x))/.0012)
		chroma = maths.RGB(1-.10*lips-.045*lids-seam,
			1-.25*lips-.081*lids-seam, 1-.21*lips-.065*lids-seam)
	}
	plate := nailMask(rest)
	keratin := maths.RGB(.61, .41, .35)
	colour := base.Times(chroma).Scale(1 - .13*plate).Add(keratin.Scale(.13 * plate))
	if paint.marks != nil {
		colour = paint.marks.At(colour, rest, footprint)
	}
	return colour
}

func lidMargin(x, y float64) float64 {
	across := (x - eyeHalfSpacing) / lidHalfWidth
	if math.Abs(across) > 1.10 {
		return 0
	}
	center := eyeHeight + lidSlant*across
	span := math.Sqrt(math.Max(0, 1-across*across))
	upper := bell((y - center - upperLidHeight*span) / .00165)
	lower := .63 * bell((y-center+lowerLidHeight*span)/.0012)
	return math.Max(upper, lower) * (1 - maths.Smooth(.92, 1.10, math.Abs(across)))
}

func nailMask(point maths.Vec) float64 {
	side := humanSides[0]
	if point.X < 0 {
		side = humanSides[1]
	}
	var group digitGroup
	switch {
	case point.Y > .640 && point.Y < .749 && math.Abs(point.X) > .202:
		group = side.handDigits()
	case point.Y < .038 && point.Z > .130:
		group = side.footDigits()
	default:
		return 0
	}
	mask := 0.0
	for _, digit := range group.digits {
		mask = math.Max(mask, digit.nailAt(point, group))
	}
	return mask
}
