package mosasaurus

import (
	"fmt"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"math"
	"sync"
)

var thirdRest = sync.OnceValue(func() implicitSurface { return polygonizeMosasaurField(thirdField, .10, 126, 58, 52) })

// Third uses new tapered swept fields and a phase-propagating axial wave.
func thirdField(p maths.Vec) float64 {
	sweep := func(a, b, scale maths.Vec, r0, r1 float64) float64 {
		tr := func(v maths.Vec) maths.Vec { return maths.V(v.X/scale.X, v.Y/scale.Y, v.Z/scale.Z) }
		aa, bb, q := tr(a), tr(b), tr(p)
		ab := bb.Sub(aa)
		u := math.Max(0, math.Min(1, q.Sub(aa).Dot(ab)/ab.Dot(ab)))
		dist := q.Sub(aa.Add(ab.Scale(u))).Len()
		return (dist - (r0 + (r1-r0)*u)) * math.Min(scale.X, math.Min(scale.Y, scale.Z))
	}
	join := func(a, b, k float64) float64 {
		h := math.Max(k-math.Abs(a-b), 0) / k
		return math.Min(a, b) - .25*k*h*h
	}
	bodyScale := maths.V(1, 1, .92)
	v := sweep(maths.V(-2.4, 0, 0), maths.V(1.7, 0, 0), bodyScale, .40, .64)
	v = join(v, sweep(maths.V(-5.25, -.22, 0), maths.V(-2.4, 0, 0), bodyScale, .18, .40), .12)
	v = join(v, sweep(maths.V(1.7, .03, 0), maths.V(3.8, .02, 0), maths.V(1, 1, .90), .60, .38), .12)
	v = join(v, sweep(maths.V(3.5, -.14, 0), maths.V(4.7, -.14, 0), maths.V(1, .75, 1), .30, .20), .08)
	for _, side := range []float64{-1, 1} {
		v = join(v, sweep(maths.V(1, -.30, side*.40), maths.V(.1, -.43, side*1.65), maths.V(1, .40, 1), .32, .12), .07)
		v = join(v, sweep(maths.V(-2, -.25, side*.32), maths.V(-2.7, -.37, side*1.30), maths.V(1, .40, 1), .26, .10), .06)
	}
	v = join(v, sweep(maths.V(-5.15, -.20, 0), maths.V(-6.35, 1.12, 0), maths.V(1, 1, .35), .38, .10), .08)
	v = join(v, sweep(maths.V(-5.15, -.20, 0), maths.V(-6.72, -1.80, 0), maths.V(1, 1, .35), .45, .13), .08)
	return v + 1e-7
}

func thirdDeform(p maths.Vec, phase, amplitude float64) maths.Vec {
	const steps = 80
	u := math.Max(0, math.Min(1, (p.X+7)/12))
	turn := func(t float64) float64 { q := math.Max(0, 1-t/.80); return amplitude * q * q * math.Sin(phase-3.0*q) }
	span := 12 * (1 - u)
	c := maths.V(5, 0, 0)
	for i := 0; i < steps; i++ {
		a := turn(1 - (float64(i)+.5)*(1-u)/steps)
		c = c.Add(maths.V(-span/steps*math.Cos(a), 0, span/steps*math.Sin(a)))
	}
	a := turn(u)
	outside := p.X - (-7 + 12*u)
	return c.Add(maths.V(outside*math.Cos(a)+p.Z*math.Sin(a), p.Y, -outside*math.Sin(a)+p.Z*math.Cos(a)))
}
func ThirdLandmark(p maths.Vec, phase, amplitude float64) maths.Vec {
	return thirdDeform(p, phase, amplitude)
}
func Third(phase, amplitude float64) (*mesh.Mesh, error) {
	if math.IsNaN(phase) || math.IsInf(phase, 0) || math.IsNaN(amplitude) || math.IsInf(amplitude, 0) || math.Abs(amplitude) > .7 {
		return nil, fmt.Errorf("third mosasaur: invalid pose")
	}
	base := thirdRest()
	p := make([]maths.Vec, len(base.points))
	for i, v := range base.points {
		p[i] = thirdDeform(v, phase, amplitude)
	}
	normals := make([]maths.Vec, len(p))
	for _, f := range base.faces {
		n := p[f[1]].Sub(p[f[0]]).Cross(p[f[2]].Sub(p[f[0]]))
		for _, i := range f {
			normals[i] = normals[i].Add(n)
		}
	}
	return mesh.NewWithRestPoints(p, base.points, base.faces, normals, true)
}

// ThirdEye places a spherical eye partly inside the freshly authored head field.
func ThirdEye(side float64) maths.Vec {
	x, y := 3.35, .22
	out, in := 1.3, 1.3
	for in > 0 && thirdField(maths.V(x, y, side*in)) > 0 {
		in -= .01
	}
	for i := 0; i < 32; i++ {
		mid := (out + in) / 2
		if thirdField(maths.V(x, y, side*mid)) > 0 {
			out = mid
		} else {
			in = mid
		}
	}
	return maths.V(x, y, side*((out+in)/2-.055))
}
