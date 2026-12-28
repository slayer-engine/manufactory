// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import "testing"

// tierShape is a building shape the tier tests draw: a front, a depth and
// the storeys of a tall building.
func tierShape(storeys int) massShape {
	return massShape{width: 28, depth: 11.5, storeys: storeys, from: 6}
}

// TestTheTiersOfABuildingAreItsStoreysAndEachIsShallower
//
//	tests: drawer.tiers, drawer.fixed
//	behaviour: tiers add up to the storeys, each shallower than the one below and not too thin
//	ft:id=manufacture.condotiers.the_tiers_of_a_building_are_its_storeys_and_each_is_shallower
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheTiersOfABuildingAreItsStoreysAndEachIsShallower(t *testing.T) {
	stepped := 0
	for seed := range Seed(seeds) {
		drawing := homeDrawer(t, seed)
		for bay := range 4 {
			at := place{Bay: bay}
			shape := tierShape(8 + bay)
			tiers := drawing.tiers(at, shape)
			total := 0
			for index, each := range tiers {
				total += each.storeys
				if index > 0 && !(each.depth < tiers[index-1].depth) {
					t.Errorf("seed %d bay %d: tier %d is not shallower than "+
						"the one under it", seed, bay, index)
				}
				if each.depth < drawing.fixed("setback-least-depth")-
					tolerance {
					t.Errorf("seed %d bay %d: a tier %v deep", seed, bay,
						each.depth)
				}
			}
			if total != shape.storeys {
				t.Errorf("seed %d bay %d: tiers hold %d of %d storeys", seed,
					bay, total, shape.storeys)
			}
			if len(tiers) > 1 {
				stepped++
			}
		}
	}
	if stepped == 0 {
		t.Error("no building steps back")
	}
}

// TestABuildingThatDoesNotStepBackIsOneTierOfItsShape
//
//	tests: drawer.tiers
//	behaviour: at quick level a five-storey building is one tier, 11.5 deep
//	ft:id=manufacture.condotiers.a_building_that_does_not_step_back_is_one_tier_of_its_shape
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestABuildingThatDoesNotStepBackIsOneTierOfItsShape(t *testing.T) {
	drawing := drawerOf(t, condominiumCulture, 1)
	shape := tierShape(5)
	tiers := drawing.tiers(place{}, shape)
	if len(tiers) != 1 || tiers[0].storeys != 5 || tiers[0].depth != 11.5 {
		t.Errorf("at the quick level the tiers are %v", tiers)
	}
}

// TestEverythingOnADeckStandsInsideTheDeck
//
//	tests: drawer.deck
//	behaviour: everything a setback deck carries lies within the deck's area
//	ft:id=manufacture.condotiers.everything_on_a_deck_stands_inside_the_deck
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestEverythingOnADeckStandsInsideTheDeck(t *testing.T) {
	area := roofArea{x0: 0.2, z0: 8.5, x1: 27.8, z1: 12, y: 15}
	carried := 0
	for seed := range Seed(seeds) {
		drawing := homeDrawer(t, seed)
		for level := 1; level <= 3; level++ {
			for _, part := range drawing.deck(place{Bay: level % 4}, level,
				area, 0) {
				low, high := reachOf(t, part)
				carried++
				if !insideArea(low, high, area) {
					t.Errorf("seed %d level %d: a deck part at %v to %v is "+
						"off the deck", seed, level, low, high)
				}
			}
		}
	}
	if carried == 0 {
		t.Error("no deck carries anything")
	}
}

// TestADeckHasARailingPlantingAndSeating
//
//	tests: drawer.deck
//	behaviour: a deck has decking, a rail and posts, a planter, a table and chairs
//	ft:id=manufacture.condotiers.a_deck_has_a_railing_planting_and_seating
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestADeckHasARailingPlantingAndSeating(t *testing.T) {
	area := roofArea{x0: 0.2, z0: 8.5, x1: 27.8, z1: 12, y: 15}
	seen := map[string]int{}
	for _, part := range homeDrawer(t, 1).deck(place{}, 1, area, 0) {
		seen[part.Element.(solid).Name]++
	}
	for _, name := range []string{"decking", "deck rail", "deck post",
		"deck planter", "deck table", "deck chair"} {
		if seen[name] == 0 {
			t.Errorf("a deck with no %s", name)
		}
	}
}

// TestSomeDecksHaveAPergolaAndSomeHaveNone
//
//	tests: drawer.deck
//	behaviour: across seeds some decks have a pergola and some do not
//	ft:id=manufacture.condotiers.some_decks_have_a_pergola_and_some_have_none
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestSomeDecksHaveAPergolaAndSomeHaveNone(t *testing.T) {
	area := roofArea{x0: 0.2, z0: 8.5, x1: 27.8, z1: 12, y: 15}
	with, without := 0, 0
	for seed := range Seed(seeds) {
		pergola := false
		for _, part := range homeDrawer(t, seed).deck(place{}, 1, area, 0) {
			pergola = pergola || part.Element.(solid).Name == "pergola beam"
		}
		if pergola {
			with++
		} else {
			without++
		}
	}
	if with == 0 || without == 0 {
		t.Errorf("%d decks with a pergola and %d without, of %d", with,
			without, seeds)
	}
}

// TestDecksStandOnlyOnTheRoofsASetbackLeavesBare
//
//	tests: drawer.tiers, court.shapeOf, CondominiumAt
//	behaviour: a demo condominium has exactly one deck for each setback
//	ft:id=manufacture.condotiers.decks_stand_only_on_the_roofs_a_setback_leaves_bare
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestDecksStandOnlyOnTheRoofsASetbackLeavesBare(t *testing.T) {
	district := Seed(drawerOf(t, condominiumCulture, 1).district)
	for index := range Seed(homeSeeds) {
		seed := index * district
		drawing := homeDrawer(t, seed)
		shared := court{width: drawing.number("court-width", place{}),
			depth: drawing.number("court-depth", place{})}
		want := 0
		for bay := range drawing.count("buildings", place{}) {
			length := shared.width
			if bay >= 2 {
				length = shared.depth
			}
			shape := shared.shapeOf(drawing, place{Bay: bay}, length)
			want += len(drawing.tiers(place{Bay: bay}, shape)) - 1
		}
		design, err := CondominiumAt(seed, nil, demoLevel)
		if err != nil {
			t.Fatal(err)
		}
		drawn, err := design.Rendered(demoLevel)
		if err != nil {
			t.Fatal(err)
		}
		if got := len(named(drawn, "decking")); got != want {
			t.Errorf("seed %d: %d decks for %d setbacks", seed, got, want)
		}
	}
}

// TestSomeCondominiumsHaveATallBuildingThatStepsBack
//
//	tests: drawer.count, court.shapeOf, drawer.tiers
//	behaviour: some seed has a building of three tiers or more
//	ft:id=manufacture.condotiers.some_condominiums_have_a_tall_building_that_steps_back
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestSomeCondominiumsHaveATallBuildingThatStepsBack(t *testing.T) {
	district := Seed(drawerOf(t, condominiumCulture, 1).district)
	tall := 0
	for index := range Seed(seeds) {
		seed := index * district
		drawing := homeDrawer(t, seed)
		shared := court{width: 30, depth: 26}
		for bay := range drawing.count("buildings", place{}) {
			shape := shared.shapeOf(drawing, place{Bay: bay}, shared.width)
			if tiers := drawing.tiers(place{Bay: bay}, shape); len(tiers) > 2 {
				tall++
				t.Logf("seed %d bay %d: %d storeys in %v", seed, bay,
					shape.storeys, tiers)
			}
		}
	}
	if tall == 0 {
		t.Error("no building of three tiers or more in the seeds")
	}
}

// TestAStairCoreReachesBackToTheHighestTier
//
//	tests: court.stair, wall
//	behaviour: a stair core is at least as deep as the setback it has to reach
//	ft:id=manufacture.condotiers.a_stair_core_reaches_back_to_the_highest_tier
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAStairCoreReachesBackToTheHighestTier(t *testing.T) {
	drawing := homeDrawer(t, 1)
	shared := court{width: 30, depth: 26, mounts: new([]Mount)}
	shape := tierShape(10)
	shape.reach = 8
	parts := shared.stair(drawing, place{}, shape, wall(
		option{Name: "cream", Colour: []float64{1, 1, 1}},
		option{Name: renderCladding, Colour: []float64{1, 1, 1}}))
	front, back := 0.0, 1e9
	for _, part := range parts {
		if solid := part.Element.(solid); solid.Name != "wall" {
			continue
		}
		low, high := reachOf(t, part)
		front, back = max(front, high.Z), min(back, low.Z)
	}
	if front-back < shape.reach {
		t.Errorf("a core %v deep for a setback of %v", front-back, shape.reach)
	}
}
