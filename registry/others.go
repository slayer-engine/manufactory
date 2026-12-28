package registry

import (
	"slices"
	"sync"

	"github.com/slayer-engine/manufactory/manufacture"
)

// The other animal families, the fern and the kelp, as manufacture's
// books name them.
const (
	familyTheropod = "theropod"
	familySquid    = "squid"
	familyWhale    = "whale"
	familyReptile  = "reptile"
	familySnake    = "snake"
	familySauropod = "sauropod"
	familyBovid    = "bovid"
	familyCanid    = "canid"
	familyFern     = "fern"
	familyKelp     = "kelp"
)

// Why these things cannot say what the first families can.
const (
	reasonNoDatedSource = "the profile book gives no dated source"
	byLivingKind        = "registry: a living species"
)

// livingKinds are the profiles of the other animal families that are of
// living species. The rest are fossil, and their era is not in the book.
var livingKinds = []string{"orca", "common-dolphin", "bottlenose-dolphin",
	"humboldt-squid", "eunectes-murinus", "boa-constrictor-occidentalis", "malayopython-reticulatus",
	"python-bivittatus", "bitis-gabonica", "python-sebae", "nilgai",
	"miniature-pinscher-black", "miniature-pinscher-red"}

// kindRow is the part of a profile of the other families the registry
// reads: its kind, where its figures came from, and its length where
// the row gives one.
type kindRow struct {
	Kind, Basis, Source string
	Length              *float64
}

// kindFile is a book of such profiles as the registry reads it.
type kindFile struct{ Profiles []kindRow }

// animalKindRows reads an animal family's embedded book once, by kind.
func animalKindRows(family string) func() (map[string]kindRow, error) {
	return sync.OnceValues(func() (map[string]kindRow, error) {
		file, raw, err := manufacture.EmbeddedAnimalBook(family)
		if err != nil {
			return nil, err
		}
		return kindRowsOf(file, raw)
	})
}

// kindRowsOf reads a book's profiles by kind.
func kindRowsOf(file string, raw []byte) (map[string]kindRow, error) {
	book, err := readBook[kindFile](file, raw)
	if err != nil {
		return nil, err
	}
	byKind := make(map[string]kindRow, len(book.Profiles))
	for _, row := range book.Profiles {
		byKind[row.Kind] = row
	}
	return byKind, nil
}

// The books of the other animals, each read when the registry is made.
var (
	theropodBook = animalBook(familyTheropod)
	squidBook    = animalBook(familySquid)
	whaleBook    = animalBook(familyWhale)
	reptileBook  = animalBook(familyReptile)
	snakeBook    = animalBook(familySnake)
	sauropodBook = animalBook(familySauropod)
	bovidBook    = animalBook(familyBovid)
	canidBook    = animalBook(familyCanid)
)

// animalKindEntries are the entry makers of a family of the other
// animals: each profile's era says whether it is living, its size is its
// length where its profile gives one, and its constructor is the
// family's book.
func animalKindEntries(family string,
	book func() (*manufacture.AnimalBook, error)) func() (map[string]entryMaker, error) {
	return func() (map[string]entryMaker, error) {
		if err := checkBook(family, book); err != nil {
			return nil, err
		}
		rows, err := animalKindRows(family)()
		if err != nil {
			return nil, err
		}
		return makersOf(rows, func(row nameRow, profile kindRow) *Entry {
			entry := otherAnimal(row, profile, animalMaker(book, row.Short))
			entry.whale = family == familyWhale
			return entry
		}), nil
	}
}

// otherAnimal is the entry of one of the other animals: its season
// unknown for want of a source, its range unknown, its era present if
// it is a living species and unknown otherwise.
func otherAnimal(row nameRow, profile kindRow, maker Maker) *Entry {
	era := UnknownAnswer[Era](reasonNoDatedSource)
	if slices.Contains(livingKinds, row.Short) {
		era = extant(byLivingKind)
	}
	size := UnknownAnswer[Size](reasonNoLength)
	if profile.Length != nil {
		size = KnownAnswer(Size{Dimension: lengthFigure,
			Least: *profile.Length, Most: *profile.Length},
			provenanceOf(profile.Basis, byAnimalBook, profile.Source))
	}
	return newEntry(row, Attributes{
		Range:  UnknownAnswer[Range](reasonNoAnimalRange),
		Era:    era,
		Size:   size,
		Season: SeasonUnsourced,
		Powers: NotApplicableAnswer[[]string](),
	}, maker)
}

// fernBook is the constructor's own checked fern book.
var fernBook = plantBook(familyFern)

// fernEntries are the entry makers of the ferns: the fern book's one
// authored fern, its size unknown, its season asked of gophernology.
func fernEntries() (map[string]entryMaker, error) {
	if err := checkBook(familyFern, fernBook); err != nil {
		return nil, err
	}
	file, raw, err := manufacture.EmbeddedPlantBook(familyFern)
	if err != nil {
		return nil, err
	}
	rows, err := kindRowsOf(file, raw)
	if err != nil {
		return nil, err
	}
	return makersOf(rows, func(row nameRow, profile kindRow) *Entry {
		return newEntry(row, Attributes{
			Range:  UnknownAnswer[Range](reasonNoPlantRange),
			Era:    extant(byExtantPlant),
			Size:   UnknownAnswer[Size](reasonNoMetres),
			Season: SeasonFromPlants,
			Powers: NotApplicableAnswer[[]string](),
		}, plantMaker(fernBook, profile.Kind))
	}), nil
}

// kelpFile is the part of the kelp book the registry reads: the species
// it describes.
type kelpFile struct{ Species string }

// kelpBook is the constructor's own checked kelp book.
var kelpBook = sync.OnceValues(func() (*manufacture.KelpProfiles, error) {
	file, raw, err := manufacture.EmbeddedAlgaBook(familyKelp)
	if err != nil {
		return nil, err
	}
	return manufacture.ReadKelpProfiles(file, raw)
})

// kelpEntries are the entry makers of the kelp: the book's one species,
// its size unknown, its season asked of gophernology, and the kelp
// book's own constructor, told the water and the forest.
func kelpEntries() (map[string]entryMaker, error) {
	if err := checkBook(familyKelp, kelpBook); err != nil {
		return nil, err
	}
	file, raw, err := manufacture.EmbeddedAlgaBook(familyKelp)
	if err != nil {
		return nil, err
	}
	book, err := readBook[kelpFile](file, raw)
	if err != nil {
		return nil, err
	}
	return map[string]entryMaker{book.Species: func(row nameRow) *Entry {
		return newEntry(row, Attributes{
			Range:  UnknownAnswer[Range](reasonNoPlantRange),
			Era:    extant(byExtantPlant),
			Size:   UnknownAnswer[Size](reasonNoMetres),
			Season: SeasonFromPlants,
			Powers: NotApplicableAnswer[[]string](),
		}, kelpMaker(book.Species))
	}}, nil
}

// kelpMaker is the constructor of the kelp species: the kelp book's own
// NewKelp, told the water condition and whether it stands in a forest.
func kelpMaker(species string) Maker {
	return func(options Options) (manufacture.Kind, error) {
		checked, err := kelpBook()
		if err != nil {
			return manufacture.Kind{}, err
		}
		return checked.NewKelp(manufacture.KelpOptions{Species: species,
			Condition: options.Condition, Forest: options.Forest})
	}
}
