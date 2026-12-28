package fishes

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
)

// finPaint follows the actual supporting rays in the web's rest frame.
// Project onto the web's midplane so a ray shows on both sides. The widths
// and contrast are display choices, scaled to each fish's own fin thickness.
type finPaint struct {
	base  maths.Light
	width float64
	rays  []finStroke
}

type finStroke struct {
	start, axis, normal maths.Vec
	inverse             float64
}

// paintFins collects only the rays that support a given membrane.
func (body *fishBody) paintFins(looks map[string]*thing.Material) {
	paints := map[string]*finPaint{}
	for _, fin := range body.fins {
		paint := paints[fin.look]
		if paint == nil {
			paint = &finPaint{base: looks[fin.look].Colour,
				width: body.plan.figure("fin-thickness") * body.outline.length}
			paints[fin.look] = paint
			looks[fin.look].Texture = paint
		}
		for _, ray := range fin.rays {
			axis := ray.tip.Sub(ray.base)
			if length := axis.Dot(axis); length > 0 {
				paint.rays = append(paint.rays, finStroke{ray.base, axis, fin.facing.Unit(), 1 / length})
			}
		}
	}
}

// At samples the unfiltered membrane.
func (paint *finPaint) At(p maths.Vec) maths.Light { return paint.Within(p, 0) }

// Within softens the tapered stripe as a pixel grows wider than a ray.
func (paint *finPaint) Within(p maths.Vec, footprint float64) maths.Light {
	fade := texture.Detail(footprint, paint.width*3)
	if fade == 0 || paint.width <= 0 {
		return paint.base
	}
	strength := 0.
	for _, line := range paint.rays {
		local := p.Sub(line.start)
		t := local.Dot(line.axis) * line.inverse
		if t < 0 || t > 1 {
			continue
		}
		offset := local.Sub(line.axis.Scale(t))
		depth := offset.Dot(line.normal)
		if math.Abs(depth) > paint.width {
			continue
		}
		d := offset.Sub(line.normal.Scale(depth)).Len()
		r := paint.width * (1 - .68*t)
		strength = max(strength, 1-maths.Smooth(.25*r, r, d))
	}
	return paint.base.Scale(1 - .38*fade*strength)
}
