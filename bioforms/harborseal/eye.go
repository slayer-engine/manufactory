package harborseal

import (
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"math"
)

// EyeLens is a flattened closed ellipsoid for the fourth study. Its short
// axis is Z, keeping most of a positioned lens inside the surrounding skin.
func EyeLens() (*mesh.Mesh, error) {
	const rings, sides = 16, 24
	points := []maths.Vec{maths.V(0, 0, -.008)}
	for i := 1; i < rings; i++ {
		t := math.Pi * float64(i) / rings
		for j := 0; j < sides; j++ {
			a := 2 * math.Pi * float64(j) / sides
			points = append(points, maths.V(.033*math.Sin(t)*math.Cos(a), .030*math.Sin(t)*math.Sin(a), -.008*math.Cos(t)))
		}
	}
	points = append(points, maths.V(0, 0, .008))
	end := len(points) - 1
	faces := make([][3]int, 0, 2*rings*sides)
	for j := 0; j < sides; j++ {
		faces = append(faces, [3]int{0, 1 + (j+1)%sides, 1 + j})
	}
	for i := 0; i < rings-2; i++ {
		for j := 0; j < sides; j++ {
			a := 1 + i*sides + j
			b := 1 + i*sides + (j+1)%sides
			faces = append(faces, [3]int{a, b, a + sides}, [3]int{b, b + sides, a + sides})
		}
	}
	for j := 0; j < sides; j++ {
		faces = append(faces, [3]int{end - sides + j, end - sides + (j+1)%sides, end})
	}
	normals := make([]maths.Vec, len(points))
	for _, f := range faces {
		n := points[f[1]].Sub(points[f[0]]).Cross(points[f[2]].Sub(points[f[0]]))
		for _, i := range f {
			normals[i] = normals[i].Add(n)
		}
	}
	return mesh.New(points, faces, normals, true)
}
