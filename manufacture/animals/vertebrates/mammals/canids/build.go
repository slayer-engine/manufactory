package canids

import (
	"fmt"
	"slices"

	"github.com/slayer-engine/manufactory/bioforms/muscle"
	"github.com/slayer-engine/manufactory/bioforms/pelage"
	"github.com/slayer-engine/manufactory/manufacture/branching"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A dog is drawn a unit high at the withers and scaled when it is made, so
// these are shares of that height.
const (
	// skinCell is the size of the cells the skin is meshed on, and noseCell
	// the nose's.
	skinCell = .0058
	noseCell = .0022
	// pressed is how far the pads are pressed flat by the dog's weight.
	pressed = .004
)

// vec is a row's place as a vector.
func vec(at place) maths.Vec { return maths.V(at[0], at[1], at[2]) }

// light is a row's colour as light.
func light(at place) maths.Light { return maths.RGB(at[0], at[1], at[2]) }

// body is a dog's flesh in a pose, and its nose, which is not of its skin.
type body struct {
	*muscle.Body
	profile Breed
	dog     Dog
	nose    *muscle.Body
}

// bodyOf lays a dog's flesh on its bones in the pose named, and sets it down
// on the ground.
func bodyOf(dog Dog, pose string) (*body, error) {
	profile := dog.Breed
	flesh := dog.flesh(profile.Asleep[pose].Folds)
	stood, err := muscle.Stand(profile.Bones, profile.Poses[pose])
	if err != nil {
		return nil, err
	}
	hung, err := muscle.Lay(stood, flesh, nil)
	if err != nil {
		return nil, err
	}
	sunk, asleep := profile.sunk(pose)
	if asleep {
		profile.Eye = profile.Eye.shut()
	}
	return dog.laid(profile, stood.Raised(-hung.Lowest()-sunk), flesh)
}

// flesh is the breed's muscle as stout as the dog is, and a pose's folds.
func (dog Dog) flesh(folds []muscle.Row) []muscle.Row {
	flesh := slices.Concat(dog.Breed.Flesh, folds)
	for at := range flesh {
		for i := range 2 {
			flesh[at].Start[i] *= dog.Stout
			flesh[at].End[i] *= dog.Stout
		}
		flesh[at].Fold = at >= len(dog.Breed.Flesh)
	}
	return flesh
}

// laid is the dog's flesh, and its nose, on bones that stand so.
func (dog Dog) laid(profile Breed, stood *muscle.Stance,
	flesh []muscle.Row,
) (*body, error) {
	laid, err := muscle.Lay(stood, flesh, profile.Hollows)
	if err != nil {
		return nil, err
	}
	nose, err := muscle.Lay(stood, profile.Nose.Flesh, profile.Nose.Hollows)
	if err != nil {
		return nil, fmt.Errorf("nose: %w", err)
	}
	made := &body{Body: laid, profile: profile, dog: dog, nose: nose}
	return made, made.mounted()
}

// mounted is why something that stands on the skin has no bone, or nil.
func (flesh *body) mounted() error {
	names := []string{flesh.profile.Eye.On, flesh.profile.Ears.On}
	for _, row := range flesh.profile.Claws {
		names = append(names, row.On)
	}
	for _, row := range flesh.profile.Whiskers {
		names = append(names, row.On)
	}
	for _, name := range names {
		if _, err := flesh.Stood.On(name, true); err != nil {
			return err
		}
	}
	return nil
}

// Build makes the dog in its pose, on the ground at nought.
func (picked Specimen) Build(from branching.Draws) ([]thing.Thing, maths.Box, error) {
	flesh, err := bodyOf(picked.dog, picked.pose)
	if err != nil {
		return nil, maths.Box{}, err
	}
	seed := seedOf(from)
	fur := picked.dog.Breed.Fur.Coarser(picked.few).
		AtLeast(picked.dog.Finest.at(0) / picked.size(from))
	worn := coatOf(picked.dog, fur, seed)
	skin, err := flesh.Skin(picked.cell)
	if err != nil {
		return nil, maths.Box{}, fmt.Errorf("skin: %w", err)
	}
	parts, err := dressed(skin, worn, fur, seed)
	if err != nil {
		return nil, maths.Box{}, err
	}
	grown, err := flesh.features(worn, fur, seed)
	if err != nil {
		return nil, maths.Box{}, err
	}
	eyes, err := flesh.eyes(worn, fur, seed)
	if err != nil {
		return nil, maths.Box{}, err
	}
	for _, part := range append(grown, eyes...) {
		parts = append(parts, part.Thing)
	}
	if _, asleep := flesh.profile.sunk(picked.pose); !asleep {
		collar, err := picked.dog.collar(flesh.Body, still())
		if err != nil {
			return nil, maths.Box{}, err
		}
		parts = append(parts, collar...)
	}
	place := maths.NewSubspace(maths.Vec{}, maths.Identity, picked.size(from))
	box := maths.EmptyBounds()
	for i := range parts {
		parts[i].Motion = thing.Still(place)
		box = geometry.Enclosing(box, geometry.Transformed(parts[i].Shape.Bounds(), place))
	}
	return parts, box, nil
}

// size is how many metres the dog's row makes one of the lengths it is drawn in.
func (picked Specimen) size(from branching.Draws) float64 {
	return picked.dog.Shoulder.at(from.Draw(0, 0, 1)) / picked.dog.Breed.Drawn
}

// skinOf is the material of a dog's skin under its coat.
func skinOf(worn coat) *thing.Material {
	return &thing.Material{Name: "skin", Colour: worn.base, Texture: hide{worn},
		Gloss: .04, Satin: .6}
}

// dressed is the dog's skin and the fur that grows on it.
func dressed(skin muscle.Skin, worn coat, fur pelage.Coat, seed uint64) ([]thing.Thing, error) {
	shape, err := skin.Mesh()
	if err != nil {
		return nil, fmt.Errorf("skin: %w", err)
	}
	parts := []thing.Thing{{Shape: shape, Material: skinOf(worn)}}
	grown, err := fur.Grow(pelage.Skin{Points: skin.Points, Rest: skin.Rest,
		Faces: skin.Faces}, worn, seed)
	if err != nil {
		return nil, err
	}
	return append(parts, grown...), nil
}
