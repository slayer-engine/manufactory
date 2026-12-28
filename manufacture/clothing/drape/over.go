package drape

import "github.com/slayer-engine/scrith/maths"

// overReach is how far from a cloth it is felt, in metres.
const overReach = .025

// Over is the outside of somebody dressed: their skin, and the cloth on it.
// It is for what is hung on them afterwards.
type Over struct {
	shell  *Shell
	points []maths.Vec
	faces  [][3]int
	thick  []float64 // half a triangle's cloth
	find   *finder
}

// NewOver is the outside of somebody in some clothes.
func NewOver(shell *Shell, sheets []*Sheet) *Over {
	made := &Over{shell: shell}
	for _, sheet := range sheets {
		first := len(made.points)
		made.points = append(made.points, sheet.Points...)
		for i, panel := range sheet.Panels {
			for _, face := range panel.Faces {
				made.faces = append(made.faces, [3]int{first + panel.ID[face[0]], first + panel.ID[face[1]], first + panel.ID[face[2]]})
				made.thick = append(made.thick, sheet.Cloths[i].Thick/2)
			}
		}
	}
	made.find = newFinder(made.points, len(made.faces), func(k int) [3]int32 {
		one := made.faces[k]
		return [3]int32{int32(one[0]), int32(one[1]), int32(one[2])}
	}, overReach/2, overReach)
	return made
}

// At is about how far a place is outside whatever is outermost near it, less
// than nought under it, and the way out there.
func (over *Over) At(at maths.Vec) (float64, maths.Vec) {
	best, way := over.shell.At(at)
	for _, item := range over.find.near(at) {
		face := over.faces[item]
		a, b, c := over.points[face[0]], over.points[face[1]], over.points[face[2]]
		spot, _ := onFace(at, a, b, c)
		away := at.Sub(spot)
		if away.Len() > overReach {
			continue
		}
		out := b.Sub(a).Cross(c.Sub(a)).Unit()
		high := away.Dot(out)
		// past the edge of a cloth, or round a fold from it, it is not under
		if away.Sub(out.Scale(high)).Len() > .3*overReach {
			continue
		}
		if far := high - over.thick[item]; far < best {
			best, way = far, out
		}
	}
	return best, way
}
