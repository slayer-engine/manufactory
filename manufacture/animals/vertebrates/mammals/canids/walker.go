package canids

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/slayer-engine/manufactory/bioforms/muscle"
	"github.com/slayer-engine/manufactory/bioforms/walking"
	"github.com/slayer-engine/manufactory/manufacture/branching"
	"github.com/slayer-engine/manufactory/manufacture/profilecheck"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"gopkg.in/yaml.v3"
)

// mayOmit is whether a row may leave a number out: any of a walk's or of a
// breed's moves, how thin its hairs are drawn, and in a row that is one animal,
// all that its species says.
func mayOmit(row *yaml.Node, path string) bool {
	return profilecheck.Field(row, "of") != nil && !strings.HasPrefix(path, "collar.") ||
		path == "finest" ||
		strings.HasPrefix(path, "walks.") ||
		strings.HasPrefix(path, "breed.fur.guard") ||
		strings.HasPrefix(path, "breed.moves.")
}

// addAnimal keeps the row of one animal, filled in with what its species says.
func (book *Book) addAnimal(own Dog) error {
	if own.Kind == "" {
		return fmt.Errorf("an animal of %s needs a kind, its own name", own.Of)
	}
	if len(own.Breed.Bones) > 0 || len(own.Patches) > 0 {
		return errors.New("an animal takes its body and its marks from the " +
			"species it is of, and says only shoulder, collar, finest and walks")
	}
	dog, err := book.speciesNamed(own.Of)
	if err != nil {
		return err
	}
	if own.Shoulder != (Figure{}) {
		if err := own.Shoulder.checked(); err != nil {
			return fmt.Errorf("shoulder: %w", err)
		}
		dog.Shoulder = own.Shoulder
	}
	if own.Collar != nil {
		if err := own.Collar.checked(); err != nil {
			return err
		}
		dog.Collar = own.Collar
	}
	if own.Finest != nil {
		if err := own.Finest.checked(); err != nil {
			return err
		}
		dog.Finest = own.Finest
	}
	if own.Words != "" {
		dog.Words = own.Words
	}
	dog.Kind, dog.Of, dog.Walks = own.Kind, own.Of, own.Walks
	return book.add(dog)
}

// speciesNamed is a species' row, from this book or the one kept with the code.
// A row that is itself one animal is no species.
func (book *Book) speciesNamed(name string) (Dog, error) {
	if dog, found := book.dogs[name]; found && dog.Of == "" {
		return dog, nil
	}
	kept, err := Read(Embedded())
	if err != nil {
		return Dog{}, err
	}
	if dog, found := kept.dogs[name]; found {
		return dog, nil
	}
	return Dog{}, fmt.Errorf("there is no species %q to be one of; there are %s",
		name, strings.Join(kept.Species(), ", "))
}

// walks is why a dog of the book cannot go as its row says, or nil.
func (book *Book) walks() error {
	for _, name := range book.Species() {
		dog := book.dogs[name]
		if dog.Walks == nil {
			continue
		}
		if dog.Breed.Moves == nil {
			return fmt.Errorf("%s walks, and its breed has no moves", name)
		}
		if err := dog.Walks.Check(dog.Breed.Moves.Postures); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		for seen := []string{name}; dog.Walks.After != nil; {
			who := dog.Walks.After.Who
			next, found := book.dogs[who]
			if !found || next.Walks == nil {
				return fmt.Errorf("%s goes after %q, and no dog of this book "+
					"walks by that name", name, who)
			}
			if slices.Contains(seen, who) {
				return fmt.Errorf("%s goes after %s, who goes after it", name, who)
			}
			seen, dog = append(seen, who), next
		}
	}
	return nil
}

// Walks is whether the dog picked goes along a way of its own.
func (picked Specimen) Walks() bool { return picked.dog.Walks != nil }

// middling is a dog of the middle of its size: half way along every range.
const middling = .5

// Walk is a dog of the book on its way, with none of its skin made: enough to
// say where it goes, when its claws touch, and what is wrong with it.
func (book *Book) Walk(name string) (*walking.Walk, error) {
	dog, found := book.dogs[name]
	if !found || dog.Walks == nil {
		return nil, fmt.Errorf("no canid %q that walks", name)
	}
	return book.walk(dog, dog.Shoulder.at(middling)/dog.Breed.Drawn)
}

// walk is a dog on its way, made at a size: whom it goes after is worked out
// first.
func (book *Book) walk(dog Dog, size float64) (*walking.Walk, error) {
	var leader *walking.Walk
	if after := dog.Walks.After; after != nil {
		var err error
		if leader, err = book.Walk(after.Who); err != nil {
			return nil, err
		}
	}
	body, err := dog.walker(size)
	if err != nil {
		return nil, err
	}
	made, err := walking.New(body, *dog.Breed.Moves, *dog.Walks, leader)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", dog.Kind, err)
	}
	return made, nil
}

// walker is what the walking rig is told of a dog's body: its bones, how high
// it stands, and how thick it is where its muscles are.
func (dog Dog) walker(size float64) (walking.Body, error) {
	flesh := dog.flesh(nil)
	raised, err := down(dog.Breed.Bones, flesh, nil)
	if err != nil {
		return walking.Body{}, err
	}
	body := walking.Body{Bones: dog.Breed.Bones, Size: size,
		Tall: dog.Breed.Drawn, Raised: raised}
	if dog.Collar != nil {
		charm := dog.Collar.charm()
		body.Charm = &charm
	}
	for _, row := range flesh {
		for _, right := range muscle.Sides(row.Paired) {
			at := vec(row.From).Add(vec(row.To)).Scale(.5)
			if row.Paired && !right {
				at = muscle.Across(at)
			}
			body.Rings = append(body.Rings, walking.Ring{On: row.On,
				Right: right, At: at, Radius: min(row.Start[0], row.Start[1],
					row.End[0], row.End[1])})
		}
	}
	return body, nil
}

// Walker is a dog on its way: ask it for any moment.
type Walker struct {
	*walking.Walk
	living *Living
}

// Walker makes the dog once and works out its way.
func (picked Specimen) Walker(from branching.Draws) (*Walker, error) {
	if !picked.Walks() {
		return nil, fmt.Errorf("%s does not walk along a way", picked.dog.Kind)
	}
	way, err := picked.book.walk(picked.dog, picked.size(from))
	if err != nil {
		return nil, err
	}
	living, err := picked.Living(from)
	if err != nil {
		return nil, err
	}
	return &Walker{Walk: way, living: living}, nil
}

// Made is the dog at a moment, where its way has taken it.
func (dog *Walker) Made(moment time.Duration) ([]thing.Thing, maths.Box, error) {
	now, err := dog.At(moment.Seconds())
	if err != nil {
		return nil, maths.Box{}, err
	}
	to := now.Place.Orientation
	return dog.living.with(now.Turns, now.Raised, now.Place, walking.Hanging{
		Ring: to.In(now.Charm.Ring), Thing: to.In(now.Charm.Thing)}, now.Lids,
		dog.living.dog.Finest.at(moment.Seconds()))
}

// Faults is what is wrong with the way the dog picked goes, and between it and
// every other dog of its book that walks.
func (picked Specimen) Faults() ([]walking.Fault, error) {
	own, err := picked.book.Walk(picked.dog.Kind)
	if err != nil {
		return nil, err
	}
	found, err := own.Faults()
	if err != nil {
		return nil, err
	}
	solid, err := own.Solids()
	if err != nil {
		return nil, err
	}
	found = append(found, solid...)
	for _, name := range picked.book.Species() {
		if name == picked.dog.Kind || picked.book.dogs[name].Walks == nil {
			continue
		}
		other, err := picked.book.Walk(name)
		if err != nil {
			return nil, err
		}
		met, err := walking.Meets(picked.dog.Kind, own, other, name)
		if err != nil {
			return nil, err
		}
		found = append(found, met...)
	}
	return found, nil
}
