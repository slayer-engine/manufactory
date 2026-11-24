package manufacture

import "github.com/janearc/slayer/maths"

// animalAreaNormals sums the oriented triangle areas at each vertex.
// Callers choose how to normalize or handle an unreferenced vertex.
func animalAreaNormals(points []maths.Vec, faces [][3]int) []maths.Vec {
	normals := make([]maths.Vec, len(points))
	for _, face := range faces {
		origin := points[face[0]]
		area := points[face[1]].Sub(origin).Cross(points[face[2]].Sub(origin))
		for _, index := range face {
			normals[index] = normals[index].Add(area)
		}
	}
	return normals
}
