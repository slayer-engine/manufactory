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

func TestTheBooksAreWholeAgainAfterTheBrokenOnesAreGone(t *testing.T) {
	if _, err := Default(newPhenology(t)); err != nil {
		t.Fatalf("Default = %v", err)
	}
}
