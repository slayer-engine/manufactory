package solid

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Cut is a stone: flat faces round some places, each face a run of them in
// either order, and every edge sharp. It must bulge everywhere, for a face's
// outside is the side away from the middle.
func Cut(places []maths.Vec, faces [][]int) *Shape {
	made := &Shape{}
	var middle maths.Vec
	for _, at := range places {
		middle = middle.Add(at.Scale(1 / float64(len(places))))
	}
	for _, face := range faces {
		a, b, c := places[face[0]], places[face[1]], places[face[2]]
		out := b.Sub(a).Cross(c.Sub(a)).Unit()
		flip := out.Dot(a.Sub(middle)) < 0
		if flip {
			out = out.Neg()
		}
		first := len(made.Points)
		for _, k := range face {
			made.add(places[k], out)
		}
		for k := 2; k < len(face); k++ {
			one := [3]int{first, first + k - 1, first + k}
			if flip {
				one[1], one[2] = one[2], one[1]
			}
			made.Faces = append(made.Faces, one)
		}
	}
	return made
}

// Brilliant is a round stone a metre in radius, table up z: a flat table, a
// ring of kites and a ring of threes between it and the girdle, and a point
// below.
func Brilliant(sides int) *Shape {
	const table, crown, girdle, foot = .56, .34, .0, -.72
	var places []maths.Vec
	ring := func(radius, high, turn float64) {
		for k := range sides {
			sine, cosine := math.Sincos(2 * math.Pi * (float64(k) + turn) / float64(sides))
			places = append(places, maths.V(radius*cosine, radius*sine, high))
		}
	}
	ring(table, crown, .5)
	ring(1, girdle, 0)
	places = append(places, maths.V(0, 0, foot))
	top := make([]int, sides)
	var faces [][]int
	for k := range sides {
		next := (k + 1) % sides
		top[k] = k
		faces = append(faces, []int{k, sides + k, sides + next}, []int{k, next, sides + next}, []int{sides + k, sides + next, 2 * sides})
	}
	return Cut(places, append(faces, top))
}

// Marquise is a long stone from nought to one along x, half as wide as wide
// says, table up z: pointed at both ends, as a petal is.
func Marquise(wide float64) *Shape {
	const high, foot = .20, -.14
	// the girdle, from the near point round, and the table over it
	places := []maths.Vec{{}, {X: .30, Y: -.72 * wide}, {X: .62, Y: -wide}, {X: .88, Y: -.52 * wide}, {X: 1},
		{X: .88, Y: .52 * wide}, {X: .62, Y: wide}, {X: .30, Y: .72 * wide},
		{X: .36, Z: high}, {X: .60, Y: -.42 * wide, Z: high}, {X: .80, Z: high}, {X: .60, Y: .42 * wide, Z: high},
		{X: .56, Z: foot}}
	faces := [][]int{{8, 9, 10, 11}, {0, 1, 8}, {1, 2, 9}, {1, 9, 8}, {2, 3, 9}, {3, 10, 9}, {3, 4, 10},
		{4, 5, 10}, {5, 11, 10}, {5, 6, 11}, {6, 7, 11}, {7, 8, 11}, {7, 0, 8}}
	for k := range 8 {
		faces = append(faces, []int{k, (k + 1) % 8, 12})
	}
	return Cut(places, faces)
}

// Set is a shape moved, turned and made larger or smaller.
func (shape *Shape) Set(at maths.Vec, turn maths.Orientation, size float64) *Shape {
	made := &Shape{Faces: shape.Faces}
	for k, one := range shape.Points {
		made.Points = append(made.Points, at.Add(turn.Out(one.Scale(size))))
		made.Out = append(made.Out, turn.Out(shape.Out[k]))
	}
	return made
}
