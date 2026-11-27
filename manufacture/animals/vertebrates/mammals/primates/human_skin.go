package primates

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// humanSkin keeps the default regional pigment bound to the canonical
// material chart, including when the head and limbs are turned.
type humanSkin struct{ base skin }

func (paint humanSkin) At(rest maths.Vec) maths.Light {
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
	return base.Times(chroma).Scale(1 - .13*plate).Add(keratin.Scale(.13 * plate))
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
	case point.Y > .640 && point.Y < .735 && math.Abs(point.X) > .22:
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
