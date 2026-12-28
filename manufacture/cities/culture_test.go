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
//	tests: cultureNames, loadCulture
//	behaviour: the cultures load, and every element says it is picked or recalled, by whom, in what unit
//	ft:id=manufacture.culture.every_culture_loads_and_every_element_is_picked_or_recalled
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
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
//	tests: loadCulture
//	behaviour: loading the tower culture again makes at most 2000 allocations
//	ft:id=manufacture.culture.repeated_culture_loads_reuse_checked_layers
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-26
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
//	tests: loadCulture
//	behaviour: changing a loaded palette does not change what another load gets
//	ft:id=manufacture.culture.concurrent_culture_loads_keep_options_and_colours_independent
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-26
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
//	tests: loadCulture
//	behaviour: the common layer, an unknown name and an empty name do not load as cultures
//	ft:id=manufacture.culture.a_culture_that_is_not_one_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestACultureThatIsNotOneIsRefused(t *testing.T) {
	for _, name := range []string{commonCulture, "atlantis", ""} {
		if _, err := loadCulture(name); err == nil {
			t.Errorf("%q was loaded as a culture", name)
		}
	}
}

// TestAnElementWithoutItsProvenanceIsRefused
//
//	tests: element.check
//	behaviour: an element with bad provenance, unit, scope, draw or range is refused
//	ft:id=manufacture.culture.an_element_without_its_provenance_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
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
//	tests: drawer.count
//	behaviour: two drawers of one seed draw the same storeys for each bay
//	ft:id=manufacture.culture.a_draw_is_the_same_for_the_same_seed_and_place
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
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
//	tests: drawer.number, drawer.count
//	behaviour: a row's draw holds across bays and a bay's across storeys, while bays differ
//	ft:id=manufacture.culture.a_draw_at_a_coarse_scope_ignores_the_finer_place
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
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
//	tests: drawer.subset, namesOf
//	behaviour: seeds 256 to 511 share a palette, and other districts draw others
//	ft:id=manufacture.culture.a_district_is_shared_by_the_seeds_that_agree_but_in_the_last_digits
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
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
//	tests: drawer.count, drawer.number
//	behaviour: asking for an element the culture lacks names it and stops later draws
//	ft:id=manufacture.culture.an_element_the_culture_lacks_is_refused_when_asked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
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
//	tests: drawer.count, drawer.chance
//	behaviour: drawing a range of metres as a count or a chance is an error
//	ft:id=manufacture.culture.an_element_asked_for_the_wrong_way_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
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
//	tests: drawer.options, drawer.pick, namesOf
//	behaviour: a pick never takes a skipped option, but still picks when all are skipped
//	ft:id=manufacture.culture.a_weighted_pick_skips_what_it_is_told_to_and_only_that
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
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
