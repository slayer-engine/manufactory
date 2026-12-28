package registry

import (
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/slayer-engine/manufactory/manufacture"
	"gopkg.in/yaml.v3"
)

// entryMaker makes the entry of one row of the name table, from the
// profile it was read with. It makes nothing else.
type entryMaker func(row nameRow) *Entry

// familyReaders are the readers of each family of profiles the registry
// wraps. Each reads one embedded book and gives an entry maker for every
// profile in it, by the profile's kind.
var familyReaders = []func() (map[string]entryMaker, error){
	madeFrom("plants/conifers/conifer-profiles.yaml", coniferEntries),
	madeFrom("plants/seasonal/profiles.yaml", seasonalEntries),
	madeFrom("plants/citrus/profiles.yaml", citrusEntries),
	madeFrom("plants/cacti/cactus-profiles.yaml", cactusEntries),
	madeFrom("plants/cereals/profiles.yaml", cerealEntries),
	madeFrom("animals/vertebrates/fishes/fish.yaml", fishEntries),
	madeFrom("animals/vertebrates/dinosaurs/theropods/birds/birds.yaml", birdEntries),
	madeFrom("animals/vertebrates/mammals/pinnipeds/profiles.yaml", pinnipedEntries),
	madeFrom("animals/vertebrates/dinosaurs/theropods/allosaurus-profiles.yaml", animalKindEntries(familyTheropod, theropodBook)),
	madeFrom("animals/molluscs/squid/squid-profiles.yaml", animalKindEntries(familySquid, squidBook)),
	madeFrom("animals/vertebrates/mammals/whales/profiles.yaml", animalKindEntries(familyWhale, whaleBook)),
	madeFrom("animals/vertebrates/reptiles/profiles.yaml", animalKindEntries(familyReptile, reptileBook)),
	madeFrom("animals/vertebrates/reptiles/snakes/profiles.yaml", animalKindEntries(familySnake, snakeBook)),
	madeFrom("animals/vertebrates/dinosaurs/sauropods/profiles.yaml", animalKindEntries(familySauropod, sauropodBook)),
	madeFrom("animals/vertebrates/mammals/bovids/profiles.yaml", animalKindEntries(familyBovid, bovidBook)),
	madeFrom("animals/vertebrates/mammals/canids/profiles.yaml", animalKindEntries(familyCanid, canidBook)),
	madeFrom("animals/vertebrates/mammals/primates/human/people.yaml", peopleEntries),
	madeFrom("plants/ferns/fern-profiles.yaml", fernEntries),
	madeFrom("algae/kelp/kelp.yaml", kelpEntries),
	assemblyEntries, vehicleEntries,
}

// profileMakers is the entry maker of every profile of every family,
// by kind. It is refused when two families give the same kind.
func profileMakers() (map[string]entryMaker, error) {
	parts := make([]map[string]entryMaker, 0, len(familyReaders))
	for _, read := range familyReaders {
		part, err := read()
		if err != nil {
			return nil, err
		}
		parts = append(parts, part)
	}
	return mergeMakers(parts...)
}

// mergeMakers joins entry makers into one map. A kind two of them give
// is refused: its second profile would never be asked for.
func mergeMakers(parts ...map[string]entryMaker) (map[string]entryMaker,
	error) {
	joined := map[string]entryMaker{}
	for _, part := range parts {
		for kind, maker := range part {
			if _, twice := joined[kind]; twice {
				return nil, fmt.Errorf("registry: two families give the "+
					"profile kind %q", kind)
			}
			joined[kind] = maker
		}
	}
	return joined, nil
}

// checkBook reads a family's book with its constructor's own strict
// reader, so a broken book is refused when the registry is made and
// not at the first thing built from it. The reader keeps what it
// parsed, so New does not parse the book again. The refusal names the
// book.
func checkBook[Book any](name string, book func() (Book, error)) error {
	if _, err := book(); err != nil {
		return fmt.Errorf("registry: the %s book is broken: %w", name, err)
	}
	return nil
}

// readBook decodes the part of an embedded book the registry reads: the
// kinds, binomials, figures and sources. It does not check the book;
// checkBook does, with the constructor's own reader. It is not strict
// about fields it does not read, as the constructors' readers are.
func readBook[Book any](file string, raw []byte) (Book, error) {
	var book Book
	if err := yaml.Unmarshal(raw, &book); err != nil {
		return book, fmt.Errorf("registry: %s: %w", file, err)
	}
	return book, nil
}

// makersOf is an entry maker for each profile, by its kind.
func makersOf[Profile any](profiles map[string]Profile,
	entry func(nameRow, Profile) *Entry) map[string]entryMaker {
	makers := make(map[string]entryMaker, len(profiles))
	for kind, profile := range profiles {
		makers[kind] = func(row nameRow) *Entry { return entry(row, profile) }
	}
	return makers
}

// profilesLeft is the refusal of profiles no row of the name table
// asked for: they would be in the books and not in the registry.
func profilesLeft(makers map[string]entryMaker) error {
	if len(makers) == 0 {
		return nil
	}
	names := slices.Sorted(maps.Keys(makers))
	return fmt.Errorf("registry: profiles %v have no row in names.list%s",
		names, rowsFor(names))
}

// rowsFor is the rows to write for vehicles that have none, and what to run once
// they are written, or nothing where none of them is a vehicle in a folder of
// its own. The kind path is the folder the file is in already.
func rowsFor(names []string) string {
	var rows strings.Builder
	for _, name := range names {
		folder := path.Dir(manufacture.VehicleFile(name))
		if path.Base(folder) != name {
			continue
		}
		fmt.Fprintf(&rows, "\n%s | %s | - | %s", identifier(name), name, folder)
	}
	if rows.Len() == 0 {
		return ""
	}
	return ". Write these there, then run go generate -run 'go run' " +
		"./registry:" + rows.String()
}

// identifier is a short name as a name in code: black-j is BlackJ. One that
// begins with a digit is given a letter to begin with.
func identifier(name string) string {
	var made strings.Builder
	for _, word := range strings.Split(name, "-") {
		if word != "" {
			made.WriteString(strings.ToUpper(word[:1]) + word[1:])
		}
	}
	if first := made.String()[:1]; first >= "0" && first <= "9" {
		return "The" + made.String()
	}
	return made.String()
}

// extant is the era of a thing that lives now, authored for the reason
// given.
func extant(why string) Answer[Era] {
	return KnownAnswer(Present, Provenance{Basis: Authored, By: why})
}

// provenanceOf is where a figure came from, as its profile says: a figure
// read or derived, and cited, is measured, cited by its source; any other
// is a modelling choice, by whom the profile says.
func provenanceOf(basis, by, source string) Provenance {
	if (basis == basisRead || basis == derivedStatus) && source != "" {
		return Provenance{Basis: Measured, Cites: []string{source}, By: by}
	}
	return Provenance{Basis: Authored, By: by}
}

// basisRead is the basis of a figure taken as written from a page.
const basisRead = "read"

// optionally is a pointer to a value, or nil where it is the zero value,
// which is how an option left out is told to a constructor that tells it
// from one given as empty.
func optionally[Value comparable](value Value) *Value {
	var none Value
	if value == none {
		return nil
	}
	return &value
}
