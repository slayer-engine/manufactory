// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
)

// waysAsked is what the animal ways guide says of one value.
func waysAsked(test *testing.T, key string, value float64) []string {
	test.Helper()
	part := seaPart()
	part.Specs = []assess.SeawornSpec{{Family: assess.GuideAnimalWays,
		Where: "way", Values: map[string]float64{key: value}}}
	var hints []string
	for _, one := range asked(test, part) {
		if one.Code == assess.CodeOddValue {
			hints = append(hints, one.Hint)
		}
	}
	return hints
}

// TestTheAnimalWaysGuideHoldsTogether
//
//	tests: animalWaysGuide
//	behaviour: every value a preset or a usual range gives is a key the guide
//	explains, and nothing the small dog's preset gives is called odd
//	ft:id=assess.ways_guide.holds_together
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheAnimalWaysGuideHoldsTogether(test *testing.T) {
	guide := guideTo(test, assess.GuideAnimalWays)
	if err := guide.Validate(); err != nil {
		test.Fatal(err)
	}
	known := map[string]bool{}
	for _, one := range guide.Params {
		known[one.Name] = one.Guidance != ""
	}
	for _, one := range guide.Usual {
		if !known[one.Key] || one.Good < one.Least || one.Good > one.Most {
			test.Errorf("what is usual of %s does not hold", one.Key)
		}
	}
	for _, preset := range guide.Presets {
		values, err := guide.Resolve(preset.Values)
		if err != nil {
			test.Fatal(err)
		}
		for key := range values {
			if value, ok := values[key].(float64); ok {
				for _, hint := range waysAsked(test, key, value) {
					test.Errorf("%s: %s: %s", preset.Name, key, hint)
				}
			}
		}
	}
}

// TestAStairForPeopleIsNoStairForADog is the anti-test: the ship's own spiral.
//
//	tests: animalWaysGuide
//	behaviour: a rise of .22, rails .30 apart and holes of .048 each draw
//	advice with a number to try
//	anti-test of: TestTheAnimalWaysGuideHoldsTogether
//	ft:id=assess.ways_guide.a_stair_for_people
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAStairForPeopleIsNoStairForADog(test *testing.T) {
	for key, value := range map[string]float64{"rise": .2206, "gap": .30,
		"hole": .048} {
		hints := waysAsked(test, key, value)
		if len(hints) != 1 || !strings.Contains(hints[0], "Try") {
			test.Errorf("%s of %g: %q", key, value, hints)
		}
	}
}
