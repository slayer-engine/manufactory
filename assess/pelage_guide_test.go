// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/bioforms/pelage"
	"github.com/slayer-engine/manufactory/manufacture"
)

// guideTo is a family's guide.
func guideTo(test *testing.T, family string) assess.Guide {
	test.Helper()
	guide, err := assess.GuideTo(family)
	if err != nil {
		test.Fatal(err)
	}
	return guide
}

// furred is the coat of a guide's preset, brushed one way.
func furred(values func(name string, otherwise float64) float64) pelage.Coat {
	return pelage.Coat{Length: values("length", 0), Radius: values("radius", 0),
		Density: values("density", 0), Lift: values("lift", 0), Settle: values("settle", 0),
		Stray: values("stray", 0), Drift: values("drift", 0), Tuft: .05, Ragged: .4, Bends: 2,
		Gloss: values("gloss", 0), Satin: values("satin", 0), Sleek: values("sleek", 0),
		Strokes: []pelage.Stroke{{Name: "back", Toward: pelage.Place{-1, 0, 0}, Reach: 1}}}
}

// TestEveryFurPresetCanBeGrown
//
//	tests: furGuide, pelage.Coat.Validate
//	behaviour: each preset of the fur guide is a coat that can be grown
//	ft:id=assess.pelage_guide.every_fur_preset_can_be_grown
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestEveryFurPresetCanBeGrown(test *testing.T) {
	guide := guideTo(test, assess.GuideFur)
	if len(guide.Presets) != 4 {
		test.Fatalf("%d presets, want four", len(guide.Presets))
	}
	for _, preset := range guide.Presets {
		if err := furred(preset.Values.Float).Validate(); err != nil {
			test.Errorf("%s: %v", preset.Name, err)
		}
	}
}

// within says which of a book's figures lie outside what its guide calls usual.
func within(guide assess.Guide, figures map[string]float64) []string {
	var outside []string
	for _, usual := range guide.Usual {
		if value, said := figures[usual.Key]; said && (value < usual.Least || value > usual.Most) {
			outside = append(outside, usual.Key)
		}
	}
	return outside
}

// TestTheBooksKeepToTheirGuides
//
//	tests: furGuide, parrotGuide, manufacture.EmbeddedAnimalBook
//	behaviour: the dogs' fur and both kea lie inside what their guides call usual, by keys the books do use
//	ft:id=assess.pelage_guide.the_books_keep_to_their_guides
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml,fixture:birds.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheBooksKeepToTheirGuides(test *testing.T) {
	read := func(family string, into any) {
		_, raw, err := manufacture.EmbeddedAnimalBook(family)
		if err != nil {
			test.Fatal(err)
		}
		if err := yaml.Unmarshal(raw, into); err != nil {
			test.Fatal(err)
		}
	}
	var dogs struct {
		Profiles []struct {
			Kind  string
			Breed struct {
				Fur struct {
					Lift, Stray, Satin, Sleek float64
					Guard                     pelage.Guard
				}
			}
		}
	}
	read("canid", &dogs)
	if len(dogs.Profiles) < 2 {
		test.Fatalf("%d dogs", len(dogs.Profiles))
	}
	for _, dog := range dogs.Profiles {
		fur := dog.Breed.Fur
		if out := within(guideTo(test, assess.GuideFur), map[string]float64{"lift": fur.Lift,
			"stray": fur.Stray, "satin": fur.Satin, "sleek": fur.Sleek,
			"guard-share": fur.Guard.Share}); len(out) > 0 || fur.Lift == 0 {
			test.Errorf("%s: unusual %v, lift %v", dog.Kind, out, fur.Lift)
		}
	}
	var birds struct {
		Species map[string]struct {
			Figures map[string]struct{ Least float64 }
		}
	}
	read("bird", &birds)
	for _, name := range []string{"kea", "kea-young"} {
		figures := map[string]float64{}
		for key, one := range birds.Species[name].Figures {
			figures[key] = one.Least
		}
		if out := within(guideTo(test, assess.GuideParrot), figures); len(out) > 0 || figures["rim"] == 0 {
			test.Errorf("%s: unusual %v, rim %v", name, out, figures["rim"])
		}
	}
}

// TestAWaspsWingAndAPlasticDogAreRemarkedOn
//
//	tests: parrotGuide, furGuide, odd
//	behaviour: odd bar count, sleekness, guard share and lid figures each draw a hint with a value to try
//	anti-test of: TestTheBooksKeepToTheirGuides
//	ft:id=assess.pelage_guide.odd_ones_are_remarked_on
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAWaspsWingAndAPlasticDogAreRemarkedOn(test *testing.T) {
	for _, one := range []struct {
		family, key string
		value       float64
		hint        string
	}{{assess.GuideParrot, "bar-count", 3, "Try 7"}, {assess.GuideFur, "sleek", 1, "Try 0.36"},
		{assess.GuideFur, "guard-share", .25, "Try 0.05"},
		{assess.GuideCanid, "lids", 60, "Try 34"}} {
		part := seaPart()
		part.Specs = []assess.SeawornSpec{{Family: one.family, Where: one.family,
			Values: map[string]float64{one.key: one.value}}}
		if found := only(test, assess.CodeOddValue, asked(test, part)); !strings.Contains(found.Hint, one.hint) {
			test.Errorf("%s: %s", one.key, found.Hint)
		}
	}
}
