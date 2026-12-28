package headwear

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"

	"github.com/slayer-engine/manufactory/manufacture/clothing/finish"
	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
	"github.com/slayer-engine/manufactory/manufacture/textiles"
)

// Part is one closed piece of a hat, on the head at rest.
type Part struct {
	Name  string
	Stuff Stuff
	Shape *solid.Shape
}

// Parts are the pieces of a hat.
func (hat *Hat) Parts() []Part {
	row, box := hat.Row, hat.box()
	all := []Part{{Name: "crown", Stuff: row.Crown, Shape: contoured(hat.crown, box, hatGrain)}}
	if row.Cuff > 0 {
		all = append(all, Part{Name: "cuff", Stuff: row.Crown, Shape: contoured(hat.cuff, box, hatGrain)})
	}
	if row.Bobble != nil {
		all = append(all, Part{Name: "bobble", Stuff: row.Bobble.Stuff, Shape: hat.ball()})
	}
	if row.Peak != nil {
		all = append(all, Part{Name: "peak", Stuff: row.Peak.Stuff, Shape: contoured(hat.peak, box, hatGrain)})
	}
	if row.Panels > 0 {
		const wide, high = .0072, .0034
		all = append(all, Part{Name: "button", Stuff: row.Crown, Shape: solid.Ball(hat.top(),
			[3]maths.Vec{maths.XAxis, maths.ZAxis, maths.YAxis}, [3]float64{wide, wide, high})})
	}
	return all
}

// Things are the hat to draw. Carry takes a place on the head at rest to
// where the pose has it; it must be a turn and a move and nothing else.
func (hat *Hat) Things(carry func(maths.Vec) maths.Vec) ([]thing.Thing, error) {
	var all []thing.Thing
	for _, part := range hat.Parts() {
		count := len(part.Shape.Points)
		points, out, rest := make([]maths.Vec, count), make([]maths.Vec, count), make([]maths.Vec, count)
		for i, at := range part.Shape.Points {
			points[i] = carry(at)
			out[i] = carry(at.Add(part.Shape.Out[i])).Sub(points[i])
			// the cloth runs round the head, and up
			rest[i] = maths.V(2*math.Pi*hat.half.X*hat.round(at), at.Y-hat.eyes, 0)
		}
		body, err := mesh.NewWithRestPoints(points, rest, part.Shape.Faces, out, true)
		if err != nil {
			return nil, fmt.Errorf("%s %s: %w", hat.Row.Name, part.Name, err)
		}
		all = append(all, thing.Thing{Shape: body, Material: part.Stuff.material(hat.Row.Name + " " + part.Name)})
	}
	return all, nil
}

// material is a part's own: a dry cloth.
func (stuff Stuff) material(name string) *thing.Material {
	return &thing.Material{Name: name, Satin: .92, Index: 1.45,
		Colour: maths.RGB(stuff.Colour[0], stuff.Colour[1], stuff.Colour[2]),
		Texture: finish.Weave{Seed: 7, Face: textiles.Face{Weave: stuff.Weave, Pitch: stuff.Pitch, Colour: stuff.Colour,
			Back: stuff.Colour, Depth: .30, Slub: .35}}}
}
