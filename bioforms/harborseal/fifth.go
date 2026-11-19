package harborseal

import (
	"fmt"
	"math"
	"sync"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
)

// Fifth is a new assembly and deformation control. The lattice polygonizer
// is shared geometry infrastructure, not a previous candidate's mesh.
var fifthRest = sync.OnceValue(func() fourthSurface { return polygonizeSealField(fifthField) })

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
	v := oval(maths.V(-.13, 0, 0), maths.V(.62, .30, .315))
	v = union(v, oval(maths.V(.36, .015, 0), maths.V(.30, .235, .225)), .13)
	v = union(v, oval(maths.V(.58, .025, 0), maths.V(.205, .175, .18)), .09)
	for _, side := range []float64{-1, 1} {
		// Cheek pads create a short, broad and bilateral muzzle.
		v = union(v, oval(maths.V(.735, -.045, side*.048), maths.V(.145, .09, .083)), .06)
		// Paired foreflippers and hindflippers retain independent tips.
		v = union(v, oval(maths.V(.17, -.12, side*.275), maths.V(.19, .05, .10)), .035)
		v = union(v, oval(maths.V(-.69, -.03, side*.13), maths.V(.27, .047, .068)), .025)
	}
	return v + 1e-7
}

func Fifth(yaw, feather float64) (*mesh.Mesh, error) {
	if math.IsNaN(yaw) || math.IsInf(yaw, 0) || math.Abs(yaw) > math.Pi/2 || math.IsNaN(feather) || math.IsInf(feather, 0) || math.Abs(feather) > .4 {
		return nil, fmt.Errorf("fifth seal: pose out of range")
	}
	base := fifthRest()
	points := make([]maths.Vec, len(base.points))
	for i, p := range base.points {
		points[i] = fifthDeform(p, yaw, feather)
	}
	normals := make([]maths.Vec, len(points))
	for _, f := range base.faces {
		n := points[f[1]].Sub(points[f[0]]).Cross(points[f[2]].Sub(points[f[0]]))
		for _, v := range f {
			normals[v] = normals[v].Add(n)
		}
	}
	return mesh.NewWithRestPoints(points, base.points, base.faces, normals, true)
}

// FifthLandmark transforms head or body coordinates consistently with the skin.
func FifthLandmark(p maths.Vec, yaw, feather float64) maths.Vec { return fifthDeform(p, yaw, feather) }

func fifthDeform(p maths.Vec, yaw, feather float64) maths.Vec {
	// A posterior feather is an authored rig control, not measured kinematics.
	f := math.Max(0, math.Min(1, (-p.X-.55)/.25))
	f = f * f * (3 - 2*f)
	// A smooth transition avoids a discontinuity at the body's midline.
	side := math.Tanh(p.Z / .04)
	twist := feather * side * f
	y, z := p.Y*math.Cos(twist)-p.Z*math.Sin(twist), p.Y*math.Sin(twist)+p.Z*math.Cos(twist)
	// Spread the rotation over as much of the spine as possible to lower local stretch.
	const steps = 80
	u := math.Max(0, math.Min(1, (p.X+.9)/1.8))
	heading := func(t float64) float64 { return yaw * (1 - t) }
	distance := 1.8 * (1 - u)
	centre := maths.V(.9, 0, 0)
	for i := 0; i < steps; i++ {
		a := heading(1 - (float64(i)+.5)*(1-u)/steps)
		centre = centre.Add(maths.V(-distance/steps*math.Cos(a), 0, distance/steps*math.Sin(a)))
	}
	a := heading(u)
	outside := p.X - (-.9 + 1.8*u)
	return centre.Add(maths.V(outside*math.Cos(a)+z*math.Sin(a), y, -outside*math.Sin(a)+z*math.Cos(a)))
}

// FifthEye returns an authored eye location solved on the rest field and
// an approximate outward normal. It does not claim a measured eye landmark.
func FifthEye(side float64) (maths.Vec, maths.Vec) {
	y, z := .075, side*.14
	outside := .97
	inside := outside
	for inside > -.5 && fifthField(maths.V(inside, y, z)) > 0 {
		inside -= .002
	}
	for i := 0; i < 32; i++ {
		mid := (outside + inside) / 2
		if fifthField(maths.V(mid, y, z)) > 0 {
			outside = mid
		} else {
			inside = mid
		}
	}
	p := maths.V((outside+inside)/2, y, z)
	const e = .0002
	normal := maths.V(fifthField(p.Add(maths.V(e, 0, 0)))-fifthField(p.Sub(maths.V(e, 0, 0))), fifthField(p.Add(maths.V(0, e, 0)))-fifthField(p.Sub(maths.V(0, e, 0))), fifthField(p.Add(maths.V(0, 0, e)))-fifthField(p.Sub(maths.V(0, 0, e)))).Unit()
	return p.Add(normal.Scale(.006)), normal
}
