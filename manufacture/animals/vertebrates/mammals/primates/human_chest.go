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
	angle = math.Remainder(angle, 2*math.Pi)
	side, _, sign := anatomy.torso.side(chart.X)
	cx, cy := anatomy.torso.landmarks(side)
	sine, cosine := math.Sincos(angle)
	front := maths.Smooth(-.15, .67, cosine)
	share := maths.Smooth(.007, .053, math.Abs(chart.X)) * front
	ax := math.Abs(chart.X)
	high := maths.Smooth(-.035, .077, y-cy)
	// The superficial upper fan drifts towards the axilla. Along the lower
	// margin the root turns up away from the sagittal meridian.
	across := (ax - cx - .020*high) / side.Width
	returnY := cy - .069 - .18*(side.Projection-.060) +
		.020*(1-bell(across/.68)) + .008*math.Tanh(across)
	rise := maths.Smooth(returnY, returnY+.053, y)
	fall := 1 - maths.Smooth(cy-.011, cy+.118, y)
	lateral := bell(across / mix(.67, 1.13, high))
	pole := rise * fall * lateral
	fan := .28 * bell((ax-cx-.021)/(.95*side.Width)) *
		bell((y-cy-.046)/.057) * maths.Smooth(returnY, cy+.014, y)
	reach := side.Projection * (pole + fan) * share
	normal := maths.V(.44*sine, -.07*(1-high), .86*cosine+.14).Unit()
	wall = wall.Add(normal.Scale(reach))
	mobile := pole * share * (1 - .67*high)
	drop := side.Projection * (.14 + .29*anatomy.torso.Compliance) *
		anatomy.torso.Gravity * (1 + .20*(anatomy.torso.AgeYears-38)/42)
	wall.Y -= drop * mobile
	wall = wall.Add(normal.Scale(anatomy.areolarHeight(side, chart, cx, cy, sign, front)))
	index := 0
	if sign < 0 {
		index = 1
	}
	return wall, chart, tissueMotion{
		gravity:  drop * mobile,
		shoulder: .025 * share * (fan + .23*pole) * maths.Smooth(.065, .145, ax),
		side:     index,
	}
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
