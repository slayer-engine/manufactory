package briar

import (
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// sheet is a skin sewn from rows of places, each row a ring or a lone pole.
type sheet struct {
	points []maths.Vec
	faces  [][3]int
}

// stitch sews rows into a skin, the last to the first as well when loop is
// set. Every ring has the same number of places.
func stitch(rows [][]maths.Vec, loop bool) sheet {
	var made sheet
	starts := make([]int, len(rows))
	for i, row := range rows {
		starts[i] = len(made.points)
		made.points = append(made.points, row...)
	}
	pairs := len(rows) - 1
	if loop {
		pairs++
	}
	for i := range pairs {
		j := (i + 1) % len(rows)
		made.join(starts[i], len(rows[i]), starts[j], len(rows[j]))
	}
	if geometry.SignedVolume6(made.points, made.faces) < 0 {
		geometry.ReverseFaces(made.faces)
	}
	return made
}

// join faces the gap between two rows. A row of one place is a pole.
func (made *sheet) join(low, lows, high, highs int) {
	around := max(lows, highs)
	for k := range around {
		a, b := low+k%lows, low+(k+1)%lows
		c, d := high+k%highs, high+(k+1)%highs
		if a != b {
			made.faces = append(made.faces, [3]int{a, b, d})
		}
		if c != d {
			made.faces = append(made.faces, [3]int{a, d, c})
		}
	}
}

// ring is a circle of places about an axis along Y at a height.
func ring(radius, up float64, around int,
	bump func(turn float64) float64) []maths.Vec {
	if radius == 0 {
		return []maths.Vec{maths.V(0, up, 0)}
	}
	places := make([]maths.Vec, around)
	for k := range places {
		turn := 2 * math.Pi * float64(k) / float64(around)
		sin, cos := math.Sincos(turn)
		out := radius
		if bump != nil {
			out += bump(turn)
		}
		places[k] = maths.V(out*sin, up, out*cos)
	}
	return places
}

// moved is the skin with every place passed through to.
func (made sheet) moved(to func(maths.Vec) maths.Vec) sheet {
	points := make([]maths.Vec, len(made.points))
	for i, p := range made.points {
		points[i] = to(p)
	}
	return sheet{points: points, faces: made.faces}
}

// closed is the skin as a mesh with smooth normals.
func (made sheet) closed() (*shape.Mesh, error) {
	return shape.NewMesh(made.points, made.faces,
		geometry.SmoothNormals(made.points, made.faces), true)
}

// split parts a closed skin in two by face, keeping the whole skin's
// normals, so no crease shows where one paint gives way to the other.
func (made sheet) split(second func(face [3]int) bool) (one,
	two *shape.Mesh, err error) {
	normals := geometry.SmoothNormals(made.points, made.faces)
	var halves [2][][3]int
	for _, face := range made.faces {
		half := 0
		if second(face) {
			half = 1
		}
		halves[half] = append(halves[half], face)
	}
	var meshes [2]*shape.Mesh
	for half, faces := range halves {
		if len(faces) == 0 {
			continue
		}
		meshes[half], err = part(made.points, normals, faces)
		if err != nil {
			return nil, nil, err
		}
	}
	return meshes[0], meshes[1], nil
}

// part is some faces of a skin as a mesh of their own.
func part(points, normals []maths.Vec,
	faces [][3]int) (*shape.Mesh, error) {
	index := map[int]int{}
	var places, leans []maths.Vec
	kept := make([][3]int, len(faces))
	for i, face := range faces {
		for k, old := range face {
			now, seen := index[old]
			if !seen {
				now = len(places)
				index[old] = now
				places, leans = append(places, points[old]),
					append(leans, normals[old])
			}
			kept[i][k] = now
		}
	}
	return shape.NewSurfaceMesh(places, kept, leans)
}
