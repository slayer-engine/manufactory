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

// femalePelvicCuff carries the complete lower pubic skin below the trunk
// before the two thigh surfaces branch. The anterior part remains ordered
// by height so its relief cannot turn into an overlapping flap.
func (model *humanMesh) femalePelvicCuff(root [2][]int, form VulvarForm) [2][]int {
	const rows = 28
	var joins [humanAround]skinJoin
	for i, index := range root[0] {
		point := model.vertices[index].point
		above := model.vertices[root[1][i]].point
		angle := 2 * math.Pi * float64(i) / humanAround
		front := maths.Smooth(.51, .99, math.Cos(angle))
		mons := front * bell(point.X/.071)
		lobes := bell((math.Abs(point.X)-.012)/.010) * form.OuterFullness
		cleft := bell(point.X / .0063)
		drop := .020 + .027*mons + front*(.0030*lobes-.0024*cleft)
		lower := maths.V(point.X*(1-.026*(1-mons)), point.Y-drop, point.Z-.020*mons)
		incoming := point.Sub(above)
		tangent := incoming.Scale(-drop / incoming.Y)
		leaving := maths.V(1.3*(lower.X-point.X), -drop, -.032*mons)
		joins[i] = skinJoin{point, tangent, lower, leaving}
	}
	previous, rim := root[1], root[0]
	for row := 1; row <= rows; row++ {
		share := float64(row) / rows
		// The pad reaches the unaltered trunk and femoral rows with
		// zero slope. A plain sine would put a ridge on the upper seam.
		round := math.Sin(math.Pi * share)
		next := make([]int, len(rim))
		for i, join := range joins {
			point := join.at(share)
			angle := 2 * math.Pi * float64(i) / humanAround
			front := maths.Smooth(.70, .985, math.Cos(angle))
			padding := .0062 * front * bell(point.X/.049) * round * round
			point.Z += padding + front*maths.Smooth(0, .29, share)*form.relief(point)
			source := model.vertices[root[0][i]]
			chart := source.chart.Add(point.Sub(source.point))
			next[i] = model.add(humanVertex{point: point, chart: mixPoint(chart, point, share),
				weights: source.weights})
		}
		model.connect(next, rim)
		previous, rim = rim, next
	}
	return [2][]int{rim, previous}
}

// femaleSaddle follows the underside of the pubis before curving back
// into the perineum. Its anterior tangent follows the trunk skin.
func femaleSaddle(front, back maths.Vec, share float64) maths.Vec {
	point := mixPoint(front, back, maths.Smooth(0, 1, share))
	point.Y -= .013 * math.Sin(math.Pi*share)
	return point
}

func (model *humanMesh) thighBoundary(trunk [2][]int, bridge []int, side humanSide) skinBoundary {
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

// relief shapes both labial pairs and retains a continuous floor at the
// vestibular recesses. The calling chart determines the direction.
func (form VulvarForm) relief(point maths.Vec) float64 {
	x, y, z := point.X, point.Y, point.Z
	if y <= .713 || y >= .844 || math.Abs(x) >= .064 || z <= -.081 {
		return 0
	}
	// Arc distance follows the shape down from the mons and back across
	// its underside. Both trunk and thigh charts use the same distance.
	course := .810 - y + .61*(.109-z)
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
	return window * (folds + hood + glans + perineum + analRelief - urethra - introitus)
}

func (form VulvarForm) underside(point maths.Vec, share float64) maths.Vec {
	point.Y -= form.relief(point) * maths.Smooth(.04, .26, share) *
		(1 - maths.Smooth(.72, .96, share))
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

func (model *humanMesh) shapeFemaleAdductors(first int) {
	for i := first; i < len(model.vertices); i++ {
		vertex := &model.vertices[i]
		if vertex.site.part == legPart {
			vertex.point = femaleAdductor(vertex.point, vertex.site.side)
			vertex.chart = vertex.point
		}
	}
}
