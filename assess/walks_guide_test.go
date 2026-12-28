// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/manufacture"
)

// TestTheWalksExampleIsAWalk
//
//	tests: walksGuide, WalksExample, manufacture.CanidProfiles.CanidWay
//	behaviour: the example in the guide is a book of two dogs whose walks have no faults, and it is shown
//	ft:id=assess.walks_guide.example_is_a_walk
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheWalksExampleIsAWalk(test *testing.T) {
	guide := guideTo(test, assess.GuideWalks)
	if !strings.Contains(guide.Summary, assess.WalksExample) {
		test.Error("the guide does not show its example")
	}
	for _, word := range []string{"look", "listen", "shake", "wag", "sit", "lie",
		"sniff", "bow", "skid", "foot-slides", "foot-floats", "leg-too-short",
		"in-step", "through-another", "turns-too-tight"} {
		if !strings.Contains(guide.Summary, word) {
			test.Errorf("the guide does not say %s", word)
		}
	}
	book, err := manufacture.ReadCanidProfiles("walks.yaml", []byte(assess.WalksExample))
	if err != nil {
		test.Fatal(err)
	}
	for _, name := range []string{"first", "second"} {
		way, err := book.CanidWay(name)
		if err != nil {
			test.Fatal(err)
		}
		faults, err := way.Faults()
		if err != nil {
			test.Fatal(err)
		}
		for _, fault := range faults {
			test.Errorf("%s: %s from %.2f s: %s", name, fault.Code, fault.From,
				fault.Said)
		}
	}
}

// TestTheCarefulExampleIsAWalk
//
//	tests: walksGuide, CarefulExample
//	behaviour: the careful example lifts one foot at a time without faults, and not once its act is removed
//	ft:id=assess.walks_guide.careful_example
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=its own second half is the way without the act
//	added: 2026-12-24
func TestTheCarefulExampleIsAWalk(test *testing.T) {
	guide := guideTo(test, assess.GuideWalks)
	for _, word := range []string{assess.CarefulExample, "careful", "step",
		"toward", "ride", "two steps"} {
		if !strings.Contains(guide.Summary, word) {
			test.Errorf("the guide does not say %s", word)
		}
	}
	act := "      acts: [{act: careful, at: 0, for: 17}]\n"
	for raw, careful := range map[string]bool{assess.CarefulExample: true,
		strings.Replace(assess.CarefulExample, act, "", 1): false} {
		book, err := manufacture.ReadCanidProfiles("walks.yaml", []byte(raw))
		if err != nil {
			test.Fatal(err)
		}
		way, err := book.CanidWay("careful-one")
		if err != nil {
			test.Fatal(err)
		}
		if most := way.Aloft(1, 16); (most == 1) != careful {
			test.Errorf("careful is %v, and %d feet are up at once", careful, most)
		}
		faults, err := way.Faults()
		if err != nil {
			test.Fatal(err)
		}
		if careful && len(faults) > 0 {
			test.Errorf("careful, and still: %s", faults[0].Said)
		}
	}
}

// TestACarouselIsRemarkedOn is the anti-test: a walk far from what the guide
// calls usual, and a species that is no walk.
//
//	tests: walksGuide, manufacture.CanidProfiles.CanidWay
//	behaviour: ears that never move draw advice with a number to try, and a dog in one pose has no way to ask for
//	anti-test of: TestTheWalksExampleIsAWalk
//	ft:id=assess.walks_guide.odd_ones_are_remarked_on
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestACarouselIsRemarkedOn(test *testing.T) {
	part := seaPart()
	part.Specs = []assess.SeawornSpec{{Family: assess.GuideWalks, Where: "walks",
		Values: map[string]float64{"listens": 0}}}
	if found := only(test, assess.CodeOddValue, asked(test, part)); !strings.Contains(found.Hint, "Try 15") {
		test.Errorf("still ears: %s", found.Hint)
	}
	file, raw, err := manufacture.EmbeddedAnimalBook("canid")
	if err != nil {
		test.Fatal(err)
	}
	book, err := manufacture.ReadCanidProfiles(file, raw)
	if err != nil {
		test.Fatal(err)
	}
	if _, err := book.CanidWay("miniature-pinscher-red"); err == nil {
		test.Error("a dog in one pose has a way")
	}
}
