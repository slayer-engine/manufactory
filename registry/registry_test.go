// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package registry

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/janearc/gophernology"
	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/registry/mocks"
	"go.uber.org/mock/gomock"
)

// tidalBasin is a place with a latitude, so gophernology will answer.
var tidalBasin = Place{Latitude: 38.88, Longitude: -77.04}

// aprilFirst is the date the mock phenology is asked about.
var aprilFirst = Date{Year: 2026, Month: time.April, Day: 1}

// newPhenology is a mock phenology with no expectations: any question
// put to it fails the test.
func newPhenology(t *testing.T) *mocks.MockPhenology {
	t.Helper()
	return mocks.NewMockPhenology(gomock.NewController(t))
}

// defaultRegistry is the registry of the real entries, with a mock
// phenology that expects to be asked nothing.
func defaultRegistry(t *testing.T) *Registry {
	t.Helper()
	found, err := Default(newPhenology(t))
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// timesFilterAsks is how often a filter asks the phenology of one
// entry: once.
const timesFilterAsks = 1

// seasonRegistry is the registry of the real entries, with a mock
// phenology that expects each conifer's science name, where it has one,
// timesFilterAsks times, at the tidal basin on April the first. It
// answers one in full leaf and in bloom, one dormant and past bloom, and
// no species for any other, as gophernology says of one it lacks.
func seasonRegistry(t *testing.T) *Registry {
	t.Helper()
	phenology := newPhenology(t)
	found, err := Default(phenology)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range Select(found.Under("plants/conifers")).Kept {
		species := entry.Names().Science
		if species == "" {
			continue
		}
		ask := phenology.EXPECT().State(species, tidalBasin, aprilFirst).
			Times(timesFilterAsks)
		switch species {
		case "Abies alba":
			ask.Return(gophernology.State{Species: species,
				Cites: []string{"test"}, Foliage: gophernology.Foliage{
					Stage: gophernology.FullLeaf},
				Flowering: gophernology.Flowering{
					Status: gophernology.InBloom}}, nil)
		case "Picea glauca":
			ask.Return(gophernology.State{Species: species,
				Foliage: gophernology.Foliage{
					Stage: gophernology.Dormant},
				Flowering: gophernology.Flowering{
					Status: gophernology.PostBloom}}, nil)
		default:
			ask.Return(gophernology.State{}, fmt.Errorf("%w: %q",
				gophernology.ErrUnknownSpecies, species))
		}
	}
	return found
}

// shortNames are the short names of entries, in order.
func shortNames(entries []*Entry) []string {
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Names().Short)
	}
	return names
}

// TestFixedWingAircraft
//
//	tests: registry
//	behaviour: fixed wing aircraft
//	ft:id=registry.registry.fixed_wing_aircraft
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestFixedWingAircraft(t *testing.T) {
	found := defaultRegistry(t)
	got := Select(found.Under("machines/aircraft/fixed-wing"))
	if want := []string{"a-12"}; !slices.Equal(shortNames(got.Kept), want) {
		t.Fatalf("fixed-wing aircraft = %v, want %v",
			shortNames(got.Kept), want)
	}
}

// TestPowerplantsOfFixedWingAircraft
//
//	tests: registry
//	behaviour: powerplants of fixed wing aircraft
//	ft:id=registry.registry.powerplants_of_fixed_wing_aircraft
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestPowerplantsOfFixedWingAircraft(t *testing.T) {
	found := defaultRegistry(t)
	got := Select(found.Under("machines/engines"),
		found.Powers("machines/aircraft/fixed-wing"))
	if want := []string{"j58"}; !slices.Equal(shortNames(got.Kept), want) {
		t.Fatalf("powerplants = %v, want %v", shortNames(got.Kept), want)
	}
	engines := Select(found.Under("machines/engines")).Kept
	if want := len(engines) - len(got.Kept); got.SetAside != want {
		t.Fatalf("set aside = %d, want the %d other engines, whose "+
			"relation is unknown", got.SetAside, want)
	}
}

// TestConifersFloweringAtAPlaceAndDate
//
//	tests: registry
//	behaviour: conifers flowering at a place and date
//	ft:id=registry.registry.conifers_flowering_at_a_place_and_date
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestConifersFloweringAtAPlaceAndDate(t *testing.T) {
	found := seasonRegistry(t)
	conifers := Select(found.Under("plants/conifers"))
	got := Select(found.Under("plants/conifers"),
		Flowering(tidalBasin, aprilFirst))
	if want := []string{"abies-alba"}; !slices.Equal(shortNames(got.Kept),
		want) {
		t.Fatalf("flowering = %v, want %v", shortNames(got.Kept), want)
	}
	if want := len(conifers.Kept) - 2; got.SetAside != want {
		t.Fatalf("set aside = %d, want %d: all but the one in bloom and "+
			"the one past it", got.SetAside, want)
	}
}

// TestConifersLeafingInAStageAtAPlaceAndDate
//
//	tests: registry
//	behaviour: conifers leafing in a stage at a place and date
//	ft:id=registry.registry.conifers_leafing_in_a_stage_at_a_place_and_date
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestConifersLeafingInAStageAtAPlaceAndDate(t *testing.T) {
	found := seasonRegistry(t)
	got := Select(found.Under("plants/conifers"),
		Leafing(tidalBasin, aprilFirst, gophernology.Dormant))
	if want := []string{"picea-glauca"}; !slices.Equal(shortNames(got.Kept),
		want) {
		t.Fatalf("dormant = %v, want %v", shortNames(got.Kept), want)
	}
	conifers := Select(found.Under("plants/conifers"))
	if want := len(conifers.Kept) - 2; got.SetAside != want {
		t.Fatalf("set aside = %d, want %d: all but the two that said",
			got.SetAside, want)
	}
}

// TestNamedByShortAndScienceName
//
//	tests: registry
//	behaviour: named by short and science name
//	ft:id=registry.registry.named_by_short_and_science_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestNamedByShortAndScienceName(t *testing.T) {
	found := defaultRegistry(t)
	short, shortFound := found.Named("abies-alba")
	science, scienceFound := found.Named("Abies alba")
	if !shortFound || !scienceFound || short != science {
		t.Fatalf("short and science name find %v %v and %v %v", short,
			shortFound, science, scienceFound)
	}
	if built, _ := found.Named("j58"); built == nil ||
		built.Kind() != "machines/engines/gas-turbine/turbojet/j58" {
		t.Fatalf("j58 is %v", built)
	}
}

// TestBuiltThingsHaveNoSeason
//
//	tests: registry
//	behaviour: built things have no season
//	ft:id=registry.registry.built_things_have_no_season
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestBuiltThingsHaveNoSeason(t *testing.T) {
	found := defaultRegistry(t)
	engine, _ := found.Named("j58")
	if state := engine.Season(tidalBasin, aprilFirst).State; state !=
		NotApplicable {
		t.Fatalf("a J58's season is %v, want not applicable", state)
	}
	for _, filter := range []Filter{Flowering(tidalBasin, aprilFirst),
		Leafing(tidalBasin, aprilFirst, gophernology.FullLeaf)} {
		got := Select(found.Under("machines"), filter)
		if len(got.Kept) != 0 || got.SetAside != 0 {
			t.Fatalf("machines: kept %d, set aside %d; a machine has no "+
				"season to be unsure of", len(got.Kept), got.SetAside)
		}
	}
	if got := engine.Estimate(tidalBasin, aprilFirst.Year,
		gophernology.EventPeakBloom); got.State != NotApplicable {
		t.Fatalf("a J58's peak bloom = %+v, want not applicable", got)
	}
}

// TestUnknownIsCountedAndReported
//
//	tests: registry
//	behaviour: unknown is counted and reported
//	ft:id=registry.registry.unknown_is_counted_and_reported
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestUnknownIsCountedAndReported(t *testing.T) {
	found := defaultRegistry(t)
	living := len(Select(found.Under("plants")).Kept) +
		len(Select(found.Under("animals")).Kept) +
		len(Select(found.Under("algae")).Kept)
	got := Select(found.Under(""), LivesAt(tidalBasin, Present))
	if len(got.Kept) != 0 || got.SetAside != living {
		t.Fatalf("lives at: kept %d, set aside %d, want 0 and %d: the "+
			"plants', animals' and algae's ranges are unknown and the "+
			"machines have none", len(got.Kept), got.SetAside, living)
	}
	spruce, _ := found.Named("spruce")
	if reason := spruce.Range().Reason; reason == "" {
		t.Fatal("an unknown range gave no reason")
	}
}

// TestSeasonIsUnknownWhereGophernologyHasNoSpecies
//
//	tests: registry
//	behaviour: season is unknown where gophernology has no species
//	ft:id=registry.registry.season_is_unknown_where_gophernology_has_no_species
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestSeasonIsUnknownWhereGophernologyHasNoSpecies(t *testing.T) {
	found, err := Default(GophernologyPhenology())
	if err != nil {
		t.Fatal(err)
	}
	tree, _ := found.Named("Abies alba")
	answer := tree.Season(tidalBasin, aprilFirst)
	if answer.State != Unknown || !strings.Contains(answer.Reason,
		"no species") {
		t.Fatalf("season = %+v, want unknown for want of a species", answer)
	}
}

// TestSeasonIsUnknownForAKnownSpeciesWithoutAClimate
//
//	tests: registry
//	behaviour: season is unknown for a known species without a climate
//	ft:id=registry.registry.season_is_unknown_for_a_known_species_without_a_climate
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestSeasonIsUnknownForAKnownSpeciesWithoutAClimate(t *testing.T) {
	row := nameRow{ID: "Cherry", Short: "yoshino", Kind: "plants/cherry"}
	row.Science = "Prunus × yedoensis"
	cherry := newEntry(row, Attributes{Season: SeasonFromPlants}, nil)
	index := assemble(GophernologyPhenology(), []*Entry{cherry})
	answer := cherry.Season(tidalBasin, aprilFirst)
	if answer.State != Unknown || strings.Contains(answer.Reason,
		"no species") {
		t.Fatalf("season = %+v, want unknown for want of a climate", answer)
	}
	if _, named := index.Named("Prunus × yedoensis"); !named {
		t.Fatal("the cherry is not named")
	}
}

// TestSeasonOfAnimalsIsUnknownForWantOfASource
//
//	tests: registry
//	behaviour: season of animals is unknown for want of a source
//	ft:id=registry.registry.season_of_animals_is_unknown_for_want_of_a_source
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestSeasonOfAnimalsIsUnknownForWantOfASource(t *testing.T) {
	row := nameRow{ID: "Orca", Short: "orca", Kind: "animals/orca"}
	orca := newEntry(row, Attributes{Season: SeasonUnsourced}, nil)
	answer := orca.Season(tidalBasin, aprilFirst)
	if answer.State != Unknown || answer.Reason != reasonNoAnimals {
		t.Fatalf("an orca's season = %+v", answer)
	}
}

// TestLivesAtKeepsTheKnownMatchesAndDropsTheRest
//
//	tests: registry
//	behaviour: lives at keeps the known matches and drops the rest
//	ft:id=registry.registry.lives_at_keeps_the_known_matches_and_drops_the_rest
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestLivesAtKeepsTheKnownMatchesAndDropsTheRest(t *testing.T) {
	maastrichtian := Era{Name: "Maastrichtian", Start: 72.1e6, End: 66e6}
	where := Range{South: 45, North: 46, West: 22, East: 23}
	from := Provenance{Basis: Authored, By: "test"}
	row := nameRow{ID: "Pterosaur", Short: "hateg", Kind: "animals/hateg"}
	hateg := newEntry(row, Attributes{Range: KnownAnswer(where, from),
		Era: KnownAnswer(maastrichtian, from)}, nil)
	island := Place{Latitude: 45.5, Longitude: 22.5}
	cases := []struct {
		place Place
		era   Era
		want  Verdict
	}{
		{island, maastrichtian, Keep},
		{island, Present, Drop},
		{tidalBasin, maastrichtian, Drop},
	}
	for _, each := range cases {
		if got := LivesAt(each.place, each.era)(hateg); got != each.want {
			t.Errorf("LivesAt(%v, %s) = %v, want %v", each.place,
				each.era.Name, got, each.want)
		}
	}
}

// TestNothingIsBuiltUntilTheConstructorIsCalled
//
//	tests: registry
//	behaviour: nothing is built until the constructor is called
//	ft:id=registry.registry.nothing_is_built_until_the_constructor_is_called
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestNothingIsBuiltUntilTheConstructorIsCalled(t *testing.T) {
	made := 0
	row := nameRow{ID: "Thing", Short: "thing", Kind: "machines/thing"}
	maker := func(Options) (manufacture.Kind, error) {
		made++
		return manufacture.Kind{}, nil
	}
	found := assemble(newPhenology(t), []*Entry{newEntry(row, Attributes{},
		maker)})
	entry, _ := found.Named("thing")
	Select(found.Under(""), LivesAt(tidalBasin, Present),
		Flowering(tidalBasin, aprilFirst), found.Powers("machines"))
	if made != 0 {
		t.Fatalf("asking built %d things", made)
	}
	if _, err := entry.New(Options{}); err != nil || made != 1 {
		t.Fatalf("New made %d, error %v", made, err)
	}
}

// TestEveryEntryBuildsWhatItWraps
//
//	tests: registry
//	behaviour: every entry builds what it wraps
//	ft:id=registry.registry.every_entry_builds_what_it_wraps
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestEveryEntryBuildsWhatItWraps(t *testing.T) {
	found := defaultRegistry(t)
	for _, name := range []string{"j58", "a-12", "v12", "turbine-exhibit",
		"spruce", "norway", "abies-alba", "Tsuga heterophylla"} {
		entry, known := found.Named(name)
		if !known {
			t.Fatalf("%s is not named", name)
		}
		if _, err := entry.New(Options{}); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// TestConiferSizeSaysWhereItCameFrom
//
//	tests: registry
//	behaviour: conifer size says where it came from
//	ft:id=registry.registry.conifer_size_says_where_it_came_from
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestConiferSizeSaysWhereItCameFrom(t *testing.T) {
	found := defaultRegistry(t)
	spruce, _ := found.Named("spruce")
	size, known := spruce.Size().Get()
	if !known || size.Least != 4 || size.Most != 11 ||
		spruce.Size().From.Basis != Authored {
		t.Fatalf("spruce size = %+v, want 4 to 11 authored", spruce.Size())
	}
	fir, _ := found.Named("abies-alba")
	if from := fir.Size().From; from.Basis != Measured ||
		len(from.Cites) != 1 {
		t.Fatalf("abies-alba size provenance = %+v, want measured", from)
	}
}

// TestPowersIsNotApplicableToThingsThatPowerNothing
//
//	tests: registry
//	behaviour: powers is not applicable to things that power nothing
//	ft:id=registry.registry.powers_is_not_applicable_to_things_that_power_nothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestPowersIsNotApplicableToThingsThatPowerNothing(t *testing.T) {
	found := defaultRegistry(t)
	got := Select(found.Under("machines"),
		found.Powers("machines/aircraft"))
	if want := []string{"j58"}; !slices.Equal(shortNames(got.Kept), want) {
		t.Fatalf("powers an aircraft = %v, want %v", shortNames(got.Kept),
			want)
	}
	tree, _ := found.Named("spruce")
	if tree.Powers().State != NotApplicable {
		t.Fatal("a spruce powers something")
	}
}

// TestEveryRowOfTheTableIsAnEntryAndOnlyOnce
//
//	tests: registry
//	behaviour: every row of the table is an entry and only once
//	ft:id=registry.registry.every_row_of_the_table_is_an_entry_and_only_once
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestEveryRowOfTheTableIsAnEntryAndOnlyOnce(t *testing.T) {
	found := defaultRegistry(t)
	kinds := map[string]bool{}
	for _, row := range nameRows {
		entry, known := found.Named(row.Short)
		if !known || entry.Kind() != row.Kind {
			t.Fatalf("row %s is not an entry at %s", row.ID, row.Kind)
		}
		if kinds[row.Kind] {
			t.Fatalf("kind %s is given to two things", row.Kind)
		}
		kinds[row.Kind] = true
	}
	for name, id := range nameTable {
		if entry, known := found.Named(name); !known || entry == nil {
			t.Fatalf("name %q (%s) finds nothing", name, id)
		}
	}
}
