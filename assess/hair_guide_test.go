// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"strings"
	"testing"

	"github.com/janearc/puzzlemouth/yamlfile"
	"github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/bioforms/barber"
	sassess "github.com/slayer-engine/scrith/assess"
)

// wearing is the hair a preset's values ask for.
func wearing(values sassess.SpecValues) barber.Wear {
	word := func(name string) string {
		text, _ := values[name].(string)
		return text
	}
	return barber.Wear{Cut: word("cut"), Worn: word("worn"),
		Texture: word("texture"), Parting: word("parting"), Colour: word("colour"),
		Length: values.Float("length", 0), Grown: values.Float("grown", 0)}
}

// TestTheHairGuidesExampleLoads
//
//	tests: hairGuide
//	behaviour: the line the guide gives as an example reads as somebody's hair,
//	  and so does every preset
//	ft:id=assess.hair_guide.the_hair_guides_example_loads
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheHairGuidesExampleLoads(t *testing.T) {
	guide := guided(t, assess.GuideHair)
	if !strings.Contains(guide.Summary, assess.HairExample) {
		t.Error("the guide does not give its example")
	}
	var person struct {
		Hair barber.Wear `yaml:"hair"`
	}
	if err := yamlfile.Read("example", []byte(assess.HairExample), &person); err != nil {
		t.Fatal(err)
	}
	if err := person.Hair.Check(); err != nil || person.Hair.Cut == "" {
		t.Errorf("the example is %+v: %v", person.Hair, err)
	}
	for _, preset := range guide.Presets {
		if err := wearing(preset.Values).Check(); err != nil {
			t.Errorf("%s: %v", preset.Name, err)
		}
	}
}

// TestTheHairGuideNamesEveryCutAndFault
//
//	tests: hairGuide
//	behaviour: a cut in the barber's book, or a fault the barber finds, that the
//	  guide does not teach is a mistake
//	anti-test of: TestTheHairGuidesExampleLoads
//	ft:id=assess.hair_guide.the_hair_guide_names_every_cut_and_fault
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheHairGuideNamesEveryCutAndFault(t *testing.T) {
	guide := guided(t, assess.GuideHair)
	all, err := barber.AllWords()
	if err != nil {
		t.Fatal(err)
	}
	shown := map[string]bool{}
	for _, preset := range guide.Presets {
		shown[wearing(preset.Values).Cut] = true
	}
	for _, cut := range all.Cuts {
		if !strings.Contains(guide.Summary, cut.Says) || !shown[cut.Name] {
			t.Errorf("the guide does not teach a %s, or shows none", cut.Name)
		}
	}
	for _, fault := range barber.AllFaults() {
		if !strings.Contains(guide.Summary, fault.Mend) {
			t.Errorf("the guide does not say how to mend %s", fault.Name)
		}
	}
	if err := (barber.Wear{Cut: "wolf", Worn: "wolf"}).Check(); err == nil {
		t.Error("a cut is taken for a way of wearing one")
	}
}
