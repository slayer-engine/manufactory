package mosasaurus

import (
	"fmt"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"math"
	"sync"
)

var fifthRest = sync.OnceValue(func() implicitSurface { return polygonizeMosasaurField(fifthField, .10, 126, 58, 52) })

type point2 struct{ x, y float64 }

// signedPlanar is the signed Euclidean distance to a closed authored outline.
func signedPlanar(x, y float64, poly []point2) float64 {
	inside := false
	best := math.Inf(1)
	for i, a := range poly {
		b := poly[(i+1)%len(poly)]
		dx, dy := b.x-a.x, b.y-a.y
		t := math.Max(0, math.Min(1, ((x-a.x)*dx+(y-a.y)*dy)/(dx*dx+dy*dy)))
		dist := math.Hypot(x-(a.x+t*dx), y-(a.y+t*dy))
		best = math.Min(best, dist)
		if (a.y > y) != (b.y > y) && x < (b.x-a.x)*(y-a.y)/(b.y-a.y)+a.x {
			inside = !inside
		}
	}
	if inside {
		return -best
	}
	return best
}

// fifthField is an original authored body, jaw and extruded caudal/paddle
// web assembly. The outlines are hypotheses, not fossil-derived meshes.
func fifthField(p maths.Vec) float64 {
	oval := func(c, r maths.Vec) float64 {
		q := p.Sub(c)
		x, y, z := q.X/r.X, q.Y/r.Y, q.Z/r.Z
		return (math.Sqrt(x*x+y*y+z*z) - 1) * math.Min(r.X, math.Min(r.Y, r.Z))
	}
	union := func(a, b, k float64) float64 {
		h := math.Max(k-math.Abs(a-b), 0) / k
		return math.Min(a, b) - .25*k*h*h
	}
	v := oval(maths.V(0, 0, 0), maths.V(2.65, .68, .62))
	v = union(v, oval(maths.V(-2.8, -.08, 0), maths.V(1.9, .38, .33)), .16)
	v = union(v, oval(maths.V(-4.5, -.17, 0), maths.V(.95, .19, .18)), .10)
	v = union(v, oval(maths.V(2.9, .03, 0), maths.V(1.4, .50, .46)), .16)
	v = union(v, oval(maths.V(3.75, -.12, 0), maths.V(1.05, .30, .34)), .09)
	caudal := []point2{{-4.7, -.05}, {-5.05, .38}, {-5.5, 1.13}, {-6.1, 1.62}, {-5.93, 1.03}, {-5.62, .34}, {-5.48, -.16}, {-5.82, -.82}, {-6.55, -1.87}, {-5.82, -1.42}, {-5.2, -.66}, {-4.7, -.28}}
	tail := math.Max(signedPlanar(p.X, p.Y, caudal), math.Abs(p.Z)-.14)
	v = union(v, tail, .11)
	fore := []point2{{1.35, .30}, {.75, .68}, {-.20, 1.63}, {-.63, 1.55}, {-.58, 1.18}, {-.35, .60}, {-.05, .32}}
	hind := []point2{{-1.65, .25}, {-2.10, .53}, {-2.72, 1.27}, {-3.05, 1.20}, {-2.94, .82}, {-2.53, .34}}
	for _, side := range []float64{-1, 1} {
		z := p.Z * side
		ycentre := -.25 - .07*math.Max(0, z-.4)
		f := math.Max(signedPlanar(p.X, z, fore), math.Abs(p.Y-ycentre)-.14)
		h := math.Max(signedPlanar(p.X, z, hind), math.Abs(p.Y-ycentre)-.12)
		v = union(v, f, .10)
		v = union(v, h, .09)
	}
	return v + 1e-7
}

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
func FifthLandmark(p maths.Vec, phase, amplitude float64) maths.Vec {
	return fifthMap(p, phase, amplitude)
}
func Fifth(phase, amplitude float64) (*mesh.Mesh, error) {
	if math.IsNaN(phase) || math.IsInf(phase, 0) || math.IsNaN(amplitude) || math.IsInf(amplitude, 0) || math.Abs(amplitude) > .7 {
		return nil, fmt.Errorf("fifth mosasaur: invalid pose")
	}
	base := fifthRest()
	p := make([]maths.Vec, len(base.points))
	for i, v := range base.points {
		p[i] = fifthMap(v, phase, amplitude)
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

// FifthFaceSurface finds the lateral surface at an authored head coordinate.
func FifthFaceSurface(x, y, side float64) maths.Vec {
	outer, inner := 1.2, 1.2
	for inner > 0 && fifthField(maths.V(x, y, side*inner)) > 0 {
		inner -= .005
	}
	for i := 0; i < 32; i++ {
		mid := (outer + inner) / 2
		if fifthField(maths.V(x, y, side*mid)) > 0 {
			outer = mid
		} else {
			inner = mid
		}
	}
	return maths.V(x, y, side*(outer+inner)/2)
}
