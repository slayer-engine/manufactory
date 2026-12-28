package visage

import (
	"sync"

	"github.com/slayer-engine/scrith/maths"
)

// patch is a part of the divided skin that folds by itself, finer than the net
// can say: its points, where in the face each one is, and the triangles that
// have one of them for a corner.
type patch struct {
	points []int
	at     []maths.Vec
	faces  [][3]int
}

// patches are one patch of the net divided each number of times, kept once
// found.
type patches [Finest + 1]struct {
	once sync.Once
	made *patch
	err  error
}

// of is the patch of a net divided some number of times.
func (all *patches) of(levels int, find func(levels int) (*patch, error)) (*patch, error) {
	kept := &all[levels]
	kept.once.Do(func() { kept.made, kept.err = find(levels) })
	return kept.made, kept.err
}

// newPatch is the points that belong to one, of a skin so finely divided. At is
// where in the face every point is, by whatever its maker goes by.
func newPatch(levels int, at []maths.Vec, belongs func(point int) bool) (*patch, error) {
	skin, err := skinOf(levels)
	if err != nil {
		return nil, err
	}
	made, in := &patch{}, make([]bool, len(at))
	for point, here := range at {
		if in[point] = belongs(point); in[point] {
			made.points = append(made.points, point)
			made.at = append(made.at, here)
		}
	}
	faces, _ := skin.Triangles()
	for _, face := range faces {
		if in[face[0]] || in[face[1]] || in[face[2]] {
			made.faces = append(made.faces, face)
		}
	}
	return made, nil
}

// raise pushes each point of the patch out of a skin, straight off it, by so
// many millimetres.
func (part *patch) raise(skin []maths.Vec, high func(at maths.Vec) float64) {
	out := make(map[int]maths.Vec, len(part.points))
	for _, face := range part.faces {
		a, b, c := skin[face[0]], skin[face[1]], skin[face[2]]
		turn := b.Sub(a).Cross(c.Sub(a))
		for _, corner := range face {
			out[corner] = out[corner].Add(turn)
		}
	}
	for i, point := range part.points {
		if by := high(part.at[i]); by != 0 {
			skin[point] = skin[point].Add(out[point].Unit().Scale(by))
		}
	}
}
