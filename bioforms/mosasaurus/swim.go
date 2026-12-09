// Package mosasaurus provides the authored axial swim rig.
package mosasaurus

import (
	"math"

	"github.com/janearc/slayer/kernel/maths"
)

// fifthMap maps rest-space point p along the integrated axial swim curve.
func fifthMap(p maths.Vec, phase, amplitude float64) maths.Vec {
	const steps = 96
	u := math.Max(0, math.Min(1, (p.X+7)/12))
	distance := 12 * (1 - u)
	c := maths.V(5, 0, 0)
	for i := 0; i < steps; i++ {
		a := swimAngle(1-(float64(i)+.5)*(1-u)/steps, phase, amplitude)
		c = c.Add(maths.V(-distance/steps*math.Cos(a), 0, distance/steps*math.Sin(a)))
	}
	a := swimAngle(u, phase, amplitude)
	extra := p.X - (-7 + 12*u)
	return c.Add(maths.V(extra*math.Cos(a)+p.Z*math.Sin(a), p.Y, -extra*math.Sin(a)+p.Z*math.Cos(a)))
}

// FifthLandmark maps one rest-space point through the two-second stroke.
func FifthLandmark(p maths.Vec, phase, amplitude float64) maths.Vec {
	return fifthMap(p, phase, amplitude)
}

// swimAngle returns the axial bend angle in radians at normalized station share.
func swimAngle(share, phase, amplitude float64) float64 {
	q := math.Max(0, (.76-share)/.76)
	return amplitude * q * q * math.Sin(phase-2.6*q)
}

// SwimAngle returns the established swim stroke rotation at rest-space x.
func SwimAngle(x, phase, amplitude float64) float64 {
	return swimAngle(math.Max(0, math.Min(1, (x+7)/12)), phase, amplitude)
}
