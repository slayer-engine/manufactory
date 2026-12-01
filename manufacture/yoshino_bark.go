package manufacture

import (
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
	"github.com/janearc/slayer/scene/texture"
)

// Yoshino bark has reddish and silver-grey patches, with small, mostly
// horizontal lenticels. Noise is sampled in tree-local metres.
type yoshinoBark struct{ seed uint64 }

func (b yoshinoBark) At(point maths.Vec) maths.Light { return b.Within(point, 0) }

func (b yoshinoBark) Within(p maths.Vec, footprint float64) maths.Light {
	grey := .5 + .8*noise.Gradient(b.seed, p.X*5, p.Y*2.8, p.Z*5)*texture.Detail(footprint, .19)
	warm := maths.RGB(.185, .101, .075)
	silver := maths.RGB(.33, .285, .251)
	colour := warm.Scale(1 - grey).Add(silver.Scale(grey))
	lenticel := b.lenticel(p, footprint)
	grain := noise.Gradient(b.seed+7, p.X*53, p.Y*89, p.Z*53) * texture.Detail(footprint, .011)
	return colour.Scale(1 + .35*grain - .62*lenticel)
}

func (b yoshinoBark) lenticel(p maths.Vec, footprint float64) float64 {
	visible := texture.Detail(footprint, .012)
	if visible == 0 {
		return 0
	}
	// Offset the elongated pits with a slower field so they form short
	// staggered marks instead of rings around the entire trunk.
	shift := noise.Gradient(b.seed+3, p.X*15, p.Y*7, p.Z*15)
	field := noise.Gradient(b.seed+4, p.X*22, p.Y*105+shift*.45, p.Z*22)
	return visible * maths.Smooth(.14, .44, field)
}

func (b yoshinoBark) FinishAt(p maths.Vec, footprint float64) (maths.Vec, float64) {
	const satin = .112
	if footprint >= .028 {
		return maths.Vec{}, satin
	}
	const step = .0017
	delta := func(x, y, z float64) float64 {
		w := maths.V(x, y, z)
		return -.0016 * (b.lenticel(p.Add(w), footprint) - b.lenticel(p.Sub(w), footprint)) / (2 * step)
	}
	return maths.V(delta(step, 0, 0), delta(0, step, 0), delta(0, 0, step)), satin
}
