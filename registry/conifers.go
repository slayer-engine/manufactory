package registry

import (
	"sync"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/manufacture/plants/conifers"
	"github.com/slayer-engine/manufactory/manufacture/profilecheck"
)

// coniferFile is the name the embedded profile book is read under.
const coniferFile = "conifer-profiles.yaml"

// derivedStatus is the status a profile says of itself when its numbers
// are derived from a study of measurements and not chosen.
const derivedStatus = "derived"

// coniferRow is one conifer's profile as the registry reads it.
type coniferRow = conifers.Profile

// coniferProfiles reads the embedded profile book's rows by species. It
// reads numbers; it builds no tree.
func coniferProfiles() (map[string]coniferRow, error) {
	rows, err := profilecheck.PlantRows[conifers.Profile](coniferFile,
		conifers.Embedded(), nil)
	if err != nil {
		return nil, err
	}
	byKind := make(map[string]coniferRow, len(rows))
	for _, row := range rows {
		byKind[row.Kind] = row
	}
	return byKind, nil
}

// coniferEntries are the entry makers of the conifers.
func coniferEntries() (map[string]entryMaker, error) {
	if err := checkBook("conifer", coniferBook); err != nil {
		return nil, err
	}
	profiles, err := coniferProfiles()
	if err != nil {
		return nil, err
	}
	return makersOf(profiles, coniferEntry), nil
}

// coniferBook is the constructor's own checked profile book, read once
// when the registry is made and kept for New.
var coniferBook = sync.OnceValues(func() (*manufacture.ConiferProfiles,
	error) {
	return manufacture.ReadConiferProfiles(coniferFile, conifers.Embedded())
})

// coniferEntry is the entry of one conifer: its size from its profile,
// its era present, its range unknown (the profile carries none), its
// season asked of gophernology, and the profile book's own constructor.
func coniferEntry(row nameRow, profile coniferRow) *Entry {
	size := Size{Dimension: "height", Least: profile.Height[0],
		Most: profile.Height[1]}
	return newEntry(row, Attributes{
		Range: UnknownAnswer[Range]("the profile book gives no range"),
		Era: KnownAnswer(Present, Provenance{Basis: Authored,
			By: "registry: every conifer in the book is extant"}),
		Size:   KnownAnswer(size, profileProvenance(profile)),
		Season: SeasonFromPlants,
		Powers: NotApplicableAnswer[[]string](),
	}, func(Options) (manufacture.Kind, error) {
		book, err := coniferBook()
		if err != nil {
			return manufacture.Kind{}, err
		}
		return book.NewConifer(profile.Kind)
	})
}

// profileProvenance is where a profile's numbers came from, as it says:
// a derived profile is measured, cited by its source; any other is a
// modelling choice, by whom it says.
func profileProvenance(profile coniferRow) Provenance {
	if profile.Status == derivedStatus {
		return Provenance{Basis: Measured, Cites: []string{profile.Source},
			By: profile.By}
	}
	return Provenance{Basis: Authored, By: profile.By}
}
