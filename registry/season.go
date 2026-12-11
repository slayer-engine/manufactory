package registry

import (
	"context"
	"errors"
	"fmt"

	"github.com/janearc/gophernology"
)

// Phenology answers what a plant's foliage is doing on a date at a
// place, and when its events fall in a year. gophernology is the one
// that does, through GophernologyPhenology; a test gives the mock in
// registry/mocks.
type Phenology interface {
	// State is the foliage of one species on a date at a place.
	// It names gophernology's types, not the registry's aliases of
	// them, so the mock need not import the registry.
	State(species string, place gophernology.Place,
		date gophernology.Date) (gophernology.State, error)
	// Season is every event gophernology has a date for, for one
	// species at a place in a season year.
	Season(species string, place gophernology.Place,
		year int) (gophernology.Season, error)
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

// Season asks gophernology for a whole season, with the options the
// answer holds.
func (answer gophernologyAnswer) Season(species string, place Place,
	year int) (gophernology.Season, error) {
	return gophernology.SeasonOf(context.Background(), species, place, year,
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
	reasonNoEvent    = "gophernology gives no %v for %q in %d"
	reasonEventWhy   = "gophernology gives no %v for %q in %d: %v"
)

// Season is what the thing is doing on a date at a place: for a plant,
// gophernology's state, with its leaf stage, flowering and sureness. A
// built thing has no season; an animal's is unknown for want of a
// source, and so is a plant gophernology does not know.
func (entry *Entry) Season(place Place, date Date) Answer[Foliage] {
	species, why := entry.askable()
	if why != nil {
		return refused[Foliage](why)
	}
	state, err := entry.phenology.State(species, place, date)
	if err != nil {
		return failed[Foliage](species, err)
	}
	return KnownAnswer(state, Provenance{Basis: Measured, Cites: state.Cites})
}

// Estimate is when an event falls in a season year at a place, with its
// early and late bounds: peak bloom of the cherries, say. gophernology
// may have no date for an event, and then the answer is unknown with the
// reason it gives. A built thing has no event; an animal's is unknown.
func (entry *Entry) Estimate(place Place, year int,
	event Event) Answer[Estimate] {
	species, why := entry.askable()
	if why != nil {
		return refused[Estimate](why)
	}
	found, err := entry.phenology.Season(species, place, year)
	if err != nil {
		return failed[Estimate](species, err)
	}
	if estimate, dated := found.Events[event]; dated {
		return KnownAnswer(estimate, Provenance{Basis: Measured,
			Cites: found.Cites})
	}
	if cause, given := found.Unknown[event]; given {
		return UnknownAnswer[Estimate](fmt.Sprintf(reasonEventWhy, event,
			species, year, cause))
	}
	return UnknownAnswer[Estimate](fmt.Sprintf(reasonNoEvent, event, species,
		year))
}

// refusal is why the phenology cannot be asked of an entry: the question
// means nothing for it, or it has no way to answer and says why.
type refusal struct {
	inapplicable bool
	reason       string
}

// refused is the answer of an entry the phenology cannot be asked of.
func refused[Value any](why *refusal) Answer[Value] {
	if why.inapplicable {
		return NotApplicableAnswer[Value]()
	}
	return UnknownAnswer[Value](why.reason)
}

// failed is the unknown answer of a phenology that could not say: a
// species gophernology lacks, or any other refusal.
func failed[Value any](species string, err error) Answer[Value] {
	if errors.Is(err, gophernology.ErrUnknownSpecies) {
		return UnknownAnswer[Value](fmt.Sprintf(reasonNoSpecies, species))
	}
	return UnknownAnswer[Value](fmt.Sprintf(reasonUnanswered, species, err))
}

// bloomingIn reads whether a plant is in bloom from a season already
// asked for, so a caller that needs the season too asks the phenology
// once. Before first bloom and after end bloom it is not; a status
// gophernology cannot say is unknown.
func bloomingIn(season Answer[Foliage]) (blooming, known bool) {
	state, ok := season.Get()
	if !ok {
		return false, false
	}
	switch state.Flowering.Status {
	case gophernology.InBloom:
		return true, true
	case gophernology.PreBloom, gophernology.PostBloom:
		return false, true
	default:
		return false, false
	}
}

// leafingIn reads whether a plant is in a leaf stage from a season
// already asked for. A stage gophernology cannot say is unknown.
func leafingIn(season Answer[Foliage], stage LeafStage) (leafing,
	known bool) {
	state, ok := season.Get()
	if !ok || state.Foliage.Stage == gophernology.LeafStageUnknown {
		return false, false
	}
	return state.Foliage.Stage == stage, true
}

// Flowering says whether the plant is in bloom on a date at a place, and
// whether that is known. It is gophernology's bloom status: in bloom
// from first bloom to end bloom.
func (entry *Entry) Flowering(place Place, date Date) (blooming,
	known bool) {
	return bloomingIn(entry.Season(place, date))
}

// Leafing says whether the plant is in the leaf stage given on a date at
// a place, and whether that is known.
func (entry *Entry) Leafing(place Place, date Date,
	stage LeafStage) (leafing, known bool) {
	return leafingIn(entry.Season(place, date), stage)
}

// askable gives the species to ask the phenology for, or the refusal of
// an entry it cannot be asked of.
func (entry *Entry) askable() (string, *refusal) {
	switch entry.attributes.Season {
	case SeasonFromPlants:
	case SeasonUnsourced:
		return "", &refusal{reason: reasonNoAnimals}
	default:
		return "", &refusal{inapplicable: true}
	}
	switch {
	case entry.phenology == nil:
		return "", &refusal{reason: reasonNoSource}
	case entry.names.Science == "":
		return "", &refusal{reason: reasonNoScience}
	}
	return entry.names.Science, nil
}
