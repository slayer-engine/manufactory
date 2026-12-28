// Package canids builds dogs and their kin from rows of bone, muscle and fur.
package canids

import (
	_ "embed"
	"errors"
	"fmt"
	"slices"

	"github.com/slayer-engine/manufactory/bioforms/muscle"
	"github.com/slayer-engine/manufactory/bioforms/pelage"
	"github.com/slayer-engine/manufactory/bioforms/walking"
	"github.com/slayer-engine/manufactory/manufacture/profilecheck"
)

//go:embed profiles.yaml
var embedded []byte

// Embedded returns a copy of the embedded book and its name.
func Embedded() (string, []byte) {
	return "canid-profiles.yaml", slices.Clone(embedded)
}

// Where a figure came from.
const (
	readBasis   = "read"   // on the page its source names
	pickedBasis = "picked" // chosen to look right
)

// Figure is a range a seed picks from, and where it came from.
type Figure struct {
	Least, Most   float64
	Basis, Source string
}

// checked is why a figure cannot be used, or nil.
func (figure Figure) checked() error {
	switch {
	case figure.Basis != readBasis && figure.Basis != pickedBasis:
		return fmt.Errorf("no basis %q", figure.Basis)
	case figure.Basis == readBasis && figure.Source == "":
		return errors.New("read, and no source")
	case !(figure.Least > 0) || !(figure.Most >= figure.Least):
		return errors.New("the least is not above nought, or is above the most")
	}
	return nil
}

// at is the figure a share of the way from its least to its most.
func (figure Figure) at(share float64) float64 {
	return figure.Least + (figure.Most-figure.Least)*share
}

type place = muscle.Place

// eyeRow is a ball in the head, and how its lids open: Wide and Tall are half
// the opening, in degrees seen from the ball's middle, along the lids and
// across them. Slant is how far its outer corner is raised, in degrees.
type eyeRow struct {
	On                string
	At, Facing        place
	Radius            float64
	Wide, Tall, Slant float64
	Iris              place
}

// noseRow is the leather of the nose, flesh of its own.
type noseRow struct {
	Flesh   []muscle.Row
	Hollows []muscle.Hollow
}

// earRow is an ear: a leaf along a line of four points, Width half as wide at
// its widest, cupped by Cup, and Thick through the middle.
type earRow struct {
	On                string
	Line              []place
	Facing            place
	Width, Cup, Thick float64
}

// clawRow is a claw from the end of a toe. Drop is how far its middle stands
// above the straight line.
type clawRow struct {
	On           string
	From, To     place
	Radius, Drop float64
}

// whiskerRow is a tuft of long single hairs: Spread is how wide they stand and
// Fan how far they part.
type whiskerRow struct {
	On                string
	At, Toward        place
	Spread, Fan, Long float64
	Count             int
}

// patchRow is one marking of the coat: an egg at a place, its edge as soft as
// Soft. One off the middle is on both sides.
type patchRow struct {
	Name     string
	At, Size place
	Soft     float64
	Leather  bool // it colours bare skin too, as at the lips and the nose
	Colour   place
}

// Dog is one dog, a row of the book: what makes it itself and no other, and
// the breed it shares.
type Dog struct {
	Kind, Scientific string
	Words            string // what one would say of it
	Shoulder         Figure // its height at the withers, in metres
	Stout            float64
	Skin             place // where the hair is thin
	Pinna            place // the inside of its ear
	Leather          place // of the nose, the lips and the lids
	Claw             place
	Base             place
	Mottle           mottle // how uneven its colours are
	Patches          []patchRow
	Breed            Breed
	// Of is the species a row that is one animal is one of; it says no more
	// than its own name, its size and its collar if it likes, and how it walks.
	Of string
	// Walks is where it goes and what it does, or nil in a dog in one pose.
	Walks *walking.Spec
	// Collar is what it wears round its neck, awake, or nil.
	Collar *collarRow
	// Finest is how thin its hairs are drawn, by time, or nothing.
	Finest finest
}

// Breed is the body the dogs of a breed share, or the animals of a species. Its
// lengths are shares of the height it is drawn at.
type Breed struct {
	Drawn    float64
	Bones    []muscle.Bone
	Flesh    []muscle.Row
	Hollows  []muscle.Hollow
	Eye      eyeRow
	Nose     noseRow
	Ears     earRow
	Claws    []clawRow
	Whiskers []whiskerRow
	Fur      pelage.Coat
	Poses    map[string][]muscle.Turn
	Asleep   map[string]sleepRow // which of the poses are taken asleep
	Mirrored map[string]string   // a pose that is another turned over, left for right
	Moves    *walking.Moves      // how it steps, sits and shakes, or nil
}

// Standing is the pose a dog takes when none is asked for.
const Standing = "standing"

// linePoints is how many points an ear's line has.
const linePoints = 4

// checked is why a breed's body cannot be made, or nil.
func (profile Breed) checked() error {
	switch {
	case !(profile.Drawn > 0):
		return errors.New("no height it was drawn at")
	case len(profile.Ears.Line) != linePoints:
		return fmt.Errorf("an ear's line has %d points", linePoints)
	case !(min(profile.Ears.Width, profile.Ears.Thick) > 0):
		return errors.New("an ear with no width or no thickness")
	case !(min(profile.Eye.Radius, profile.Eye.Wide, profile.Eye.Tall) > 0),
		max(profile.Eye.Wide, profile.Eye.Tall) >= lidReach:
		return fmt.Errorf("an eye opens by more than nought and less than %v degrees", lidReach)
	case len(profile.Flesh) == 0 || len(profile.Nose.Flesh) == 0:
		return errors.New("no flesh, or no nose")
	}
	if _, ok := profile.Poses[Standing]; !ok {
		return fmt.Errorf("no %s pose", Standing)
	}
	if err := errors.Join(profile.Fur.Validate(), profile.asleep()); err != nil {
		return err
	}
	if profile.Moves != nil {
		if err := profile.Moves.Checked(); err != nil {
			return fmt.Errorf("moves: %w", err)
		}
	}
	for at, row := range slices.Concat(profile.Flesh, profile.Nose.Flesh) {
		if err := row.Checked(); err != nil {
			return fmt.Errorf("flesh %d: %w", at, err)
		}
	}
	return nil
}

// checked is why a dog cannot be made, or nil.
func (dog Dog) checked() error {
	if dog.Kind == "" || dog.Scientific == "" || !(dog.Stout > .5 && dog.Stout < 2) {
		return errors.New("a dog needs its names, and to be half to twice as stout as drawn")
	}
	if err := dog.Shoulder.checked(); err != nil {
		return fmt.Errorf("shoulder: %w", err)
	}
	if !dog.Mottle.checked() {
		return errors.New("mottle: clouds, tufts and hairs are shares, 0 to 1")
	}
	if err := errors.Join(dog.Breed.checked(), dog.Finest.checked()); err != nil {
		return err
	}
	if dog.Collar != nil {
		if err := dog.Collar.checked(); err != nil {
			return err
		}
	}
	for name := range dog.Breed.Poses {
		if _, err := bodyOf(dog, name); err != nil {
			return fmt.Errorf("pose %s: %w", name, err)
		}
	}
	for _, row := range dog.Patches {
		if !(min(row.Size[0], row.Size[1], row.Size[2], row.Soft) > 0) {
			return fmt.Errorf("patch %s: a size that is not above nought", row.Name)
		}
	}
	return nil
}

// Book is a checked book of dogs, asked for by kind.
type Book struct{ dogs map[string]Dog }

// Read checks a book and keeps its rows.
func Read(file string, raw []byte) (*Book, error) {
	rows, err := profilecheck.Rows[Dog](file, raw, "canid profile book",
		"canid profile", mayOmit)
	if err != nil {
		return nil, err
	}
	book := &Book{dogs: map[string]Dog{}}
	for _, dog := range rows {
		if dog.Of != "" {
			continue
		}
		if err := dog.Breed.overturned(); err != nil {
			return nil, fmt.Errorf("%s: %s: %w", file, dog.Kind, err)
		}
		if err := dog.checked(); err != nil {
			return nil, fmt.Errorf("%s: %s: %w", file, dog.Kind, err)
		}
		if err := book.add(dog); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
	}
	for _, dog := range rows {
		if dog.Of == "" {
			continue
		}
		if err := book.addAnimal(dog); err != nil {
			return nil, fmt.Errorf("%s: %s: %w", file, dog.Kind, err)
		}
	}
	return book, book.walks()
}

// add keeps a dog, unless its name is taken.
func (book *Book) add(dog Dog) error {
	if _, twice := book.dogs[dog.Kind]; twice {
		return fmt.Errorf("two dogs named %q", dog.Kind)
	}
	book.dogs[dog.Kind] = dog
	return nil
}

// Species is the names of the book's dogs, in order.
func (book *Book) Species() []string {
	names := make([]string, 0, len(book.dogs))
	for name := range book.dogs {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// Specimen is a dog in a pose, ready to be made.
type Specimen struct {
	dog  Dog
	pose string
	cell float64 // the size of the cells the skin is meshed on
	few  float64 // one strand is grown for this many
	book *Book   // the others in it may be whom it goes after
}

// New picks a dog and a pose from the book.
func (book *Book) New(species, pose string) (Specimen, error) {
	dog, ok := book.dogs[species]
	if !ok {
		return Specimen{}, fmt.Errorf("no canid %q", species)
	}
	if _, ok := dog.Breed.Poses[pose]; !ok {
		return Specimen{}, fmt.Errorf("%s has no pose %q", species, pose)
	}
	return Specimen{dog: dog, pose: pose, cell: skinCell, few: 1, book: book}, nil
}

// Far is the same dog for across a room: its skin on larger cells, and its
// hair fewer and as much wider, so that the coat covers and shines the same.
func (picked Specimen) Far() Specimen {
	picked.cell, picked.few = 2*skinCell, 8
	return picked
}
