package primates

import (
	"math"

	"github.com/janearc/slayer/bioforms/skeleton"
	"github.com/janearc/slayer/maths"
)

type tissueMotion struct {
	gravity, shoulder float64
	side              int
}

func (anatomy humanAnatomy) chest(angle, y float64) (maths.Vec, maths.Vec, tissueMotion) {
	wall, chart := anatomy.torso.wall(angle, y)
	if y < 1.055 || y > 1.36 {
		return wall, chart, tissueMotion{}
	}
	if anatomy.spec.Anatomy == MaleAnatomy {
		return anatomy.pectoral(wall, chart, angle)
	}
	angle = math.Remainder(angle, 2*math.Pi)
	wall, motion := anatomy.breastWall(wall, chart, angle)
	side, _, sign := anatomy.torso.side(chart.X)
	cx, cy := anatomy.torso.landmarks(side)
	front := maths.Smooth(-.15, .67, math.Cos(angle))
	height := anatomy.areolarHeight(side, chart, cx, cy, sign, front)
	if height > 0 {
		// Place areolar relief relative to the local tissue, including the
		// rounded pole, rather than to an analytical chest-wall normal.
		const step = .0002
		angleBefore, angleAfter := anatomy.breastAt(angle-step, y), anatomy.breastAt(angle+step, y)
		lower, upper := anatomy.breastAt(angle, y-step), anatomy.breastAt(angle, y+step)
		normal := angleAfter.Sub(angleBefore).Cross(upper.Sub(lower)).Unit()
		wall = wall.Add(normal.Scale(height))
	}
	return wall, chart, motion
}

func (anatomy humanAnatomy) breastAt(angle, y float64) maths.Vec {
	wall, chart := anatomy.torso.wall(angle, y)
	point, _ := anatomy.breastWall(wall, chart, angle)
	return point
}

func (anatomy humanAnatomy) breastWall(wall, chart maths.Vec, angle float64) (maths.Vec, tissueMotion) {
	side, _, sign := anatomy.torso.side(chart.X)
	cx, cy := anatomy.torso.landmarks(side)
	sine, cosine := math.Sincos(angle)
	ax, y := math.Abs(chart.X), chart.Y
	front := maths.Smooth(-.15, .67, cosine)
	share := maths.Smooth(.004, .063, ax) * front
	high := maths.Smooth(-.035, .077, y-cy)
	// The superficial upper fan drifts towards the axilla. Along the lower
	// margin the root turns up away from the sagittal meridian. Its
	// rising ramp preserves room for the projection and vertical travel.
	across := (ax - cx - .020*high) / side.Width
	returnY := cy - .086 - .15*(side.Projection-.060) +
		.015*(1-bell(across/.72)) + .006*math.Tanh(across)
	returnSpan := .079 + .21*(side.Projection-.060)
	rise := maths.Smooth(returnY, returnY+returnSpan, y)
	fall := 1 - maths.Smooth(cy-.025, cy+.111, y)
	lateral := bell(across / mix(.78, 1.14, high))
	pole := rise * fall * lateral
	fan := .24 * bell((ax-cx-.018)/(1.13*side.Width)) *
		bell((y-cy-.042)/.065) * maths.Smooth(returnY+.010, cy+.012, y) *
		(1 - maths.Smooth(1.325, 1.360, y))
	reach := side.Projection * (pole + fan) * share
	normal := maths.V(.37*sine, -.025*(1-high), .91*cosine+.09).Unit()
	wall = wall.Add(normal.Scale(reach))
	mobile := pole * share * (1 - .67*high)
	drop := side.Projection * (.112 + .235*anatomy.torso.Compliance) *
		anatomy.torso.Gravity * (1 + .20*(anatomy.torso.AgeYears-38)/42)
	drop = math.Min(drop, .31*returnSpan)
	wall.Y -= drop * mobile
	index := 0
	if sign < 0 {
		index = 1
	}
	return wall, tissueMotion{
		gravity:  drop * mobile,
		shoulder: .025 * share * (fan + .23*pole) * maths.Smooth(.065, .145, ax),
		side:     index,
	}
}

// pectoral carries the clavicular and sternocostal heads over the rib cage,
// then narrows the lateral mass toward its upper-arm attachment.
func (anatomy humanAnatomy) pectoral(wall, chart maths.Vec, angle float64) (maths.Vec, maths.Vec, tissueMotion) {
	side, _, sign := anatomy.torso.side(chart.X)
	x, y := math.Abs(chart.X), chart.Y
	cx, cy := anatomy.torso.landmarks(side)
	sine, cosine := math.Sincos(angle)
	front := maths.Smooth(-.10, .76, cosine)
	root := front * maths.Smooth(.009, .043, x) * (1 - maths.Smooth(1.328, 1.359, y))
	abdominalEdge := cy - .037 + .21*(x-cx)
	sternoCostal := maths.Smooth(abdominalEdge, abdominalEdge+.034, y) *
		(1 - maths.Smooth(1.248, 1.319, y)) * bell((x-cx)/(.77*side.Width))
	clavicular := bell((x-cx-.013)/(.89*side.Width)) * bell((y-(1.312-.26*x))/.041)
	axillaryFold := bell((x-.141)/.028) * bell((y-1.249-.23*(x-.141))/.046)
	projection := side.Projection * (.40*sternoCostal + .17*clavicular + .24*axillaryFold) * root
	normal := maths.V(.51*sine, 0, .92*cosine+.08).Unit()
	relief := anatomy.areolarHeight(side, chart, cx, cy, sign, front)
	wall = wall.Add(normal.Scale(projection + relief))
	index := 0
	if sign < 0 {
		index = 1
	}
	return wall, chart, tissueMotion{shoulder: .013 * root * axillaryFold, side: index}
}

func (anatomy humanAnatomy) areolarHeight(side Side, chart maths.Vec, cx, cy, sign, front float64) float64 {
	u := (math.Abs(chart.X) - cx) / side.AreolaRadius
	v := (chart.Y - cy + .008) / (.93 * side.AreolaRadius)
	radius := math.Hypot(u, v)
	if radius >= 1.75 || front == 0 {
		return 0
	}
	papilla, tubercle := anatomy.torso.relief(side, u, v, sign)
	return front * (1 - maths.Smooth(1.43, 1.75, radius)) *
		(.0016*bell(radius/.77) + side.PapillaProjection*papilla + .00063*tubercle)
}

func (human *Human) moveTissue(pose *skeleton.SkinPose, points []maths.Vec) {
	thorax, _ := pose.Frame("thorax")
	down := maths.YAxis.Neg()
	gravity := down.Sub(thorax.Direction(down))
	var pull [2]maths.Vec
	for i, side := range humanSides {
		frame, _ := pose.Frame(side.name("upper-arm"))
		site := proportionSite{part: armPart, attachment: 1, side: side.sign}
		shoulder := human.spec.measure(side.shoulder(), site)
		elbow := human.spec.measure(side.elbow(), site)
		line := elbow.Sub(shoulder).Unit()
		from := thorax.Direction(line)
		to := frame.Direction(line)
		// Cap travel independently of rotation magnitude and follow the ribs.
		pull[i] = to.Sub(from).Scale(.70)
	}
	scale := human.spec.Stature / humanHeight
	for i, motion := range human.tissue {
		if motion.gravity != 0 || motion.shoulder != 0 {
			offset := gravity.Scale(motion.gravity).Add(pull[motion.side].Scale(motion.shoulder))
			points[i] = points[i].Add(offset.Scale(scale))
		}
	}
}
