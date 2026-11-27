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
		lids := forward * bell((x-.032)/.016) * bell((y-lidLine(x))/.0039)
		seam := .09 * lips * bell((y-lipLine(x))/.0012)
		chroma = maths.RGB(1-.10*lips-.045*lids-seam,
			1-.25*lips-.081*lids-seam, 1-.21*lips-.065*lids-seam)
	}
	return base.Times(chroma)
}
