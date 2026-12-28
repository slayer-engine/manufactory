package registry

import (
	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/manufacture/plants/citrus"
)

// citrusEntries are the entry makers of the citrus trees, from the book as
// their own package reads and checks it.
func citrusEntries() (map[string]entryMaker, error) {
	book, err := citrus.Read(citrus.BookName, citrus.Embedded())
	if err != nil {
		return nil, err
	}
	rows := map[string]citrus.Profile{}
	for _, kind := range book.Kinds() {
		rows[kind], _ = book.Get(kind)
	}
	return makersOf(rows, citrusEntry), nil
}

// citrusEntry is the entry of one citrus: its height in its tub from its
// profile, its era present, its range unknown, and its season asked of
// gophernology. It keeps its leaves, and flowers and fruits together.
func citrusEntry(row nameRow, profile citrus.Profile) *Entry {
	size := Size{Dimension: "height", Least: profile.Trunk.Clear,
		Most: profile.Height()}
	return newEntry(row, Attributes{
		Range:  UnknownAnswer[Range](reasonNoPlantRange),
		Era:    extant(byExtantPlant),
		Size:   KnownAnswer(size, provenanceOf(profile.Status, profile.By, "")),
		Season: SeasonFromPlants,
		Powers: NotApplicableAnswer[[]string](),
	}, func(Options) (manufacture.Kind, error) {
		return manufacture.KindNamed(profile.Kind)
	})
}
