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

// femaleSaddle follows the underside of the pubis first, before curving
// back into the perineum. Its anterior tangent follows the trunk skin.
func femaleSaddle(front, back maths.Vec, share float64) maths.Vec {
	point := mixPoint(front, back, maths.Smooth(0, 1, share))
	point.Y -= .047 * math.Sin(math.Pi*share)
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
		saddle := 1 - maths.Smooth(.002, .057, math.Abs(root.X))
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

// vulvarSurface sculpts both labial pairs on the same saddle as the mons,
// thighs and perineum. The surface remains closed at the vestibular recesses.
func (form VulvarForm) surface(point maths.Vec) maths.Vec {
	x, y, z := point.X, point.Y, point.Z
	if y <= .714 || y >= .824 || math.Abs(x) >= .066 || z <= -.081 || z >= .114 {
		return point
	}
	window := maths.Smooth(.714, .746, y) * (1 - maths.Smooth(.792, .824, y)) *
		(1 - maths.Smooth(.044, .066, math.Abs(x))) *
		maths.Smooth(-.081, -.073, z) * (1 - maths.Smooth(.105, .114, z))
	outer, inner := form.labialFolds(x, z)
	hoodSpan := bell((z - .077) / .013)
	hood := .0022 * hoodSpan * bell((math.Abs(x)-.0044)/.0050)
	glans := .0018 * bell(x/.0035) * bell((z-.066)/.0068)
	// Broad, shallow recesses give the closed vestibule anatomical scale.
	urethra := .0007 * bell(x/.0028) * bell((z-.056)/.0049)
	introitus := .00165 * bell(x/.0046) * bell((z-.033)/.012)
	perineum := .0015 * bell(x/.0095) * bell((z+.004)/.022)
	analRelief := -.0024 * bell(x/.0064) * bell((z+.056)/.0090)
	depth := window * (outer + inner + hood + glans + perineum + analRelief - urethra - introitus)
	// The anterior folds face partly forward. Posterior relief follows
	// the underside of the saddle into the perineum.
	forward := .68 * maths.Smooth(.021, .093, z)
	point.Y -= math.Sqrt(1-forward*forward) * depth
	point.Z += forward * depth
	return point
}

func (form VulvarForm) labialFolds(x, z float64) (outer, inner float64) {
	outerLength := maths.Smooth(-.020, .020, z) * (1 - maths.Smooth(.075, .106, z))
	innerLength := maths.Smooth(.007, .027, z) * (1 - maths.Smooth(.064, .084, z))
	outerAxis := .0135 + .0032*bell((z-.046)/.030)
	innerAxis := .0047 + .0022*bell((z-.049)/.020)
	for _, side := range humanSides {
		asymmetry := form.Asymmetry * side.sign
		across := x * side.sign
		outer += (.0116 * form.OuterFullness * (1 + .70*asymmetry)) *
			bell((across-outerAxis)/.0130) * outerLength
		inner += (.0040 * form.InnerFullness * (1 + asymmetry)) *
			bell((across-innerAxis)/.0046) * innerLength
	}
	return outer, inner
}

func (model *humanMesh) shapeFemaleSaddle(first int, form VulvarForm) {
	for i := first; i < len(model.vertices); i++ {
		vertex := &model.vertices[i]
		vertex.point = form.surface(vertex.point)
		vertex.chart = vertex.point
	}
}
