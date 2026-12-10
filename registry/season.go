package registry

import (
	"context"
	"errors"
	"fmt"

	"github.com/janearc/gophernology"
)

// Phenology answers what a plant's foliage is doing on a date at a
// place. gophernology is the one that does, through
// GophernologyPhenology; a test gives the mock in registry/mocks.
type Phenology interface {
	// State is the foliage of one species on a date at a place.
	// It names gophernology's types, not the registry's aliases of
	// them, so the mock need not import the registry.
	State(species string, place gophernology.Place,
		date gophernology.Date) (gophernology.State, error)
}

//go:generate sh mocks/generate.sh

// gophernologyAnswer is the Phenology that asks gophernology.
type gophernologyAnswer struct {
	options []gophernology.Option
}

// State asks gophernology, with the options the answer holds.
func (answer gophernologyAnswer) State(species string, place Place,
	date Date) (gophernology.State, error) {
	return gophernology.What(context.Background(), species, place, date,
		answer.options...)
}

// GophernologyPhenology asks gophernology, with the options it is
// given (a climate, species of its own). The answer's weather comes
// from the climate in the options, so one without a climate is unknown
// for every species gophernology does know.
func GophernologyPhenology(options ...gophernology.Option) Phenology {
	return gophernologyAnswer{options: options}
}

// Reasons an entry cannot say its season.
const (
	reasonNoSource   = "no phenology source was given to the registry"
	reasonNoScience  = "the thing has no science name to ask gophernology by"
	reasonNoAnimals  = "no source of animals' seasons yet"
	reasonNoSpecies  = "gophernology has no species %q"
	reasonUnanswered = "gophernology cannot say for %q: %v"
)

// Season is what the thing is doing on a date at a place: for a plant,
// gophernology's state, with its leaf stage, flowering and sureness. A
// built thing has no season; an animal's is unknown for want of a
// source, and so is a plant gophernology does not know.
func (entry *Entry) Season(place Place, date Date) Answer[Foliage] {
	switch entry.attributes.Season {
	case SeasonFromPlants:
		return entry.plantSeason(place, date)
	case SeasonUnsourced:
		return UnknownAnswer[Foliage](reasonNoAnimals)
	default:
		return NotApplicableAnswer[Foliage]()
	}
}

// plantSeason asks the phenology for the entry's science name.
func (entry *Entry) plantSeason(place Place, date Date) Answer[Foliage] {
	species := entry.names.Science
	switch {
	case entry.phenology == nil:
		return UnknownAnswer[Foliage](reasonNoSource)
	case species == "":
		return UnknownAnswer[Foliage](reasonNoScience)
	}
	state, err := entry.phenology.State(species, place, date)
	if errors.Is(err, gophernology.ErrUnknownSpecies) {
		return UnknownAnswer[Foliage](fmt.Sprintf(reasonNoSpecies, species))
	}
	if err != nil {
		return UnknownAnswer[Foliage](fmt.Sprintf(reasonUnanswered, species,
			err))
	}
	return KnownAnswer(state, Provenance{Basis: Measured, Cites: state.Cites})
}

// InSeason says whether the plant is in its growing season on a date at
// a place, and whether that is known. It is in season in any leaf stage
// but dormant. Authored: gophernology gives stages, not a season, so
// this is the plainest reading of them. A stage it cannot say is unknown.
func (entry *Entry) InSeason(place Place, date Date) (inSeason, known bool) {
	return seasonal(entry.Season(place, date))
}

// seasonal reads in-season from a season already asked for, so a caller
// that needs the season too asks the phenology once.
func seasonal(season Answer[Foliage]) (inSeason, known bool) {
	state, ok := season.Get()
	if !ok {
		return false, false
	}
	switch state.Foliage.Stage {
	case gophernology.LeafStageUnknown:
		return false, false
	case gophernology.Dormant:
		return false, true
	default:
		return true, true
	}
}
