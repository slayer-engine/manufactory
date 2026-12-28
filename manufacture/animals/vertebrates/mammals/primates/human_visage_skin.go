package primates

import (
	"cmp"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/bioforms/visage"
	"github.com/slayer-engine/scrith/maths"
)

// Where a visage is cut off and joined to the body: below visageCut, a row of
// its grid, there is only the body's own neck. From visageFree down its own
// neck goes over to the body's.
const (
	visageCut  = 29
	visageFree = 26
	// visageSeam is how far over the body's last ring the visage ends, in
	// metres.
	visageSeam = .0025
	// onRing is how near a ring's own number a point of the ring is.
	onRing = 1e-4
)

// visageHead puts a visage on the body's neck in place of the reference head.
func (anatomy humanAnatomy) visageHead(model *humanMesh, neck []int) error {
	known, err := theVisageSkin()
	if err != nil {
		return err
	}
	skin, err := anatomy.visage.Skin(visageLevels)
	if err != nil {
		return err
	}
	first := len(model.vertices)
	model.headVertices.first = first
	for i, at := range skin.Points {
		vertex := anatomy.visageVertex(model.face, known, i, at)
		vertex.skin = i + 1
		model.add(vertex)
	}
	model.headVertices.crown = len(model.vertices) - 1
	runs := known.sorted(skin.Faces)
	for _, face := range runs.plain {
		model.visageFace(face, first)
	}
	for i := range humanSides {
		model.lashMargins[i].first = len(model.faces)
		for _, face := range runs.lashes[i] {
			model.visageFace(face, first)
		}
		model.lashMargins[i].end = len(model.faces)
		model.lidRings[i] = known.lidRings(i, first)
	}
	model.earFaces[0] = len(model.faces)
	for _, face := range runs.ears {
		model.visageFace(face, first)
	}
	model.earFaces[1] = len(model.faces)
	ring, angles := known.seam(first)
	model.zip(neck, ring, angles)
	model.worn = &worn{head: anatomy.visage, rest: skin.Points}
	return nil
}

// visageFace adds one of the visage's faces, whose points begin at first.
func (model *humanMesh) visageFace(face [3]int, first int) {
	model.faces = append(model.faces,
		[3]int{first + face[0], first + face[1], first + face[2]})
}

// visageVertex is one point of a visage as the body has it: where it stands,
// what it is on the paint chart, and what it moves with.
func (anatomy humanAnatomy) visageVertex(face *faceShape, known *visageSkin,
	index int, at maths.Vec,
) humanVertex {
	chart, row, round := known.chart[index], known.row[index], known.round[index]
	point := fromVisage(at)
	seam := maths.Smooth(visageFree, visageCut, row)
	if seam > 0 {
		wall, _ := anatomy.torso.wall(round, headBase+visageSeam)
		point = mixPoint(point, wall, seam)
		chart = mixPoint(chart, wall, seam)
	}
	made := humanVertex{chart: chart, keep: 1 - seam,
		set:     known.lid[index] > visage.LidOuterRing+onRing,
		weights: blendWeight("neck", "head", headShare(row, round))}
	if made.set {
		made.lid = lidHoldAt(math.Abs(chart.X), chart.Y, 0, chart.X)
	} else {
		point = point.Add(face.weathered(chart))
		made.lid = face.holdAt(chart)
	}
	made.point = point
	return made
}

// headShare is how much of the head's turn a place of the visage takes, by how
// far down it is and how far round: all of it down to the jaw in front and to
// the skull's foot behind, and none at the seam.
func headShare(row, round float64) float64 {
	const jaw, nape = 26.5, 15.0
	behind := maths.Smooth(.25, .75, math.Abs(math.Remainder(round, 2*math.Pi))/
		math.Pi)
	return 1 - maths.Smooth(mix(jaw, nape, behind), visageCut, row)
}

// visageRuns are a visage's faces, sorted so that the lashes' and the ears'
// lie together.
type visageRuns struct {
	plain, ears [][3]int
	lashes      [2][][3]int
}

// sorted leaves out the faces under the cut and sorts the others.
func (known *visageSkin) sorted(faces [][3]int) visageRuns {
	// lashes grow on the outer half of the last ring before the lid's edge
	const lashes = visage.LidOuterRing - .5
	var runs visageRuns
	for _, face := range faces {
		high, lid, most, ear := math.Inf(1), 0.0, 0.0, 0.0
		for _, corner := range face {
			high = min(high, known.row[corner])
			lid += known.lid[corner] / 3
			most = max(most, known.lid[corner])
			ear += known.ear[corner] / 3
		}
		switch {
		case high > visageCut-onRing:
		case lid > lashes && most < visage.LidOuterRing+onRing:
			side := 0
			if known.chart[face[0]].X < 0 {
				side = 1
			}
			runs.lashes[side] = append(runs.lashes[side], face)
		case ear > onRing:
			runs.ears = append(runs.ears, face)
		default:
			runs.plain = append(runs.plain, face)
		}
	}
	return runs
}

// lidRings are the edges of one side's lids, round from the outer corner over
// the top on either side.
func (known *visageSkin) lidRings(side, first int) lidRings {
	outer := known.lidRing(side, visage.LidOuterRing)
	inner := known.lidRing(side, visage.LidInnerRing)
	made := lidRings{}
	for i, point := range outer {
		made.outer = append(made.outer, first+point)
		made.inner = append(made.inner, first+inner[i])
		made.angles = append(made.angles, known.turn[point])
	}
	return made
}

// lidRing is the points of one ring of one side's lids, in order round it.
func (known *visageSkin) lidRing(side, ring int) []int {
	var found []int
	for i, lid := range known.lid {
		if math.Abs(lid-float64(ring)) < onRing &&
			known.chart[i].X*humanSides[side].sign > 0 {
			found = append(found, i)
		}
	}
	return known.inOrder(found, known.turn)
}

// inOrder sorts points by an angle, nought first.
func (known *visageSkin) inOrder(points []int, angles []float64) []int {
	slices.SortFunc(points, func(a, b int) int {
		return cmp.Compare(angles[a], angles[b])
	})
	return points
}

// seam is the visage's last ring, round from the front to the left.
func (known *visageSkin) seam(first int) ([]int, []float64) {
	var ring []int
	for i, row := range known.row {
		if math.Abs(row-visageCut) < onRing {
			ring = append(ring, i)
		}
	}
	known.inOrder(ring, known.round)
	angles := make([]float64, len(ring))
	for i, point := range ring {
		angles[i] = known.round[point]
		ring[i] = first + point
	}
	return ring, angles
}

// zip joins an even ring of the body to one above it that has another number
// of points, at the angles given.
func (model *humanMesh) zip(lower, upper []int, angles []float64) {
	low, high := 0, 0
	for low < len(lower) || high < len(upper) {
		here, there := lower[low%len(lower)], upper[high%len(upper)]
		nextLow := 2 * math.Pi * float64(low+1) / float64(len(lower))
		nextHigh := 2 * math.Pi
		if high+1 < len(angles) {
			nextHigh = angles[high+1]
		}
		if high == len(upper) || low < len(lower) && nextLow <= nextHigh {
			low++
			model.faces = append(model.faces,
				[3]int{here, lower[low%len(lower)], there})
			continue
		}
		high++
		model.faces = append(model.faces,
			[3]int{here, upper[high%len(upper)], there})
	}
}
