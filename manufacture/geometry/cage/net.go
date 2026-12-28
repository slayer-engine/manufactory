// Package cage makes a smooth closed skin from a net of few points. A net is
// joined once and divided by Catmull and Clark's rule; the same net can then
// be stood anywhere, and every finer point is a fixed mean of the net's own.
package cage

import (
	"fmt"
	"slices"
)

// quadSides is how many corners a net's ordinary face has.
const quadSides = 4

// Net is how points are joined, and not where they stand. Every edge must be
// shared by two faces, so that the skin is closed.
type Net struct {
	// Count is how many points there are.
	Count int
	// Faces are the corners of each face, counterclockwise from outside. A
	// face may have any number of corners, but four are smoothest.
	Faces [][]int
}

// edge is the two ends of an edge, the smaller first.
type edge [2]int

// edgeOf is the edge between two points.
func edgeOf(first, second int) edge {
	if first > second {
		return edge{second, first}
	}
	return edge{first, second}
}

// joined is what a net says of itself once its edges are found: the edges in
// the order first met, each edge's two faces, and the faces and edges round
// every point.
type joined struct {
	edges  []edge
	number map[edge]int
	beside [][]int
	faces  [][]int
	spokes [][]int
}

// join finds a net's edges, and refuses a net that is not closed.
func (net Net) join() (joined, error) {
	found := joined{number: map[edge]int{},
		faces: make([][]int, net.Count), spokes: make([][]int, net.Count)}
	for index, face := range net.Faces {
		for _, point := range face {
			if point < 0 || point >= net.Count {
				return joined{}, fmt.Errorf("cage: face %d has no point %d",
					index, point)
			}
		}
		for corner, point := range face {
			found.faces[point] = append(found.faces[point], index)
			found.meet(edgeOf(point, face[(corner+1)%len(face)]), index)
		}
	}
	for index, sides := range found.beside {
		if len(sides) != 2 {
			return joined{}, fmt.Errorf("cage: edge %v has %d faces, not two",
				found.edges[index], len(sides))
		}
	}
	return found, nil
}

// meet notes that a face has an edge.
func (found *joined) meet(ends edge, face int) {
	index, known := found.number[ends]
	if !known {
		index = len(found.edges)
		found.number[ends] = index
		found.edges = append(found.edges, ends)
		found.beside = append(found.beside, nil)
		for _, end := range ends {
			found.spokes[end] = append(found.spokes[end], index)
		}
	}
	found.beside[index] = append(found.beside[index], face)
}

// Neighbours are the points joined to each point by an edge.
func (net Net) Neighbours() [][]int {
	near := make([][]int, net.Count)
	for _, face := range net.Faces {
		for corner, point := range face {
			next := face[(corner+1)%len(face)]
			if !slices.Contains(near[point], next) {
				near[point] = append(near[point], next)
			}
			if !slices.Contains(near[next], point) {
				near[next] = append(near[next], point)
			}
		}
	}
	return near
}
