// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import (
	"slices"
	"testing"
)

// endSeeds is how many seeds the end-colour tests draw a terrace from.
const endSeeds = 30

// TestTheRunOfATerraceNamesTheColoursOfItsFirstAndLastBay
//
//	tests: TerraceRun, drawer.row
//	behaviour: a run's first and last colours are those of the plan's first and last bays
//	ft:id=manufacture.terrace_ends.the_run_of_a_terrace_names_the_colours_of_its_first_and_last_bay
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestTheRunOfATerraceNamesTheColoursOfItsFirstAndLastBay(t *testing.T) {
	for seed := range Seed(endSeeds) {
		run, err := TerraceRun("portofino", seed)
		if err != nil {
			t.Fatal(err)
		}
		plan := drawerOf(t, "portofino", seed).row()
		if run.First != plan.colours[0].Name {
			t.Errorf("seed %d: first bay %q, plan says %q", seed, run.First,
				plan.colours[0].Name)
		}
		if run.Last != plan.colours[len(plan.colours)-1].Name {
			t.Errorf("seed %d: last bay %q, plan says %q", seed, run.Last,
				plan.colours[len(plan.colours)-1].Name)
		}
	}
}

// TestTheEndColoursOfARunAreColoursOfTheCulturesPalette
//
//	tests: namesOf, drawer.options, TerraceRun
//	behaviour: both end colours of every portofino run are names in its palette
//	ft:id=manufacture.terrace_ends.the_end_colours_of_a_run_are_colours_of_the_cultures_palette
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestTheEndColoursOfARunAreColoursOfTheCulturesPalette(t *testing.T) {
	names := namesOf(drawerOf(t, "portofino", 1).options("palette"))
	for seed := range Seed(endSeeds) {
		run, err := TerraceRun("portofino", seed)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(names, run.First) ||
			!slices.Contains(names, run.Last) {
			t.Errorf("seed %d: ends %q and %q are not among %v", seed,
				run.First, run.Last, names)
		}
	}
}

// TestARunSaysWhetherItsCultureKeepsNeighboursApart
//
//	tests: TerraceRun
//	behaviour: portofino and groningen runs both say neighbouring bays differ in colour
//	ft:id=manufacture.terrace_ends.a_run_says_whether_its_culture_keeps_neighbours_apart
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestARunSaysWhetherItsCultureKeepsNeighboursApart(t *testing.T) {
	for _, culture := range []string{"portofino", "groningen"} {
		run, err := TerraceRun(culture, 3)
		if err != nil {
			t.Fatal(err)
		}
		if !run.Differ {
			t.Errorf("%s says no two neighbours share a colour, and its "+
				"run does not", culture)
		}
	}
}

// TestTheRoomOfARunIsTheSameWhateverItsEndColoursAreAskedFor
//
//	tests: TerraceRun, drawer.row
//	behaviour: a run is as long as its plan's bays times their pitch
//	ft:id=manufacture.terrace_ends.the_room_of_a_run_is_the_same_whatever_its_end_colours_are_asked_for
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestTheRoomOfARunIsTheSameWhateverItsEndColoursAreAskedFor(t *testing.T) {
	run, err := TerraceRun("portofino", 5)
	if err != nil {
		t.Fatal(err)
	}
	plan := drawerOf(t, "portofino", 5).row()
	if want := float64(plan.bays) * plan.pitch; run.Length != want {
		t.Errorf("a run is %g m long, its plan says %g", run.Length, want)
	}
}

// TestARunOfACultureThatIsNotKnownIsRefused
//
//	tests: TerraceRun
//	behaviour: a terrace run for atlantis is an error
//	ft:id=manufacture.terrace_ends.a_run_of_a_culture_that_is_not_known_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestARunOfACultureThatIsNotKnownIsRefused(t *testing.T) {
	if _, err := TerraceRun("atlantis", 1); err == nil {
		t.Error("a run of a culture with no file was drawn")
	}
}
