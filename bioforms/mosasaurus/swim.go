// Package mosasaurus provides the authored axial swim rig.
package mosasaurus

import (
	"math"

	"github.com/janearc/slayer/maths"
)

func fifthMap(p maths.Vec, phase, amplitude float64) maths.Vec {
	const steps = 96
	u := math.Max(0, math.Min(1, (p.X+7)/12))
	angle := func(t float64) float64 {
		q := math.Max(0, (.76-t)/.76)
		return amplitude * q * q * math.Sin(phase-2.6*q)
	}
	distance := 12 * (1 - u)
	c := maths.V(5, 0, 0)
	for i := 0; i < steps; i++ {
		a := angle(1 - (float64(i)+.5)*(1-u)/steps)
		c = c.Add(maths.V(-distance/steps*math.Cos(a), 0, distance/steps*math.Sin(a)))
	}
	a := angle(u)
	extra := p.X - (-7 + 12*u)
	return c.Add(maths.V(extra*math.Cos(a)+p.Z*math.Sin(a), p.Y, -extra*math.Sin(a)+p.Z*math.Cos(a)))
}

// FifthLandmark maps one rest-space point through the two-second stroke.
func FifthLandmark(p maths.Vec, phase, amplitude float64) maths.Vec {
	return fifthMap(p, phase, amplitude)
}
