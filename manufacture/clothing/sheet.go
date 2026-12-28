package clothing

import (
	"fmt"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// sheet is a cloth surface as a grid of places. Columns run so that the
// way along them crossed with the way up the rows points out of the cloth.
type sheet struct {
	rows, cols int
	outer      []maths.Vec
	// round joins the last column to the first, and ring the last row.
	round, ring bool
}

// draw lays a flat sheet of rows by cols places, u across and v up from 0
// to 1, both ends included.
func draw(rows, cols int, place func(u, v float64) maths.Vec) sheet {
	return laid(sheet{rows: rows, cols: cols}, place)
}

// tube lays a sheet whose columns go all the way round; ring makes its
// rows go round too.
func tube(rows, cols int, ring bool, place func(u, v float64) maths.Vec) sheet {
	return laid(sheet{rows: rows, cols: cols, round: true, ring: ring}, place)
}

// laid fills a sheet's grid.
func laid(made sheet, place func(u, v float64) maths.Vec) sheet {
	across, up := made.cols-1, made.rows-1
	if made.round {
		across++
	}
	if made.ring {
		up++
	}
	made.outer = make([]maths.Vec, made.rows*made.cols)
	for row := range made.rows {
		for col := range made.cols {
			made.outer[row*made.cols+col] = place(float64(col)/float64(across),
				float64(row)/float64(up))
		}
	}
	return made
}

// rims is the sheet's edges, each once round, as places in the grid.
func (cloth sheet) rims() [][]int {
	rows, cols := cloth.rows, cloth.cols
	switch {
	case cloth.ring:
		return nil
	case cloth.round:
		var low, high []int
		for col := range cols {
			low = append(low, col)
			high = append(high, (rows-1)*cols+cols-1-col)
		}
		return [][]int{low, high}
	}
	var edge []int
	for col := range cols - 1 {
		edge = append(edge, col)
	}
	for row := range rows - 1 {
		edge = append(edge, row*cols+cols-1)
	}
	for col := cols - 1; col > 0; col-- {
		edge = append(edge, (rows-1)*cols+col)
	}
	for row := rows - 1; row > 0; row-- {
		edge = append(edge, row*cols)
	}
	return [][]int{edge}
}

// quads is the faces of the grid whose first place is at from, turned the
// other way when inward.
func (cloth sheet) quads(faces [][3]int, from int, inward bool) [][3]int {
	rows, cols := cloth.rows-1, cloth.cols-1
	if cloth.ring {
		rows++
	}
	if cloth.round {
		cols++
	}
	for row := range rows {
		for col := range cols {
			a := from + row*cloth.cols + col
			b := from + row*cloth.cols + (col+1)%cloth.cols
			c := from + (row+1)%cloth.rows*cloth.cols + (col+1)%cloth.cols
			d := from + (row+1)%cloth.rows*cloth.cols + col
			if inward {
				b, d = d, b
			}
			faces = append(faces, [3]int{a, b, c}, [3]int{a, c, d})
		}
	}
	return faces
}

// thick gives the sheet its thickness, the edge rolled round, as one
// closed skin of a material.
func (cloth sheet) thick(thickness float64, material *thing.Material) (thing.Thing, error) {
	if cloth.ring && cloth.round {
		// a roll is solid as it stands: an inner face would be a hollow
		return skinned(cloth.outer, cloth.quads(nil, 0, false), material)
	}
	count := len(cloth.outer)
	normals := geometry.UnitNormals(cloth.outer, cloth.quads(nil, 0, false))
	points := append([]maths.Vec(nil), cloth.outer...)
	for i, at := range cloth.outer {
		points = append(points, at.Sub(normals[i].Scale(thickness)))
	}
	faces := cloth.quads(cloth.quads(nil, 0, false), count, true)
	for _, edge := range cloth.rims() {
		middle := len(points)
		for k, at := range edge {
			before, after := edge[(k+len(edge)-1)%len(edge)], edge[(k+1)%len(edge)]
			away := cloth.outer[after].Sub(cloth.outer[before]).Cross(normals[at])
			points = append(points, cloth.outer[at].Sub(normals[at].Scale(thickness/2)).
				Add(away.Unit().Scale(thickness*rolled)))
		}
		for k, at := range edge {
			next := (k + 1) % len(edge)
			a, b, c, d := at, edge[next], middle+next, middle+k
			faces = append(faces, [3]int{a, d, c}, [3]int{a, c, b},
				[3]int{d, a + count, b + count}, [3]int{d, b + count, c})
		}
	}
	return skinned(points, faces, material)
}

// rolled is how far an edge bulges past the cloth, as a share of its
// thickness; picked, for a soft melton edge.
const rolled = .45

// skinned is a smooth mesh of points and faces in a material.
func skinned(points []maths.Vec, faces [][3]int, material *thing.Material) (thing.Thing, error) {
	shape, err := mesh.New(points, faces, geometry.AreaNormals(points, faces), true)
	if err != nil {
		return thing.Thing{}, fmt.Errorf("%s, %d faces from %v: %w", material.Name,
			len(faces), points[0], err)
	}
	return thing.Thing{Shape: shape, Material: material}, nil
}
