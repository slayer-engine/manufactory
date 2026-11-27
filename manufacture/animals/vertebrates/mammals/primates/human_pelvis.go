package primates

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// The opening wraps across the trunk chart's anterior midline. Its low edge
// is shared with the two thigh roots. The lower and upper branches share
// the transverse row between them, retaining the normal torso winding.
const (
	pubisHalfColumns = 11
	pubisSharedRow   = 6
	pubisTopRow      = 14
)

func malePubicOpening(column, lowerRow int) bool {
	return lowerRow < pubisTopRow &&
		(column < pubisHalfColumns || column >= humanAround-pubisHalfColumns)
}

func wrappedPubisColumn(column int) int {
	return (column + humanAround) % humanAround
}

func pubicRim(trunk [][]int, bottom, top int) []int {
	rim := make([]int, 0, 4*pubisHalfColumns+2*(top-bottom))
	add := func(column, row int) {
		rim = append(rim, trunk[row][wrappedPubisColumn(column)])
	}
	for column := -pubisHalfColumns; column < pubisHalfColumns; column++ {
		add(column, bottom)
	}
	for row := bottom; row < top; row++ {
		add(pubisHalfColumns, row)
	}
	for column := pubisHalfColumns; column > -pubisHalfColumns; column-- {
		add(column, top)
	}
	for row := top; row > bottom; row-- {
		add(-pubisHalfColumns, row)
	}
	return rim
}

func (model *humanMesh) maleGroin(trunk [][]int) {
	// Bring the raphe and ventral shaft root forward between the two branches.
	// Both grow out of the same transferred points.
	for column := 1 - pubisHalfColumns; column < pubisHalfColumns; column++ {
		share := float64(column) / pubisHalfColumns
		transition := math.Pow(1-share*share, 2)
		index := trunk[pubisSharedRow][wrappedPubisColumn(column)]
		vertex := &model.vertices[index]
		vertex.point.Z += .010 * transition
		vertex.point.Y -= .002 * transition
		vertex.chart = vertex.point
	}
	model.shaft(pubicRim(trunk, pubisSharedRow, pubisTopRow))
	model.scrotum(pubicRim(trunk, 0, pubisSharedRow))
}

func (model *humanMesh) pubicBranch(rim []int, stations []limbSection,
	detail func(maths.Vec, float64, float64, float64) maths.Vec,
) []int {
	return model.sweep(limbSweep{
		rim: rim, stations: stations, rows: 54, blendEnd: .31,
		across: func(float64) maths.Vec { return maths.XAxis },
		forward: func(bend float64) maths.Vec {
			sine, cosine := math.Sincos(bend)
			return maths.V(0, -cosine, -sine)
		},
		detail: detail,
		weight: func(at float64, _ maths.Vec, root jointWeights) jointWeights {
			return jointWeights{"pelvis", root.joint, root.share * (1 - maths.Smooth(0, .32, at))}
		},
	})
}

func (model *humanMesh) shaft(rim []int) {
	// Neutral longitudinal sections continue from the pubic insertion
	// through the shaft, coronal sulcus, glans and recessed meatal rim.
	stations := []limbSection{
		{0, .0290, .0180, .05, model.centre(rim)},
		{.14, .0180, .0160, .40, maths.V(.000, .835, .134)},
		{.33, .0143, .0137, 1.04, maths.V(.002, .817, .153)},
		{.52, .0130, .0124, 1.36, maths.V(.003, .801, .160)},
		{.67, .0123, .0118, 1.46, maths.V(.004, .788, .162)},
		{.73, .0119, .0114, 1.51, maths.V(.004, .781, .163)},
		{.79, .0150, .0153, 1.52, maths.V(.005, .777, .163)},
		{.86, .0136, .0136, 1.53, maths.V(.005, .771, .163)},
		{.93, .0102, .0107, 1.55, maths.V(.006, .766, .163)},
		{.98, .0051, .0064, 1.55, maths.V(.006, .761, .162)},
		{1, .0009, .0030, 1.55, maths.V(.006, .760, .162)},
	}
	end := model.pubicBranch(rim, stations, shaftRelief)
	// The cavity ends just behind its lip, with no open internal canal.
	model.cap(end, model.point(maths.V(.006, .762, .162), fixedWeight("pelvis")))
}

func shaftRelief(point maths.Vec, at, sine, cosine float64) maths.Vec {
	dorsal := maths.Smooth(.13, .96, -cosine)
	corona := bell((at - .788) / .036)
	point.Z += .0019 * dorsal * corona
	point.Y -= .0012 * dorsal * corona
	ventralFold := maths.Smooth(.45, .96, cosine) * bell(sine/.28)
	point.Z -= .0014 * ventralFold * bell((at-.813)/.078)
	return point
}

func (model *humanMesh) scrotum(rim []int) {
	stations := []limbSection{
		{0, .033, .016, .13, model.centre(rim)},
		{.22, .034, .021, .81, maths.V(.000, .800, .124)},
		{.42, .033, .023, 1.39, maths.V(-.002, .778, .120)},
		{.64, .030, .022, 1.60, maths.V(-.002, .753, .110)},
		{.82, .026, .018, 1.62, maths.V(-.002, .738, .103)},
		{.93, .018, .013, 1.64, maths.V(-.002, .731, .101)},
		{1, .007, .006, 1.65, maths.V(-.003, .728, .100)},
	}
	end := model.pubicBranch(rim, stations, scrotalRelief)
	model.cap(end, model.point(maths.V(-.003, .726, .100), fixedWeight("pelvis")))
}

func scrotalRelief(point maths.Vec, at, sine, cosine float64) maths.Vec {
	body := bell((at - .71) / .27)
	lobe := bell((math.Abs(sine) - .44) / .31)
	point.Y -= (.0052 - .0010*sine) * body * lobe
	point.Z += .0055 * body * lobe * maths.Smooth(.05, .92, -cosine)
	raphe := bell(sine/.15) * body
	point.Z += .0010 * raphe * maths.Smooth(.10, .89, -cosine)
	return point
}

func (anatomy humanAnatomy) perineum(point maths.Vec) maths.Vec {
	if anatomy.spec.Anatomy != MaleAnatomy {
		return perinealPoint(point)
	}
	x, y, z := point.X, point.Y, point.Z
	window := maths.Smooth(.721, .743, y) * (1 - maths.Smooth(.787, .817, y))
	raphe := .00135 * bell(x/.0040) * bell((z-.009)/.046)
	analDepression := .0034 * bell(x/.0070) * bell((z+.056)/.0079)
	point.Y += window * (analDepression - raphe)
	return point
}
