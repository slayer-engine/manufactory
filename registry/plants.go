package registry

import (
	"errors"
	"fmt"
	"sync"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/manufacture/plants/cereals"
)

// The plant families the registry wraps beyond the conifers, as
// manufacture's plant book names them.
const (
	familySeasonal = "seasonal"
	familyCactus   = "cactus"
)

// Why the plants cannot say what an animal's profile can.
const (
	reasonNoPlantRange = "the profile book gives no range"
	reasonNoMetres     = "the profile gives a scale of its architecture, " +
		"not a size in metres"
	reasonNoCactusSize = "the profile gives no height"
	byExtantPlant      = "registry: every plant in the book is extant"
)

// The figures of a cactus profile that say its height, in metres.
const (
	cactusHeightLeast = "height-minimum"
	cactusHeightMost  = "height-maximum"
)

// plantRow is the part of a seasonal plant's row the registry reads:
// its kind, the binomial where it gives one, and where its figures came
// from.
type plantRow struct {
	Kind, Species, Status, By, Source string
}

// cactusRow is the part of a cactus's row the registry reads.
type cactusRow struct {
	Kind, Status, By, Source string
	Values                   map[string]float64
}

// seasonalFile and cactusFile are the files as the registry reads them.
type (
	seasonalFile struct{ Profiles []plantRow }
	cactusFile   struct{ Profiles []cactusRow }
)

// plantBook is the constructor's own checked book of a plant family,
// read once when the registry is made and kept for New.
func plantBook(family string) func() (*manufacture.PlantBook, error) {
	return sync.OnceValues(func() (*manufacture.PlantBook, error) {
		file, raw, err := manufacture.EmbeddedPlantBook(family)
		if err != nil {
			return nil, err
		}
		return manufacture.ReadPlantBook(family, file, raw)
	})
}

// The books of the plants, each read when the registry is made.
var (
	seasonalBook = plantBook(familySeasonal)
	cactusBook   = plantBook(familyCactus)
)

// plantMaker is the constructor of one plant of a family's book: the
// book's own New, told the season and representation asked for.
func plantMaker(book func() (*manufacture.PlantBook, error),
	kind string) Maker {
	return func(options Options) (manufacture.Kind, error) {
		checked, err := book()
		if err != nil {
			return manufacture.Kind{}, err
		}
		return checked.New(manufacture.PlantOptions{Species: kind,
			Season:         optionally(options.Season),
			Representation: optionally(options.Representation)})
	}
}

// seasonalRows reads the seasonal plants' embedded book once, by kind.
// It reads the rows' kinds, binomials and sources; it builds no plant.
var seasonalRows = sync.OnceValues(func() (map[string]plantRow, error) {
	file, raw, err := manufacture.EmbeddedPlantBook(familySeasonal)
	if err != nil {
		return nil, err
	}
	book, err := readBook[seasonalFile](file, raw)
	if err != nil {
		return nil, err
	}
	byKind := make(map[string]plantRow, len(book.Profiles))
	for _, row := range book.Profiles {
		byKind[row.Kind] = row
	}
	return byKind, nil
})

// seasonalEntries are the entry makers of the seasonal plants.
func seasonalEntries() (map[string]entryMaker, error) {
	if err := checkBook(familySeasonal, seasonalBook); err != nil {
		return nil, err
	}
	rows, err := seasonalRows()
	if err != nil {
		return nil, err
	}
	return makersOf(rows, seasonalEntry), nil
}

// seasonalEntry is the entry of one seasonal plant: its era present, its
// range and size unknown (the profile gives a scale of its architecture,
// not metres), its season asked of gophernology by its binomial, and
// the plant book's own constructor.
func seasonalEntry(row nameRow, profile plantRow) *Entry {
	return newEntry(row, Attributes{
		Range:  UnknownAnswer[Range](reasonNoPlantRange),
		Era:    extant(byExtantPlant),
		Size:   UnknownAnswer[Size](reasonNoMetres),
		Season: SeasonFromPlants,
		Powers: NotApplicableAnswer[[]string](),
	}, plantMaker(seasonalBook, profile.Kind))
}

// cactusRows reads the cacti's embedded book once, by kind.
var cactusRows = sync.OnceValues(func() (map[string]cactusRow, error) {
	file, raw, err := manufacture.EmbeddedPlantBook(familyCactus)
	if err != nil {
		return nil, err
	}
	book, err := readBook[cactusFile](file, raw)
	if err != nil {
		return nil, err
	}
	byKind := make(map[string]cactusRow, len(book.Profiles))
	for _, row := range book.Profiles {
		byKind[row.Kind] = row
	}
	return byKind, nil
})

// cactusEntries are the entry makers of the cacti.
func cactusEntries() (map[string]entryMaker, error) {
	if err := checkBook(familyCactus, cactusBook); err != nil {
		return nil, err
	}
	rows, err := cactusRows()
	if err != nil {
		return nil, err
	}
	return makersOf(rows, cactusEntry), nil
}

// cactusEntry is the entry of one cactus: its height from its profile,
// its era present, its range unknown, its season asked of gophernology
// and the plant book's own constructor.
func cactusEntry(row nameRow, profile cactusRow) *Entry {
	size := UnknownAnswer[Size](reasonNoCactusSize)
	least, hasLeast := profile.Values[cactusHeightLeast]
	most, hasMost := profile.Values[cactusHeightMost]
	if hasLeast && hasMost {
		size = KnownAnswer(Size{Dimension: "height", Least: least,
			Most: most}, provenanceOf(profile.Status, profile.By,
			profile.Source))
	}
	return newEntry(row, Attributes{
		Range:  UnknownAnswer[Range](reasonNoPlantRange),
		Era:    extant(byExtantPlant),
		Size:   size,
		Season: SeasonFromPlants,
		Powers: NotApplicableAnswer[[]string](),
	}, plantMaker(cactusBook, profile.Kind))
}

// cerealProfiles reads the cereals' embedded book once, by kind.
var cerealProfiles = sync.OnceValues(func() (map[string]cereals.Profile,
	error) {
	book, err := cereals.Read(cereals.BookName, cereals.Embedded())
	if err != nil {
		return nil, err
	}
	byKind := map[string]cereals.Profile{}
	for _, kind := range book.Kinds() {
		byKind[kind], _ = book.Get(kind)
	}
	return byKind, nil
})

// errCerealIsACrop is the refusal of New for a cereal: it is not built
// as a manufacture Kind. A field is laid with its profile, which Crop
// gives.
var errCerealIsACrop = errors.New("registry: a cereal is a crop a field " +
	"is laid with, not a Kind: ask Crop for its profile")

// cerealEntries are the entry makers of the cereals.
func cerealEntries() (map[string]entryMaker, error) {
	profiles, err := cerealProfiles()
	if err != nil {
		return nil, fmt.Errorf("registry: the cereal book is broken: %w",
			err)
	}
	return makersOf(profiles, cerealEntry), nil
}

// cerealEntry is the entry of one cereal: its height from its profile,
// its era present, its range unknown and its season asked of
// gophernology. Its constructor is its profile: New refuses, Crop gives
// it, since cereals are laid as a field and not built as a Kind.
func cerealEntry(row nameRow, profile cereals.Profile) *Entry {
	size := Size{Dimension: "height",
		Least: profile.Height * (1 - profile.Spread),
		Most:  profile.Height * (1 + profile.Spread)}
	entry := newEntry(row, Attributes{
		Range: UnknownAnswer[Range](reasonNoPlantRange),
		Era:   extant(byExtantPlant),
		Size: KnownAnswer(size, provenanceOf(profile.Status, profile.By,
			profile.Source)),
		Season: SeasonFromPlants,
		Powers: NotApplicableAnswer[[]string](),
	}, func(Options) (manufacture.Kind, error) {
		return manufacture.Kind{}, errCerealIsACrop
	})
	entry.crop = func() (cereals.Profile, error) { return profile, nil }
	return entry
}
