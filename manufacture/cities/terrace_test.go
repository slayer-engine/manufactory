// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"
)

// seeds are the seeds the row tests draw, enough to meet each choice a
// culture makes.
const seeds = 24

// drawnDesign is a design of a culture and a seed, drawn at the quick
// level, or the test's end.
func drawnDesign(t *testing.T, culture string, seed Seed) []Rendered {
	t.Helper()
	design, err := Terrace(culture, seed)
	if err != nil {
		t.Fatalf("%s from seed %d: %v", culture, seed, err)
	}
	drawn, err := design.Rendered("quick")
	if err != nil {
		t.Fatal(err)
	}
	return drawn
}

// planOf is the row plan of a culture and a seed.
func planOf(t *testing.T, culture string, seed Seed) (*drawer, rowPlan) {
	t.Helper()
	drawing := drawerOf(t, culture, seed)
	plan := drawing.row()
	if drawing.trouble != nil {
		t.Fatal(drawing.trouble)
	}
	return drawing, plan
}

// digest is every corner, material and name of what a design drew, as a
// string: equal for two draws only if they are the same drawing.
func digest(drawn []Rendered) string {
	var builder strings.Builder
	for _, one := range drawn {
		builder.WriteString(one.Mesh.Name + one.Material.Name)
		for _, triangle := range one.Mesh.Triangles {
			for _, corner := range triangle {
				placed := one.Place.Out(corner)
				fmt.Fprintf(&builder, "%.5f,%.5f,%.5f;", placed.X, placed.Y,
					placed.Z)
			}
		}
	}
	return builder.String()
}

// TestTheSameSeedMakesTheSameRowAndAnotherSeedAnotherRow
//
//	tests: Terrace, Design.Rendered
//	behaviour: in three cultures seed 11 draws one row twice and seed 12 draws another
//	ft:id=manufacture.terrace.the_same_seed_makes_the_same_row_and_another_seed_another_row
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheSameSeedMakesTheSameRowAndAnotherSeedAnotherRow(t *testing.T) {
	for _, culture := range []string{"groningen", "portofino", "midwest"} {
		first := digest(drawnDesign(t, culture, 11))
		if first != digest(drawnDesign(t, culture, 11)) {
			t.Errorf("%s: one seed made two rows", culture)
		}
		if first == digest(drawnDesign(t, culture, 12)) {
			t.Errorf("%s: two seeds made the same row", culture)
		}
	}
}

// TestNoTwoAdjacentBaysShareAColourWhenTheCultureSaysSo
//
//	tests: drawer.row
//	behaviour: in portofino and groningen no two neighbouring bays have the same colour
//	ft:id=manufacture.terrace.no_two_adjacent_bays_share_a_colour_when_the_culture_says_so
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestNoTwoAdjacentBaysShareAColourWhenTheCultureSaysSo(t *testing.T) {
	for _, culture := range []string{"groningen", "portofino"} {
		for seed := range Seed(seeds) {
			_, plan := planOf(t, culture, seed)
			for index := 1; index < len(plan.colours); index++ {
				if plan.colours[index].Name ==
					plan.colours[index-1].Name {
					t.Errorf("%s seed %d: bays %d and %d are both %s",
						culture, seed, index-1, index,
						plan.colours[index].Name)
				}
			}
		}
	}
}

// TestWithTheRuleOffNeighboursMayShareAColour
//
//	tests: drawer.row
//	behaviour: a midwest row of several bays is all one colour
//	ft:id=manufacture.terrace.with_the_rule_off_neighbours_may_share_a_colour
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestWithTheRuleOffNeighboursMayShareAColour(t *testing.T) {
	_, plan := planOf(t, "midwest", 3)
	for _, colour := range plan.colours {
		if colour.Name != plan.colours[0].Name {
			t.Fatalf("a district of one colour drew %v", plan.colours)
		}
	}
	if len(plan.colours) < 2 {
		t.Fatal("a row of one bay shows nothing")
	}
}

// TestEveryBayOfARowIsDrawnFromTheDistrictsPalette
//
//	tests: drawer.row
//	behaviour: every groningen row uses at least three colours
//	ft:id=manufacture.terrace.every_bay_of_a_row_is_drawn_from_the_districts_palette
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestEveryBayOfARowIsDrawnFromTheDistrictsPalette(t *testing.T) {
	for seed := range Seed(seeds) {
		_, plan := planOf(t, "groningen", seed)
		used := map[string]bool{}
		for _, colour := range plan.colours {
			used[colour.Name] = true
		}
		if len(used) < 3 {
			t.Errorf("seed %d: a row of %d bays used only %v", seed,
				plan.bays, used)
		}
	}
}

// TestAFlatRoofHasNoEavesAndBothFormsAreMet
//
//	tests: rowPlan.shape, drawer.roof
//	behaviour: portofino draws flat roofs without eaves and hips with them
//	ft:id=manufacture.terrace.a_flat_roof_has_no_eaves_and_both_forms_are_met
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAFlatRoofHasNoEavesAndBothFormsAreMet(t *testing.T) {
	seen := map[roofForm]bool{}
	for seed := range Seed(seeds) {
		drawing, plan := planOf(t, "portofino", seed)
		for bay := range plan.bays {
			shape := plan.shape(drawing, place{Bay: bay}, false)
			roof := drawing.roof(place{Bay: bay}, shape, nil)
			seen[roof.Form] = true
			if roof.Form == roofFlat && roof.Eave != 0 {
				t.Errorf("a flat roof with eaves of %v", roof.Eave)
			}
			if roof.Form == hip && !(roof.Eave > 0) {
				t.Errorf("a hip with no eaves")
			}
		}
	}
	if !seen[roofFlat] || !seen[hip] {
		t.Errorf("portofino drew only %v", seen)
	}
}

// TestATowerStandsOnlyAtAnEndOfTheRow
//
//	tests: drawer.row
//	behaviour: a groningen tower is at the first or last bay, and a midwest row has none
//	ft:id=manufacture.terrace.a_tower_stands_only_at_an_end_of_the_row
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestATowerStandsOnlyAtAnEndOfTheRow(t *testing.T) {
	for seed := range Seed(seeds) {
		_, plan := planOf(t, "groningen", seed)
		if plan.tower != 0 && plan.tower != plan.bays-1 {
			t.Errorf("seed %d: a tower at bay %d of %d", seed, plan.tower,
				plan.bays)
		}
		_, other := planOf(t, "midwest", seed)
		if other.tower != noTower {
			t.Errorf("seed %d: a midwest tower at %d", seed, other.tower)
		}
	}
}

// TestTheTallestPartOfAGroningenRowIsAtAnEnd
//
//	tests: drawer.row, Terrace
//	behaviour: the highest drawn part of a groningen row is in its first or last bay
//	ft:id=manufacture.terrace.the_tallest_part_of_a_groningen_row_is_at_an_end
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheTallestPartOfAGroningenRowIsAtAnEnd(t *testing.T) {
	for seed := range Seed(seeds) {
		_, plan := planOf(t, "groningen", seed)
		var tallest, across float64
		for _, one := range drawnDesign(t, "groningen", seed) {
			if low, high := reach(one); high.Y > tallest {
				tallest, across = high.Y, (low.X+high.X)/2
			}
		}
		if bay := math.Floor(across / plan.pitch); bay != 0 &&
			int(bay) != plan.bays-1 {
			t.Errorf("seed %d: the tallest part is in bay %v of %d", seed,
				bay, plan.bays)
		}
	}
}

// TestAChimneyStandsOnAPartyWallAndNeverAtTheRowsEnd
//
//	tests: drawer.row, Terrace
//	behaviour: every chimney is centred on a boundary between two bays, never an end of the row
//	ft:id=manufacture.terrace.a_chimney_stands_on_a_party_wall_and_never_at_the_rows_end
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAChimneyStandsOnAPartyWallAndNeverAtTheRowsEnd(t *testing.T) {
	met := 0
	for _, culture := range []string{"groningen", "midwest"} {
		for seed := range Seed(seeds) {
			_, plan := planOf(t, culture, seed)
			for _, one := range drawnDesign(t, culture, seed) {
				if one.Mesh.Name != "chimney" {
					continue
				}
				met++
				low, high := reach(one)
				boundary := (low.X + high.X) / 2 / plan.pitch
				if math.Abs(boundary-math.Round(boundary)) > 1e-6 ||
					boundary < 1-1e-6 ||
					boundary > float64(plan.bays-1)+1e-6 {
					t.Errorf("%s seed %d: a chimney at %v pitches",
						culture, seed, boundary)
				}
			}
		}
	}
	if met == 0 {
		t.Error("no chimney was drawn in any row")
	}
}

// TestWindowsAreRecessedIntoTheWallNotStuckOnIt
//
//	tests: drawer.fixed
//	behaviour: each pane sits behind the wall face, more than half the recess but no more than all of it
//	ft:id=manufacture.terrace.windows_are_recessed_into_the_wall_not_stuck_on_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestWindowsAreRecessedIntoTheWallNotStuckOnIt(t *testing.T) {
	for seed := range Seed(8) {
		drawing, plan := planOf(t, "portofino", seed)
		recess := drawing.fixed("recess")
		for _, one := range drawnDesign(t, "portofino", seed) {
			if one.Mesh.Name != "pane" {
				continue
			}
			_, high := reach(one)
			if high.Z >= plan.depth-recess/2 || high.Z < plan.depth-recess {
				t.Errorf("seed %d: a pane reaches z %v, the wall is at %v "+
					"and the cut is %v deep", seed, high.Z, plan.depth,
					recess)
			}
		}
	}
}

// TestWindowsAreDrawnWithinTheCulturesSizesAndLightRange
//
//	tests: Terrace, Design.Rendered
//	behaviour: lit panes burn between 2200 K and 6500 K, and dark panes are at least as many
//	ft:id=manufacture.terrace.windows_are_drawn_within_the_cultures_sizes_and_light_range
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestWindowsAreDrawnWithinTheCulturesSizesAndLightRange(t *testing.T) {
	lit, dark := 0, 0
	for seed := range Seed(seeds) {
		for _, one := range drawnDesign(t, "portofino", seed) {
			if one.Mesh.Name != "pane" {
				continue
			}
			if name, found := strings.CutPrefix(one.Material.Name,
				"cities lit window "); found {
				lit++
				heat, err := strconv.Atoi(strings.TrimSuffix(name, "K"))
				if err != nil || heat < 2200 || heat > 6500 {
					t.Errorf("a lit window at %q", name)
				}
				continue
			}
			dark++
		}
	}
	if lit == 0 || dark == 0 || lit > dark {
		t.Errorf("%d lit and %d dark panes, want some of each and most dark",
			lit, dark)
	}
}

// TestPortofinoHasShuttersAndGroningenHasNone
//
//	tests: Terrace, Design.Rendered
//	behaviour: at seed 2 the portofino terrace has shutter parts and the groningen one has not a single one
//	ft:id=manufacture.terrace.portofino_has_shutters_and_groningen_has_none
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestPortofinoHasShuttersAndGroningenHasNone(t *testing.T) {
	count := func(culture string) int {
		shutters := 0
		for _, one := range drawnDesign(t, culture, 2) {
			if one.Mesh.Name == "shutter" {
				shutters++
			}
		}
		return shutters
	}
	if count("portofino") == 0 {
		t.Error("portofino has no shutters")
	}
	if count("groningen") != 0 {
		t.Error("groningen has shutters")
	}
}

// TestADetachedMidwestHouseHasAGarageBesideIt
//
//	tests: Terrace, drawer.row
//	behaviour: a midwest row has at least one garage-sized low wall for each house
//	ft:id=manufacture.terrace.a_detached_midwest_house_has_a_garage_beside_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestADetachedMidwestHouseHasAGarageBesideIt(t *testing.T) {
	garages := 0
	for _, one := range drawnDesign(t, "midwest", 4) {
		if one.Mesh.Name == "wall" {
			if low, high := reach(one); high.Y < 3 && high.X-low.X > 3 &&
				high.X-low.X < 3.3 {
				garages++
			}
		}
	}
	_, plan := planOf(t, "midwest", 4)
	if garages < plan.bays {
		t.Errorf("%d garage walls for %d houses", garages, plan.bays)
	}
}

// TestATerraceOfACultureThatIsNotOneIsRefused
//
//	tests: Terrace
//	behaviour: a terrace of atlantis, the common file or the condominium culture is refused
//	ft:id=manufacture.terrace.a_terrace_of_a_culture_that_is_not_one_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestATerraceOfACultureThatIsNotOneIsRefused(t *testing.T) {
	for _, name := range []string{"atlantis", commonCulture,
		condominiumCulture} {
		if _, err := Terrace(name, 1); err == nil {
			t.Errorf("a terrace was drawn of %q", name)
		}
	}
}

// TestARowIsAsWideAsItsBaysAtTheirPitch
//
//	tests: drawer.row, Terrace
//	behaviour: a row reaches between one bay short of its bays' width and 1 m past it
//	ft:id=manufacture.terrace.a_row_is_as_wide_as_its_bays_at_their_pitch
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestARowIsAsWideAsItsBaysAtTheirPitch(t *testing.T) {
	_, plan := planOf(t, "groningen", 1)
	var wide float64
	for _, one := range drawnDesign(t, "groningen", 1) {
		if _, high := reach(one); high.X > wide {
			wide = high.X
		}
	}
	whole := float64(plan.bays) * plan.pitch
	if wide < whole-plan.pitch || wide > whole+1 {
		t.Errorf("a row of %d bays at %v spans %v", plan.bays, plan.pitch,
			wide)
	}
}
