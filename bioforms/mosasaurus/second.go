package mosasaurus

import (
	"fmt"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"math"
	"sync"
)

type implicitSurface struct {
	points []maths.Vec
	faces  [][3]int
}

var secondRest = sync.OnceValue(func() implicitSurface { return polygonizeMosasaurField(secondField, .15, 85, 39, 35) })

// Second creates a new implicit field; no previous candidate mesh is reused.
func secondField(p maths.Vec) float64 {
	ellipsoid := func(c, r maths.Vec) float64 {
		q := p.Sub(c)
		x, y, z := q.X/r.X, q.Y/r.Y, q.Z/r.Z
		return (math.Sqrt(x*x+y*y+z*z) - 1) * math.Min(r.X, math.Min(r.Y, r.Z))
	}
	blend := func(a, b, k float64) float64 {
		h := math.Max(k-math.Abs(a-b), 0) / k
		return math.Min(a, b) - .25*k*h*h
	}
	v := ellipsoid(maths.V(.15, 0, 0), maths.V(2.6, .66, .58))
	v = blend(v, ellipsoid(maths.V(-2.7, -.04, 0), maths.V(2, .40, .35)), .20)
	v = blend(v, ellipsoid(maths.V(-4.5, -.20, 0), maths.V(1.35, .23, .20)), .15)
	v = blend(v, ellipsoid(maths.V(3, .05, 0), maths.V(1.30, .52, .48)), .20)
	v = blend(v, ellipsoid(maths.V(4, .0, 0), maths.V(.95, .32, .35)), .15)
	for _, side := range []float64{-1, 1} {
		v = blend(v, ellipsoid(maths.V(1, -.34, side*.75), maths.V(.72, .12, .85)), .15)
		v = blend(v, ellipsoid(maths.V(-2, -.28, side*.65), maths.V(.52, .10, .65)), .13)
	}
	v = blend(v, ellipsoid(maths.V(-5.75, .52, 0), maths.V(.52, 1.05, .12)), .15)
	v = blend(v, ellipsoid(maths.V(-5.92, -1.03, 0), maths.V(.57, 1.30, .12)), .18)
	return v + 1e-7
}

func secondDeform(p maths.Vec, yaw float64) maths.Vec {
	const steps = 80
	u := math.Max(0, math.Min(1, (p.X+7)/12))
	turn := func(t float64) float64 { q := math.Max(0, 1-t/.72); return yaw * q * q }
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
func Second(yaw float64) (*mesh.Mesh, error) {
	if math.IsNaN(yaw) || math.IsInf(yaw, 0) || math.Abs(yaw) > .7 {
		return nil, fmt.Errorf("second mosasaur: invalid yaw")
	}
	base := secondRest()
	p := make([]maths.Vec, len(base.points))
	for i, v := range base.points {
		p[i] = secondDeform(v, yaw)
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
