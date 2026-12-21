// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import (
	"math"
	"slices"
	"strings"
	"testing"
)

// halfGrown is the accretion of a planned block partly overgrown.
const halfGrown = 0.5

// planSeeds is how many seeds the plan's tests grow.
const planSeeds = 4

// rising are numbers of people, each more than the last, up to the
// picture's.
var rising = []int{1000, 3000, 6000, parcelPeople}

// doubled is twice the crowding the tests plan for.
const doubled = 2

// The kinds of fixture only the accretion hangs, which a planned block has
// none of.
var accretedKinds = []string{"bridge", "jetty", "cage", "box", "sign",
	"cable", "pipe", "rail", "line"}

// TestAPlannedBlockIsSlabsAndCoresOnAPodiumRoundACourt
//
//	tests: superblock_plan
//	behaviour: a planned block is slabs and cores on a podium round a court
//	ft:id=manufacture.superblock_plan.a_planned_block_is_slabs_and_cores_on_a_podium_round_a_court
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestAPlannedBlockIsSlabsAndCoresOnAPodiumRoundACourt(t *testing.T) {
	for seed := range Seed(planSeeds) {
		block := growSuperblock(t, kowloon().at(0), seed)
		if got := len(usedAs(block, useInfill)) +
			len(usedAs(block, useTopping)); got != 0 {
			t.Errorf("seed %d: a planned block with %d grown plots", seed,
				got)
		}
		if len(usedAs(block, useFlats)) < sidesAround ||
			len(usedAs(block, useCore)) < sidesAround {
			flats := len(usedAs(block, useFlats))
			cores := len(usedAs(block, useCore))
			t.Errorf("seed %d: %d runs of flats and %d cores", seed,
				flats, cores)
		}
		kinds := kindsOf(block.Fixtures)
		for _, kind := range accretedKinds {
			if kinds[kind] != 0 {
				t.Errorf("seed %d: %d of %s on a planned block", seed,
					kinds[kind], kind)
			}
		}
		for _, kind := range []string{"deck", "canopy", "ramp"} {
			if kinds[kind] == 0 {
				t.Errorf("seed %d: no %s on a planned block", seed, kind)
			}
		}
		if len(block.Yards) == 0 || block.Court.area() <= 0 {
			t.Errorf("seed %d: a planned court of no open ground", seed)
		}
	}
}

// TestTheSlabsRiseToTheStoreysTheirPeopleNeed
//
//	tests: superblock_plan
//	behaviour: the slabs rise to the storeys their people need
//	ft:id=manufacture.superblock_plan.the_slabs_rise_to_the_storeys_their_people_need
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestTheSlabsRiseToTheStoreysTheirPeopleNeed(t *testing.T) {
	block := growSuperblock(t, kowloon().at(0), 1)
	var footprint float64
	for _, plot := range usedAs(block, useFlats) {
		footprint += plot.Lot.area()
	}
	want := int(math.Ceil(parcelPeople * block.PerPerson / footprint))
	if block.Storeys != want {
		t.Errorf("slabs of %d storeys for %d people on %v square metres, "+
			"want %d", block.Storeys, parcelPeople, footprint, want)
	}
	for _, plot := range usedAs(block, useFlats) {
		if plot.Storeys != want {
			t.Errorf("a run of %d storeys among slabs of %d", plot.Storeys,
				want)
		}
	}
	for _, plot := range usedAs(block, useCore) {
		if plot.Storeys != want+1 {
			t.Errorf("a core of %d storeys over slabs of %d", plot.Storeys,
				want)
		}
	}
}

// TestMorePeopleNeverLowerTheSlabsAndMoreCrowdingNeverRaisesThem
//
//	tests: superblock_plan
//	behaviour: more people never lower the slabs and more crowding never raises them
//	ft:id=manufacture.superblock_plan.more_people_never_lower_the_slabs_and_more_crowding_never_raises_them
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestMorePeopleNeverLowerTheSlabsAndMoreCrowdingNeverRaisesThem(
	t *testing.T) {
	last := 0
	for _, people := range rising {
		ask := kowloon().at(0)
		ask.Occupants = people
		block := growSuperblock(t, ask, 1)
		if block.Storeys < last {
			t.Errorf("%d people in %d storeys, fewer than %d", people,
				block.Storeys, last)
		}
		last = block.Storeys
		ask.Crowding = doubled
		if crowded := growSuperblock(t, ask, 1); crowded.Storeys >
			block.Storeys {
			t.Errorf("at twice the crowding %d storeys, over %d",
				crowded.Storeys, block.Storeys)
		}
	}
}

// TestAccessDecksStandEveryThirdStoreyOnTheCourtFace
//
//	tests: superblock_plan
//	behaviour: access decks stand every third storey on the court face
//	ft:id=manufacture.superblock_plan.access_decks_stand_every_third_storey_on_the_court_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestAccessDecksStandEveryThirdStoreyOnTheCourtFace(t *testing.T) {
	block := growSuperblock(t, kowloon().at(0), 2)
	every := drawerOf(t, superblockCulture, 1).count("deck-every", place{})
	for _, deck := range block.Fixtures {
		if deck.Kind != "deck" {
			continue
		}
		plot := block.Plots[deck.Plot]
		thick := drawerOf(t, superblockCulture, 1).fixed("deck-thickness")
		found := false
		for storey := every; storey < plot.Storeys; storey += every {
			found = found || math.Abs(plot.floorOf(storey)-
				(deck.Low[1]+thick)) < areaSlack
		}
		if !found {
			t.Errorf("a deck at %v m on no third storey of %+v", deck.Low[1],
				plot)
		}
		if !deck.inside(block.Court) {
			t.Errorf("a deck %+v not over the court", deck)
		}
	}
}

// inside is whether a volume stands over a stretch of ground.
func (volume Volume) inside(ground rect) bool {
	return volume.Low[0] >= ground.X0-meeting &&
		volume.High[0] <= ground.X1+meeting &&
		volume.Low[2] >= ground.Z0-meeting &&
		volume.High[2] <= ground.Z1+meeting
}

// TestNoTwoVolumesMeetAtAnyAccretion
//
//	tests: superblock_plan
//	behaviour: no two volumes meet at any accretion
//	ft:id=manufacture.superblock_plan.no_two_volumes_meet_at_any_accretion
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestNoTwoVolumesMeetAtAnyAccretion(t *testing.T) {
	for _, grown := range []float64{0, halfGrown, 1} {
		volumes := growSuperblock(t, kowloon().at(grown), 3).Volumes()
		for first := range volumes {
			for second := first + 1; second < len(volumes); second++ {
				if volumes[first].meets(volumes[second]) {
					t.Fatalf("accretion %v: %+v meets %+v", grown,
						volumes[first], volumes[second])
				}
			}
		}
	}
}

// TestDensityRisesWithAccretionAndComesFromTheFacts
//
//	tests: superblock_plan
//	behaviour: density rises with accretion and comes from the facts
//	ft:id=manufacture.superblock_plan.density_rises_with_accretion_and_comes_from_the_facts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestDensityRisesWithAccretionAndComesFromTheFacts(t *testing.T) {
	last := 0.0
	for _, grown := range []float64{0, halfGrown, 1} {
		block := growSuperblock(t, kowloon().at(grown), 4)
		density, err := block.Density()
		if err != nil {
			t.Fatal(err)
		}
		var floor float64
		for _, plot := range block.Plots {
			if plot.Use != useCore {
				floor += plot.Lot.area() * float64(plot.Storeys)
			}
		}
		want := floor / block.PerPerson / block.Parcel.area()
		if math.Abs(density-want) > areaSlack {
			t.Errorf("accretion %v: a density of %v, and the facts give %v",
				grown, density, want)
		}
		if density <= last {
			t.Errorf("accretion %v: a density of %v, not over %v", grown,
				density, last)
		}
		last = density
	}
}

// TestHalfwayIsAPlannedBlockPartlyOvergrown
//
//	tests: superblock_plan
//	behaviour: halfway is a planned block partly overgrown
//	ft:id=manufacture.superblock_plan.halfway_is_a_planned_block_partly_overgrown
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestHalfwayIsAPlannedBlockPartlyOvergrown(t *testing.T) {
	planned := growSuperblock(t, kowloon().at(0), 5)
	half := growSuperblock(t, kowloon().at(halfGrown), 5)
	whole := growSuperblock(t, kowloon().at(1), 5)
	court := func(block Superblock) int {
		return len(usedAs(block, useInfill))
	}
	if !(court(planned) < court(half) && court(half) < court(whole)) {
		t.Errorf("the court is built over %d, %d and %d times at "+
			"nought, a half and one", court(planned), court(half),
			court(whole))
	}
	if len(usedAs(half, useFlats)) != len(usedAs(planned, useFlats)) {
		t.Error("a block partly overgrown lost its plan")
	}
}

// TestADrawnAccretionIsTheSeedsAndFromNoughtToOne
//
//	tests: superblock_plan
//	behaviour: a drawn accretion is the seeds and from nought to one
//	ft:id=manufacture.superblock_plan.a_drawn_accretion_is_the_seeds_and_from_nought_to_one
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestADrawnAccretionIsTheSeedsAndFromNoughtToOne(t *testing.T) {
	ask := kowloon()
	ask.Accretion = Accretion{Drawn: true}
	seen := map[float64]bool{}
	// The accretion is drawn by district, and seeds that differ by less
	// than a district draw the same district: the seeds are one district
	// apart.
	district := Seed(drawerOf(t, superblockCulture, 0).fixed(
		"rows-per-district"))
	for index := range Seed(planSeeds) {
		seed := index * district
		first := growSuperblock(t, ask, seed)
		again := growSuperblock(t, ask, seed)
		if first.Accretion != again.Accretion || first.Accretion < 0 ||
			first.Accretion > 1 {
			t.Errorf("seed %d drew %v and %v", seed, first.Accretion,
				again.Accretion)
		}
		seen[first.Accretion] = true
	}
	if len(seen) < 2 {
		t.Errorf("%d seeds drew one accretion", planSeeds)
	}
}

// TestPlannedFacesAreHouseholdsAtTheDemoLevel
//
//	tests: superblock_plan
//	behaviour: planned faces are households at the demo level
//	ft:id=manufacture.superblock_plan.planned_faces_are_households_at_the_demo_level
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestPlannedFacesAreHouseholdsAtTheDemoLevel(t *testing.T) {
	ask := small(false).at(0)
	ask.Level = demoLevel
	drawn, err := growSuperblock(t, ask, 6).Design().Rendered(demoLevel)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, one := range drawn {
		names = append(names, one.Mesh.Name)
	}
	for _, want := range []string{"curtain", "blind"} {
		if !slices.ContainsFunc(names, func(name string) bool {
			return strings.Contains(name, want)
		}) {
			t.Errorf("no %s among the planned faces' parts", want)
		}
	}
}

// TestPeopleWhoDoNotFitAreCountedInTheRefusal
//
//	tests: superblock_plan
//	behaviour: people who do not fit are counted in the refusal
//	ft:id=manufacture.superblock_plan.people_who_do_not_fit_are_counted_in_the_refusal
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestPeopleWhoDoNotFitAreCountedInTheRefusal(t *testing.T) {
	ask := small(false)
	ask.Occupants = crushing * smallPeople
	_, err := NewSuperblock(ask, 1)
	if err == nil || !strings.Contains(err.Error(), "do not fit") {
		t.Errorf("a block too small for its people: %v", err)
	}
}
