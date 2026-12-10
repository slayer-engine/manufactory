package registry

import (
	"sync"

	"github.com/slayer-engine/manufactory/manufacture"
)

// The animal families the registry wraps, as manufacture's animal book
// names them.
const (
	familyFish     = "fish"
	familyBird     = "bird"
	familyPinniped = "pinniped"
)

// Why an animal cannot say what a plant's profile can.
const (
	reasonNoAnimalRange = "the profile gives no range"
	reasonBirdPlace     = "the profile says where the bird is found in " +
		"words, not as bounds"
	reasonNoLength = "the profile gives no length"
	byExtantAnimal = "registry: every animal in the book is extant"
	byAnimalBook   = "the family's profile book"
)

// lengthFigure is the figure of a fish's or a bird's row that says how
// long it is, in metres.
const lengthFigure = "length"

// figureRow is a range a seed picks from, and where it came from: the
// basis (read, derived or picked) and the source that says so.
type figureRow struct {
	Least, Most   float64
	Basis, Source string
}

// animalRow is the part of a fish's or a bird's row the registry reads:
// the binomial, which a fish's row does not give, and its figures.
type animalRow struct {
	Binomial string
	Figures  map[string]figureRow
}

// animalFile is a fish or bird book as the registry reads it.
type animalFile struct{ Species map[string]animalRow }

// pinnipedRow is the part of a pinniped's row the registry reads: where
// its figures came from and its length, which a walrus's row leaves to
// its outline.
type pinnipedRow struct {
	Kind, Status, By, Source string
	Length                   *float64
}

// pinnipedFile is the pinniped book as the registry reads it.
type pinnipedFile struct{ Profiles []pinnipedRow }

// animalBook is the constructor's own checked book of an animal family,
// read once when the registry is made and kept for New.
func animalBook(family string) func() (*manufacture.AnimalBook, error) {
	return sync.OnceValues(func() (*manufacture.AnimalBook, error) {
		file, raw, err := manufacture.EmbeddedAnimalBook(family)
		if err != nil {
			return nil, err
		}
		return manufacture.ReadAnimalBook(family, file, raw)
	})
}

// The books of the animals, each read when the registry is made.
var (
	fishBook     = animalBook(familyFish)
	birdBook     = animalBook(familyBird)
	pinnipedBook = animalBook(familyPinniped)
)

// animalMaker is the constructor of one animal of a family's book: the
// book's own New, told the options asked for. The book refuses an option
// its family does not take.
func animalMaker(book func() (*manufacture.AnimalBook, error),
	species string) Maker {
	return func(options Options) (manufacture.Kind, error) {
		checked, err := book()
		if err != nil {
			return manufacture.Kind{}, err
		}
		return checked.New(manufacture.AnimalOptions{Species: species,
			Pose: optionally(options.Pose), Count: optionally(options.Count),
			Representation: optionally(options.Representation),
			Study:          optionally(options.Study),
			Seconds:        optionally(options.Seconds),
			Phase:          optionally(options.Phase)})
	}
}

// animalRows reads an animal family's embedded book once and gives its
// species' rows by name. It reads figures and binomials; it builds
// nothing.
func animalRows(family string) func() (map[string]animalRow, error) {
	return sync.OnceValues(func() (map[string]animalRow, error) {
		file, raw, err := manufacture.EmbeddedAnimalBook(family)
		if err != nil {
			return nil, err
		}
		book, err := readBook[animalFile](file, raw)
		return book.Species, err
	})
}

// The rows of the fishes and the birds, each read when first asked.
var (
	fishRows = animalRows(familyFish)
	birdRows = animalRows(familyBird)
)

// lengthOf is an animal's size: the length its profile gives as a range,
// and where that came from. A row with no length says so.
func lengthOf(row animalRow) Answer[Size] {
	figure, found := row.Figures[lengthFigure]
	if !found {
		return UnknownAnswer[Size](reasonNoLength)
	}
	from := provenanceOf(figure.Basis, byAnimalBook, figure.Source)
	return KnownAnswer(Size{Dimension: lengthFigure, Least: figure.Least,
		Most: figure.Most}, from)
}

// animalEntry is the entry of one animal: its era present, its season
// unknown for want of a source, and what its family's profile says of its
// range and size.
func animalEntry(row nameRow, where Answer[Range], size Answer[Size],
	maker Maker) *Entry {
	return newEntry(row, Attributes{
		Range:  where,
		Era:    extant(byExtantAnimal),
		Size:   size,
		Season: SeasonUnsourced,
		Powers: NotApplicableAnswer[[]string](),
	}, maker)
}

// fishEntries are the entry makers of the fishes.
func fishEntries() (map[string]entryMaker, error) {
	if err := checkBook(familyFish, fishBook); err != nil {
		return nil, err
	}
	rows, err := fishRows()
	if err != nil {
		return nil, err
	}
	return makersOf(rows, func(row nameRow, fish animalRow) *Entry {
		return animalEntry(row, UnknownAnswer[Range](reasonNoAnimalRange),
			lengthOf(fish), animalMaker(fishBook, row.Short))
	}), nil
}

// birdEntries are the entry makers of the birds.
func birdEntries() (map[string]entryMaker, error) {
	if err := checkBook(familyBird, birdBook); err != nil {
		return nil, err
	}
	rows, err := birdRows()
	if err != nil {
		return nil, err
	}
	return makersOf(rows, func(row nameRow, bird animalRow) *Entry {
		return animalEntry(row, UnknownAnswer[Range](reasonBirdPlace),
			lengthOf(bird), animalMaker(birdBook, row.Short))
	}), nil
}

// pinnipedRows reads the pinniped book once, by kind.
var pinnipedRows = sync.OnceValues(func() (map[string]pinnipedRow, error) {
	file, raw, err := manufacture.EmbeddedAnimalBook(familyPinniped)
	if err != nil {
		return nil, err
	}
	book, err := readBook[pinnipedFile](file, raw)
	if err != nil {
		return nil, err
	}
	byKind := make(map[string]pinnipedRow, len(book.Profiles))
	for _, row := range book.Profiles {
		byKind[row.Kind] = row
	}
	return byKind, nil
})

// pinnipedEntries are the entry makers of the pinnipeds.
func pinnipedEntries() (map[string]entryMaker, error) {
	if err := checkBook(familyPinniped, pinnipedBook); err != nil {
		return nil, err
	}
	rows, err := pinnipedRows()
	if err != nil {
		return nil, err
	}
	return makersOf(rows, pinnipedEntry), nil
}

// pinnipedEntry is the entry of one pinniped: its length where its
// profile gives one (the lofted seals do; the walrus's outline stands
// in for it), as one figure picked by the profile's author.
func pinnipedEntry(row nameRow, profile pinnipedRow) *Entry {
	size := UnknownAnswer[Size](reasonNoLength)
	if profile.Length != nil {
		size = KnownAnswer(Size{Dimension: lengthFigure,
			Least: *profile.Length, Most: *profile.Length},
			provenanceOf(profile.Status, profile.By, profile.Source))
	}
	return animalEntry(row, UnknownAnswer[Range](reasonNoAnimalRange), size,
		animalMaker(pinnipedBook, row.Short))
}
