package briar

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// The chamber's lining and what is packed in it, in metres; recalled from
// pipes at large and picked.
const (
	cakeThick  = .0007
	cakeSink   = .0001 // into the wood, so the two never fight
	cakeBelow  = .0012 // the cake's top under the wood's rim
	packAround = 180
	packRings  = 36
	packRows   = 14
	moundHigh  = .0022 // the ash stands higher in its middle
	shredSize  = .0021
	shredHigh  = .0011
	packBite   = .0002 // the tobacco runs into the cake
	ashShare   = .10   // noise over which a face is ash, not tobacco
	ashScale   = 260   // patches to a metre
)

// boreRadius is the chamber's radius.
func boreRadius(spec Spec) float64 {
	return boreShare * spec.BowlWidth / 2
}

// cake is the black skin on the chamber's wall, round bottom and all.
func cake(spec Spec) sheet {
	radius := boreRadius(spec)
	low := boreFloor*spec.BowlHeight + radius
	top := woodTop*spec.BowlHeight - cakeBelow
	var rows [][]maths.Vec
	wall := func(out float64, up bool) {
		for i := range packRows + 1 {
			quarter := math.Pi / 2 * float64(i) / packRows
			sin, cos := math.Sincos(quarter)
			row := ring(out*sin, low-out*cos, packAround, nil)
			if up {
				rows = append(rows, row)
			} else {
				rows = append([][]maths.Vec{row}, rows...)
			}
		}
	}
	wall(radius+cakeSink, true)
	rows = append(rows, ring(radius+cakeSink, top, packAround, nil),
		ring(radius-cakeThick, top, packAround, nil))
	for i := packRows; i >= 0; i-- {
		sin, cos := math.Sincos(math.Pi / 2 * float64(i) / packRows)
		out := radius - cakeThick
		rows = append(rows, ring(out*sin, low-out*cos, packAround, nil))
	}
	return stitch(rows, false)
}

// surface is the height of the tobacco's top at a place across the chamber.
func surface(spec Spec, x, z float64, seed uint64) float64 {
	radius := boreRadius(spec)
	floor := boreFloor * spec.BowlHeight
	depth := woodTop*spec.BowlHeight - floor - cakeBelow
	level := floor + .006 + (depth-.010)*spec.Fill
	far := math.Min(math.Hypot(x, z)/radius, 1)
	lumps := noise.Fractal(seed, x/shredSize, z/shredSize, 0, 3)
	return level + moundHigh*(1-far*far) + shredHigh*lumps
}

// pack is the tobacco left in the chamber: a round bottom under a lumpy top.
func pack(spec Spec, seed uint64) sheet {
	radius := boreRadius(spec) - cakeThick + packBite
	low := boreFloor*spec.BowlHeight + boreRadius(spec)
	rows := [][]maths.Vec{{maths.V(0, low-radius, 0)}}
	for i := 1; i <= packRows; i++ {
		sin, cos := math.Sincos(math.Pi / 2 * float64(i) / packRows)
		up := math.Min(low-radius*cos, surface(spec, 0, 0, seed)-.003)
		rows = append(rows, ring(radius*sin, up, packAround, nil))
	}
	for i := packRings; i >= 1; i-- {
		out := radius * float64(i) / packRings
		row := ring(out, 0, packAround, nil)
		for k, p := range row {
			row[k].Y = surface(spec, p.X, p.Z, seed)
		}
		rows = append(rows, row)
	}
	rows = append(rows, []maths.Vec{maths.V(0, surface(spec, 0, 0, seed), 0)})
	return stitch(rows, false)
}

// ashen says whether a face of the pack has burnt to ash: its top, in
// patches.
func ashen(spec Spec, points []maths.Vec, seed uint64) func([3]int) bool {
	return func(face [3]int) bool {
		p := points[face[0]].Add(points[face[1]]).Add(points[face[2]]).
			Scale(1. / 3)
		if p.Y < surface(spec, p.X, p.Z, seed)-.0012 {
			return false
		}
		return noise.Fractal(seed+1, p.X*ashScale, p.Z*ashScale, 0, 3) >
			-ashShare
	}
}
