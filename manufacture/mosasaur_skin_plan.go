package manufacture

import (
	"math"

	"github.com/janearc/slayer/kernel/maths"
)

// skinPlanPoint is a point of a flat outline: a is across the chord, b
// is along the span or height.
type skinPlanPoint struct{ a, b float64 }

// skinPlan is a thin leaf solid grown from a closed outline. It is
// star-shaped about its centre: every ray from the centre meets the
// outline once. The thickness is greatest at the centre and falls to
// nothing at the outline, so the edge is round.
type skinPlan struct {
	// outline is the control points, in order round the leaf; a smooth
	// closed curve is drawn through them.
	outline []skinPlanPoint
	// centre is the point the leaf is grown outward from.
	centre skinPlanPoint
	// perControl is how many outline samples lie between control points.
	perControl int
	// layers is how many rings lie between the centre and the outline.
	layers int
	// thick is the half-thickness at the centre, in metres.
	thick float64
	// taper scales the thickness at a point of the plan; nil is one.
	taper func(a, b float64) float64
}

// The two exponents of a leaf's thickness profile, (1 - r^2)^q at a
// share r of the way to the outline.
const (
	// skinPlanProfileExponent is q: below one, so the edge is round and
	// not a knife.
	skinPlanProfileExponent = .55
	// skinPlanRimBunch bunches rings toward the outline, where the
	// thickness changes fastest.
	skinPlanRimBunch = 1.6
)

// curve is the closed Catmull-Rom curve through the control points,
// sampled perControl times between each pair.
func (plan skinPlan) curve() []skinPlanPoint {
	count := len(plan.outline)
	samples := make([]skinPlanPoint, 0, count*plan.perControl)
	for i := 0; i < count; i++ {
		before := plan.outline[(i+count-1)%count]
		from := plan.outline[i]
		to := plan.outline[(i+1)%count]
		after := plan.outline[(i+2)%count]
		for step := 0; step < plan.perControl; step++ {
			t := float64(step) / float64(plan.perControl)
			samples = append(samples, skinPlanPoint{
				a: skinCatmull(before.a, from.a, to.a, after.a, t),
				b: skinCatmull(before.b, from.b, to.b, after.b, t)})
		}
	}
	return samples
}

// skinCatmull is the uniform Catmull-Rom spline between two points.
func skinCatmull(before, from, to, after, t float64) float64 {
	squared, cubed := t*t, t*t*t
	return .5 * (2*from + (to-before)*t +
		(2*before-5*from+4*to-after)*squared +
		(3*from-before-3*to+after)*cubed)
}

// thickness is the half-thickness at a share of the way to the outline.
func (plan skinPlan) thickness(a, b, share float64) float64 {
	scale := 1.
	if plan.taper != nil {
		scale = plan.taper(a, b)
	}
	return plan.thick * scale *
		math.Pow(math.Max(0, 1-share*share), skinPlanProfileExponent)
}

// build makes the closed leaf in local coordinates: a and b in the plane
// and the thickness along local z.
func (plan skinPlan) build() skinSolid {
	rim := plan.curve()
	count := len(rim)
	var solid skinSolid
	apexHeight := plan.thickness(plan.centre.a, plan.centre.b, 0)
	solid.points = append(solid.points,
		maths.V(plan.centre.a, plan.centre.b, apexHeight),
		maths.V(plan.centre.a, plan.centre.b, -apexHeight))
	// top and bottom hold the vertex numbers of each layer's two faces;
	// the outermost layer is one ring shared by both.
	top := make([][]int, plan.layers+1)
	bottom := make([][]int, plan.layers+1)
	for layer := 1; layer <= plan.layers; layer++ {
		share := 1 - math.Pow(1-float64(layer)/float64(plan.layers),
			skinPlanRimBunch)
		top[layer] = make([]int, count)
		bottom[layer] = make([]int, count)
		for i, edge := range rim {
			a := plan.centre.a + share*(edge.a-plan.centre.a)
			b := plan.centre.b + share*(edge.b-plan.centre.b)
			height := plan.thickness(a, b, share)
			top[layer][i] = len(solid.points)
			solid.points = append(solid.points, maths.V(a, b, height))
			bottom[layer][i] = top[layer][i]
			if layer < plan.layers {
				bottom[layer][i] = len(solid.points)
				solid.points = append(solid.points, maths.V(a, b, -height))
			}
		}
	}
	for i := 0; i < count; i++ {
		next := (i + 1) % count
		solid.faces = append(solid.faces,
			[3]int{0, top[1][i], top[1][next]},
			[3]int{1, bottom[1][next], bottom[1][i]})
		for layer := 1; layer < plan.layers; layer++ {
			solid.faces = append(solid.faces,
				skinQuad(top, layer, i, next, false)...)
			solid.faces = append(solid.faces,
				skinQuad(bottom, layer, i, next, true)...)
		}
	}
	return solid
}

// skinQuad is the two triangles between a layer and the next, on one
// face of a leaf; the other face runs the other way round.
func skinQuad(rings [][]int, layer, i, next int, reverse bool) [][3]int {
	a, b := rings[layer][i], rings[layer][next]
	c, d := rings[layer+1][i], rings[layer+1][next]
	if reverse {
		return [][3]int{{a, c, b}, {b, c, d}}
	}
	return [][3]int{{a, b, c}, {b, d, c}}
}
