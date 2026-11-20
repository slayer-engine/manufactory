// Package mosasaurus studies original, procedural mosasaur skins.
package mosasaurus

import (
	"fmt"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"math"
)

// First is the first continuous body and vertical, downturned tail control.
func First(yaw float64) (*mesh.Mesh, error) {
	if math.IsNaN(yaw) || math.IsInf(yaw, 0) || math.Abs(yaw) > .7 {
		return nil, fmt.Errorf("first mosasaur: invalid yaw")
	}
	const n, m = 120, 40
	build := func(bend float64) []maths.Vec {
		centre := make([]maths.Vec, n+1)
		centre[n] = maths.V(5, 0, 0)
		angles := make([]float64, n+1)
		turn := func(u float64) float64 { q := math.Max(0, 1-u/.7); return bend * q * q }
		for i := n - 1; i >= 0; i-- {
			a := turn((float64(i) + .5) / n)
			centre[i] = centre[i+1].Add(maths.V(-12./n*math.Cos(a), 0, 12./n*math.Sin(a)))
		}
		for i := range angles {
			angles[i] = turn(float64(i) / n)
		}
		out := []maths.Vec{centre[0]}
		for i := 1; i < n; i++ {
			u := float64(i) / n
			thick := math.Pow(math.Sin(math.Pi*u), .62)
			height := .64 * thick
			width := .50 * thick
			fin := math.Exp(-math.Pow((u-.105)/.055, 2))
			down := -.38 * math.Exp(-math.Pow((u-.08)/.09, 2))
			for j := 0; j < m; j++ {
				theta := 2 * math.Pi * float64(j) / m
				s, c := math.Sin(theta), math.Cos(theta)
				lobe := 1.10
				if s < 0 {
					lobe = 1.65
				}
				y := down + s*(height+lobe*fin*math.Pow(math.Abs(s), 8))
				z := width * c
				out = append(out, centre[i].Add(maths.V(math.Sin(angles[i])*z, y, math.Cos(angles[i])*z)))
			}
		}
		return append(out, centre[n])
	}
	rest, points := build(0), build(yaw)
	faces := make([][3]int, 0, 2*n*m)
	for j := 0; j < m; j++ {
		faces = append(faces, [3]int{0, 1 + j, 1 + (j+1)%m})
	}
	for i := 0; i < n-2; i++ {
		for j := 0; j < m; j++ {
			a := 1 + i*m + j
			b := 1 + i*m + (j+1)%m
			faces = append(faces, [3]int{a, a + m, b}, [3]int{b, a + m, b + m})
		}
	}
	end := len(points) - 1
	for j := 0; j < m; j++ {
		faces = append(faces, [3]int{end - m + (j+1)%m, end - m + j, end})
	}
	normals := make([]maths.Vec, len(points))
	for _, f := range faces {
		normal := points[f[1]].Sub(points[f[0]]).Cross(points[f[2]].Sub(points[f[0]]))
		for _, v := range f {
			normals[v] = normals[v].Add(normal)
		}
	}
	return mesh.NewWithRestPoints(points, rest, faces, normals, true)
}
