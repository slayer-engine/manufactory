package mosasaurus

import (
	"fmt"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"math"
	"sync"
)

type fourthRestData struct {
	points []maths.Vec
	faces  [][3]int
}

var fourthRest = sync.OnceValue(fourthBuildRest)

// Fourth builds a new indexed shell with six welded branching fin webs.
func fourthBuildRest() fourthRestData {
	const rings, sides = 160, 48
	type hole struct {
		i0, i1, j0, j1 int
		dir            maths.Vec
	}
	holes := []hole{
		{94, 106, 3, 9, maths.V(-.75, -.20, 1.05)}, {94, 106, 27, 33, maths.V(-.75, -.20, -1.05)},
		{46, 56, 3, 9, maths.V(-.70, -.13, .80)}, {46, 56, 27, 33, maths.V(-.70, -.13, -.80)},
		{9, 19, 15, 21, maths.V(-1.55, 1.32, 0)}, {9, 19, 39, 45, maths.V(-1.8, -1.80, 0)},
	}
	out := fourthRestData{}
	out.points = append(out.points, maths.V(-5.25, -.18, 0))
	idx := func(i, j int) int { return 1 + (i-1)*sides + (j+sides)%sides }
	type station struct{ u, h, w, up float64 }
	profile := []station{{0, 0, 0, -.18}, {.05, .19, .18, -.15}, {.16, .32, .27, -.06}, {.32, .46, .40, 0}, {.52, .67, .58, 0}, {.68, .60, .52, .02}, {.78, .51, .45, .02}, {.90, .34, .32, -.02}, {.98, .24, .23, -.04}, {1, 0, 0, -.04}}
	dimensions := func(u float64) (float64, float64, float64) {
		for i := 1; i < len(profile); i++ {
			a, b := profile[i-1], profile[i]
			if u <= b.u {
				t := (u - a.u) / (b.u - a.u)
				t = t * t * (3 - 2*t)
				return a.h + (b.h-a.h)*t, a.w + (b.w-a.w)*t, a.up + (b.up-a.up)*t
			}
		}
		return 0, 0, 0
	}
	for i := 1; i < rings; i++ {
		u := float64(i) / rings
		x := -5.25 + 10.2*u
		h, w, y := dimensions(u)
		for j := 0; j < sides; j++ {
			a := 2*math.Pi*float64(j)/sides - math.Pi/4
			out.points = append(out.points, maths.V(x, y+h*math.Sin(a), w*math.Cos(a)))
		}
	}
	out.points = append(out.points, maths.V(4.95, -.04, 0))
	end := len(out.points) - 1
	for j := 0; j < sides; j++ {
		out.faces = append(out.faces, [3]int{0, idx(1, j), idx(1, j+1)})
	}
	for i := 1; i < rings-1; i++ {
		for j := 0; j < sides; j++ {
			skip := false
			for _, h := range holes {
				if i >= h.i0 && i < h.i1 && j >= h.j0 && j < h.j1 {
					skip = true
					break
				}
			}
			if skip {
				continue
			}
			a, b, c, d := idx(i, j), idx(i, j+1), idx(i+1, j), idx(i+1, j+1)
			out.faces = append(out.faces, [3]int{a, c, b}, [3]int{b, c, d})
		}
	}
	for j := 0; j < sides; j++ {
		out.faces = append(out.faces, [3]int{idx(rings-1, j+1), idx(rings-1, j), end})
	}
	for _, h := range holes {
		boundary := make([]int, 0, 2*(h.i1-h.i0+h.j1-h.j0))
		for i := h.i0; i < h.i1; i++ {
			boundary = append(boundary, idx(i, h.j0))
		}
		for j := h.j0; j < h.j1; j++ {
			boundary = append(boundary, idx(h.i1, j))
		}
		for i := h.i1; i > h.i0; i-- {
			boundary = append(boundary, idx(i, h.j1))
		}
		for j := h.j1; j > h.j0; j-- {
			boundary = append(boundary, idx(h.i0, j))
		}
		center := maths.Vec{}
		for _, i := range boundary {
			center = center.Add(out.points[i])
		}
		center = center.Scale(1 / float64(len(boundary)))
		previous := boundary
		for ring := 1; ring <= 6; ring++ {
			u := float64(ring) / 7
			scale := (1 - u) * (1 + .45*math.Sin(math.Pi*u))
			next := make([]int, len(boundary))
			for j, i := range boundary {
				next[j] = len(out.points)
				out.points = append(out.points, center.Add(out.points[i].Sub(center).Scale(scale)).Add(h.dir.Scale(u)))
			}
			for j, a := range previous {
				b := previous[(j+1)%len(previous)]
				c, d := next[j], next[(j+1)%len(next)]
				out.faces = append(out.faces, [3]int{a, b, c}, [3]int{b, d, c})
			}
			previous = next
		}
		tip := len(out.points)
		out.points = append(out.points, center.Add(h.dir))
		for j, a := range previous {
			out.faces = append(out.faces, [3]int{a, previous[(j+1)%len(previous)], tip})
		}
	}
	return out
}

func fourthMap(p maths.Vec, phase, amplitude float64) maths.Vec {
	const steps = 80
	u := math.Max(0, math.Min(1, (p.X+5.25)/10.2))
	ang := func(t float64) float64 {
		q := math.Max(0, (.75-t)/.75)
		return amplitude * q * q * math.Sin(phase-3.2*q)
	}
	distance := 10.2 * (1 - u)
	center := maths.V(4.95, 0, 0)
	for i := 0; i < steps; i++ {
		a := ang(1 - (float64(i)+.5)*(1-u)/steps)
		center = center.Add(maths.V(-distance/steps*math.Cos(a), 0, distance/steps*math.Sin(a)))
	}
	a := ang(u)
	extra := p.X - (-5.25 + 10.2*u)
	return center.Add(maths.V(extra*math.Cos(a)+p.Z*math.Sin(a), p.Y, -extra*math.Sin(a)+p.Z*math.Cos(a)))
}
func FourthLandmark(p maths.Vec, phase, amplitude float64) maths.Vec {
	return fourthMap(p, phase, amplitude)
}
func Fourth(phase, amplitude float64) (*mesh.Mesh, error) {
	if math.IsNaN(phase) || math.IsInf(phase, 0) || math.IsNaN(amplitude) || math.IsInf(amplitude, 0) || math.Abs(amplitude) > .7 {
		return nil, fmt.Errorf("fourth mosasaur: invalid pose")
	}
	base := fourthRest()
	points := make([]maths.Vec, len(base.points))
	for i, p := range base.points {
		points[i] = fourthMap(p, phase, amplitude)
	}
	normals := make([]maths.Vec, len(points))
	for _, f := range base.faces {
		n := points[f[1]].Sub(points[f[0]]).Cross(points[f[2]].Sub(points[f[0]]))
		for _, i := range f {
			normals[i] = normals[i].Add(n)
		}
	}
	for i, n := range normals {
		if n == (maths.Vec{}) {
			normals[i] = maths.Up
		}
	}
	return mesh.NewWithRestPoints(points, base.points, base.faces, normals, true)
}
