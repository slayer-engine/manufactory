package canids

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/bioforms/hair"
	"github.com/slayer-engine/manufactory/bioforms/muscle"
	"github.com/slayer-engine/manufactory/bioforms/pelage"
	"github.com/slayer-engine/manufactory/bioforms/walking"
	"github.com/slayer-engine/manufactory/manufacture/branching"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Living is a dog made once, to be moved: one skin, one set of hairs, and its
// stiff parts. A dog made again for every pose costs a minute a pose, and its
// hairs are other hairs every time, so that its coat seems to boil.
type Living struct {
	dog   Dog
	flesh []muscle.Row
	hide  *muscle.Hide
	skin  *thing.Material
	coat  *hair.Groom
	parts []mounted                // as they rest
	eyes  [lidStages + 1][]mounted // from open to shut
	size  float64                  // metres to one of its drawn lengths
}

// Living makes the dog, awake, ready to be moved. Its first pose is dear and
// every one after it cheap.
func (picked Specimen) Living(from branching.Draws) (*Living, error) {
	dog := picked.dog
	seed := seedOf(from)
	fur := dog.Breed.Fur.Coarser(picked.few).
		AtLeast(dog.Finest.nearest() / picked.size(from))
	worn := coatOf(dog, fur, seed)
	made := &Living{dog: dog, flesh: dog.flesh(nil), skin: skinOf(worn),
		size: picked.size(from)}
	drawn, err := muscle.Stand(dog.Breed.Bones, nil)
	if err != nil {
		return nil, err
	}
	down, err := made.Down(nil)
	if err != nil {
		return nil, err
	}
	cut, err := muscle.Lay(drawn.Raised(down), made.flesh, dog.Breed.Hollows)
	if err != nil {
		return nil, err
	}
	if made.hide, err = cut.Hide(picked.cell); err != nil {
		return nil, fmt.Errorf("skin: %w", err)
	}
	made.coat, err = fur.Root(pelage.Skin{Points: made.hide.Points,
		Rest: made.hide.Rest, Faces: made.hide.Faces}, worn, seed)
	if err != nil {
		return nil, err
	}
	resting, err := dog.laid(dog.Breed, drawn, made.flesh)
	if err != nil {
		return nil, err
	}
	awake := resting.profile.Eye
	for stage := range made.eyes {
		resting.profile.Eye = awake.lidded(float64(stage) / lidStages)
		if made.eyes[stage], err = resting.eyes(worn, fur, seed); err != nil {
			return nil, err
		}
	}
	made.parts, err = resting.features(worn, fur, seed)
	return made, err
}

// Down is how far a dog with its joints turned so is to be raised to stand on
// the ground, pressing on it as a standing dog does.
func (dog *Living) Down(turns []muscle.Turn) (float64, error) {
	return down(dog.dog.Breed.Bones, dog.flesh, turns)
}

// down is how far bones with their joints turned so are to be raised for their
// flesh to stand on the ground, and press on it as a standing dog does.
func down(bones []muscle.Bone, flesh []muscle.Row, turns []muscle.Turn) (float64, error) {
	stood, err := muscle.Stand(bones, turns)
	if err != nil {
		return 0, err
	}
	hung, err := muscle.Lay(stood, flesh, nil)
	if err != nil {
		return 0, err
	}
	return -hung.Lowest() - pressed, nil
}

// In is the dog with its joints turned so and its bones raised by a share of
// its height, at a place in the world. The ground is at the place's own nought,
// and its feet are flat where they press on it.
func (dog *Living) In(turns []muscle.Turn, raised float64,
	at maths.Subspace,
) ([]thing.Thing, maths.Box, error) {
	return dog.with(turns, raised, at, still(), 0, dog.dog.Finest.at(0))
}

// still is how what is on a collar hangs from a dog that has long been still.
func still() walking.Hanging {
	down := maths.V(0, -1, 0)
	return walking.Hanging{Ring: down, Thing: down}
}

// with is the dog as In has it, with what is on her collar hanging so, by the
// dog's own up, her eyes shut by a share, and no hair drawn thinner than thin,
// in metres.
func (dog *Living) with(turns []muscle.Turn, raised float64,
	at maths.Subspace, hangs walking.Hanging, lids, thin float64,
) ([]thing.Thing, maths.Box, error) {
	drawn, err := muscle.Stand(dog.dog.Breed.Bones, turns)
	if err != nil {
		return nil, maths.Box{}, err
	}
	stood := drawn.Raised(raised)
	posed, err := muscle.Lay(stood, dog.flesh, dog.dog.Breed.Hollows)
	if err != nil {
		return nil, maths.Box{}, err
	}
	whole := maths.NewSubspace(maths.Vec{}, maths.Identity, dog.size).Within(at)
	parts, err := dog.worn(posed, whole, thin)
	if err != nil {
		return nil, maths.Box{}, err
	}
	collar, err := dog.dog.collar(posed, hangs)
	if err != nil {
		return nil, maths.Box{}, err
	}
	for _, part := range collar {
		part.Motion = thing.Still(whole)
		parts = append(parts, part)
	}
	eyes := dog.eyes[int(math.Round(lids*lidStages))]
	for _, part := range slices.Concat(dog.parts, eyes) {
		moved, err := stood.On(part.on, part.right)
		if err != nil {
			return nil, maths.Box{}, err
		}
		placed := part.Thing
		placed.Motion = thing.Still(moved.Frame.Place(
			maths.NewSubspace(maths.Vec{}, maths.Identity, 1)).Within(whole))
		parts = append(parts, placed)
	}
	box := maths.EmptyBounds()
	for _, part := range parts {
		box = geometry.Enclosing(box,
			geometry.Transformed(part.Shape.Bounds(), part.At(0)))
	}
	return parts, box, nil
}

// worn is the skin and the coat on a posed body, no hair thinner than thin.
func (dog *Living) worn(posed *muscle.Body, whole maths.Subspace,
	thin float64) ([]thing.Thing, error) {
	skin, err := dog.hide.On(posed)
	if err != nil {
		return nil, err
	}
	shape, err := skin.Mesh()
	if err != nil {
		return nil, fmt.Errorf("skin: %w", err)
	}
	parts, err := dog.coat.AtLeast(skin.Points, thin/dog.size)
	if err != nil {
		return nil, fmt.Errorf("coat: %w", err)
	}
	parts = append([]thing.Thing{{Shape: shape, Material: dog.skin}}, parts...)
	for i := range parts {
		parts[i].Motion = thing.Still(whole)
	}
	return parts, nil
}

// seedOf is the number a dog's hairs and marks are drawn from.
func seedOf(from branching.Draws) uint64 {
	return uint64(from.Draw(0, 0, 0) * (1 << 40))
}
