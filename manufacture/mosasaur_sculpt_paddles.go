package manufacture

import (
	"math"

	"github.com/janearc/slayer/kernel/maths"
)

const (
	paddleSocketBlend    = .055
	paddleOutlineSamples = 512
)

// sculptPaddle samples the same span, chord and thickness profile as
// the loft. Radii of the star-shaped outline are tabulated once.
type sculptPaddle struct {
	radius [paddleOutlineSamples]float64
	plan   skinPlan
	frame  skinFrame
	scale  float64
}

// sculptPaddles tabulates all four limb paddles for voxel sculpting.
func sculptPaddles() []sculptPaddle {
	leaves := make([]sculptPaddle, 0, 4)
	for _, limb := range skinLimbs {
		plan := skinPaddlePlan(limb)
		radius := paddleOutlineRadii(plan)
		for _, side := range []float64{-1, 1} {
			leaves = append(leaves, sculptPaddle{radius, plan, skinLimbFrame(limb, side, 0), limb.scale})
		}
	}
	return leaves
}

// paddleOutlineRadii samples the radial edge distance of plan around its interior centre.
func paddleOutlineRadii(plan skinPlan) [paddleOutlineSamples]float64 {
	outline := plan.curve()
	var radius [paddleOutlineSamples]float64
	for i := range radius {
		angle := 2 * math.Pi * float64(i) / paddleOutlineSamples
		da, db := math.Cos(angle), math.Sin(angle)
		for j, from := range outline {
			to := outline[(j+1)%len(outline)]
			a, b := from.a-plan.centre.a, from.b-plan.centre.b
			ea, eb := to.a-from.a, to.b-from.b
			determinant := da*eb - db*ea
			if math.Abs(determinant) < 1e-12 {
				continue
			}
			edge := (a*db - b*da) / determinant
			reach := (a*eb - b*ea) / determinant
			if edge >= 0 && edge <= 1 && reach > 0 {
				radius[i] = reach
				break
			}
		}
	}
	return radius
}

// join smoothly blends the paddle implicit surface into distance at point.
func (paddle sculptPaddle) join(distance float64, point maths.Vec) float64 {
	offset := point.Sub(paddle.frame.origin)
	if math.Abs(offset.X) >= .95*paddle.scale || point.Z*paddle.frame.origin.Z <= 0 {
		return distance
	}
	span, chord, normal := offset.Dot(paddle.frame.ex), offset.Dot(paddle.frame.ey), offset.Dot(paddle.frame.ez)
	if span < -.08 || span > 1.88*paddle.scale || math.Abs(chord) > .49*paddle.scale ||
		math.Abs(normal) > .20*paddle.scale {
		return distance
	}
	a, b := chord-paddle.plan.centre.a, span-paddle.plan.centre.b
	angle := math.Atan2(b, a) / (2 * math.Pi)
	sample := (angle - math.Floor(angle)) * paddleOutlineSamples
	index := int(sample)
	i := index % paddleOutlineSamples
	blend := sample - float64(index)
	edge := paddle.radius[i]*(1-blend) + paddle.radius[(i+1)%paddleOutlineSamples]*blend
	reach := math.Hypot(a, b)
	thickness := paddle.plan.thickness(chord, span, reach/edge)
	// Leave a rounded 9 mm radius under the last thin rim so the
	// voxel lattice still samples a paddle held oblique to its cells.
	leaf := max(reach-edge, math.Abs(normal)-math.Hypot(thickness, .009*paddle.scale))
	overlap := max(0, paddleSocketBlend-math.Abs(distance-leaf))
	return min(distance, leaf) - overlap*overlap/(4*paddleSocketBlend)
}

// sculptPaddleCoat continues the body's countershading onto each paddle,
// then uses the local dorsal and ventral faces as they peel away.
func sculptPaddleCoat(point maths.Vec, body maths.Light) maths.Light {
	if math.Abs(point.Z) < .35 {
		return body
	}
	side := math.Copysign(1, point.Z)
	for _, limb := range skinLimbs {
		if math.Abs(point.X-limb.root.X) > .97*limb.scale {
			continue
		}
		frame := skinLimbFrame(limb, side, 0)
		delta := point.Sub(frame.origin)
		span := delta.Dot(frame.ex)
		share := delta.Dot(frame.ez) * side / (.066 * limb.scale)
		top := skinDorsalColour.Scale(.88).Add(skinFlankColour.Scale(.12))
		bottom := skinBellyColour.Scale(.62).Add(skinFlankColour.Scale(.38))
		dorsal := maths.Smooth(-.29, .38, share)
		paddle := bottom.Scale(1 - dorsal).Add(top.Scale(dorsal))
		blend := maths.Smooth(.35, .71, math.Abs(point.Z)) * maths.Smooth(.15, .48, span)
		return body.Scale(1 - blend).Add(paddle.Scale(blend))
	}
	return body
}
