package manufacture

import (
	"errors"
	"fmt"

	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/canids"
)

// CanidProfiles is a checked book of dogs.
type CanidProfiles struct{ book *canids.Book }

// ReadCanidProfiles checks a book of dogs and keeps its rows.
func ReadCanidProfiles(file string, raw []byte) (*CanidProfiles, error) {
	book, err := canids.Read(file, raw)
	if err != nil {
		return nil, err
	}
	return &CanidProfiles{book: book}, nil
}

// NewCanid picks a dog from the book in a pose; no pose is standing.
func (book *CanidProfiles) NewCanid(species, pose string) (Kind, error) {
	return book.canid(species, pose, false)
}

// NewFarCanid is the same dog made light, to be seen from across a room.
func (book *CanidProfiles) NewFarCanid(species, pose string) (Kind, error) {
	return book.canid(species, pose, true)
}

// canid is a dog in a pose, whole or made light.
func (book *CanidProfiles) canid(species, pose string, far bool) (Kind, error) {
	if book == nil || book.book == nil {
		return Kind{}, errors.New("manufacture: no canid book")
	}
	asked := pose
	if pose == "" {
		pose = canids.Standing
	}
	picked, err := book.book.New(species, pose)
	if err != nil {
		return Kind{}, fmt.Errorf("manufacture: %w", err)
	}
	name := "canid-" + species + "-" + pose
	if picked.Walks() {
		if asked != "" {
			return Kind{}, fmt.Errorf("manufacture: %s walks; it has no pose "+
				"%q: say what it does in its row, under walks", species, asked)
		}
		name = "canid-" + species + "-walking"
	}
	if far {
		picked, name = picked.Far(), name+"-far"
	}
	if picked.Walks() {
		return Kind{name: name, how: canidWalker{picked: picked,
			kept: &keptDogs{made: map[seed]*canids.Walker{}}}}, nil
	}
	return Kind{name: name, how: canidKind{picked: picked}}, nil
}

type canidKind struct{ picked canids.Specimen }

// owner is the package that builds the dogs.
func (canidKind) owner() string { return packagePath[canids.Specimen]() }

// made builds the dog with the checked seed.
func (kind canidKind) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	parts, box, err := kind.picked.Build(from)
	if err != nil {
		return good{}, err
	}
	return good{native: parts, extent: &box}, nil
}
