package footwear

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"

	"github.com/slayer-engine/manufactory/manufacture/clothing/finish"
	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
	"github.com/slayer-engine/manufactory/manufacture/textiles"
)

// Part is one closed piece of a shoe, as it is on the foot.
type Part struct {
	Name  string
	Stuff Stuff
	Shape *solid.Shape
	// Each is every place the shape is at, for what there are many of. With
	// none it is where its points say.
	Each []maths.Subspace
}

// Parts are all the pieces of a shoe.
func (shoe *Shoe) Parts() []Part {
	if shoe.Row.Thong != nil {
		return append(shoe.soles(), shoe.thonged()...)
	}
	all := []Part{{Name: "upper", Stuff: shoe.Row.Upper,
		Shape: shoe.contouredBy(shoe.Row.Open.grain(), func(x, y float64) solid.Column {
			return shoe.opened(shoe.Row.Open, x, y, shoe.upper(x, y, 0))
		})}}
	all = append(all, shoe.overs()...)
	all = append(all, shoe.soles()...)
	if shoe.Row.Cap != nil && shoe.Row.Cap.Punched {
		all = append(all, shoe.holes()...)
	}
	if shoe.Row.Sole.Welt != nil {
		all = append(all, shoe.welt())
	}
	all = append(all, shoe.trimmed()...)
	all = append(all, shoe.sewn()...)
	all = append(all, shoe.slipped()...)
	all = append(all, shoe.studded()...)
	return append(all, shoe.laces()...)
}

// trimmed is what a plain shoe does without.
func (shoe *Shoe) trimmed() []Part {
	row := shoe.Row
	var all []Part
	if row.Tongue != nil {
		all = append(all, Part{Name: "tongue", Stuff: row.Tongue.Stuff,
			Shape: shoe.contouredBy(row.Tongue.Open.grain(), func(x, y float64) solid.Column {
				return shoe.opened(row.Tongue.Open, x, y, shoe.tongue(x, y))
			})})
	}
	if row.Lining != nil {
		all = append(all, shoe.lining())
	}
	if shoe.Empty && (row.Insole != nil || row.Lining != nil) {
		all = append(all, shoe.insole())
	}
	if row.Piping != nil {
		all = append(all, shoe.piping()...)
	}
	if row.Loop != nil {
		all = append(all, shoe.loop())
	}
	return all
}

// welt is the stitched rim along the top of the sole.
func (shoe *Shoe) welt() Part {
	lip, edge := shoe.Row.Sole.Lip*millimetre, shoe.Row.Sole.Edge*millimetre
	out, section := edge*.55, solid.Section{Side: .0011, Up: .0016}
	if shoe.Row.Piping != nil { // it is one more of the shoe's cords, at the very edge
		thick := shoe.Row.Piping.Thick * millimetre / 2
		out, section = edge-thick/2, solid.Section{Side: thick, Up: thick}
	}
	var path []maths.Vec
	count := len(shoe.print)
	for k := range count { // its two ends all but meet, behind the heel
		at, before, after := shoe.print[k], shoe.print[(k+count-1)%count], shoe.print[(k+1)%count]
		x, y := after[0]-before[0], after[1]-before[1]
		long := math.Hypot(x, y)
		off := out - shoe.waisted(at[1])
		path = append(path, shoe.foot.place(at[0]+off*y/long, at[1]-off*x/long, lip))
	}
	return Part{Name: "welt", Stuff: *shoe.Row.Sole.Welt, Shape: solid.Sweep(path, maths.YAxis,
		func(float64) solid.Section { return section }, 0)}
}

// holes are a brogue's, in two lines along the edge of its cap: big and
// small by turns, each a dark dot pressed into the leather.
func (shoe *Shoe) holes() []Part {
	const apart, big, small, in, deep = .0052, .0012, .0006, .0042, .0004
	stuff := Stuff{Colour: [3]float64{.012, .007, .004}, Satin: .9}
	at := shoe.Row.Cap.At * shoe.foot.long
	half := shoe.foot.at(shoe.foot.half, at)
	var all []Part
	for x := -.96 * half; x < .96*half; x += apart / 2 {
		wide := big
		if int(math.Round((x+.96*half)/(apart/2)))%2 == 1 {
			wide = small
		}
		along := shoe.capLine(x) + in
		body := shoe.body(x, along, proud)
		top := shoe.Row.Top * millimetre
		for top > .008 && body(top) > 0 {
			top -= .0002
		}
		if top <= .008 {
			continue // it is down the side, under the welt
		}
		const by = .0008
		out := maths.V(shoe.body(x+by, along, proud)(top)-shoe.body(x-by, along, proud)(top),
			shoe.body(x, along+by, proud)(top)-shoe.body(x, along-by, proud)(top), body(top+by)-body(top-by)).Unit()
		up := shoe.way(out)
		side := up.Cross(shoe.foot.along).Unit()
		all = append(all, Part{Name: "hole", Stuff: stuff, Shape: solid.Ball(shoe.foot.place(x, along, top),
			[3]maths.Vec{side, up.Cross(side), up}, [3]float64{wide, wide, deep})})
	}
	return all
}

// material is a part's own.
func (shoe *Shoe) material(part Part) (*thing.Material, error) {
	stuff := part.Stuff
	if shoe.Right && stuff.Right != nil {
		stuff.Colour = *stuff.Right
	}
	colour := maths.RGB(stuff.Colour[0], stuff.Colour[1], stuff.Colour[2])
	name := shoe.Row.Name + " " + part.Name
	if stuff.Metal != "" {
		made := finish.Hard(stuff.Metal)
		made.Name, made.Gloss, made.Satin, made.Colour = name, stuff.Gloss, stuff.Satin, colour
		return made, nil
	}
	const polish = 1.5
	made := &thing.Material{Name: name, Gloss: stuff.Gloss, Satin: stuff.Satin, Index: max(stuff.Index, polish), Colour: colour}
	if stuff.Lustre != nil {
		made.Metal = finish.Mirrored(*stuff.Lustre)
	}
	if stuff.Glitter > 0 {
		const slope, seed = .70, 37 // how far its flakes lean, picked, and which way each does
		made.Crinkle = &thing.Crinkle{Size: stuff.Glitter * millimetre, Slope: slope, Seed: seed}
	}
	fade := faded{long: shoe.foot.long}
	if stuff.Fade != nil {
		if fade.fade = *stuff.Fade; fade.fade.Up > 0 {
			fade.long = fade.fade.Up * millimetre
		}
		made.Texture = fade
		stuff.Colour = [3]float64{undyed, undyed, undyed}
	}
	if stuff.Weave == "" {
		return made, nil
	}
	weave := finish.Weave{Seed: 3, Face: textiles.Face{Weave: stuff.Weave, Pitch: stuff.Pitch,
		Colour: stuff.Colour, Back: stuff.Colour, Depth: .45, Slub: .1}}
	if stuff.Print != "" {
		print, err := textiles.PrintNamed(stuff.Print)
		if err != nil {
			return nil, err
		}
		weave.Print, weave.Lays = print, []pattern.Flat{shoe.lay(part)}
	}
	made.Texture = weave
	if stuff.Fade != nil {
		fade.cloth = &weave
		made.Texture = fade
	}
	return made, nil
}

// Things are the shoe to draw.
func (shoe *Shoe) Things() ([]thing.Thing, error) {
	var all []thing.Thing
	for _, part := range shoe.Parts() {
		rest := make([]maths.Vec, len(part.Shape.Points))
		for i, at := range part.Shape.Points {
			rest[i] = shoe.unrolled(at, part.Stuff.Print != "")
		}
		body, err := mesh.NewWithRestPoints(part.Shape.Points, rest, part.Shape.Faces, part.Shape.Out, true)
		if err != nil {
			return nil, fmt.Errorf("%s %s: %w", shoe.Row.Name, part.Name, err)
		}
		stuff, err := shoe.material(part)
		if err != nil {
			return nil, fmt.Errorf("%s %s: %w", shoe.Row.Name, part.Name, err)
		}
		if len(part.Each) == 0 {
			all = append(all, thing.Thing{Shape: body, Material: stuff})
		}
		for _, place := range part.Each {
			all = append(all, thing.Thing{Shape: body, Material: stuff, Motion: thing.Still(place)})
		}
	}
	return all, nil
}

// Pair is both of somebody's shoes, the left first.
type Pair [2]*Shoe

// PairFor is a pair fitted to somebody as they stand. The body need not have
// a head, but it must stand flat on the ground.
func PairFor(name string, body *measure.Body) (*Pair, error) {
	row, err := Named(name)
	if err != nil {
		return nil, err
	}
	ankle := func(side string) maths.Vec { return body.Bones[measure.Side(side, measure.Shin)].To }
	ankles := [2]maths.Vec{ankle(measure.Left), ankle(measure.Right)}
	made := &Pair{}
	for k, one := range ankles {
		foot, err := Seen(body.Posed, one, ankles[1-k])
		if err != nil {
			return nil, err
		}
		made[k] = Fit(row, foot)
		made[k].Right = k == 1
	}
	return made, nil
}

// Things are both shoes to draw.
func (pair *Pair) Things() ([]thing.Thing, error) {
	left, err := pair[0].Things()
	if err != nil {
		return nil, err
	}
	right, err := pair[1].Things()
	return append(left, right...), err
}

// Skins are the outsides of both, for cloth to lie on: an upper with no hole
// in it, and what is under it.
func (pair *Pair) Skins() []measure.Skin {
	var all []measure.Skin
	for _, shoe := range pair {
		whole := shoe.contoured(func(x, y float64) solid.Column { return shoe.body(x, y, proud) })
		all = append(all, measure.Skin{Points: whole.Points, Faces: whole.Faces})
		for _, sole := range shoe.soles() {
			all = append(all, measure.Skin{Points: sole.Shape.Points, Faces: sole.Shape.Faces})
		}
	}
	return all
}
