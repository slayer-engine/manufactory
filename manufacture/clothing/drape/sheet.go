// Package drape sews a cut garment together on somebody and lets it fall:
// cloth with its own weight, stretch and stiffness, against a body and
// against the other clothes, the same every time.
package drape

import (
	"errors"
	"fmt"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
	"github.com/slayer-engine/manufactory/manufacture/textiles"
)

// ErrDrape is a garment that cannot be put on.
var ErrDrape = errors.New("wardrobe/drape: this cannot be worn")

// Sheet is a garment sewn together: one skin of triangles in space, each of
// which knows where it was on the flat.
type Sheet struct {
	Cut *pattern.Cut
	// Points are its places in space.
	Points []maths.Vec
	Panels []Panel
	// Cloths are by panel.
	Cloths []textiles.Cloth
}

// Panel is one piece of a sheet. ID gives each flat place's in the sheet:
// places that are sewn together share one.
type Panel struct {
	Flat  []pattern.Flat
	Faces [][3]int
	ID    []int
	Edges map[string][]int
}

// joined finds which of many things have been made one.
type joined []int

// root is the thing that stands for one and all it is joined to.
func (group joined) root(at int) int {
	for group[at] != at {
		group[at] = group[group[at]]
		at = group[at]
	}
	return at
}

// join makes two things one. The lesser stands for both, so that the order
// they are joined in makes no difference.
func (group joined) join(one, two int) {
	one, two = group.root(one), group.root(two)
	group[max(one, two)] = min(one, two)
}

// sewn makes a cut garment's points one along its seams. laid is where each
// panel's points were put on the wearer.
func sewn(cut *pattern.Cut, laid [][]maths.Vec) (*Sheet, error) {
	made := &Sheet{Cut: cut}
	first := make([]int, len(cut.Panels))
	total := 0
	for i, panel := range cut.Panels {
		first[i] = total
		total += len(panel.Points)
		cloth, err := textiles.Named(panel.Cloth)
		if err != nil {
			return nil, err
		}
		if cut.Garment.Age != nil {
			cloth = cloth.Aged(*cut.Garment.Age)
		}
		made.Cloths = append(made.Cloths, cloth)
	}
	group := make(joined, total)
	for i := range group {
		group[i] = i
	}
	for _, seam := range cut.Seams {
		if err := stitched(cut, seam, laid, first, group); err != nil {
			return nil, err
		}
	}
	ids, sum, count := make([]int, total), []maths.Vec{}, []float64{}
	for i, panel := range cut.Panels {
		one := Panel{Flat: panel.Points, Faces: panel.Faces, Edges: panel.Edges}
		for k := range panel.Points {
			at := first[i] + k
			root := group.root(at)
			if root == at {
				ids[at] = len(sum)
				sum, count = append(sum, maths.Vec{}), append(count, 0)
			}
			ids[at] = ids[root]
			sum[ids[at]] = sum[ids[at]].Add(laid[i][k])
			count[ids[at]]++
			one.ID = append(one.ID, ids[at])
		}
		made.Panels = append(made.Panels, one)
	}
	for i, at := range sum {
		made.Points = append(made.Points, at.Scale(1/count[i]))
	}
	return made, nil
}

// stitched joins the points of one seam. Which end meets which is seen from
// where the two edges lie on the wearer.
func stitched(cut *pattern.Cut, seam pattern.Seam, laid [][]maths.Vec, first []int, group joined) error {
	one := cut.Panels[seam.One.Panel].Edges[seam.One.Edge]
	two := cut.Panels[seam.Two.Panel].Edges[seam.Two.Edge]
	if len(one) != len(two) || len(one) == 0 {
		return fmt.Errorf("%w: a seam of %d points to %d", ErrDrape, len(one), len(two))
	}
	same, back := 0.0, 0.0
	last := len(one) - 1
	for k := range one {
		at := laid[seam.One.Panel][one[k]]
		near, far := at.Sub(laid[seam.Two.Panel][two[k]]), at.Sub(laid[seam.Two.Panel][two[last-k]])
		same += near.Dot(near)
		back += far.Dot(far)
	}
	for k := range one {
		other := two[k]
		if back < same {
			other = two[last-k]
		}
		group.join(first[seam.One.Panel]+one[k], first[seam.Two.Panel]+other)
	}
	return nil
}

// pair is two of a sheet's points, the lesser first.
type pair [2]int

// paired is two points as a pair.
func paired(one, two int) pair { return pair{min(one, two), max(one, two)} }

// Finer is the sheet with each triangle cut in four. The new places are
// eased toward a smooth surface through the old, so folds stay round.
func (sheet *Sheet) Finer() *Sheet {
	made := &Sheet{Cut: sheet.Cut, Cloths: sheet.Cloths, Points: append([]maths.Vec(nil), sheet.Points...)}
	smooth := sheet.rounder()
	shared := map[pair]int{}
	for _, panel := range sheet.Panels {
		made.Panels = append(made.Panels, panel.finer(func(a, b int, rim bool) int {
			one := paired(panel.ID[a], panel.ID[b])
			if id, ok := shared[one]; ok && rim {
				return id
			}
			id := len(made.Points)
			made.Points = append(made.Points, smooth(one))
			if rim {
				shared[one] = id
			}
			return id
		}))
	}
	return made
}

// rounder gives the place midway between two points of the sheet, lifted by
// how the cloth on both sides turns. (Loop 1987's rule for a new point.)
func (sheet *Sheet) rounder() func(pair) maths.Vec {
	opposite := map[pair][]int{}
	for _, face := range sheet.Faces() {
		for k := range face {
			one := paired(face[k], face[(k+1)%3])
			opposite[one] = append(opposite[one], face[(k+2)%3])
		}
	}
	return func(one pair) maths.Vec {
		middle := sheet.Points[one[0]].Add(sheet.Points[one[1]])
		across := opposite[one]
		if len(across) != 2 {
			return middle.Scale(.5)
		}
		aside := sheet.Points[across[0]].Add(sheet.Points[across[1]])
		return middle.Scale(3. / 8).Add(aside.Scale(1. / 8))
	}
}

// finer cuts a panel's triangles in four. fresh gives a new point's place in
// the sheet, between two of the panel's own, on its rim or not.
func (panel Panel) finer(fresh func(a, b int, rim bool) int) Panel {
	made := Panel{Flat: append([]pattern.Flat(nil), panel.Flat...), ID: append([]int(nil), panel.ID...),
		Edges: map[string][]int{}}
	uses := map[pair]int{}
	for _, face := range panel.Faces {
		for k := range face {
			uses[paired(face[k], face[(k+1)%3])]++
		}
	}
	halves := map[pair]int{}
	half := func(a, b int) int {
		one := paired(a, b)
		if at, ok := halves[one]; ok {
			return at
		}
		at := len(made.Flat)
		halves[one] = at
		p, q := panel.Flat[a], panel.Flat[b]
		made.Flat = append(made.Flat, pattern.Flat{(p[0] + q[0]) / 2, (p[1] + q[1]) / 2})
		made.ID = append(made.ID, fresh(a, b, uses[one] == 1))
		return at
	}
	for _, face := range panel.Faces {
		a, b, c := face[0], face[1], face[2]
		ab, bc, ca := half(a, b), half(b, c), half(c, a)
		made.Faces = append(made.Faces, [3]int{a, ab, ca}, [3]int{ab, b, bc}, [3]int{ca, bc, c}, [3]int{ab, bc, ca})
	}
	for name, line := range panel.Edges {
		run := []int{line[0]}
		for k := range len(line) - 1 {
			run = append(run, half(line[k], line[k+1]), line[k+1])
		}
		made.Edges[name] = run
	}
	return made
}

// How much stiffer cloth is where there is more of it. Picked: three layers
// sewn through are much more than three times one.
const (
	hemStiff  = 6
	seamStiff = 3.5
	seamWide  = .012 // metres either side of a felled seam
)

// firmness is how many times stiffer than its cloth the sheet is at each
// point: at a turned hem, and along a seam felled and sewn down.
func (sheet *Sheet) firmness() []float64 {
	firm := make([]float64, len(sheet.Points))
	for id := range firm {
		firm[id] = 1
	}
	raise := func(whole string, wide, by float64) {
		for _, end := range sheet.Cut.Ends(whole) {
			panel := sheet.Panels[end.Panel]
			var line []pattern.Flat
			for _, id := range panel.Edges[end.Edge] {
				line = append(line, panel.Flat[id])
			}
			for k, at := range panel.Flat {
				in := 1 - maths.Smooth(.8*wide, 1.3*wide, pattern.ToLine(line, at, false))
				firm[panel.ID[k]] = max(firm[panel.ID[k]], 1+(by-1)*in)
			}
		}
	}
	for _, trim := range sheet.Cut.Garment.Trim {
		for _, whole := range trim.Hem {
			raise(whole, trim.Wide, hemStiff)
		}
		if trim.Rows > 1 {
			for _, whole := range trim.Topstitch {
				raise(whole, seamWide, seamStiff)
			}
		}
	}
	return firm
}

// Faces are all the sheet's triangles, by its points.
func (sheet *Sheet) Faces() [][3]int {
	var made [][3]int
	for _, panel := range sheet.Panels {
		for _, face := range panel.Faces {
			made = append(made, [3]int{panel.ID[face[0]], panel.ID[face[1]], panel.ID[face[2]]})
		}
	}
	return made
}

// outward is each point's way out of the cloth: away from whatever part of
// the wearer that cloth was cut to go round.
func (sheet *Sheet) outward() []maths.Vec {
	out := make([]maths.Vec, len(sheet.Points))
	for _, face := range sheet.Faces() {
		a, b, c := sheet.Points[face[0]], sheet.Points[face[1]], sheet.Points[face[2]]
		across := b.Sub(a).Cross(c.Sub(a))
		for _, id := range face {
			out[id] = out[id].Add(across)
		}
	}
	for id, sum := range out {
		if sum.Len() > 0 {
			out[id] = sum.Unit()
		}
	}
	return out
}
