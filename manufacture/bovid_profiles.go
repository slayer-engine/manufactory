package manufacture

import (
	"errors"
	"fmt"

	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/bovids"
)

// BovidProfiles is a checked book of antelopes.
type BovidProfiles struct{ book *bovids.Book }

// ReadBovidProfiles checks an antelope book and keeps its rows.
func ReadBovidProfiles(file string, raw []byte) (*BovidProfiles, error) {
	book, err := bovids.Read(file, raw)
	if err != nil {
		return nil, err
	}
	return &BovidProfiles{book: book}, nil
}

// NewBovid picks a species from the book in a pose; no pose is standing.
func (book *BovidProfiles) NewBovid(species, pose string) (Kind, error) {
	if book == nil || book.book == nil {
		return Kind{}, errors.New("manufacture: no bovid book")
	}
	if pose == "" {
		pose = bovids.Standing
	}
	picked, err := book.book.New(species, pose)
	if err != nil {
		return Kind{}, fmt.Errorf("manufacture: %w", err)
	}
	return Kind{name: "bovid-" + species + "-" + pose,
		how: bovidKind{picked: picked}}, nil
}

// NewNilgai is a nilgai bull in the pose asked for.
func (book *BovidProfiles) NewNilgai(pose string) (Kind, error) {
	return book.NewBovid("nilgai", pose)
}

type bovidKind struct{ picked bovids.Specimen }

// owner is the package that builds the antelopes.
func (bovidKind) owner() string { return packagePath[bovids.Specimen]() }

// made builds the antelope with the checked seed.
func (kind bovidKind) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	parts, box, err := kind.picked.Build(from)
	if err != nil {
		return good{}, err
	}
	return good{native: parts, extent: &box}, nil
}
