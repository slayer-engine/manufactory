package solid

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Plate is a flat thing with an outline: its foot at nought, its top so high
// up y, and the edge of the top cut back by so much. The outline is places
// about its own middle, x and then z, and goes round once by the angle from
// the one to the other, so that every place is seen from the middle.
func Plate(outline [][2]float64, high, bevel float64) *Shape {
	made, count := &Shape{}, len(outline)
	at := func(k int, up, in float64) maths.Vec {
		one := outline[k%count]
		share := 1 - in/math.Hypot(one[0], one[1])
		return maths.V(share*one[0], up, share*one[1])
	}
	face := func(corners ...maths.Vec) {
		out := corners[1].Sub(corners[0]).Cross(corners[2].Sub(corners[0])).Unit()
		first := len(made.Points)
		for _, one := range corners {
			made.add(one, out)
		}
		for k := 2; k < len(corners); k++ {
			made.Faces = append(made.Faces, [3]int{first, first + k - 1, first + k})
		}
	}
	low, top := maths.Vec{}, maths.V(0, high, 0)
	for k := range count {
		face(at(k, 0, 0), at(k, high-bevel, 0), at(k+1, high-bevel, 0), at(k+1, 0, 0))
		face(at(k, high-bevel, 0), at(k, high, bevel), at(k+1, high-bevel, 0))
		face(at(k, high, bevel), at(k+1, high, bevel), at(k+1, high-bevel, 0))
		face(top, at(k+1, high, bevel), at(k, high, bevel))
		face(low, at(k, 0, 0), at(k+1, 0, 0))
	}
	return made
}

// The outlines a small charm can have, each about a unit across from its
// middle to its farthest place, in so many places.
const outlineSteps = 72

// Outline is a shape by name: star, heart, flower, round, or toothed as a
// knob is. It is nothing for a name there is none of.
func Outline(name string) [][2]float64 {
	far, ok := map[string]func(turn float64) float64{
		"round":   func(float64) float64 { return 1 },
		"flower":  func(turn float64) float64 { return .80 + .20*math.Cos(5*turn) },
		"toothed": func(turn float64) float64 { return .97 + .03*math.Cos(24*turn) },
		"star": func(turn float64) float64 {
			// one of its ten halves, a straight line from a point to a corner
			const half, blunt = math.Pi / 5, .45
			round := math.Abs(math.Remainder(turn, 2*half))
			slope := (1 - blunt*math.Cos(half)) / (blunt * math.Sin(half))
			return 1 / (math.Cos(round) + slope*math.Sin(round))
		},
		"heart": func(turn float64) float64 {
			// two lobes over a point, about the middle: from the point round
			share := math.Abs(math.Remainder(turn, 2*math.Pi)) / math.Pi
			return .98 - .30*math.Sin(math.Pi*math.Min(share*1.35, 1)) + .12*maths.Smooth(.55, .78, share) - .50*maths.Smooth(.84, 1, share)
		},
	}[name]
	if !ok {
		return nil
	}
	made := make([][2]float64, outlineSteps)
	for k := range made {
		turn := 2 * math.Pi * float64(k) / outlineSteps
		sine, cosine := math.Sincos(turn)
		made[k] = [2]float64{far(turn) * cosine, far(turn) * sine}
	}
	return made
}
