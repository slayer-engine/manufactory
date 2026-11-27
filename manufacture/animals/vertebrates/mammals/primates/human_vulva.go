package primates

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
)

// VulvarForm varies outer and inner labial fullness independently. Zero
// fullness uses the authored reference ratio of 1. Asymmetry changes the
// relative fullness of the two sides, with positive values favouring +X.
type VulvarForm struct {
	OuterFullness, InnerFullness, Asymmetry float64
}

func (form VulvarForm) resolved() (VulvarForm, error) {
	if form.OuterFullness == 0 {
		form.OuterFullness = 1
	}
	if form.InnerFullness == 0 {
		form.InnerFullness = 1
	}
	if !between(form.OuterFullness, .72, 1.32) ||
		!between(form.InnerFullness, .65, 1.50) ||
		!between(form.Asymmetry, -.25, .25) {
		return VulvarForm{}, fmt.Errorf("adult human: vulvar form outside authored range")
	}
	return form, nil
}

func femalePubicAngle(angle, y float64) float64 {
	if y >= .935 {
		return angle
	}
	fromFront := math.Remainder(angle, 2*math.Pi)
	support := (1 - maths.Smooth(0, .30, math.Abs(fromFront))) *
		(1 - maths.Smooth(.852, .935, y))
	return angle - .40*fromFront*support
}

// femalePubicPad carries the lower pubic skin below the pelvic frame.
// The pad tapers into the inguinal skin before it meets the thigh roots.
func femalePubicPad(point, chart maths.Vec, angle float64) (maths.Vec, maths.Vec) {
	if chart.Y >= .932 {
		return point, chart
	}
	front := maths.Smooth(.73, .972, math.Cos(angle))
	across := chart.X / .067
	fill := front * bell(across) * (1 - maths.Smooth(.804, .931, chart.Y))
	point.Y -= .037 * fill
	point.Z += .0056 * fill
	return point, mixPoint(chart, point, fill)
}

// femaleSaddle follows the underside of the pubis before curving back
// into the perineum. Its anterior tangent follows the trunk skin.
func femaleSaddle(front, back maths.Vec, share float64) maths.Vec {
	point := mixPoint(front, back, maths.Smooth(0, 1, share))
	point.Y -= .027 * math.Sin(math.Pi*share)
	return point
}

func (model *humanMesh) thighBoundary(trunk [][]int, bridge []int, side humanSide) skinBoundary {
	const half = humanAround / 2
	var boundary skinBoundary
	lateral := side.at(1, 0, 0)
	for i := 0; i <= half; i++ {
		column := half - i
		if side.sign < 0 {
			column = (humanAround - i) % humanAround
		}
		index := trunk[0][column]
		root := model.vertices[index].point
		above := model.vertices[trunk[1][column]].point
		down := root.Sub(above).Unit()
		saddle := 1 - maths.Smooth(.002, .034, math.Abs(root.X))
		boundary.append(index, mixPoint(down, lateral, saddle))
	}
	for i := range bridge {
		vertex := i
		if side.sign < 0 {
			vertex = len(bridge) - i - 1
		}
		boundary.append(bridge[vertex], lateral)
	}
	return boundary
}

// surface shapes both labial pairs across the front and underside of the
// pubic skin. It preserves a continuous floor at the vestibular recesses.
func (form VulvarForm) surface(point maths.Vec) maths.Vec {
	x, y, z := point.X, point.Y, point.Z
	if y <= .713 || y >= .844 || math.Abs(x) >= .064 || z <= -.081 {
		return point
	}
	// Arc distance follows the shape down from the mons and back across
	// its underside. Both trunk and thigh charts use the same distance.
	course := .823 - y + .67*(.113-z)
	window := maths.Smooth(.713, .741, y) * (1 - maths.Smooth(.812, .844, y)) *
		(1 - maths.Smooth(.037, .064, math.Abs(x))) * maths.Smooth(-.081, -.073, z)
	folds := form.labialFolds(x, course)
	hoodSpan := bell((course - .029) / .013)
	hood := .0022 * hoodSpan * bell((math.Abs(x)-.0044)/.0050)
	glans := .0018 * bell(x/.0035) * bell((course-.040)/.0068)
	// Broad, shallow recesses give the closed vestibule anatomical scale.
	urethra := .0007 * bell(x/.0028) * bell((course-.052)/.0049)
	introitus := .0014 * bell(x/.0046) * bell((course-.074)/.010)
	perineum := .0015 * bell(x/.0095) * bell((course-.109)/.022)
	analRelief := -.0024 * bell(x/.0064) * bell((z+.056)/.0090)
	depth := window * (folds + hood + glans + perineum + analRelief - urethra - introitus)
	// Anterior folds face forward. Posterior relief follows the underside
	// of the saddle into the perineum.
	forward := .921 * maths.Smooth(.018, .110, z)
	point.Y -= math.Sqrt(1-forward*forward) * depth
	point.Z += forward * depth
	return point
}

func (form VulvarForm) labialFolds(x, course float64) float64 {
	outerLength := maths.Smooth(.003, .032, course) * (1 - maths.Smooth(.077, .111, course))
	innerLength := maths.Smooth(.027, .046, course) * (1 - maths.Smooth(.078, .097, course))
	outerAxis := .0105 + .0020*bell((course-.049)/.028)
	innerAxis := .0039 + .0015*bell((course-.058)/.023)
	var outer, inner [2]float64
	for i, side := range humanSides {
		asymmetry, across := form.Asymmetry*side.sign, x*side.sign
		outer[i] = .0131 * form.OuterFullness * (1 + .70*asymmetry) *
			bell((across-outerAxis)/.0151)
		inner[i] = .0038 * form.InnerFullness * (1 + asymmetry) *
			bell((across-innerAxis)/.0037)
	}
	// Neighboring outer folds nearly meet along a rounded skin seam.
	// Inner relief is more visible where the outer pads are less full.
	margin := 1 - maths.Smooth(.009, .019, math.Abs(x))
	envelope := outerLength * roundedContact(outer[0], outer[1], .0020)
	innerRelief := roundedContact(inner[0], inner[1], .0004) * innerLength * margin
	return envelope + innerRelief*(1-.58*outerLength*maths.Smooth(.75, 1.15, form.OuterFullness))
}

func roundedContact(left, right, radius float64) float64 {
	overlap := math.Max(0, 1-math.Abs(left-right)/radius)
	return math.Max(left, right) + .25*radius*overlap*overlap
}

func femaleAdductor(point maths.Vec, side float64) maths.Vec {
	across := side * point.X
	if across <= 0 || across >= .055 || point.Y <= .690 || point.Y >= .783 {
		return point
	}
	medial := 1 - maths.Smooth(.018, .055, across)
	level := maths.Smooth(.690, .738, point.Y) * (1 - maths.Smooth(.751, .783, point.Y))
	span := .0064 * medial * level * bell((point.Z-.027)/.081)
	// The medial thigh stays on its side of the saddle and retains a
	// separate contour below it. The rounded labial contour lies forward.
	limit := .59 * across
	point.X -= side * limit * (-math.Expm1(-span / limit))
	return point
}

func (model *humanMesh) shapeFemaleSaddle(trunk [][]int, first int, form VulvarForm) {
	apply := func(index int) {
		vertex := &model.vertices[index]
		point := vertex.point
		if vertex.site.part == legPart {
			point = femaleAdductor(point, vertex.site.side)
		}
		point = form.surface(point)
		vertex.chart = vertex.chart.Add(point.Sub(vertex.point))
		vertex.point = point
	}
	for _, row := range trunk {
		for _, index := range row {
			apply(index)
		}
	}
	for i := first; i < len(model.vertices); i++ {
		apply(i)
	}
}
