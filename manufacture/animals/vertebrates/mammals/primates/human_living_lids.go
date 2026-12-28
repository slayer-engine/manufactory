package primates

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// The lids of an adult to be seen close. The plain face stands eight
// millimetres ahead of the eye at both its corners, and drops to them in a
// pit. Here the skin round the opening is drawn in to meet the lid's edge,
// and that edge has a thickness.
//
// Every skin point keeps its place in the paint chart, so that lips, lids and
// freckles stay where they were painted. Only where it stands is moved.

const (
	// lidSamples is how many places round the opening are held.
	lidSamples = 128
	// lidRoom is how far the lid's inner edge rides over the eye, in metres.
	// The plain face leaves a millimetre more, for the cornea to turn under;
	// a living lid is pushed out by it instead, as lidTurns.carry has it.
	lidRoom = .00012
)

// lidShape is the left eye's opening in the paint chart, and how far each
// place of its edge moves from there. The right eye is its mirror.
type lidShape struct {
	rest  [lidSamples]maths.Vec
	shift [lidSamples]maths.Vec
	eyes  LivingEyes
}

// newLidShape draws the opening for a pair of living eyes.
func newLidShape(eyes LivingEyes) *lidShape {
	shape := &lidShape{eyes: eyes}
	orbit := humanSides[0].orbit()
	for i := range lidSamples {
		angle := 2 * math.Pi * float64(i) / lidSamples
		old := orbit.lidPosition(angle)
		old.Z = eyelidSkin(old.X, old.Y).Z
		shape.rest[i] = maths.V(old.X, old.Y, 0)
		shape.shift[i] = shape.outer(angle).Sub(old)
	}
	return shape
}

// inner is where the lid's inner edge rests on the wet eye, at an angle round
// the opening from the outer corner over the top.
func (shape *lidShape) inner(angle float64) maths.Vec {
	sine, cosine := math.Sincos(angle)
	span := math.Max(0, 1-cosine*cosine)
	line := eyeHeight + lidSlant*cosine
	y := line - .00455*math.Pow(span, .72)*(1+.31*cosine)
	if sine >= 0 {
		// a drooping lid falls furthest toward the temple
		hood := shape.eyes.Droop * (.24 + .20*maths.Smooth(-.1, .9, cosine))
		y = line + .00465*math.Sqrt(span)*(1-.45*cosine)*(1-hood)
	}
	offset := lidHalfWidth*cosine - lidMedialShift*cosine*cosine
	radius := math.Hypot(offset, (y-eyeHeight)/globeHeight)
	// the inner corner stands a little forward of the plain face's, with the
	// pink flesh in it
	depth := lidSeat(radius, offset, lidRoom, radialGlobe) +
		.0008*maths.Smooth(.55, 1, -cosine)
	return maths.V(eyeHalfSpacing+offset, y, depth)
}

// outer is the lid's outer edge, a lid's thickness out from the inner one and
// a little back from the opening. The lashes grow from it.
func (shape *lidShape) outer(angle float64) maths.Vec {
	sine, cosine := math.Sincos(angle)
	open := math.Sqrt(math.Max(0, 1-cosine*cosine))
	thick := shape.eyes.Lid * (.42 + .58*open)
	away := maths.V(.30*cosine*cosine*cosine, .46*math.Copysign(open, sine), .90)
	return shape.inner(angle).Add(away.Scale(thick))
}

// lidReach is how far from the opening's edge the skin is drawn with it: up
// to the fold of the lid, down to the cheek, and well out past the corners.
const (
	lidReachUp      = .0092
	lidReachDown    = .0115
	lidReachNose    = .0200
	lidReachTemple  = .0210
	lidReachFurther = .0220 // past every one of them
)

// near is how far a chart point on the left is from the opening's edge, and
// what the edge does beside it. The shift is a mean over the edge, wider the
// farther off the point is. The nearest place alone would not do: past each
// corner of a many-sided edge it stands still, and the skin came out ribbed.
func (shape *lidShape) near(x, y float64) (away float64, shift maths.Vec) {
	var fars [lidSamples]float64
	away = math.Inf(1)
	for i, from := range shape.rest {
		to := shape.rest[(i+1)%lidSamples]
		dx, dy := to.X-from.X, to.Y-from.Y
		along := ((x-from.X)*dx + (y-from.Y)*dy) / (dx*dx + dy*dy)
		along = math.Max(0, math.Min(1, along))
		away = math.Min(away, math.Hypot(x-from.X-along*dx, y-from.Y-along*dy))
		fars[i] = math.Hypot(x-from.X, y-from.Y)
	}
	const sharp, spread = .0003, .45 // the mean's width, at the edge and off it
	width := sharp + spread*away
	var total float64
	for i, far := range fars {
		weight := math.Exp((away*away - far*far) / (2 * width * width))
		shift, total = shift.Add(shape.shift[i].Scale(weight)), total+weight
	}
	return away, shift.Scale(1 / total)
}

// reachAt is how far the pull of the edge goes toward a chart point.
func reachAt(x, y float64) float64 {
	dx, dy := x-eyeHalfSpacing, y-eyeHeight
	level := math.Abs(dx) / math.Hypot(dx, 1.5*dy+1e-9)
	level = maths.Smooth(.50, .98, level)
	upright, across := lidReachUp, lidReachNose
	if dy < 0 {
		upright = lidReachDown
	}
	if dx > 0 {
		across = lidReachTemple
	}
	return mix(upright, across, level)
}

// moved is how far the skin at a chart point is drawn to meet the lid's edge.
func (shape *lidShape) moved(chart maths.Vec) maths.Vec {
	x := math.Abs(chart.X)
	if chart.Z < 0 || math.Abs(x-eyeHalfSpacing) > lidHalfWidth+lidReachFurther ||
		math.Abs(chart.Y-eyeHeight) > .030 {
		return maths.Vec{}
	}
	away, shift := shape.near(x, chart.Y)
	pull := 1 - maths.Smooth(0, reachAt(x, chart.Y), away)
	// the two eyes' pulls die away before they meet, or they pinch the bridge
	// of the nose between them into a blade
	pull *= maths.Smooth(.0015, .0110, x)
	if chart.X < 0 {
		shift.X = -shift.X
	}
	eased := socketEase(x, chart.Y) * (1 - pull)
	return shift.Scale(pull).Add(maths.V(0, 0, eased))
}

// socketEase is how far a living face's skin stands ahead of the plain one's
// round the eye, away from the lids' edge. The plain face carries its lid fold
// and its lower roll in this skin, and joins it to the brow and the cheek in
// three millimetres; close to, those are creases tight enough to glint. Here
// the skin is laid plain, and the join is eased.
func socketEase(x, y float64) float64 {
	const join, near, far = .0075, .016, .029
	across, height := x-eyeHalfSpacing, y-eyeHeight
	radius := math.Hypot(across, height/globeHeight)
	if radius >= far {
		return 0
	}
	ring := headSection(y)
	cosine := math.Sqrt(math.Max(0, 1-x*x/(ring.w*ring.w)))
	wall, face := faceWall(ring, x, cosine)
	if !face {
		return 0
	}
	reach := radius / .0146
	cover := eyeDepth + globeRadius + cornealBulge + .00065 - .0074*reach*reach
	meet := math.Max(0, join-math.Abs(wall-cover)) / join
	laid := math.Max(wall, cover) + .25*join*meet*meet
	laid = mix(wall, laid, 1-maths.Smooth(near, far, radius))
	return laid - orbitalDepth(wall, x, y)
}

// lidHold is how much of each lid's turn a skin point takes, and the side
// whose eye it turns about: one for the left, minus one for the right.
type lidHold struct{ upper, lower, side float64 }

// holdAt is how the skin at a chart point goes with the lids. The corners
// stay where they are.
func (shape *lidShape) holdAt(chart maths.Vec) lidHold {
	x := math.Abs(chart.X)
	if chart.Z < 0 || math.Abs(x-eyeHalfSpacing) > lidHalfWidth+.004 ||
		math.Abs(chart.Y-eyeHeight) > lidReachFurther {
		return lidHold{}
	}
	away, _ := shape.near(x, chart.Y)
	return lidHoldAt(x, chart.Y, away, chart.X)
}

// lidHoldAt is holdAt with the distance to the edge known.
func lidHoldAt(x, y, away, signed float64) lidHold {
	across := (x - eyeHalfSpacing) / lidHalfWidth
	span := math.Sqrt(math.Max(0, 1-across*across))
	hold := lidHold{side: math.Copysign(1, signed)}
	if y >= eyeHeight+lidSlant*across {
		hold.upper = span * (1 - maths.Smooth(0, .0125, away))
	} else {
		hold.lower = span * (1 - maths.Smooth(0, .0135, away))
	}
	return hold
}

// lidRings are the corners of one eye's lids, in order round the opening: the
// outer edge where the lashes are, and the inner one that touches the eye.
// Angles is where round the opening each stands.
type lidRings struct {
	outer, inner []int
	angles       []float64
}

// renumbered is the rings with each corner at its new number.
func (rings lidRings) renumbered(numbers []int) lidRings {
	made := lidRings{angles: rings.angles}
	for i, outer := range rings.outer {
		made.outer = append(made.outer, numbers[outer])
		made.inner = append(made.inner, numbers[rings.inner[i]])
	}
	return made
}

// The rows of a living lid, from the face's opening to the outer edge, and
// over the edge to the inner one.
const (
	lidSkinRows, lidEdgeRows = 24, 5
	// lashRows is how many of the last skin rows carry lashes: together they
	// are three quarters of a millimetre wide.
	lashRows = 3
	// lidChartStep is how far each row of the edge is set inside the opening
	// in the paint chart, in metres, which is how its paint knows it is wet.
	lidChartStep = .00024
)

// livingLids lofts one eye's lids and keeps their edges.
func (orbit eyeOrbit) livingLids(model *humanMesh, rim []int, shape *lidShape) (lidMargin, lidRings) {
	angles := make([]float64, len(rim))
	edges := make([]maths.Vec, len(rim))
	for i, index := range rim {
		chart := model.vertices[index].chart
		dx := orbit.side.sign*chart.X - eyeHalfSpacing
		angles[i] = math.Atan2((chart.Y-eyeHeight)/.020, dx/.025)
		edge := humanSides[0].orbit().lidPosition(angles[i])
		edges[i] = orbit.side.at(edge.X, edge.Y, 0)
	}
	var margin lidMargin
	previous := rim
	for row := 1; row <= lidSkinRows; row++ {
		share := 1 - math.Pow(1-float64(row)/lidSkinRows, 1.5)
		next := make([]int, len(rim))
		for i, index := range rim {
			at := mixPoint(model.vertices[index].chart, edges[i], share)
			chart := eyelidSkin(at.X, at.Y)
			next[i] = model.headVertex(chart, fixedWeight("head"))
		}
		if row == lidSkinRows-lashRows+1 {
			margin.first = len(model.faces)
		}
		model.connect(previous, next)
		previous = next
	}
	margin.end = len(model.faces)
	rings := lidRings{outer: previous, angles: angles}
	rings.inner = orbit.lidEdge(model, previous, angles, shape)
	return margin, rings
}

// lidEdge turns the skin over the lid's edge, down to where it rests on the
// eye, and shuts it behind. It returns the ring that rests on the eye.
func (orbit eyeOrbit) lidEdge(model *humanMesh, outer []int, angles []float64,
	shape *lidShape,
) []int {
	place := func(at, chart maths.Vec, hold lidHold) int {
		index := model.headVertex(chart, fixedWeight("head"))
		model.vertices[index].point = headPosition(at)
		model.vertices[index].lid, model.vertices[index].set = hold, true
		return index
	}
	mirror := func(at maths.Vec) maths.Vec { return orbit.side.at(at.X, at.Y, at.Z) }
	var rest []int
	previous := outer
	for row := 1; row <= lidEdgeRows; row++ {
		share := float64(row) / lidEdgeRows
		next := make([]int, len(outer))
		for i, angle := range angles {
			from, to := shape.outer(angle), shape.inner(angle)
			// the edge is flat with a rounded lip, not a knife
			at := mixPoint(from, to, share)
			sine, cosine := math.Sincos(angle)
			lip := .16 * shape.eyes.Lid * math.Sin(math.Pi*math.Sqrt(share))
			at = at.Add(maths.V(-.25*cosine, -.7*sine, .65).Scale(lip))
			chart := model.vertices[outer[i]].chart
			inward := maths.V(-orbit.side.sign*cosine, -sine, 0)
			chart = chart.Add(inward.Scale(lidChartStep * float64(row)))
			next[i] = place(mirror(at), chart, model.vertices[outer[i]].lid)
		}
		model.connect(previous, next)
		previous, rest = next, next
	}
	orbit.lidBack(model, rest, place)
	return rest
}

// lidBack runs the skin in behind the lid, under the eye's surface, and closes
// it out of sight.
func (orbit eyeOrbit) lidBack(model *humanMesh, rest []int,
	place func(at, chart maths.Vec, hold lidHold) int,
) {
	const buried = .0016 // under the eye's surface, in metres
	behind := make([]int, len(rest))
	for i, index := range rest {
		vertex := model.vertices[index]
		centre := headPosition(orbit.centre)
		out := vertex.point.Sub(centre)
		at := centre.Add(out.Scale(1 - buried/out.Len()))
		at.Y -= centre.Y - orbit.centre.Y // place lifts it again
		behind[i] = place(at, vertex.chart, vertex.lid)
	}
	model.connect(rest, behind)
	pole := orbit.centre.Add(maths.ZAxis.Scale(-.014))
	model.cap(behind, place(pole, pole, lidHold{}))
}
