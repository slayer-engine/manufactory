package harborseal

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
)

// Third constructs a different topology: four sewn, tapered branches
// share their boundary vertices with a closed body shell.
func Third(yaw float64) (*mesh.Mesh, error) {
	if math.IsNaN(yaw) || math.IsInf(yaw, 0) || math.Abs(yaw) > math.Pi/2 {
		return nil, fmt.Errorf("third seal: invalid yaw")
	}
	const n, m = 96, 48
	type opening struct {
		i0, i1, j0, j1 int
		side           float64
		hind           bool
	}
	holes := []opening{{60, 68, 3, 9, 1, false}, {60, 68, 27, 33, -1, false}, {10, 16, 3, 9, 1, true}, {10, 16, 27, 33, -1, true}}
	points := make([]maths.Vec, 0, 2+(n-1)*m+400)
	points = append(points, maths.V(-.9, 0, 0))
	idx := func(i, j int) int { return 1 + (i-1)*m + (j+m)%m }
	for i := 1; i < n; i++ {
		u := float64(i) / n
		x := 1.8*u - .9
		r := math.Pow(math.Sin(math.Pi*u), .48)
		h := .31 * r * (1 - .18*math.Pow(u, 5))
		w := .325 * r * (1 - .28*math.Pow(u, 4))
		up := .018 * math.Exp(-math.Pow((u-.89)/.13, 2))
		for j := 0; j < m; j++ {
			a := 2*math.Pi*float64(j)/m - math.Pi/4
			points = append(points, maths.V(x, up+h*math.Sin(a), w*math.Cos(a)))
		}
	}
	points = append(points, maths.V(.9, .01, 0))
	end := len(points) - 1
	faces := make([][3]int, 0, 2*n*m+1000)
	for j := 0; j < m; j++ {
		faces = append(faces, [3]int{0, idx(1, j), idx(1, j+1)})
	}
	for i := 1; i < n-1; i++ {
		for j := 0; j < m; j++ {
			omitted := false
			for _, h := range holes {
				if i >= h.i0 && i < h.i1 && j >= h.j0 && j < h.j1 {
					omitted = true
					break
				}
			}
			if omitted {
				continue
			}
			a, b, c, d := idx(i, j), idx(i, j+1), idx(i+1, j), idx(i+1, j+1)
			faces = append(faces, [3]int{a, c, b}, [3]int{b, c, d})
		}
	}
	for j := 0; j < m; j++ {
		faces = append(faces, [3]int{idx(n-1, j+1), idx(n-1, j), end})
	}
	for _, h := range holes {
		loop := []int{}
		for i := h.i0; i < h.i1; i++ {
			loop = append(loop, idx(i, h.j0))
		}
		for j := h.j0; j < h.j1; j++ {
			loop = append(loop, idx(h.i1, j))
		}
		for i := h.i1; i > h.i0; i-- {
			loop = append(loop, idx(i, h.j1))
		}
		for j := h.j1; j > h.j0; j-- {
			loop = append(loop, idx(h.i0, j))
		}
		centre := maths.Vec{}
		for _, v := range loop {
			centre = centre.Add(points[v])
		}
		centre = centre.Scale(1 / float64(len(loop)))
		direction := maths.V(-.18, -.07, h.side*.20)
		if h.hind {
			direction = maths.V(-.24, -.015, h.side*.10)
		}
		prev := loop
		for ring := 1; ring <= 4; ring++ {
			t := float64(ring) / 5
			scale := 1 - t*t
			next := make([]int, len(loop))
			for k, v := range loop {
				next[k] = len(points)
				points = append(points, centre.Add(points[v].Sub(centre).Scale(scale)).Add(direction.Scale(t)))
			}
			for k, a := range prev {
				b := prev[(k+1)%len(prev)]
				c := next[k]
				d := next[(k+1)%len(next)]
				faces = append(faces, [3]int{a, b, c}, [3]int{b, d, c})
			}
			prev = next
		}
		tip := len(points)
		points = append(points, centre.Add(direction))
		for k, a := range prev {
			faces = append(faces, [3]int{a, prev[(k+1)%len(prev)], tip})
		}
	}
	rest := append([]maths.Vec(nil), points...)
	centres := make([]maths.Vec, n+1)
	centres[n] = maths.V(.9, 0, 0)
	angle := func(u float64) float64 { u = math.Max(0, math.Min(1, u)); p := 1 - u; return yaw * p * p }
	for i := n - 1; i >= 0; i-- {
		a := angle((float64(i) + .5) / n)
		centres[i] = centres[i+1].Add(maths.V(-1.8/n*math.Cos(a), 0, 1.8/n*math.Sin(a)))
	}
	for k, p := range points {
		u := (p.X + .9) / 1.8
		clamped := math.Max(0, math.Min(1, u))
		z := clamped * n
		i := int(z)
		if i == n {
			i = n - 1
		}
		f := z - float64(i)
		centre := centres[i].Scale(1 - f).Add(centres[i+1].Scale(f))
		a := angle(u)
		outside := p.X - (-.9 + 1.8*clamped)
		points[k] = centre.Add(maths.V(outside*math.Cos(a)+p.Z*math.Sin(a), p.Y, -outside*math.Sin(a)+p.Z*math.Cos(a)))
	}
	normals := make([]maths.Vec, len(points))
	for _, f := range faces {
		normal := points[f[1]].Sub(points[f[0]]).Cross(points[f[2]].Sub(points[f[0]]))
		for _, v := range f {
			normals[v] = normals[v].Add(normal)
		}
	}
	for i, n := range normals {
		if n == (maths.Vec{}) {
			normals[i] = maths.Up
		}
	}
	return mesh.NewWithRestPoints(points, rest, faces, normals, true)
}

// ThirdLandmark follows the same integrated centreline as Third. It is
// suitable for head-mounted details; points in a flipper need their own rig.
func ThirdLandmark(p maths.Vec, yaw float64) maths.Vec {
	const n = 96
	angle := func(u float64) float64 { u = math.Max(0, math.Min(1, u)); q := 1 - u; return yaw * q * q }
	centres := [n + 1]maths.Vec{}
	centres[n] = maths.V(.9, 0, 0)
	for i := n - 1; i >= 0; i-- {
		a := angle((float64(i) + .5) / n)
		centres[i] = centres[i+1].Add(maths.V(-1.8/n*math.Cos(a), 0, 1.8/n*math.Sin(a)))
	}
	u := (p.X + .9) / 1.8
	clamped := math.Max(0, math.Min(1, u))
	z := clamped * n
	i := int(z)
	if i == n {
		i = n - 1
	}
	f := z - float64(i)
	centre := centres[i].Scale(1 - f).Add(centres[i+1].Scale(f))
	a := angle(u)
	outside := p.X - (-.9 + 1.8*clamped)
	return centre.Add(maths.V(outside*math.Cos(a)+p.Z*math.Sin(a), p.Y, -outside*math.Sin(a)+p.Z*math.Cos(a)))
}
