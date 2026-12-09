package manufacture

import (
	"fmt"
	"github.com/janearc/slayer/kernel/maths"
)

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
