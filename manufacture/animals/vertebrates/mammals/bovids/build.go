package bovids

import (
	"fmt"

	"github.com/slayer-engine/manufactory/bioforms/muscle"
	"github.com/slayer-engine/manufactory/manufacture/branching"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// skinCell is the size of the cells the skin is meshed on, in metres.
const skinCell = .0065

// Build makes the animal in its pose, standing on the ground at nought.
func (picked Specimen) Build(from branching.Draws) ([]thing.Thing, maths.Box, error) {
	profile := picked.profile
	flesh, err := bodyOf(profile, picked.pose)
	if err != nil {
		return nil, maths.Box{}, err
	}
	seed := uint64(from.Draw(0, 0, 0) * (1 << 40))
	skin, err := flesh.skin(picked.cell)
	if err != nil {
		return nil, maths.Box{}, err
	}
	parts := []thing.Thing{{Shape: skin, Material: &thing.Material{
		Name: profile.Kind + " coat", Colour: light(profile.Coat.Base),
		Texture: coatOf(profile.Coat, seed), Gloss: .05, Satin: .55}}}
	grown, err := flesh.growths(from, seed)
	if err != nil {
		return nil, maths.Box{}, err
	}
	parts = append(parts, grown...)
	size := profile.Shoulder.at(from.Draw(0, 0, 1)) / profile.Drawn
	scaled := maths.NewSubspace(maths.Vec{}, maths.Identity, size)
	box := maths.EmptyBounds()
	for i := range parts {
		place := scaled
		if parts[i].Motion != nil {
			own := parts[i].Motion.At(0)
			place = maths.NewSubspace(own.Out(maths.Vec{}).Scale(size),
				maths.Identity, size)
		}
		parts[i].Motion = thing.Still(place)
		box = geometry.Enclosing(box, geometry.Transformed(parts[i].Shape.Bounds(), place))
	}
	return parts, box, nil
}

// growths is what stands on the skin: eyes, horns, ears and hair.
func (flesh *body) growths(from branching.Draws, seed uint64) ([]thing.Thing, error) {
	profile := flesh.profile
	parts := []thing.Thing{}
	long := profile.Horns.Length.at(from.Draw(0, 0, 2))
	for at, right := range muscle.Sides(true) {
		parts = append(parts, eye(profile.Eye, flesh.eyes[at], right))
		made, err := horn(carried(profile.Horns.Line, flesh.horns[at], right), long,
			profile.Horns.Radius)
		if err != nil {
			return nil, fmt.Errorf("horns: %w", err)
		}
		parts = append(parts, thing.Thing{Shape: made, Material: &thing.Material{
			Name: "horn", Colour: light(profile.Horns.Colour), Gloss: .22, Satin: .4}})
		root := flesh.ears[at]
		facing := vec(profile.Ears.Facing)
		if !right {
			facing = across(facing)
		}
		leaves, err := ear(profile.Ears, carried(profile.Ears.Line, root, right),
			root.Frame.Direction(facing).Unit())
		if err != nil {
			return nil, fmt.Errorf("ears: %w", err)
		}
		parts = append(parts, leaves...)
	}
	for at, row := range profile.Hair {
		made, err := flesh.hair(row, flesh.hairs[at], seed+uint64(at)*977)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", row.Name, err)
		}
		parts = append(parts, thing.Thing{Shape: made, Material: &thing.Material{
			Name: row.Name, Colour: light(row.Colour), Gloss: .1, Satin: .5}})
	}
	return parts, nil
}
