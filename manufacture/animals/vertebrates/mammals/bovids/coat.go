package bovids

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// patch is a marking of the coat, ready to be asked.
type patch struct {
	at, size maths.Vec
	soft     float64
	colour   maths.Light
}

// coat colours the skin by where each point of it is at rest.
type coat struct {
	base    maths.Light
	patches []patch
	seed    uint64
}

// coatOf is a row of coat ready to be asked, its noise by seed.
func coatOf(row coatRow, seed uint64) coat {
	made := coat{base: light(row.Base), seed: seed}
	for _, one := range row.Patches {
		made.patches = append(made.patches, patch{at: vec(one.At),
			size: vec(one.Size), soft: one.Soft, colour: light(one.Colour)})
	}
	return made
}

// ease goes from nought to one, level at both ends.
func ease(share float64) float64 {
	share = math.Max(0, math.Min(1, share))
	return share * share * (3 - 2*share)
}

// At is the coat's colour. The markings' edges are broken up the way hair
// breaks them, and the whole is streaked along the body.
func (worn coat) At(p maths.Vec) maths.Light {
	ragged := .09 * noise.Fractal(worn.seed, p.X*55, p.Y*90, p.Z*55, 3)
	out := worn.base
	for _, one := range worn.patches {
		q := maths.V((p.X-one.at.X)/one.size.X, (p.Y-one.at.Y)/one.size.Y,
			(math.Abs(p.Z)-one.at.Z)/one.size.Z)
		if one.at.Z == 0 {
			q.Z = p.Z / one.size.Z
		}
		share := ease((1 + ragged - q.Len()) / one.soft)
		out = out.Scale(1 - share).Add(one.colour.Scale(share))
	}
	streak := noise.Fractal(worn.seed+1, p.X*70, p.Y*230, p.Z*230, 3)
	cloud := noise.Fractal(worn.seed+2, p.X*7, p.Y*7, p.Z*7, 3)
	return out.Scale(1 + .22*streak + .16*cloud)
}
