package whales

import (
	"fmt"
	"math"
	"strings"

	"github.com/slayer-engine/manufactory/manufacture/profilecheck"
	"gopkg.in/yaml.v3"
)

// dolphinFormName is the form of a row that has a dolphin's shape.
const dolphinFormName = "dolphin"

// The shortest and longest a dolphin's row may be, in metres. Chosen, from a
// newborn harbour porpoise to more than any beaked dolphin.
const (
	dolphinShortest = .5
	dolphinLongest  = 5.0
)

// mayOmit is whether a row may leave a number out. A swim's and a self's
// numbers may always be left out; what belongs to the orca's form need only
// be in a row of that form.
func mayOmit(row *yaml.Node, path string) bool {
	if strings.HasPrefix(path, "swims.") || strings.HasPrefix(path, "self.") {
		return true
	}
	if strings.HasPrefix(path, "dolphin.") {
		return false
	}
	form := profilecheck.Alias(profilecheck.Field(row, "form"))
	return profilecheck.Field(row, "of") != nil ||
		(form != nil && form.Value == dolphinFormName && path != "satin")
}

// readDolphins takes in the rows that are dolphins, species first, then
// every row that is one animal of a species, here or in the book that is
// kept with the code.
func (book *Book) readDolphins(file string, rows []Profile) error {
	for _, p := range rows {
		if p.Of != "" || (p.Form != dolphinFormName && p.Dolphin == nil) {
			continue
		}
		if err := book.addSpecies(file, p); err != nil {
			return err
		}
	}
	for _, p := range rows {
		if p.Of == "" {
			continue
		}
		if err := book.addAnimal(file, p); err != nil {
			return err
		}
	}
	return nil
}

// add keeps a row, unless its name is taken.
func (book *Book) add(file string, p Profile) error {
	if _, found := book.profiles[p.Kind]; found {
		return fmt.Errorf("%s: duplicate whale %q", file, p.Kind)
	}
	if err := p.checkSwim(file); err != nil {
		return err
	}
	book.profiles[p.Kind] = p
	return nil
}

// addSpecies checks a dolphin species' row and lays out its shape.
func (book *Book) addSpecies(file string, p Profile) error {
	if !profilecheck.Authored(strings.TrimSpace(p.Kind), p.Status,
		strings.TrimSpace(p.By), strings.TrimSpace(p.Date),
		strings.TrimSpace(p.Source)) {
		return fmt.Errorf("%s: invalid whale provenance for %q", file, p.Kind)
	}
	if p.Form != dolphinFormName || p.Dolphin == nil || p.Length == nil ||
		p.Self != nil || len(p.Stations) > 0 {
		return fmt.Errorf("%s: %s: a dolphin species has form: dolphin, a "+
			"length and a dolphin block, and no stations or self", file, p.Kind)
	}
	if err := p.checkLength(file); err != nil {
		return err
	}
	if !(p.Satin >= 0 && p.Satin <= 1) {
		return fmt.Errorf("%s: %s: satin is a share, 0 to 1", file, p.Kind)
	}
	if err := p.Dolphin.check(); err != nil {
		return fmt.Errorf("%s: %s: %w", file, p.Kind, err)
	}
	p.dolphin = newDolphinModel(p.Dolphin, p.long())
	return book.add(file, p)
}

// checkLength refuses a dolphin no dolphin is as long as.
func (p Profile) checkLength(file string) error {
	if p.Length == nil || (p.long() >= dolphinShortest && p.long() <= dolphinLongest) {
		return nil
	}
	return fmt.Errorf("%s: %s: length is metres, %g to %g", file, p.Kind,
		dolphinShortest, dolphinLongest)
}

// checkSwim refuses a swim that cannot be worked out.
func (p Profile) checkSwim(file string) error {
	if p.Swims == nil {
		return nil
	}
	if err := p.Swims.Check(); err != nil {
		return fmt.Errorf("%s: %s: %w", file, p.Kind, err)
	}
	return nil
}

// addAnimal checks the row of one animal and fills in what its species says.
func (book *Book) addAnimal(file string, own Profile) error {
	kind := strings.TrimSpace(own.Kind)
	if kind == "" {
		return fmt.Errorf("%s: an animal of %s needs a kind, its own name",
			file, own.Of)
	}
	if own.Form != "" || own.Dolphin != nil || len(own.Stations) > 0 {
		return fmt.Errorf("%s: %s: an animal takes its shape from the species "+
			"it is of, and says only length, self and swims", file, kind)
	}
	p, found := book.speciesNamed(own.Of)
	if !found {
		return fmt.Errorf("%s: %s: there is no species %q to be one of; "+
			"there are %s", file, kind, own.Of,
			strings.Join(book.allSpecies(), ", "))
	}
	if p.Dolphin == nil && (own.Length != nil || own.Self != nil) {
		return fmt.Errorf("%s: %s: %s takes no length or self", file, kind, own.Of)
	}
	if err := own.checkLength(file); err != nil {
		return err
	}
	if own.Self != nil {
		if err := own.Self.check(); err != nil {
			return fmt.Errorf("%s: %s: %w", file, kind, err)
		}
	}
	p.Kind, p.Of, p.Self, p.Swims = kind, own.Of, own.Self, own.Swims
	if own.Length != nil {
		p.Length = own.Length
	}
	if own.Satin != 0 {
		p.Satin = math.Min(math.Max(own.Satin, 0), 1)
	}
	return book.add(file, p)
}

// speciesNamed is a species' row, from this book or the one kept with the
// code: a row that is itself one animal is no species.
func (book *Book) speciesNamed(name string) (Profile, bool) {
	if p, found := book.profiles[name]; found && p.Of == "" {
		return p, true
	}
	return keptBook.Get(name)
}

// allSpecies is every species an animal may be one of.
func (book *Book) allSpecies() []string {
	names := keptBook.Species()
	for _, name := range book.Species() {
		if _, kept := keptBook.Get(name); !kept && book.profiles[name].Of == "" {
			names = append(names, name)
		}
	}
	return names
}
