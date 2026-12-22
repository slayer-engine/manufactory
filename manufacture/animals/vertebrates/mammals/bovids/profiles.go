// Package bovids builds antelopes from rows of bone, muscle, coat and hair.
package bovids

import (
	_ "embed"
	"errors"
	"fmt"
	"slices"

	"github.com/slayer-engine/manufactory/manufacture/profilecheck"
)

//go:embed profiles.yaml
var embedded []byte

// Embedded returns a copy of the embedded book and its name.
func Embedded() (string, []byte) {
	return "bovid-profiles.yaml", slices.Clone(embedded)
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

type place = [3]float64

// boneRow is one bone, or a pair of them.
type boneRow struct {
	Name, Parent string
	Paired       bool
	From, To     place
	Thick        [2]float64
}

// fleshRow is a muscle that goes where its bone goes.
type fleshRow struct {
	On         string
	Paired     bool
	From, To   place
	Start, End [2]float64
	Over       float64
}

// hollowRow is a groove pressed into the skin.
type hollowRow struct {
	On         string
	Paired     bool
	From, To   place
	Size, Over float64
}

type eyeRow struct {
	On     string
	At     place
	Radius float64
	Colour place
}

type hornRow struct {
	On     string
	Line   []place
	Length Figure
	Radius float64
	Colour place
}

type earRow struct {
	On                   string
	Line                 []place
	Facing               place
	Width, Cup           float64
	Outside, Inside, Tip place
}

// patchRow is one marking of the coat.
type patchRow struct {
	Name     string
	At, Size place
	Soft     float64
	Colour   place
}

type coatRow struct {
	Base    place
	Patches []patchRow
}

type hairRow struct {
	Name, On          string
	From, To, Toward  place
	Wide, Long, Droop float64
	Count             int
	Colour            place
}

// turnRow is one joint's turn in a pose, in degrees.
type turnRow struct {
	Joint             string
	Swing, Turn, Roll float64
}

// Profile is one species.
type Profile struct {
	Kind, Scientific string
	Drawn            float64
	Shoulder         Figure
	Bones            []boneRow
	Flesh            []fleshRow
	Hollows          []hollowRow
	Eye              eyeRow
	Horns            hornRow
	Ears             earRow
	Coat             coatRow
	Hair             []hairRow
	Poses            map[string][]turnRow
}

// Standing is the pose an animal takes when none is asked for.
const Standing = "standing"

// linePoints is how many points a horn's or an ear's line has.
const linePoints = 4

// checked is why a row cannot make an animal, or nil.
func (profile Profile) checked() error {
	if profile.Kind == "" || profile.Scientific == "" {
		return errors.New("a row with no name")
	}
	if !(profile.Drawn > 0) {
		return errors.New("no height it was drawn at")
	}
	if err := profile.Shoulder.checked(); err != nil {
		return fmt.Errorf("shoulder: %w", err)
	}
	if err := profile.Horns.Length.checked(); err != nil {
		return fmt.Errorf("horns: %w", err)
	}
	if len(profile.Horns.Line) != linePoints ||
		len(profile.Ears.Line) != linePoints {
		return fmt.Errorf("a horn's and an ear's line has %d points", linePoints)
	}
	if _, ok := profile.Poses[Standing]; !ok {
		return fmt.Errorf("no %s pose", Standing)
	}
	if err := profile.fleshChecked(); err != nil {
		return err
	}
	for name := range profile.Poses {
		if _, err := bodyOf(profile, name); err != nil {
			return fmt.Errorf("pose %s: %w", name, err)
		}
	}
	return nil
}

// fleshChecked is why the muscle cannot be meshed, or nil.
func (profile Profile) fleshChecked() error {
	if len(profile.Flesh) == 0 {
		return errors.New("no flesh")
	}
	for at, row := range profile.Flesh {
		least := min(row.Start[0], row.Start[1], row.End[0], row.End[1], row.Over)
		if !(least > 0) {
			return fmt.Errorf("flesh %d: a size that is not above nought", at)
		}
		if row.From == row.To {
			return fmt.Errorf("flesh %d: no length", at)
		}
	}
	for _, row := range profile.Coat.Patches {
		if !(min(row.Size[0], row.Size[1], row.Size[2], row.Soft) > 0) {
			return fmt.Errorf("patch %s: a size that is not above nought", row.Name)
		}
	}
	return nil
}

// Book is a checked book of species.
type Book struct{ profiles map[string]Profile }

// Read checks a book and keeps its rows.
func Read(file string, raw []byte) (*Book, error) {
	rows, err := profilecheck.Rows[Profile](file, raw, "bovid profile book",
		"bovid profile", nil)
	if err != nil {
		return nil, err
	}
	book := &Book{profiles: make(map[string]Profile, len(rows))}
	for _, row := range rows {
		if err := row.checked(); err != nil {
			return nil, fmt.Errorf("%s: %s: %w", file, row.Kind, err)
		}
		if _, twice := book.profiles[row.Kind]; twice {
			return nil, fmt.Errorf("%s: two rows named %q", file, row.Kind)
		}
		book.profiles[row.Kind] = row
	}
	return book, nil
}

// Species is the names of the book's rows, in order.
func (book *Book) Species() []string {
	names := make([]string, 0, len(book.profiles))
	for name := range book.profiles {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// Specimen is a species in a pose, ready to be made.
type Specimen struct {
	profile Profile
	pose    string
	cell    float64 // the size of the cells the skin is meshed on
}

// New picks a species and a pose from the book.
func (book *Book) New(species, pose string) (Specimen, error) {
	profile, ok := book.profiles[species]
	if !ok {
		return Specimen{}, fmt.Errorf("no bovid %q", species)
	}
	if _, ok := profile.Poses[pose]; !ok {
		return Specimen{}, fmt.Errorf("%s has no pose %q", species, pose)
	}
	return Specimen{profile: profile, pose: pose, cell: skinCell}, nil
}
