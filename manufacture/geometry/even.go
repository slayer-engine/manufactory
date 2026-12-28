package geometry

import "math"

// EvenBends is the second slope at each station of the cubic through the
// values whose curvature does not jump, so that a highlight running over it
// does not kink. An end is level, or else straight.
func EvenBends(at, values []float64, levelFirst, levelLast bool) []float64 {
	n := len(at)
	under, middle := make([]float64, n), make([]float64, n)
	over, want := make([]float64, n), make([]float64, n)
	rise := func(i int) float64 {
		return (values[i+1] - values[i]) / (at[i+1] - at[i])
	}
	middle[0], middle[n-1] = 1, 1
	if levelFirst {
		wide := at[1] - at[0]
		middle[0], over[0], want[0] = wide/3, wide/6, rise(0)
	}
	if levelLast {
		wide := at[n-1] - at[n-2]
		middle[n-1], under[n-1], want[n-1] = wide/3, wide/6, -rise(n-2)
	}
	for i := 1; i < n-1; i++ {
		under[i], over[i] = (at[i]-at[i-1])/6, (at[i+1]-at[i])/6
		middle[i], want[i] = (at[i+1]-at[i-1])/3, rise(i)-rise(i-1)
	}
	for i := 1; i < n; i++ {
		by := under[i] / middle[i-1]
		middle[i] -= by * over[i-1]
		want[i] -= by * want[i-1]
	}
	bends := make([]float64, n)
	bends[n-1] = want[n-1] / middle[n-1]
	for i := n - 2; i >= 0; i-- {
		bends[i] = (want[i] - over[i]*bends[i+1]) / middle[i]
	}
	return bends
}

// evenly is that cubic's slope at each station, held where it would run
// past a station: never against the spans beside it, nor over three times
// the gentler of them, and at a turning point no steeper than that one.
func evenly(at, values []float64) []float64 {
	bends := EvenBends(at, values, false, false)
	last := len(at) - 1
	slope := make([]float64, len(at))
	secant := make([]float64, last)
	for i := range secant {
		wide := at[i+1] - at[i]
		secant[i] = (values[i+1] - values[i]) / wide
		slope[i] = secant[i] - wide/6*(2*bends[i]+bends[i+1])
		slope[i+1] = secant[i] + wide/6*(bends[i]+2*bends[i+1])
	}
	for i := range slope {
		before, after := secant[max(0, i-1)], secant[min(last-1, i)]
		most := min(math.Abs(before), math.Abs(after))
		if before*after > 0 {
			way := math.Copysign(1, before)
			slope[i] = way * min(max(way*slope[i], 0), 3*most)
			continue
		}
		slope[i] = min(max(slope[i], -most), most)
	}
	return slope
}
