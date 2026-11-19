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
	const step = .025
	const nx, ny, nz = 83, 39, 49
	coord := func(i, j, k int) maths.Vec {
		return maths.V(-1.05+float64(i)*step, -.475+float64(j)*step, -.60+float64(k)*step)
	}
	id := func(i, j, k int) int { return i + nx*(j+ny*k) }
	vals := make([]float64, nx*ny*nz)
	xyz := make([]maths.Vec, len(vals))
	for k := 0; k < nz; k++ {
		for j := 0; j < ny; j++ {
			for i := 0; i < nx; i++ {
				v := id(i, j, k)
				xyz[v] = coord(i, j, k)
				vals[v] = field(xyz[v])
			}
		}
	}
	out := fourthSurface{}
	edges := make(map[uint64]int)
	cut := func(a, b int) int {
		if a > b {
			a, b = b, a
		}
		key := uint64(a)<<32 | uint64(b)
		if i, ok := edges[key]; ok {
			return i
		}
		t := vals[a] / (vals[a] - vals[b])
		p := xyz[a].Add(xyz[b].Sub(xyz[a]).Scale(t))
		i := len(out.points)
		out.points = append(out.points, p)
		edges[key] = i
		return i
	}
	add := func(a, b, c int, away maths.Vec) {
		p, q, r := out.points[a], out.points[b], out.points[c]
		if q.Sub(p).Cross(r.Sub(p)).Dot(away) < 0 {
			b, c = c, b
		}
		out.faces = append(out.faces, [3]int{a, b, c})
	}
	tets := [6][4]int{{0, 1, 3, 7}, {0, 3, 2, 7}, {0, 2, 6, 7}, {0, 6, 4, 7}, {0, 4, 5, 7}, {0, 5, 1, 7}}
	for k := 0; k < nz-1; k++ {
		for j := 0; j < ny-1; j++ {
			for i := 0; i < nx-1; i++ {
				corners := [8]int{id(i, j, k), id(i+1, j, k), id(i, j+1, k), id(i+1, j+1, k), id(i, j, k+1), id(i+1, j, k+1), id(i, j+1, k+1), id(i+1, j+1, k+1)}
				for _, tet := range tets {
					inside := make([]int, 0, 4)
					outside := make([]int, 0, 4)
					for _, t := range tet {
						v := corners[t]
						if vals[v] < 0 {
							inside = append(inside, v)
						} else {
							outside = append(outside, v)
						}
					}
					if len(inside) == 0 || len(inside) == 4 {
						continue
					}
					incentre, outcentre := maths.Vec{}, maths.Vec{}
					for _, v := range inside {
						incentre = incentre.Add(xyz[v])
					}
					for _, v := range outside {
						outcentre = outcentre.Add(xyz[v])
					}
					away := outcentre.Scale(1 / float64(len(outside))).Sub(incentre.Scale(1 / float64(len(inside))))
					if len(inside) == 1 {
						a := inside[0]
						add(cut(a, outside[0]), cut(a, outside[1]), cut(a, outside[2]), away)
					} else if len(inside) == 3 {
						a := outside[0]
						add(cut(a, inside[0]), cut(a, inside[1]), cut(a, inside[2]), away)
					} else {
						a, b := inside[0], inside[1]
						c, d := outside[0], outside[1]
						ac, ad, bc, bd := cut(a, c), cut(a, d), cut(b, c), cut(b, d)
						add(ac, bc, bd, away)
						add(ac, bd, ad, away)
					}
				}
			}
		}
	}
	return out
}
