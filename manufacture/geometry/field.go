package geometry

import (
	"fmt"
	"math"
	"runtime"
	"sync"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// SmoothMin blends two signed fields over a positive width.
func SmoothMin(a, b, width float64) float64 {
	h := math.Max(width-math.Abs(a-b), 0) / width
	return math.Min(a, b) - width*h*h*.25
}

// FieldMesh uses the original coarse grid for a scalar-field skin.
func FieldMesh(field func(maths.Vec) float64, warp func(maths.Vec) maths.Vec) (*shape.Mesh, error) {
	return FieldMeshGrid(field, warp, 70, 38, 44)
}

// FieldMeshFine is generic scalar-field triangulation on a grid of
// 112 by 64 by 80 cells; it contains no animal shape.
func FieldMeshFine(field func(maths.Vec) float64, warp func(maths.Vec) maths.Vec) (*shape.Mesh, error) {
	return FieldMeshGrid(field, warp, 112, 64, 80)
}

// FieldMeshGrid triangulates the zero set of a scalar field over the
// box from -1.9 to 1.9 in x, -.75 to .75 in y and -1 to 1 in z, split into
// nx by ny by nz cells, then moves every vertex through warp.
func FieldMeshGrid(field func(maths.Vec) float64, warp func(maths.Vec) maths.Vec, nx, ny, nz int) (*shape.Mesh, error) {
	return fieldMesh(field, warp, nil, nx, ny, nz, 1)
}

// FieldMeshShared is FieldMeshGrid with the field sampled by several
// goroutines at once, so the field must be safe to call from them. The
// mesh is the same.
func FieldMeshShared(field func(maths.Vec) float64, warp func(maths.Vec) maths.Vec, nx, ny, nz int) (*shape.Mesh, error) {
	return fieldMesh(field, warp, nil, nx, ny, nz, fieldHands())
}

// FieldMeshSparse is FieldMeshShared that passes by the blocks of cells no
// surface crosses. sides says whether the field has one sign all through a
// block, and any value of that sign; the block is given by its middle and by
// half its size, in the box's own space. The mesh is the same.
func FieldMeshSparse(field func(maths.Vec) float64,
	warp func(maths.Vec) maths.Vec, sides Sides, nx, ny, nz int,
) (*shape.Mesh, error) {
	return fieldMesh(field, warp, sides, nx, ny, nz, fieldHands())
}

// fieldHands is how many goroutines sample a field at once.
func fieldHands() int { return max(1, runtime.GOMAXPROCS(0)/2) }

// fieldMesh samples the field over the box with the hands given, then
// triangulates it.
func fieldMesh(field func(maths.Vec) float64, warp func(maths.Vec) maths.Vec, sides Sides, nx, ny, nz, hands int) (*shape.Mesh, error) {
	sx, sy, sz := 3.8/float64(nx), 1.5/float64(ny), 2.0/float64(nz)
	point := func(i, j, k int) maths.Vec {
		return maths.V(-1.9+float64(i)*sx+.000137, -.75+float64(j)*sy+.000193, -1+float64(k)*sz+.000233)
	}
	index := func(i, j, k int) int { return (i*(ny+1)+j)*(nz+1) + k }
	corner := func(q int) maths.Vec {
		return point(q/((ny+1)*(nz+1)), q/(nz+1)%(ny+1), q%(nz+1))
	}
	passed := blocksOf(sides, point, [axes]int{nx, ny, nz}, hands)
	val := make([]float64, (nx+1)*(ny+1)*(nz+1))
	sample := func(hand int) {
		for i := hand; i <= nx; i += hands {
			for j := 0; j <= ny; j++ {
				for k := 0; k <= nz; k++ {
					if value, clear := passed.corner(i, j, k); clear {
						val[index(i, j, k)] = value
						continue
					}
					val[index(i, j, k)] = field(point(i, j, k))
				}
			}
		}
	}
	var group sync.WaitGroup
	for hand := 1; hand < hands; hand++ {
		group.Go(func() { sample(hand) })
	}
	sample(0)
	group.Wait()
	type edge struct{ a, b int }
	edges := map[edge]int{}
	verts := []maths.Vec{}
	faces := [][3]int{}
	vertex := func(a, b int) int {
		if a > b {
			a, b = b, a
		}
		key := edge{a, b}
		if v, ok := edges[key]; ok {
			return v
		}
		t := val[a] / (val[a] - val[b])
		p := corner(a).Scale(1 - t).Add(corner(b).Scale(t))
		v := len(verts)
		verts = append(verts, p)
		edges[key] = v
		return v
	}
	emit := func(a, b, c int) {
		if a == b || b == c || a == c {
			return
		}
		// wound either way: orientBioformFaces turns each closed piece out
		faces = append(faces, [3]int{a, b, c})
	}
	tetra := func(v [4]int) {
		in, out := []int{}, []int{}
		for _, p := range v {
			if val[p] < 0 {
				in = append(in, p)
			} else {
				out = append(out, p)
			}
		}
		switch len(in) {
		case 1:
			emit(vertex(in[0], out[0]), vertex(in[0], out[1]), vertex(in[0], out[2]))
		case 3:
			emit(vertex(out[0], in[0]), vertex(out[0], in[1]), vertex(out[0], in[2]))
		case 2:
			a, b := in[0], in[1]
			c, d := out[0], out[1]
			ac, ad, bc, bd := vertex(a, c), vertex(a, d), vertex(b, c), vertex(b, d)
			emit(ac, ad, bc)
			emit(ad, bd, bc)
		}
	}
	for i := 0; i < nx; i++ {
		for j := 0; j < ny; j++ {
			for k := 0; k < nz; k++ {
				if passed.cell(i, j, k) {
					k += blockCells - 1 - k%blockCells
					continue
				}
				p := [8]int{index(i, j, k), index(i+1, j, k), index(i, j+1, k), index(i+1, j+1, k), index(i, j, k+1), index(i+1, j, k+1), index(i, j+1, k+1), index(i+1, j+1, k+1)}
				if !fieldCellCrosses(val, p) {
					continue
				}
				for _, q := range [][4]int{{0, 1, 3, 7}, {0, 3, 2, 7}, {0, 2, 6, 7}, {0, 6, 4, 7}, {0, 4, 5, 7}, {0, 5, 1, 7}} {
					tetra([4]int{p[q[0]], p[q[1]], p[q[2]], p[q[3]]})
				}
			}
		}
	}
	if err := orientBioformFaces(verts, faces); err != nil {
		return nil, err
	}
	for i := range verts {
		verts[i] = warp(verts[i])
	}
	normals := AreaNormals(verts, faces)
	skin, e := shape.NewMesh(verts, faces, normals, true)
	if e != nil {
		return nil, fmt.Errorf("implicit bioform skin: %w", e)
	}
	if !skin.Closed() {
		return nil, fmt.Errorf("implicit bioform skin is open")
	}
	return skin, nil
}

// fieldCellCrosses reports whether a cell has corners on both sides of
// the tetrahedron classifier. Zero and NaN count as outside.
func fieldCellCrosses(values []float64, corners [8]int) bool {
	inside := values[corners[0]] < 0
	for _, corner := range corners[1:] {
		if (values[corner] < 0) != inside {
			return true
		}
	}
	return false
}

// Orient triangles by edge adjacency, then orient each closed component by
// signed volume. Gradient directions near a field crease can disagree.
func orientBioformFaces(vertices []maths.Vec, faces [][3]int) error {
	type key struct{ a, b int }
	type ref struct{ face, dir int }
	type link struct {
		other int
		flip  bool
	}
	edges := map[key][]ref{}
	for i, f := range faces {
		for j := 0; j < 3; j++ {
			a, b := f[j], f[(j+1)%3]
			dir := 1
			if a > b {
				a, b = b, a
				dir = -1
			}
			k := key{a, b}
			edges[k] = append(edges[k], ref{i, dir})
		}
	}
	links := make([][]link, len(faces))
	for k, refs := range edges {
		if len(refs) != 2 {
			return fmt.Errorf("edge %d-%d has %d adjacent faces", k.a, k.b, len(refs))
		}
		a, b := refs[0], refs[1]
		same := a.dir == b.dir
		links[a.face] = append(links[a.face], link{b.face, same})
		links[b.face] = append(links[b.face], link{a.face, same})
	}
	states := make([]int8, len(faces))
	for seed := range faces {
		if states[seed] != 0 {
			continue
		}
		states[seed] = 1
		queue := []int{seed}
		component := []int{}
		for len(queue) > 0 {
			a := queue[len(queue)-1]
			queue = queue[:len(queue)-1]
			component = append(component, a)
			for _, edge := range links[a] {
				want := states[a]
				if edge.flip {
					want = -want
				}
				if states[edge.other] == 0 {
					states[edge.other] = want
					queue = append(queue, edge.other)
				} else if states[edge.other] != want {
					return fmt.Errorf("nonorientable surface")
				}
			}
		}
		for _, i := range component {
			if states[i] < 0 {
				faces[i][1], faces[i][2] = faces[i][2], faces[i][1]
			}
		}
		volume := 0.
		for _, i := range component {
			f := faces[i]
			volume += vertices[f[0]].Dot(vertices[f[1]].Cross(vertices[f[2]])) / 6
		}
		if volume < 0 {
			for _, i := range component {
				faces[i][1], faces[i][2] = faces[i][2], faces[i][1]
			}
		}
	}
	return nil
}
