package harborseal

import (
	"fmt"
	"math"
	"sync"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
)

type fourthSurface struct {
	points []maths.Vec
	faces  [][3]int
}

var fourthRest = sync.OnceValue(fourthConstruct)

// Fourth extracts a new blended implicit skin, then bends its rest vertices.
func Fourth(yaw float64) (*mesh.Mesh, error) {
	if math.IsNaN(yaw) || math.IsInf(yaw, 0) || math.Abs(yaw) > math.Pi/2 {
		return nil, fmt.Errorf("fourth seal: invalid yaw")
	}
	base := fourthRest()
	points := make([]maths.Vec, len(base.points))
	for i, p := range base.points {
		points[i] = fourthDeform(p, yaw)
	}
	normals := make([]maths.Vec, len(points))
	for _, f := range base.faces {
		normal := points[f[1]].Sub(points[f[0]]).Cross(points[f[2]].Sub(points[f[0]]))
		for _, v := range f {
			normals[v] = normals[v].Add(normal)
		}
	}
	return mesh.NewWithRestPoints(points, base.points, base.faces, normals, true)
}

// FourthLandmark follows a body-mounted detail through the same frame field.
func FourthLandmark(p maths.Vec, yaw float64) maths.Vec { return fourthDeform(p, yaw) }

func fourthDeform(p maths.Vec, yaw float64) maths.Vec {
	const steps = 72
	u := math.Max(0, math.Min(1, (p.X+.9)/1.8))
	angle := func(t float64) float64 { q := math.Max(0, (.85-t)/.85); return yaw * q * q * (3 - 2*q) }
	span := (1 - u) * 1.8
	mid := maths.V(.9, 0, 0)
	for i := 0; i < steps; i++ {
		t := 1 - (float64(i)+.5)*(1-u)/steps
		a := angle(t)
		mid = mid.Add(maths.V(-span/steps*math.Cos(a), 0, span/steps*math.Sin(a)))
	}
	a := angle(u)
	outside := p.X - (-.9 + 1.8*u)
	return mid.Add(maths.V(outside*math.Cos(a)+p.Z*math.Sin(a), p.Y, -outside*math.Sin(a)+p.Z*math.Cos(a)))
}

func fourthConstruct() fourthSurface {
	// Each field is an authored mass; the blended field is not sampled data.
	ellipsoid := func(p, c, r maths.Vec) float64 {
		x := (p.X - c.X) / r.X
		y := (p.Y - c.Y) / r.Y
		z := (p.Z - c.Z) / r.Z
		return (math.Sqrt(x*x+y*y+z*z) - 1) * math.Min(r.X, math.Min(r.Y, r.Z))
	}
	blend := func(a, b, k float64) float64 {
		h := math.Max(k-math.Abs(a-b), 0) / k
		return math.Min(a, b) - h*h*k*.25
	}
	field := func(p maths.Vec) float64 {
		v := ellipsoid(p, maths.V(-.12, 0, 0), maths.V(.68, .30, .32))
		v = blend(v, ellipsoid(p, maths.V(.48, .015, 0), maths.V(.29, .205, .20)), .11)
		v = blend(v, ellipsoid(p, maths.V(.72, -.015, 0), maths.V(.15, .10, .125)), .075)
		for _, side := range []float64{-1, 1} {
			// Rotated ellipsoid axes form a small swept-back foreflipper.
			q := p.Sub(maths.V(.22, -.09, side*.27))
			a := side * .5
			local := maths.V(q.X*math.Cos(a)-q.Z*math.Sin(a), q.Y, q.X*math.Sin(a)+q.Z*math.Cos(a))
			v = blend(v, ellipsoid(local, maths.Vec{}, maths.V(.21, .06, .115)), .065)
			q = p.Sub(maths.V(-.70, -.025, side*.13))
			a = -side * .35
			local = maths.V(q.X*math.Cos(a)-q.Z*math.Sin(a), q.Y, q.X*math.Sin(a)+q.Z*math.Cos(a))
			v = blend(v, ellipsoid(local, maths.Vec{}, maths.V(.24, .055, .09)), .06)
		}
		return v + 1e-7
	}
	return polygonizeSealField(field)
}
