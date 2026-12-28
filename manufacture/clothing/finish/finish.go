// Package finish turns a garment that has fallen into things to draw: cloth
// with a thickness and a weave, its hems, stitches and pockets, and the
// metal on it. All of it is placed on the flat pattern and follows the cloth.
package finish

import (
	"cmp"
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"

	"github.com/slayer-engine/manufactory/manufacture/clothing/drape"
	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
	"github.com/slayer-engine/manufactory/manufacture/textiles"
)

// ErrFinish is a trimming that cannot be put on.
var ErrFinish = errors.New("wardrobe/finish: this cannot be put on")

// Look is what an outfit says of one garment beside its pattern: colours of
// its own for the cloth and the thread, and a print by name.
type Look struct {
	Colour *textiles.Colour
	Thread *textiles.Colour
	Print  string
	Seed   uint64
}

// finisher is one garment being finished.
type finisher struct {
	sheet *drape.Sheet
	look  Look
	names pattern.Finder
	out   []maths.Vec // each point's way out
	thick []float64   // each point's whole thickness, hems and all
	maps  []*chart    // each panel's flat, where it now is
	print *textiles.Print
	made  []thing.Thing
}

// Finish is a garment as things.
func Finish(sheet *drape.Sheet, look Look) ([]thing.Thing, error) {
	made := &finisher{sheet: sheet, look: look, names: pattern.Known(sheet.Cut.Names)}
	made.out = Outward(sheet.Points, sheet.Faces())
	name := look.Print
	for _, cloth := range sheet.Cloths {
		name = cmp.Or(name, cloth.Print)
	}
	if name != "" {
		var err error
		if made.print, err = textiles.PrintNamed(name); err != nil {
			return nil, err
		}
	}
	if err := made.thicken(); err != nil {
		return nil, err
	}
	for i := range sheet.Panels {
		made.maps = append(made.maps, made.chart(i))
	}
	for _, step := range []func() error{made.cloth, made.trim} {
		if err := step(); err != nil {
			return nil, fmt.Errorf("%s: %w", sheet.Cut.Garment.Name, err)
		}
	}
	return made.made, nil
}

// Outward is each point's way out, by the size of the triangles round it.
func Outward(points []maths.Vec, faces [][3]int) []maths.Vec {
	out := make([]maths.Vec, len(points))
	for _, face := range faces {
		a, b, c := points[face[0]], points[face[1]], points[face[2]]
		across := b.Sub(a).Cross(c.Sub(a))
		for _, id := range face {
			out[id] = out[id].Add(across)
		}
	}
	for i := range out {
		if out[i].Len() > 0 {
			out[i] = out[i].Unit()
		}
	}
	return out
}

// hemmed is how much thicker a turned hem is than its cloth, on each side.
const hemmed = .9

// thicken is each point's thickness, more where a hem is turned under.
func (made *finisher) thicken() error {
	made.thick = make([]float64, len(made.sheet.Points))
	for i, panel := range made.sheet.Panels {
		for _, id := range panel.ID {
			made.thick[id] = max(made.thick[id], made.sheet.Cloths[i].Thick)
		}
	}
	extra := make([]float64, len(made.thick))
	for _, trim := range made.sheet.Cut.Garment.Trim {
		for _, whole := range trim.Hem {
			ends := made.sheet.Cut.Ends(whole)
			if len(ends) == 0 {
				return fmt.Errorf("%w: %s hems %q, and there is no such edge", ErrFinish, made.sheet.Cut.Garment.Name, whole)
			}
			for _, end := range ends {
				panel, line := made.sheet.Panels[end.Panel], made.line(end)
				for k, id := range panel.ID {
					in := pattern.ToLine(line, panel.Flat[k], false)
					share := 1 - maths.Smooth(trim.Wide*.9, trim.Wide*1.12, in)
					extra[id] = max(extra[id], share*hemmed*made.sheet.Cloths[end.Panel].Thick)
				}
			}
		}
	}
	for id := range made.thick {
		made.thick[id] += extra[id]
	}
	return nil
}

// line is an edge's places on the flat.
func (made *finisher) line(end pattern.End) []pattern.Flat {
	panel := made.sheet.Panels[end.Panel]
	var line []pattern.Flat
	for _, id := range panel.Edges[end.Edge] {
		line = append(line, panel.Flat[id])
	}
	return line
}

// skin is a mesh being made: its points, where each was on the flat, and
// which way each faces.
type skin struct {
	points, rest, out []maths.Vec
	faces             [][3]int
	heavy             bool // stitches are being sewn in thick thread
}

// add puts in one point.
func (one *skin) add(at, rest, out maths.Vec) int {
	one.points = append(one.points, at)
	one.rest = append(one.rest, rest)
	one.out = append(one.out, out)
	return len(one.points) - 1
}

// thing is the skin in a material.
func (one *skin) thing(material *thing.Material) (thing.Thing, error) {
	shape, err := mesh.NewWithRestPoints(one.points, one.rest, one.faces, one.out, true)
	if err != nil {
		return thing.Thing{}, fmt.Errorf("%s, %d faces: %w", material.Name, len(one.faces), err)
	}
	return thing.Thing{Shape: shape, Material: material}, nil
}

// flatly is a place on a panel as the paint knows it: the panel's number is
// its z, so that no two panels share a place.
func flatly(at pattern.Flat, panel int) maths.Vec {
	return maths.V(at[0], at[1], float64(panel))
}

// rolled is how far a raw edge bulges past the cloth, of its thickness.
const rolled = .45

// cloth is the garment's own cloth, a thing for each kind there is in it.
func (made *finisher) cloth() error {
	kinds := map[string][]int{}
	var order []string
	for i, cloth := range made.sheet.Cloths {
		if len(kinds[cloth.Name]) == 0 {
			order = append(order, cloth.Name)
		}
		kinds[cloth.Name] = append(kinds[cloth.Name], i)
	}
	for _, name := range order {
		one := &skin{}
		for _, i := range kinds[name] {
			made.panel(one, i)
		}
		made.edge(one, kinds[name])
		cloth := made.sheet.Cloths[kinds[name][0]]
		done, err := one.thing(made.material(cloth, made.sheet.Cut.Garment.Name+" "+cloth.Name, made.rims(), made.lays()))
		if err != nil {
			return err
		}
		made.made = append(made.made, done)
	}
	return nil
}

// panel adds the two faces of a panel's cloth.
func (made *finisher) panel(one *skin, index int) {
	panel := made.sheet.Panels[index]
	for _, side := range [2]float64{1, -1} {
		first := len(one.points)
		for k, id := range panel.ID {
			out := made.out[id]
			at := made.sheet.Points[id].Add(out.Scale(side * made.thick[id] / 2))
			one.add(at, flatly(panel.Flat[k], index), out.Scale(side))
		}
		for _, face := range panel.Faces {
			a, b, c := first+face[0], first+face[1], first+face[2]
			if side < 0 {
				b, c = c, b
			}
			one.faces = append(one.faces, [3]int{a, b, c})
		}
	}
}

// open is a step of raw edge: a triangle's side that no other shares, by
// the panel's own places, in the order its triangle has them.
type open struct{ panel, from, to int }

// raw finds the raw edges among some panels.
func (made *finisher) raw(panels []int) []open {
	type side struct{ from, to int }
	held := map[side]int{}
	each := func(job func(panel, from, to int, at side)) {
		for _, index := range panels {
			panel := made.sheet.Panels[index]
			for _, face := range panel.Faces {
				for k := range face {
					from, to := face[k], face[(k+1)%3]
					job(index, from, to, side{panel.ID[from], panel.ID[to]})
				}
			}
		}
	}
	each(func(_, _, _ int, at side) { held[at]++ })
	var all []open
	each(func(panel, from, to int, at side) {
		if held[side{at.to, at.from}] == 0 {
			all = append(all, open{panel, from, to})
		}
	})
	return all
}

// edge closes the raw edges of some panels, each rolled a little.
func (made *finisher) edge(one *skin, panels []int) {
	raw := made.raw(panels)
	past := map[int]maths.Vec{} // out past the edge, at each point
	for _, step := range raw {
		panel := made.sheet.Panels[step.panel]
		a, b := panel.ID[step.from], panel.ID[step.to]
		along := made.sheet.Points[b].Sub(made.sheet.Points[a])
		past[a] = past[a].Add(along.Cross(made.out[a]))
		past[b] = past[b].Add(along.Cross(made.out[b]))
	}
	for _, step := range raw {
		panel := made.sheet.Panels[step.panel]
		var ids [2][3]int
		for end, k := range [2]int{step.from, step.to} {
			id := panel.ID[k]
			at, out, half := made.sheet.Points[id], made.out[id], made.thick[id]/2
			away := past[id].Unit()
			rest := flatly(panel.Flat[k], step.panel)
			ids[end] = [3]int{one.add(at.Add(out.Scale(half)), rest, out),
				one.add(at.Add(away.Scale(2*half*rolled)), rest, away),
				one.add(at.Sub(out.Scale(half)), rest, out.Neg())}
		}
		for k := range 2 {
			a, b, c, d := ids[0][k], ids[1][k], ids[1][k+1], ids[0][k+1]
			one.faces = append(one.faces, [3]int{b, a, d}, [3]int{b, d, c})
		}
	}
}

// rims are each panel's outline, for the wear along its seams.
func (made *finisher) rims() [][]pattern.Flat {
	var all [][]pattern.Flat
	for _, panel := range made.sheet.Cut.Panels {
		all = append(all, panel.Points[:panel.Rim])
	}
	return all
}

// clashing is how far on in the lays a pocket's own is, when its print is
// not meant to run on from what it is sewn to.
const clashing = 101

// lay is where on the printed cloth a piece was cut from: nowhere that lines
// up with the next.
func (made *finisher) lay(piece int) pattern.Flat {
	if made.print == nil {
		return pattern.Flat{}
	}
	// shares that never come round (the golden ratio's, in two ways)
	part := func(by float64) float64 { return math.Mod(by*float64(piece+1), 1) }
	return pattern.Flat{part(.754878) * made.print.Repeat[0], part(.569840) * made.print.Repeat[1]}
}

// lays are every panel's.
func (made *finisher) lays() []pattern.Flat {
	var all []pattern.Flat
	for i := range made.sheet.Cut.Panels {
		all = append(all, made.lay(i))
	}
	return all
}

// named is a cloth of the book, as worn as the garment is.
func (made *finisher) named(name string) (textiles.Cloth, error) {
	cloth, err := textiles.Named(name)
	if age := made.sheet.Cut.Garment.Age; age != nil {
		cloth = cloth.Aged(*age)
	}
	return cloth, err
}

// face is a cloth's face in the colour the outfit gives it, if it does.
func (made *finisher) face(cloth textiles.Cloth) textiles.Face {
	face := cloth.Face
	if made.look.Colour != nil {
		face.Colour = *made.look.Colour
		// it fades to a paler cloth of its own colour
		for k := range face.Back {
			face.Back[k] = .62*face.Colour[k] + .38*.52
		}
	}
	return face
}

// material is a cloth's look in this garment.
func (made *finisher) material(cloth textiles.Cloth, name string, rims [][]pattern.Flat, lays []pattern.Flat) *thing.Material {
	face := made.face(cloth)
	return &thing.Material{Name: name, Colour: light(face.Colour), Gloss: face.Sheen, Index: 1.45, Satin: face.Satin,
		Texture: Weave{Face: face, Seed: made.look.Seed, Rims: rims, Print: made.print, Lays: lays}}
}

// light is a colour as light.
func light(one textiles.Colour) maths.Light { return maths.RGB(one[0], one[1], one[2]) }

// chart is one panel's flat, and where each place of it is now.
type chart struct {
	flat  []pattern.Flat
	faces [][3]int
	at    []maths.Vec
	out   []maths.Vec
	cells map[[2]int][]int
	rim   []pattern.Flat
}

// chartCell is the side of the cells a panel's triangles are found by.
const chartCell = .012

// cell is the cell a flat place is in.
func cell(at pattern.Flat) [2]int {
	return [2]int{int(math.Floor(at[0] / chartCell)), int(math.Floor(at[1] / chartCell))}
}

// chart is a panel's outer face.
func (made *finisher) chart(index int) *chart {
	panel := made.sheet.Panels[index]
	cut := made.sheet.Cut.Panels[index]
	one := &chart{flat: panel.Flat, faces: panel.Faces, cells: map[[2]int][]int{}, rim: cut.Points[:cut.Rim]}
	for _, id := range panel.ID {
		one.at = append(one.at, made.sheet.Points[id].Add(made.out[id].Scale(made.thick[id]/2)))
		one.out = append(one.out, made.out[id])
	}
	one.binned()
	return one
}

// binned lists the triangles by the cells they are in.
func (one *chart) binned() {
	for i, face := range one.faces {
		a, b, c := cell(one.flat[face[0]]), cell(one.flat[face[1]]), cell(one.flat[face[2]])
		for x := min(a[0], b[0], c[0]); x <= max(a[0], b[0], c[0]); x++ {
			for y := min(a[1], b[1], c[1]); y <= max(a[1], b[1], c[1]); y++ {
				one.cells[[2]int{x, y}] = append(one.cells[[2]int{x, y}], i)
			}
		}
	}
}

// spot is a place on the cloth: where it is, which way is out, and which
// ways the flat's x and y run there.
type spot struct{ at, out, right, up maths.Vec }

// find is where a flat place is now. A place past the edge is refused.
func (one *chart) find(at pattern.Flat) (spot, bool) {
	const slack = 1e-6
	for _, i := range one.cells[cell(at)] {
		face := one.faces[i]
		a, b, c := one.flat[face[0]], one.flat[face[1]], one.flat[face[2]]
		whole := (b[0]-a[0])*(c[1]-a[1]) - (c[0]-a[0])*(b[1]-a[1])
		v := ((at[0]-a[0])*(c[1]-a[1]) - (c[0]-a[0])*(at[1]-a[1])) / whole
		w := ((b[0]-a[0])*(at[1]-a[1]) - (at[0]-a[0])*(b[1]-a[1])) / whole
		if v < -slack || w < -slack || v+w > 1+slack {
			continue
		}
		mix := func(all []maths.Vec) maths.Vec {
			return all[face[0]].Scale(1 - v - w).Add(all[face[1]].Scale(v)).Add(all[face[2]].Scale(w))
		}
		ab, ac := one.at[face[1]].Sub(one.at[face[0]]), one.at[face[2]].Sub(one.at[face[0]])
		up := ac.Scale(b[0] - a[0]).Sub(ab.Scale(c[0] - a[0])).Scale(1 / whole)
		made := spot{at: mix(one.at), out: mix(one.out).Unit()}
		made.up = up.Sub(made.out.Scale(up.Dot(made.out))).Unit()
		right := ab.Scale(c[1] - a[1]).Sub(ac.Scale(b[1] - a[1])).Scale(1 / whole)
		made.right = made.up.Cross(made.out)
		if made.right.Dot(right) < 0 {
			made.right = made.right.Neg()
		}
		return made, true
	}
	return spot{}, false
}
