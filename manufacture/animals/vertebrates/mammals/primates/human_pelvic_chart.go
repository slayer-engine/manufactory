package primates

import (
	"math"
	"slices"

	"github.com/janearc/slayer/maths"
)

// pelvicChart measures one midsagittal line through the indexed skin.
// Its longitudinal coordinate continues past the ends of the pubic rows.
type pelvicChart struct {
	arc  []pelvicStation
	zero float64
	turn float64
	anal float64
}

type pelvicStation struct {
	point    maths.Vec
	distance float64
}

func (chart *pelvicChart) add(point maths.Vec) {
	point.X = 0
	next := pelvicStation{point: point}
	if count := len(chart.arc); count != 0 {
		last := chart.arc[count-1]
		next.distance = last.distance + point.Sub(last.point).Len()
	}
	chart.arc = append(chart.arc, next)
}

func (model *humanMesh) pelvicChart(trunk [][]int, firstCuff int, bridge []int, back int) pelvicChart {
	var chart pelvicChart
	for row := len(trunk) - 1; row >= 0; row-- {
		point := model.vertices[trunk[row][0]].point
		if point.Y <= .878 {
			chart.add(point)
		}
	}
	chart.zero = chart.arc[len(chart.arc)-1].distance - .009
	for index := firstCuff; index < bridge[0]; index += humanAround {
		chart.add(model.vertices[index].point)
	}
	chart.turn = chart.arc[len(chart.arc)-1].distance - chart.zero
	for _, index := range bridge {
		chart.add(model.vertices[index].point)
	}
	chart.add(model.vertices[back].point)
	chart.anal = chart.posteriorCourse(-.056)
	return chart
}

func (chart pelvicChart) posteriorCourse(depth float64) float64 {
	for i := len(chart.arc) - 1; i > 0; i-- {
		prior, next := chart.arc[i-1], chart.arc[i]
		if prior.point.Z >= depth && next.point.Z < depth {
			share := (depth - prior.point.Z) / (next.point.Z - prior.point.Z)
			return mix(prior.distance, next.distance, share) - chart.zero
		}
	}
	return chart.arc[len(chart.arc)-1].distance - chart.zero
}

func (chart pelvicChart) coordinates(point maths.Vec) (course, away float64) {
	point.X = 0
	best := math.Inf(1)
	weighted, total := 0.0, 0.0
	const projectionWidth = .0045
	const variance = projectionWidth * projectionWidth
	for i := 1; i < len(chart.arc); i++ {
		prior, next := chart.arc[i-1], chart.arc[i]
		path := next.point.Sub(prior.point)
		length := path.Dot(path)
		if length == 0 {
			continue
		}
		share := point.Sub(prior.point).Dot(path) / length
		share = max(0, min(1, share))
		delta := point.Sub(prior.point.Add(path.Scale(share)))
		square := delta.Dot(delta)
		if square < best {
			decay := math.Exp((square - best) / variance)
			weighted *= decay
			total *= decay
			best = square
		}
		// Weight by length so the more closely sampled front rows cannot
		// pull the chart away from the underside at the turn.
		weight := (next.distance - prior.distance) * math.Exp((best-square)/variance)
		weighted += weight * mix(prior.distance, next.distance, share)
		total += weight
	}
	return weighted/total - chart.zero, math.Sqrt(best)
}

func (chart pelvicChart) displacement(point maths.Vec, form VulvarForm) maths.Vec {
	if math.Abs(point.X) >= .067 {
		return maths.Vec{}
	}
	course, away := chart.coordinates(point)
	support := 1 - maths.Smooth(.028, .067, away)
	relief := form.relief(point.X, course, chart.anal)
	// The outer pads are supported by the mons and the anterior groin.
	// Only the inner folds and recesses take the full underbody turn.
	outerTurn := .68 * maths.Smooth(chart.turn-.023, chart.turn+.064, course)
	outerDown, outerForward := math.Sincos(outerTurn)
	lateral := .22 * maths.Smooth(.014, .055, math.Abs(point.X)) *
		(1 - maths.Smooth(.072, .116, course))
	outer := maths.V(math.Copysign(lateral, point.X), -outerDown, outerForward).Unit()
	innerTurn := (math.Pi / 2) * maths.Smooth(chart.turn-.037, chart.turn+.050, course)
	innerDown, innerForward := math.Sincos(innerTurn)
	inner := maths.V(0, -innerDown, innerForward)
	return outer.Scale(relief.outer).Add(inner.Scale(relief.inner)).Scale(support)
}

// fitPelvicRelief fits the authored displacements on the same mesh edges
// used to fit the base skin. Holding the relief target on its own chart
// keeps this solve from rounding away the narrow central features.
func (model *humanMesh) fitPelvicRelief(nodes []pelvicNode, chart pelvicChart, form VulvarForm) {
	authored := make([]maths.Vec, len(nodes))
	for i, node := range nodes {
		authored[i] = chart.displacement(model.vertices[node.vertex].point, form)
	}
	current := slices.Clone(authored)
	next := make([]maths.Vec, len(nodes))
	for sweep := 0; sweep < 8; sweep++ {
		for i, node := range nodes {
			var sum maths.Vec
			total := 0.0
			for _, edge := range node.edges {
				if edge.node != 0 {
					sum = sum.Add(current[edge.node-1].Scale(edge.weight))
				}
				total += edge.weight
			}
			next[i] = authored[i]
			if total > 0 {
				point := model.vertices[node.vertex].point
				ease := .05 + .075*maths.Smooth(.005, .020, math.Abs(point.X))
				next[i] = mixPoint(authored[i], sum.Scale(1/total), ease)
			}
		}
		current, next = next, current
	}
	for i, node := range nodes {
		point := model.vertices[node.vertex].point
		model.movePelvicPoint(node.vertex, point.Add(current[i]))
	}
}
