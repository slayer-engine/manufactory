package primates

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// skinBoundary gives the shared root vertices and the cross-boundary
// directions of the adjoining skin.
type skinBoundary struct {
	rim    []int
	inward []maths.Vec
}

func shoulderChart(angle, y float64, stations []float64, sockets [2]socket) (float64, float64) {
	for _, opening := range sockets {
		angleMiddle := math.Pi * float64(opening.lo+opening.hi) / humanAround
		angleHalf := math.Pi * float64(opening.hi-opening.lo) / humanAround
		yMiddle := .5 * (stations[opening.bottom] + stations[opening.top])
		yHalf := .5 * (stations[opening.top] - stations[opening.bottom])
		across, height := (angle-angleMiddle)/angleHalf, (y-yMiddle)/yHalf
		boxRadius := math.Max(math.Abs(across), math.Abs(height))
		if boxRadius == 0 || boxRadius >= 1.77 {
			continue
		}
		// Move the cut's perimeter onto an ellipse while preserving each
		// point's direction from its centre. Fade into the outer wall.
		round := boxRadius / math.Hypot(across, height)
		scale := mix(round, 1, maths.Smooth(1, 1.77, boxRadius))
		return angleMiddle + (angle-angleMiddle)*scale, yMiddle + (y-yMiddle)*scale
	}
	return angle, y
}

func (model *humanMesh) shoulderBoundary(trunk [][]int, opening socket) skinBoundary {
	keys := opening.rim()
	result := skinBoundary{rim: make([]int, len(keys)), inward: make([]maths.Vec, len(keys))}
	for i, key := range keys {
		row, column := key/humanAround, key%humanAround
		index := trunk[row][column]
		result.rim[i] = index
		root := model.vertices[index].point
		add := func(row, column int) {
			next := root.Sub(model.vertices[trunk[row][column]].point)
			result.inward[i] = result.inward[i].Add(next.Unit())
		}
		if column == opening.lo {
			add(row, column-1)
		}
		if column == opening.hi {
			add(row, column+1)
		}
		if row == opening.bottom {
			add(row-1, column)
		}
		if row == opening.top {
			add(row+1, column)
		}
	}
	return result
}

type skinJoin struct {
	root, startTangent, target, endTangent maths.Vec
}

func (join skinJoin) at(share float64) maths.Vec {
	return maths.V(
		hermite(join.root.X, join.target.X, join.startTangent.X, join.endTangent.X, share),
		hermite(join.root.Y, join.target.Y, join.startTangent.Y, join.endTangent.Y, share),
		hermite(join.root.Z, join.target.Z, join.startTangent.Z, join.endTangent.Z, share),
	)
}

// connectedSweep joins an existing skin to a distal profile using matching
// cross-boundary tangents. The distal sweep takes over after the join.
func (model *humanMesh) connectedSweep(limb limbSweep, boundary skinBoundary, rootTravel float64) []int {
	first := limb.stations[0]
	angles := model.angles(boundary.rim, model.centre(boundary.rim), limb.across(first.bend),
		limb.forward(first.bend), first.width, first.depth)
	targetAt := func(at float64, index int) maths.Vec {
		ring := limbSectionAt(limb.stations, at)
		return limb.point(ring, angles.angle(index, maths.Smooth(0, .52, at)))
	}
	joinAt := limb.blendEnd
	joins := make([]skinJoin, len(boundary.rim))
	const difference = .0004
	for i, index := range boundary.rim {
		target := targetAt(joinAt, i)
		tangent := targetAt(joinAt+difference, i).Sub(targetAt(joinAt-difference, i)).
			Scale(joinAt / (2 * difference))
		root := model.vertices[index].point
		joins[i] = skinJoin{root, boundary.inward[i].Unit().Scale(rootTravel), target, tangent}
	}
	previous := boundary.rim
	for row := 1; row <= limb.rows; row++ {
		at := float64(row) / float64(limb.rows)
		ring := limbSectionAt(limb.stations, at)
		round := maths.Smooth(0, .52, at)
		share := maths.Smooth(0, joinAt, at)
		next := make([]int, len(previous))
		for i, index := range boundary.rim {
			point := limb.point(ring, angles.angle(i, round))
			if at < joinAt {
				point = joins[i].at(at / joinAt)
			}
			root := model.vertices[index]
			site, tissue := limb.site, root.tissue
			site.attachment = share
			tissue.shoulder *= 1 - share
			tissue.gravity *= 1 - share
			next[i] = model.add(humanVertex{point: point, chart: point, site: site,
				weights: limb.weight(at, point, root.weights), tissue: tissue})
		}
		model.connect(previous, next)
		previous = next
	}
	return turnRim(previous, angles.front)
}
