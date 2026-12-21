// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
)

// drawerOf is a drawer of a culture for a seed, or the test's end.
func drawerOf(t *testing.T, culture string, seed Seed) *drawer {
	t.Helper()
	drawing, err := newDrawer(culture, seed)
	if err != nil {
		t.Fatal(err)
	}
	return drawing
}

// TestEveryCultureLoadsAndEveryElementIsPickedOrRecalled
//
//	tests: culture
//	behaviour: every culture loads and every element is picked or recalled
//	ft:id=manufacture.culture.every_culture_loads_and_every_element_is_picked_or_recalled
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestEveryCultureLoadsAndEveryElementIsPickedOrRecalled(t *testing.T) {
	names := cultureNames()
	for _, want := range []string{"groningen", "portofino", "midwest",
		"condominium"} {
		if !slices.Contains(names, want) {
			t.Errorf("no culture %s among %v", want, names)
		}
	}
	for _, name := range names {
		culture, err := loadCulture(name)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		for _, each := range culture.elements {
			chosen := each.Kind == pickedKind || each.Kind == recalledKind
			if !chosen || each.By == "" || each.Unit == "" {
				t.Errorf("%s: %s is not a picked or recalled number with "+
					"a unit and who chose it", name, each.Name)
			}
		}
	}
}

// TestRepeatedCultureLoadsReuseCheckedLayers
//
//	tests: culture
//	behaviour: repeated culture loads reuse checked layers
//	ft:id=manufacture.culture.repeated_culture_loads_reuse_checked_layers
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestRepeatedCultureLoadsReuseCheckedLayers(t *testing.T) {
	allocations := testing.AllocsPerRun(3, func() {
		_, err := loadCulture("tower")
		if err != nil {
			t.Fatal(err)
		}
	})
	// The assembled tower culture has hundreds of elements. Its fresh
	// copies fit this allowance, but repeated YAML decoding does not.
	if allocations > 2000 {
		t.Fatalf("repeated tower load made %.0f allocations", allocations)
	}
}

// TestConcurrentCultureLoadsKeepOptionsAndColoursIndependent
//
//	tests: culture
//	behaviour: concurrent culture loads keep options and colours independent
//	ft:id=manufacture.culture.concurrent_culture_loads_keep_options_and_colours_independent
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestConcurrentCultureLoadsKeepOptionsAndColoursIndependent(t *testing.T) {
	var loads sync.WaitGroup
	for range 4 {
		loads.Go(func() {
			data, err := loadCulture("portofino")
			if err != nil {
				t.Error(err)
				return
			}
			palette := data.elements["palette"].Options
			if len(palette) == 0 || len(palette[0].Colour) == 0 {
				t.Error("loaded culture has no palette colour")
				return
			}
			if palette[0].Name == "changed" || palette[0].Colour[0] == -1 {
				t.Error("another load's changed palette escaped")
				return
			}
			palette[0].Name, palette[0].Colour[0] = "changed", -1
			delete(data.elements, "palette")
		})
	}
	loads.Wait()
	data, err := loadCulture("portofino")
	if err != nil {
		t.Fatal(err)
	}
	palette := data.elements["palette"].Options
	if len(palette) == 0 || palette[0].Name == "changed" || palette[0].Colour[0] == -1 {
		t.Fatal("a caller changed the checked culture for future loads")
	}
}

// TestACultureThatIsNotOneIsRefused
//
//	tests: culture
//	behaviour: a culture that is not one is refused
//	ft:id=manufacture.culture.a_culture_that_is_not_one_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestACultureThatIsNotOneIsRefused(t *testing.T) {
	for _, name := range []string{commonCulture, "atlantis", ""} {
		if _, err := loadCulture(name); err == nil {
			t.Errorf("%q was loaded as a culture", name)
		}
	}
}

// TestAnElementWithoutItsProvenanceIsRefused
//
//	tests: culture
//	behaviour: an element without its provenance is refused
//	ft:id=manufacture.culture.an_element_without_its_provenance_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestAnElementWithoutItsProvenanceIsRefused(t *testing.T) {
	good := element{Name: "x", Says: "x", Scope: scopeRow, Draw: drawShare,
		Unit: "chance", Share: 0.5, Kind: pickedKind, By: "test"}
	if err := good.check(); err != nil {
		t.Fatal(err)
	}
	flawed := map[string]func(*element){
		"measured":      func(each *element) { each.Kind = "measured" },
		"no unit":       func(each *element) { each.Unit = "" },
		"no by":         func(each *element) { each.By = "" },
		"unknown scope": func(each *element) { each.Scope = "street" },
		"unknown draw":  func(each *element) { each.Draw = "dice" },
		"chance over 1": func(each *element) { each.Share = 1.5 },
		"backwards": func(each *element) {
			each.Draw, each.Least, each.Most = drawRange, 2, 1
		},
		"no options": func(each *element) { each.Draw = drawOptions },
		"bad colour": func(each *element) {
			each.Draw = drawOptions
			each.Options = []option{{Name: "a", Weight: 1,
				Colour: []float64{2, 0, 0}}}
		},
	}
	for name, spoil := range flawed {
		each := good
		spoil(&each)
		if err := each.check(); err == nil {
			t.Errorf("%s: the element was accepted", name)
		}
	}
}

// TestADrawIsTheSameForTheSameSeedAndPlace
//
//	tests: culture
//	behaviour: a draw is the same for the same seed and place
//	ft:id=manufacture.culture.a_draw_is_the_same_for_the_same_seed_and_place
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestADrawIsTheSameForTheSameSeedAndPlace(t *testing.T) {
	first := drawerOf(t, "portofino", 7)
	second := drawerOf(t, "portofino", 7)
	for bay := range 10 {
		at := place{Bay: bay}
		if first.count("storeys", at) != second.count("storeys", at) {
			t.Errorf("bay %d has different storeys on the same seed", bay)
		}
	}
	if first.trouble != nil || second.trouble != nil {
		t.Fatal(first.trouble, second.trouble)
	}
}

// TestADrawAtACoarseScopeIgnoresTheFinerPlace
//
//	tests: culture
//	behaviour: a draw at a coarse scope ignores the finer place
//	ft:id=manufacture.culture.a_draw_at_a_coarse_scope_ignores_the_finer_place
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestADrawAtACoarseScopeIgnoresTheFinerPlace(t *testing.T) {
	drawing := drawerOf(t, "portofino", 3)
	row := drawing.number("storey-height", place{Bay: 1, Storey: 4})
	if row != drawing.number("storey-height", place{Bay: 9}) {
		t.Error("a row's element changed from bay to bay")
	}
	bay := drawing.count("storeys", place{Bay: 2, Storey: 0})
	if bay != drawing.count("storeys", place{Bay: 2, Storey: 5}) {
		t.Error("a bay's element changed from storey to storey")
	}
	varied := map[int]bool{}
	for index := range 30 {
		varied[drawing.count("storeys", place{Bay: index})] = true
	}
	if len(varied) < 2 {
		t.Errorf("a bay's storeys never varied across bays: %v", varied)
	}
}

// TestADistrictIsSharedByTheSeedsThatAgreeButInTheLastDigits
//
//	tests: culture
//	behaviour: a district is shared by the seeds that agree but in the last digits
//	ft:id=manufacture.culture.a_district_is_shared_by_the_seeds_that_agree_but_in_the_last_digits
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestADistrictIsSharedByTheSeedsThatAgreeButInTheLastDigits(t *testing.T) {
	names := func(seed Seed) string {
		drawing := drawerOf(t, "midwest", seed)
		subset := drawing.subset("palette", 1, place{})
		return fmt.Sprint(namesOf(subset))
	}
	if names(256) != names(257) || names(256) != names(511) {
		t.Error("seeds in one district drew different palettes")
	}
	seen := map[string]bool{}
	for district := range Seed(40) {
		seen[names(district*256)] = true
	}
	if len(seen) < 2 {
		t.Errorf("forty districts all drew the palette %v", seen)
	}
}

// TestAnElementTheCultureLacksIsRefusedWhenAsked
//
//	tests: culture
//	behaviour: an element the culture lacks is refused when asked
//	ft:id=manufacture.culture.an_element_the_culture_lacks_is_refused_when_asked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestAnElementTheCultureLacksIsRefusedWhenAsked(t *testing.T) {
	drawing := drawerOf(t, "midwest", 1)
	drawing.count("flying-buttresses", place{})
	if drawing.trouble == nil ||
		!strings.Contains(drawing.trouble.Error(), "flying-buttresses") {
		t.Errorf("an unknown element was drawn: %v", drawing.trouble)
	}
	if drawing.number("bay-width", place{}) != 0 {
		t.Error("a drawer that had failed went on drawing")
	}
}

// TestAnElementAskedForTheWrongWayIsRefused
//
//	tests: culture
//	behaviour: an element asked for the wrong way is refused
//	ft:id=manufacture.culture.an_element_asked_for_the_wrong_way_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestAnElementAskedForTheWrongWayIsRefused(t *testing.T) {
	drawing := drawerOf(t, "midwest", 1)
	drawing.count("bay-width", place{})
	if drawing.trouble == nil {
		t.Error("a range of metres was drawn as a count")
	}
	other := drawerOf(t, "midwest", 1)
	other.chance("bay-width", place{})
	if other.trouble == nil {
		t.Error("a range was drawn as a chance")
	}
}

// TestAWeightedPickSkipsWhatItIsToldToAndOnlyThat
//
//	tests: culture
//	behaviour: a weighted pick skips what it is told to and only that
//	ft:id=manufacture.culture.a_weighted_pick_skips_what_it_is_told_to_and_only_that
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestAWeightedPickSkipsWhatItIsToldToAndOnlyThat(t *testing.T) {
	drawing := drawerOf(t, "groningen", 5)
	options := drawing.options("palette")
	for bay := range 40 {
		if drawing.pick("palette", options, place{Bay: bay},
			"blue", "red", "grey").Name != "orange" {
			t.Fatal("a skipped option was picked")
		}
	}
	all := namesOf(options)
	if drawing.pick("palette", options, place{}, all...).Name == "" {
		t.Error("with every option skipped, nothing was picked")
	}
}
