package drape

import (
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
)

// Through is a place where something comes through something else.
type Through struct {
	At maths.Vec
	// Deep is how far, in metres.
	Deep float64
	// Panel is the piece it is on, by its place in the sheet's cut.
	Panel int
}

// Inside is every place where a sheet's cloth is under a skin by more than
// slack: its points and the middles of its triangles.
func (sheet *Sheet) Inside(shell *Shell, slack float64) []Through {
	var found []Through
	ask := func(at maths.Vec, panel int) {
		if far, _ := shell.At(at); far < -slack {
			found = append(found, Through{At: at, Deep: -far, Panel: panel})
		}
	}
	for i, panel := range sheet.Panels {
		for _, face := range panel.Faces {
			a, b, c := sheet.Points[panel.ID[face[0]]], sheet.Points[panel.ID[face[1]]], sheet.Points[panel.ID[face[2]]]
			ask(a, i)
			ask(a.Add(b).Add(c).Scale(1./3), i)
		}
	}
	return found
}

// Crossings is every place where a side of one sheet's triangles goes
// through a triangle of the other, both ways about. It is exact: two layers
// with none are nowhere through one another.
func Crossings(one, other *Sheet) []Through {
	found := pierces(one, other, true)
	return append(found, pierces(other, one, false)...)
}

// pierces is where one sheet's sides go through another's triangles. The
// panel it gives is the first sheet's when mine is so, or the other's.
func pierces(one, other *Sheet, mine bool) []Through {
	faces := other.Faces()
	owner := make([]int, 0, len(faces))
	for i, panel := range other.Panels {
		for range panel.Faces {
			owner = append(owner, i)
		}
	}
	const cell = .012
	find := newFinder(other.Points, len(faces), func(k int) [3]int32 {
		return [3]int32{int32(faces[k][0]), int32(faces[k][1]), int32(faces[k][2])}
	}, cell, cell)
	var found []Through
	for i, panel := range one.Panels {
		seen := map[pair]bool{}
		for _, face := range panel.Faces {
			for k := range face {
				ends := paired(panel.ID[face[k]], panel.ID[face[(k+1)%3]])
				if seen[ends] {
					continue
				}
				seen[ends] = true
				a, b := one.Points[ends[0]], one.Points[ends[1]]
				for _, item := range find.near(a.Add(b).Scale(.5)) {
					three := faces[item]
					p, q, r := other.Points[three[0]], other.Points[three[1]], other.Points[three[2]]
					at, deep, met := passes(a, b, p, q, r)
					if !met {
						continue
					}
					panel := i
					if !mine {
						panel = owner[item]
					}
					found = append(found, Through{At: at, Deep: deep, Panel: panel})
				}
			}
		}
	}
	return found
}

// passes is where a line from a to b goes through a triangle, and how far
// its shorter end is past it.
func passes(a, b, p, q, r maths.Vec) (maths.Vec, float64, bool) {
	out := q.Sub(p).Cross(r.Sub(p))
	from, to := a.Sub(p).Dot(out), b.Sub(p).Dot(out)
	if (from > 0) == (to > 0) || from == to {
		return maths.Vec{}, 0, false
	}
	at := a.Add(b.Sub(a).Scale(from / (from - to)))
	for _, side := range [3][2]maths.Vec{{p, q}, {q, r}, {r, p}} {
		if side[1].Sub(side[0]).Cross(at.Sub(side[0])).Dot(out) < 0 {
			return maths.Vec{}, 0, false
		}
	}
	return at, min(math.Abs(from), math.Abs(to)) / out.Len(), true
}

// Strain is how cloth is stretched at a triangle.
type Strain struct {
	At maths.Vec
	// Along is the stretch along the weft and the warp, nought for none,
	// and Give what the cloth has of each.
	Along, Give [2]float64
	Area        float64
	Panel       int
}

// Strains is every triangle's stretch.
func (sheet *Sheet) Strains() []Strain {
	made := newFabric([]*Sheet{sheet})
	made.stretch()
	var all []Strain
	next := 0
	for i, panel := range sheet.Panels {
		give := sheet.Cloths[i].Give
		for range panel.Faces {
			one := &made.tiles[next]
			next++
			middle := made.at[one.at[0]].Add(made.at[one.at[1]]).Add(made.at[one.at[2]]).Scale(1. / 3)
			all = append(all, Strain{At: middle, Area: one.area, Panel: i,
				Along: [2]float64{one.weft.Len() - 1, one.warp.Len() - 1}, Give: [2]float64{give[1], give[0]}})
		}
	}
	return all
}

// Turn is how sharply cloth is folded at a side of a triangle, in radians,
// where the pattern has it flat.
type Turn struct {
	At    maths.Vec
	Angle float64
	Long  float64
	Panel int
}

// Turns is every fold of the sheet.
func (sheet *Sheet) Turns() []Turn {
	made := newFabric([]*Sheet{sheet})
	var all []Turn
	for _, one := range made.hinges {
		a, b := made.at[one.at[0]], made.at[one.at[1]]
		c, d := made.at[one.at[2]], made.at[one.at[3]]
		first, second := b.Sub(a).Cross(c.Sub(a)).Unit(), d.Sub(a).Cross(b.Sub(a)).Unit()
		all = append(all, Turn{At: a.Add(b).Scale(.5), Long: b.Sub(a).Len(),
			Angle: math.Acos(min(max(first.Dot(second), -1), 1))})
	}
	return all
}

// Hanging is how far each step of an edge hangs from straight down, in
// radians, and how far it is off the skin: a hem that floats is far off it
// and near level.
func (sheet *Sheet) Hanging(end pattern.End, shell *Shell) (tilt, off []float64) {
	panel := sheet.Panels[end.Panel]
	in := map[int]bool{}
	for _, id := range panel.Edges[end.Edge] {
		in[id] = true
	}
	for _, face := range panel.Faces {
		if !in[face[0]] && !in[face[1]] && !in[face[2]] {
			continue
		}
		a, b, c := sheet.Points[panel.ID[face[0]]], sheet.Points[panel.ID[face[1]]], sheet.Points[panel.ID[face[2]]]
		out := b.Sub(a).Cross(c.Sub(a)).Unit()
		far, _ := shell.At(a)
		tilt = append(tilt, math.Asin(min(math.Abs(out.Y), 1)))
		off = append(off, far)
	}
	return tilt, off
}
