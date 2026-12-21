// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package registry

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/janearc/gophernology"
	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/registry/mocks"
)

// brokenBook is bytes no book reader accepts: yaml that never closes.
var brokenBook = []byte("profiles: [unclosed")

// peakBloomDay is the day the mock phenology gives for peak bloom.
var peakBloomDay = Date{Year: 2026, Month: time.March, Day: 30}

// valleyOak is the species the tests ask the mock about, by binomial.
const valleyOak = "Quercus lobata"

// oakAndPhenology is the valley oak of a registry made with a mock
// phenology that expects nothing until a test says what.
func oakAndPhenology(t *testing.T) (*Entry, *mocks.MockPhenology) {
	t.Helper()
	phenology := newPhenology(t)
	found, err := Default(phenology)
	if err != nil {
		t.Fatal(err)
	}
	oak, _ := found.Named("valley-oak")
	return oak, phenology
}

// TestAnEventEstimateIsKnownWithItsCitations
//
//	tests: gophernology_terms
//	behaviour: an event estimate is known with its citations
//	ft:id=registry.gophernology_terms.an_event_estimate_is_known_with_its_citations
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestAnEventEstimateIsKnownWithItsCitations(t *testing.T) {
	oak, phenology := oakAndPhenology(t)
	phenology.EXPECT().Season(valleyOak, tidalBasin, aprilFirst.Year).
		Times(timesFilterAsks).Return(gophernology.Season{
		Events: map[gophernology.Event]gophernology.Estimate{
			gophernology.EventPeakBloom: {Day: peakBloomDay}},
		Cites: []string{"test"}}, nil)
	got := oak.Estimate(tidalBasin, aprilFirst.Year,
		gophernology.EventPeakBloom)
	estimate, known := got.Get()
	if !known || estimate.Day != peakBloomDay || got.From.Basis != Measured ||
		len(got.From.Cites) != 1 {
		t.Fatalf("peak bloom = %+v", got)
	}
}

// TestAnEventWithNoDateIsUnknownAndSaysWhy
//
//	tests: gophernology_terms
//	behaviour: an event with no date is unknown and says why
//	ft:id=registry.gophernology_terms.an_event_with_no_date_is_unknown_and_says_why
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestAnEventWithNoDateIsUnknownAndSaysWhy(t *testing.T) {
	oak, phenology := oakAndPhenology(t)
	reasons := map[gophernology.Event]gophernology.Reason{
		gophernology.EventPeakBloom: gophernology.ThresholdNotMet}
	phenology.EXPECT().Season(valleyOak, tidalBasin, aprilFirst.Year).
		Return(gophernology.Season{Unknown: reasons}, nil)
	phenology.EXPECT().Season(valleyOak, tidalBasin, aprilFirst.Year+1).
		Return(gophernology.Season{}, nil)
	given := oak.Estimate(tidalBasin, aprilFirst.Year,
		gophernology.EventPeakBloom)
	if given.State != Unknown || !strings.Contains(given.Reason,
		string(gophernology.ThresholdNotMet)) {
		t.Fatalf("an event with a reason = %+v", given)
	}
	silent := oak.Estimate(tidalBasin, aprilFirst.Year+1,
		gophernology.EventPeakBloom)
	if silent.State != Unknown || silent.Reason == "" {
		t.Fatalf("an event with no word = %+v", silent)
	}
}

// TestAnEstimateIsUnknownWithoutASpeciesOrAScienceName
//
//	tests: gophernology_terms
//	behaviour: an estimate is unknown without a species or a science name
//	ft:id=registry.gophernology_terms.an_estimate_is_unknown_without_a_species_or_a_science_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestAnEstimateIsUnknownWithoutASpeciesOrAScienceName(t *testing.T) {
	oak, phenology := oakAndPhenology(t)
	phenology.EXPECT().Season(valleyOak, tidalBasin, aprilFirst.Year).
		Return(gophernology.Season{}, fmt.Errorf("%w: %q",
			gophernology.ErrUnknownSpecies, valleyOak))
	if got := oak.Estimate(tidalBasin, aprilFirst.Year,
		gophernology.EventPeakBloom); got.State != Unknown ||
		!strings.Contains(got.Reason, "no species") {
		t.Fatalf("a species gophernology lacks = %+v", got)
	}
	found, _ := Default(newPhenology(t))
	for _, name := range []string{"saguaro", "walrus"} {
		entry, _ := found.Named(name)
		if got := entry.Estimate(tidalBasin, aprilFirst.Year,
			gophernology.EventPeakBloom); got.State != Unknown {
			t.Errorf("%s peak bloom = %+v, want unknown", name, got)
		}
	}
}

// TestABloomStatusItCannotSayIsUnknownNotKept
//
//	tests: gophernology_terms
//	behaviour: a bloom status it cannot say is unknown not kept
//	ft:id=registry.gophernology_terms.a_bloom_status_it_cannot_say_is_unknown_not_kept
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestABloomStatusItCannotSayIsUnknownNotKept(t *testing.T) {
	oak, phenology := oakAndPhenology(t)
	phenology.EXPECT().State(valleyOak, tidalBasin, aprilFirst).
		Return(gophernology.State{Flowering: gophernology.Flowering{
			Status: gophernology.BloomUnknown}}, nil)
	if blooming, known := oak.Flowering(tidalBasin, aprilFirst); blooming ||
		known {
		t.Fatalf("flowering = %v, known %v, want neither", blooming, known)
	}
}

// TestALeafStageItCannotSayIsUnknownNotKept
//
//	tests: gophernology_terms
//	behaviour: a leaf stage it cannot say is unknown not kept
//	ft:id=registry.gophernology_terms.a_leaf_stage_it_cannot_say_is_unknown_not_kept
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestALeafStageItCannotSayIsUnknownNotKept(t *testing.T) {
	oak, phenology := oakAndPhenology(t)
	phenology.EXPECT().State(valleyOak, tidalBasin, aprilFirst).
		Return(gophernology.State{Foliage: gophernology.Foliage{
			Stage: gophernology.LeafStageUnknown}}, nil)
	if leafing, known := oak.Leafing(tidalBasin, aprilFirst,
		gophernology.FullLeaf); leafing || known {
		t.Fatalf("leafing = %v, known %v, want neither", leafing, known)
	}
}

// corruptions break one family's book, each putting it back when its
// test is done. The key is the name the refusal must give.
var corruptions = map[string]func(t *testing.T){
	familySeasonal: func(t *testing.T) {
		was := seasonalBook
		t.Cleanup(func() { seasonalBook = was })
		seasonalBook = func() (*manufacture.PlantBook, error) {
			return manufacture.ReadPlantBook(familySeasonal,
				"seasonal-profiles.yaml", brokenBook)
		}
	},
	"conifer": func(t *testing.T) {
		was := coniferBook
		t.Cleanup(func() { coniferBook = was })
		coniferBook = func() (*manufacture.ConiferProfiles, error) {
			return manufacture.ReadConiferProfiles(coniferFile, brokenBook)
		}
	},
	familyFish: func(t *testing.T) {
		was := fishBook
		t.Cleanup(func() { fishBook = was })
		fishBook = func() (*manufacture.AnimalBook, error) {
			return manufacture.ReadAnimalBook(familyFish,
				"fish-profiles.yaml", brokenBook)
		}
	},
}

// TestABrokenBookIsRefusedWhenTheRegistryIsMade
//
//	tests: gophernology_terms
//	behaviour: a broken book is refused when the registry is made
//	ft:id=registry.gophernology_terms.a_broken_book_is_refused_when_the_registry_is_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestABrokenBookIsRefusedWhenTheRegistryIsMade(t *testing.T) {
	for name, corrupt := range corruptions {
		t.Run(name, func(t *testing.T) {
			corrupt(t)
			_, err := Default(newPhenology(t))
			if err == nil || !strings.Contains(err.Error(), name+" book") {
				t.Fatalf("Default with a broken %s book = %v, want it "+
					"refused by name", name, err)
			}
		})
	}
}

// TestTheBooksAreWholeAgainAfterTheBrokenOnesAreGone
//
//	tests: gophernology_terms
//	behaviour: the books are whole again after the broken ones are gone
//	ft:id=registry.gophernology_terms.the_books_are_whole_again_after_the_broken_ones_are_gone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestTheBooksAreWholeAgainAfterTheBrokenOnesAreGone(t *testing.T) {
	if _, err := Default(newPhenology(t)); err != nil {
		t.Fatalf("Default = %v", err)
	}
}
