package hung

import (
	"fmt"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"

	"github.com/slayer-engine/manufactory/manufacture/clothing/drape"
	"github.com/slayer-engine/manufactory/manufacture/clothing/finish"
	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// millimetre is one of a file's, in metres.
const millimetre = .001

// Part is one closed piece of a thing, or many of a kind, where it hangs.
type Part struct {
	Name  string
	Stuff Stuff
	// Shape is its own, and with none it is a ball a metre in radius, that
	// each place in Each scales down.
	Shape *solid.Shape
	Each  []maths.Subspace
}

// hanger is somebody dressed, for things to be hung on.
type hanger struct {
	body *measure.Body
	over *drape.Over
}

// neck is the middle of the root of the neck.
func (made *hanger) neck() maths.Vec { return made.body.Bones[measure.Trunk].To }

// Parts hangs a thing on somebody who is dressed already.
func Parts(row Row, body *measure.Body, over *drape.Over) ([]Part, error) {
	made := &hanger{body: body, over: over}
	switch {
	case row.Strand != nil:
		return made.strand(row.Strand)
	case row.Watch != nil:
		return made.watch(row.Watch)
	case row.Chain != nil:
		return nil, fmt.Errorf("%w: %s hangs from glasses", ErrHung, row.Name)
	}
	return made.rope(row.Rope)
}

// material is a part's own.
func (stuff Stuff) material(name string) *thing.Material {
	made := &thing.Material{Name: name, Gloss: stuff.Gloss, Satin: stuff.Satin, Index: 1.53,
		Colour: maths.RGB(stuff.Colour[0], stuff.Colour[1], stuff.Colour[2])}
	switch {
	case stuff.Lustre != nil:
		made.Metal = finish.Mirrored(*stuff.Lustre)
	case stuff.Metal == "gold":
		made.Metal = thing.Gold()
	case stuff.Metal == "steel":
		made.Metal = thing.Titanium()
	}
	return made
}

// Things is a thing of the wardrobe, hung on somebody, to draw.
func Things(name string, body *measure.Body, over *drape.Over) ([]thing.Thing, error) {
	row, err := Named(name)
	if err != nil {
		return nil, err
	}
	parts, err := Parts(row, body, over)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return drawn(name, parts)
}

// drawn is some parts as things to draw.
func drawn(name string, parts []Part) ([]thing.Thing, error) {
	var all []thing.Thing
	for _, part := range parts {
		stuff := part.Stuff.material(name + " " + part.Name)
		var body shape.Shape = shape.Sphere{Radius: 1}
		if part.Shape != nil {
			var err error
			body, err = mesh.NewWithRestPoints(part.Shape.Points, part.Shape.Points, part.Shape.Faces, part.Shape.Out, true)
			if err != nil {
				return nil, fmt.Errorf("%s %s: %w", name, part.Name, err)
			}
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
