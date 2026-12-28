package geometry

import (
	"math"
	"slices"
)

// When a turn between the straight lines through three stations was meant
// as an edge, in degrees: any turn of a corner or more, or a lone one of
// loneTurn or more that is loneShare times its neighbours' turns.
const (
	cornerTurn = 45.0 // picked: nobody cuts a curve this coarsely
	loneTurn   = 20.0 // picked: under this a turn is a curve's own
	loneShare  = 3.0  // picked: a run of turns are within this of each other
)

// deepest is how often one span between stations may be halved.
const deepest = 9 // picked: 512 rings in a span, past any need

// Breaks says at which stations of a profile an edge was meant: a chine,
// a step or a crank, as told from a curve cut into few stations.
func Breaks(at, values []float64) []bool {
	turns := make([]float64, len(at))
	for i := 1; i+1 < len(at); i++ {
		before := math.Atan((values[i] - values[i-1]) / (at[i] - at[i-1]))
		after := math.Atan((values[i+1] - values[i]) / (at[i+1] - at[i]))
		turns[i] = math.Abs(after-before) * 180 / math.Pi
	}
	broken := make([]bool, len(at))
	for i := 1; i+1 < len(at); i++ {
		beside := -1.0
		if i > 1 {
			beside = turns[i-1]
		}
		if i+2 < len(at) {
			beside = max(beside, turns[i+1])
		}
		lone := beside >= 0 && turns[i] >= loneShare*beside
		broken[i] = turns[i] >= cornerTurn || turns[i] >= loneTurn && lone
	}
	return broken
}

// Curve runs through stations without going past them: a cubic in each
// span, monotone between its two ends, with one slope at each station
// unless an edge is meant there.
type Curve struct {
	at     []float64
	values [][]float64 // a column for each thing that varies
	leave  [][]float64 // the slope leaving each station, by column
	reach  [][]float64 // the slope reaching each station, by column
	broken []bool
}

// Shaping is what a curve is told about its stations.
type Shaping struct {
	// Marked are the stations the author says are edges.
	Marked []int
	// Lengths are the columns that are lengths, whose turns are real
	// angles: they find edges and set how finely the curve is cut.
	Lengths []int
	// Dome closes a bulging end steeply, as a nose is round.
	Dome bool
	// Even keeps the curvature from jumping at a station, for a skin
	// that is polished. It may pass a turning point by a little.
	Even bool
}

// NewCurve runs a curve through rows of values, one row to a station.
func NewCurve(at []float64, rows [][]float64, shape Shaping) Curve {
	curve := Curve{at: at, broken: make([]bool, len(at))}
	for _, i := range shape.Marked {
		curve.broken[i] = true
	}
	for column := range rows[0] {
		values := make([]float64, len(at))
		for i := range rows {
			values[i] = rows[i][column]
		}
		broken := make([]bool, len(at))
		length := slices.Contains(shape.Lengths, column)
		if length {
			broken = Breaks(at, values)
			if shape.Dome {
				spareNose(at, values, broken)
			}
		}
		for _, i := range shape.Marked {
			broken[i] = true
		}
		leave, reach := slopes(at, values, broken, shape.Dome && length,
			shape.Even)
		curve.values = append(curve.values, values)
		curve.leave = append(curve.leave, leave)
		curve.reach = append(curve.reach, reach)
		for i, is := range broken {
			curve.broken[i] = curve.broken[i] || is
		}
	}
	return curve
}

// spareNose takes back the edge found one station in from an end the
// profile bulges toward. A round nose turns hardest just behind its tip,
// so a lone turn there is the nose's own; a corner is still an edge.
func spareNose(at, values []float64, broken []bool) {
	last := len(at) - 1
	if last < 2 {
		return
	}
	for _, end := range [][3]int{{0, 1, 2}, {last, last - 1, last - 2}} {
		tip, shoulder, body := end[0], end[1], end[2]
		first := (values[shoulder] - values[tip]) / (at[shoulder] - at[tip])
		second := (values[body] - values[shoulder]) /
			(at[body] - at[shoulder])
		turn := math.Abs(math.Atan(first)-math.Atan(second)) * 180 / math.Pi
		bulging := first*second > 0 && math.Abs(first) > math.Abs(second)
		if bulging && turn < cornerTurn {
			broken[shoulder] = false
		}
	}
}

// slopes is the slope leaving and reaching every station, each run
// between two edges curved on its own.
func slopes(at, values []float64, broken []bool,
	dome, even bool) (leave, reach []float64) {
	leave, reach = make([]float64, len(at)), make([]float64, len(at))
	from := 0
	for to := 1; to < len(at); to++ {
		if to != len(at)-1 && !broken[to] {
			continue
		}
		run := monotone(at[from:to+1], values[from:to+1])
		if even {
			run = evenly(at[from:to+1], values[from:to+1])
		}
		if dome && len(run) > 2 {
			if from == 0 {
				run[0] = domed(at, values, 0, 1, 2, run[0])
			}
			if to == len(at)-1 {
				last := len(run) - 1
				run[last] = domed(at, values, to, to-1, to-2, run[last])
			}
		}
		copy(leave[from:to], run[:len(run)-1])
		copy(reach[from+1:to+1], run[1:])
		from = to
	}
	return leave, reach
}

// domed is an end's slope where the profile bulges toward it: steeper by
// as much as the end span is steeper than the next, up to three times,
// which is as steep as a monotone cubic may be.
func domed(at, values []float64, end, next, after int,
	otherwise float64) float64 {
	first := (values[next] - values[end]) / (at[next] - at[end])
	second := (values[after] - values[next]) / (at[after] - at[next])
	if first*second <= 0 || math.Abs(first) <= math.Abs(second) {
		return otherwise
	}
	return first * math.Min(3, first/second)
}

// monotone is Fritsch and Carlson's slopes: at each station a mean of the
// spans beside it that is nought where they turn back.
func monotone(at, values []float64) []float64 {
	n := len(at)
	wide, secant := make([]float64, n-1), make([]float64, n-1)
	for i := range wide {
		wide[i] = at[i+1] - at[i]
		secant[i] = (values[i+1] - values[i]) / wide[i]
	}
	slope := make([]float64, n)
	if n == 2 {
		slope[0], slope[1] = secant[0], secant[0]
		return slope
	}
	for i := 1; i < n-1; i++ {
		if secant[i-1]*secant[i] <= 0 {
			continue
		}
		before, after := 2*wide[i]+wide[i-1], wide[i]+2*wide[i-1]
		slope[i] = (before + after) /
			(before/secant[i-1] + after/secant[i])
	}
	slope[0] = endSlope(wide[0], wide[1], secant[0], secant[1])
	slope[n-1] = endSlope(wide[n-2], wide[n-3], secant[n-2], secant[n-3])
	return slope
}

// endSlope is the slope at an end, from its two nearest spans, held to
// keep the curve monotone.
func endSlope(near, far, first, second float64) float64 {
	slope := ((2*near+far)*first - near*second) / (near + far)
	switch {
	case slope*first <= 0:
		return 0
	case first*second <= 0 && math.Abs(slope) > 3*math.Abs(first):
		return 3 * first
	}
	return slope
}

// Sample is one place along a curve.
type Sample struct {
	// Station is the station before it, plus how far on to the next.
	Station float64
	// Param is where it is by the measure the stations were given in.
	Param  float64
	Values []float64
	// Crease is an edge meant here.
	Crease bool
}

// Samples cuts the curve so that no length's direction turns more than
// step degrees from one sample to the next, except at an edge. Every
// station is one of them.
func (curve Curve) Samples(step float64, lengths []int) []Sample {
	samples := []Sample{curve.sample(0, 0)}
	for i := 0; i+1 < len(curve.at); i++ {
		for _, share := range curve.cut(i, 0, 1, step, lengths, 0) {
			samples = append(samples, curve.sample(i, share))
		}
	}
	return samples
}

// At is the curve at a place by the measure the stations were given in,
// held to its two ends.
func (curve Curve) At(param float64) Sample {
	i := 0
	for i+2 < len(curve.at) && curve.at[i+1] <= param {
		i++
	}
	share := (param - curve.at[i]) / (curve.at[i+1] - curve.at[i])
	return curve.sample(i, min(max(share, 0), 1))
}

// cut is the shares of a span after low, up to and with high.
func (curve Curve) cut(i int, low, high, step float64, lengths []int,
	depth int) []float64 {
	middle := (low + high) / 2
	turn := 0.0
	for _, column := range lengths {
		a := math.Atan(curve.slope(column, i, low))
		b := math.Atan(curve.slope(column, i, middle))
		c := math.Atan(curve.slope(column, i, high))
		turn = max(turn, math.Abs(b-a)+math.Abs(c-b))
	}
	if depth >= deepest || turn <= step*math.Pi/180 {
		return []float64{high}
	}
	return append(curve.cut(i, low, middle, step, lengths, depth+1),
		curve.cut(i, middle, high, step, lengths, depth+1)...)
}

// sample is the curve a share of the way along span i.
func (curve Curve) sample(i int, share float64) Sample {
	station, wide := float64(i)+share, curve.at[i+1]-curve.at[i]
	made := Sample{Station: station, Param: curve.at[i] + share*wide}
	switch share {
	case 0:
		made.Crease = curve.broken[i]
	case 1:
		made.Param, made.Crease = curve.at[i+1], curve.broken[i+1]
	}
	rest := 1 - share
	for c, values := range curve.values {
		low, high := values[i], values[i+1]
		value := (1+2*share)*rest*rest*low +
			share*rest*rest*wide*curve.leave[c][i] +
			share*share*(3-2*share)*high -
			share*share*rest*wide*curve.reach[c][i+1]
		made.Values = append(made.Values, value)
	}
	return made
}

// slope is a column's rate of change a share of the way along span i.
func (curve Curve) slope(c, i int, share float64) float64 {
	wide := curve.at[i+1] - curve.at[i]
	rise := (curve.values[c][i+1] - curve.values[c][i]) / wide
	rest := 1 - share
	return 6*share*rest*rise +
		rest*(1-3*share)*curve.leave[c][i] +
		share*(3*share-2)*curve.reach[c][i+1]
}
