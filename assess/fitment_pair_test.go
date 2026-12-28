// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
)

// shedOn is what is said of a shed, a floor with two walls on it, set down
// on a round hull with its floor's underside at a height.
func shedOn(test *testing.T, under float64) []sassess.Finding {
	test.Helper()
	shed := assess.Placed{Name: "shed", Parts: []sassess.PartRef{
		boxed("floor", block(0, under+.1, 0, 5, .2, 5)),
		boxed("wall#1", block(-2.4, under+1.7, 0, .2, 3, 5)),
		boxed("wall#2", block(2.4, under+1.7, 0, .2, 3, 5))}}
	hull := assess.Placed{Name: "boat", Parts: []sassess.PartRef{
		boxed("hull", roundHull(5.5, 40))}}
	found, err := assess.FitmentBetween(shed, hull)
	if err != nil {
		test.Fatal(err)
	}
	return found
}

// TestAModelSetDownOnAnotherIsNamedOnce
//
//	tests: FitmentBetween
//	behaviour: a shed floor resting on a round hull gives one finding that says to move the whole shed
//	ft:id=assess.fitment_pair.a_model_set_down_on_another_is_named_once
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAModelSetDownOnAnotherIsNamedOnce(test *testing.T) {
	found := only(test, assess.CodeFitmentGap, shedOn(test, -.1))
	if found.PartPath != "floor" {
		test.Errorf("names %s", found.PartPath)
	}
	for _, words := range []string{"shed is set down on boat",
		"4 square corners", "move shed", "down (-y)",
		"0.20 m thick", "flat floor was once laid"} {
		if !strings.Contains(found.Message+found.Hint, words) {
			test.Errorf("does not say %q: %s %s", words, found.Message,
				found.Hint)
		}
	}
}

// TestAModelClearOrSunkIsLeft
//
//	tests: FitmentBetween
//	behaviour: a shed held a metre over the hull, and one sunk until its corners are under the skin, both pass
//	anti-test of: TestAModelSetDownOnAnotherIsNamedOnce
//	ft:id=assess.fitment_pair.a_model_clear_or_sunk_is_left
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAModelClearOrSunkIsLeft(test *testing.T) {
	for name, under := range map[string]float64{"clear": 1, "sunk": -.65} {
		if found := shedOn(test, under); len(found) > 0 {
			test.Errorf("%s: %s", name, found[0].Message)
		}
	}
}
