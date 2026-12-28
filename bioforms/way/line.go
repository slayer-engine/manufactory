// Package way is what any animal that goes along a way needs, whatever it goes
// on: a smooth line through timed places, numbers that change without a jump,
// small movements that wander by a seed, blinks, and a watch that gathers what
// is wrong. It knows no legs and no fins; the rigs that do are built on it.
//
// Lengths are metres and times seconds. Angles are radians.
package way

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Line is a place at every second: a way, before and after each act has bent
// it. Every line made here is smooth, so that nothing drawn from it jumps.
type Line func(second float64) maths.Vec

// How finely a line's speed and quickening are measured, in seconds. Chosen:
// small beside any act, large beside a float's last places.
const (
	SpeedStep = .002
	quickStep = .01
)

// Speed is how fast the line goes at a second.
func (line Line) Speed(at float64) maths.Vec {
	return line(at + SpeedStep).Sub(line(at - SpeedStep)).
		Scale(1 / (2 * SpeedStep))
}

// Quickening is how its speed changes at a second.
func (line Line) Quickening(at float64) maths.Vec {
	return line(at + quickStep).Add(line(at - quickStep)).
		Sub(line(at).Scale(2)).Scale(1 / (quickStep * quickStep))
}

// Through is the line through timed places, each a second and x, y and z, whose
// bends are the gentlest: a cubic spline, straight on at each end. One place
// alone stays there. There is at least one, and each is later than the last.
func Through(points [][4]float64) Line {
	if len(points) == 1 {
		only := maths.V(points[0][1], points[0][2], points[0][3])
		return func(float64) maths.Vec { return only }
	}
	bends := splineBends(points)
	return func(at float64) maths.Vec {
		i := 0
		for i < len(points)-2 && at > points[i+1][0] {
			i++
		}
		held := math.Min(math.Max(at, points[0][0]), points[len(points)-1][0])
		place, slope := splineSpan(points, bends, i, held)
		return place.Add(slope.Scale(at - held))
	}
}

// splineSpan is the place and speed on span i at a second within it.
func splineSpan(points [][4]float64, bends []maths.Vec, i int,
	at float64) (place, slope maths.Vec) {
	from, to := points[i], points[i+1]
	long := to[0] - from[0]
	b := (at - from[0]) / long
	a := 1 - b
	p, q := maths.V(from[1], from[2], from[3]), maths.V(to[1], to[2], to[3])
	sixth := long * long / 6
	place = p.Scale(a).Add(q.Scale(b)).
		Add(bends[i].Scale((a*a*a - a) * sixth)).
		Add(bends[i+1].Scale((b*b*b - b) * sixth))
	slope = q.Sub(p).Scale(1 / long).
		Sub(bends[i].Scale((3*a*a - 1) * long / 6)).
		Add(bends[i+1].Scale((3*b*b - 1) * long / 6))
	return place, slope
}

// splineBends solves for the bend at each place that makes speed and bend
// both run on through it, with none at the ends: one sweep down the places
// and one back.
func splineBends(points [][4]float64) []maths.Vec {
	n := len(points)
	bends, share := make([]maths.Vec, n), make([]float64, n)
	at := func(i int) maths.Vec {
		return maths.V(points[i][1], points[i][2], points[i][3])
	}
	for i := 1; i < n-1; i++ {
		before := points[i][0] - points[i-1][0]
		after := points[i+1][0] - points[i][0]
		part := before / (before + after)
		pivot := part*share[i-1] + 2
		share[i] = (part - 1) / pivot
		turn := at(i + 1).Sub(at(i)).Scale(1 / after).
			Sub(at(i).Sub(at(i - 1)).Scale(1 / before))
		bends[i] = turn.Scale(6 / (before + after)).
			Sub(bends[i-1].Scale(part)).Scale(1 / pivot)
	}
	for i := n - 2; i >= 0; i-- {
		bends[i] = bends[i].Add(bends[i+1].Scale(share[i]))
	}
	return bends
}
