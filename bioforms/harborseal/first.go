// Package harborseal develops original, procedural seal skins for controlled studies.
package harborseal

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
)

// First is the cycle-one spindle baseline. Yaw is the rear tangent angle.
func First(yaw float64) (*mesh.Mesh, error) {
	if math.IsNaN(yaw) || math.IsInf(yaw, 0) || math.Abs(yaw) > math.Pi/2 {
		return nil, fmt.Errorf("first seal: yaw outside finite 90-degree limit")
	}
	const sections, around = 80, 32
	rest := firstPoints(0)
	points := firstPoints(yaw)
	faces := make([][3]int, 0, 2*sections*around)
	for j := 0; j < around; j++ {
		faces = append(faces, [3]int{0, 1 + (j+1)%around, 1 + j})
	}
	for i := 0; i < sections-2; i++ {
		for j := 0; j < around; j++ {
			a := 1 + i*around + j
			b := 1 + i*around + (j+1)%around
			c := a + around
			d := b + around
			faces = append(faces, [3]int{a, b, c}, [3]int{b, d, c})
		}
	}
	last := len(points) - 1
	start := last - around
	for j := 0; j < around; j++ {
		faces = append(faces, [3]int{start + j, start + (j+1)%around, last})
	}
	for i := range faces {
		faces[i][1], faces[i][2] = faces[i][2], faces[i][1]
	}
	normal := make([]maths.Vec, len(points))
	for _, f := range faces {
		n := points[f[1]].Sub(points[f[0]]).Cross(points[f[2]].Sub(points[f[0]]))
		for _, i := range f {
			normal[i] = normal[i].Add(n)
		}
	}
	return mesh.NewWithRestPoints(points, rest, faces, normal, true)
}

func firstPoints(yaw float64) []maths.Vec {
	const sections, around = 80, 32
	p := make([]maths.Vec, 0, 2+(sections-1)*around)
	// Integrate from head to tail. Frames rotate about vertical, so each
	// cross section remains perpendicular to the backbone tangent.
	centers := make([]maths.Vec, sections+1)
	angles := make([]float64, sections+1)
	centers[sections] = maths.V(.9, 0, 0)
	for i := sections - 1; i >= 0; i-- {
		u := (float64(i) + .5) / sections
		a := yaw * (1 - u) * (1 - u)
		centers[i] = centers[i+1].Add(maths.V(-1.8/sections*math.Cos(a), 0, 1.8/sections*math.Sin(a)))
	}
	for i := range angles {
		u := float64(i) / sections
		angles[i] = yaw * (1 - u) * (1 - u)
	}
	p = append(p, centers[0])
	for i := 1; i < sections; i++ {
		u := float64(i) / sections
		r := math.Pow(math.Sin(math.Pi*u), .56)
		a := angles[i]
		for j := 0; j < around; j++ {
			t := 2 * math.Pi * float64(j) / around
			y := .29 * r * math.Sin(t)
			z := .31 * r * math.Cos(t)
			p = append(p, centers[i].Add(maths.V(math.Sin(a)*z, y, math.Cos(a)*z)))
		}
	}
	return append(p, centers[sections])
}
