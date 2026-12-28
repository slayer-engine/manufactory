package wear

import (
	"fmt"
	"strings"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"

	"github.com/slayer-engine/manufactory/manufacture/clothing/drape"
	"github.com/slayer-engine/manufactory/manufacture/clothing/finish"
	"github.com/slayer-engine/manufactory/manufacture/clothing/footwear"
	"github.com/slayer-engine/manufactory/manufacture/clothing/form"
	"github.com/slayer-engine/manufactory/manufacture/clothing/hung"
	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
)

// formed is what a person begins as when they are a form: form-middling.
const formed = "form-"

// Form is the body of a person who is a tailor's form, or false.
func (one Person) Form() (*measure.Body, bool, error) {
	name, is := strings.CutPrefix(one.From, formed)
	if !is {
		return nil, false, nil
	}
	if len(one.Stands) > 0 {
		return nil, true, fmt.Errorf("%w: a form stands in a pose of its own, such as %s", ErrWears, form.ArmRaised)
	}
	pose := one.Pose
	if pose == "" {
		pose = form.Standing
	}
	body, err := form.New(name, pose)
	return body, true, err
}

// Shod puts a person's shoes on their body, for clothes to go over, and is
// the shoes to draw and how far off the ground they lift whoever has them on.
// It is nothing for a person with none.
func (one Person) Shod(body *measure.Body) ([]thing.Thing, float64, error) {
	if one.Shoes == "" {
		return nil, 0, nil
	}
	pair, err := footwear.PairFor(one.Shoes, body)
	if err != nil {
		return nil, 0, err
	}
	body.Shod = pair.Skins()
	things, err := pair.Things()
	return things, pair[0].High, err
}

// Alone is a form's shoes with nobody in them, and the things to draw.
func (one Person) Alone() (*footwear.Pair, []thing.Thing, error) {
	body, is, err := one.Form()
	if err != nil {
		return nil, nil, err
	}
	if !is {
		return nil, nil, fmt.Errorf("%w: shoes by themselves are made on a form's feet, not on %s", ErrWears, one.From)
	}
	pair, err := footwear.Off(one.Shoes, body)
	if err != nil {
		return nil, nil, err
	}
	var things []thing.Thing
	switch one.Unworn {
	case "standing":
		things, err = pair.Standing()
	case "tipped":
		things, err = pair.Shown()
	default:
		err = fmt.Errorf("%w: shoes with nobody in them are standing or tipped, and not %q", ErrWears, one.Unworn)
	}
	return pair, things, err
}

// Hang is what a person has hung on them over their clothes, to draw.
func (one Person) Hang(worn *Worn) ([]thing.Thing, error) {
	if len(one.Hung) == 0 {
		return nil, nil
	}
	over := drape.NewOver(drape.Shod(worn.Body), worn.Sheets)
	var all []thing.Thing
	for _, name := range one.Hung {
		things, err := hung.Things(name, worn.Body, over)
		if err != nil {
			return nil, err
		}
		all = append(all, things...)
	}
	return all, nil
}

// Chained is the chain on a person's glasses, over all they wear, to draw. The
// ends are where the arms of the glasses hold it, as the person stands.
func (one Person) Chained(worn *Worn, ends [2]hung.End) ([]thing.Thing, error) {
	if one.Chain == "" {
		return nil, nil
	}
	return hung.Chained(one.Chain, worn.Body, drape.NewOver(drape.Shod(worn.Body), worn.Sheets), ends)
}

// linen is the cover of a tailor's form.
var linen = maths.RGB(.46, .42, .35)

// Bare is a form to draw: plain linen over its shape.
func Bare(body *measure.Body) (thing.Thing, error) {
	weave := texture.Canvas{Cloth: linen, Soil: linen, Pitch: .0012, Depth: .3, Radius: .15, SoilHeight: 1}
	shape, err := mesh.NewWithRestPoints(body.Posed, body.Rest, body.Faces, finish.Outward(body.Posed, body.Faces), true)
	return thing.Thing{Shape: shape, Material: &thing.Material{Name: "form linen", Colour: linen, Satin: .9, Texture: weave}}, err
}
