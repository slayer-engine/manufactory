// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
)

// lining is a tub, as a box, so wide and high about a middle height, in a
// body 1 wide and 1 high that stands from 0 to 1, 4 long.
func lining(test *testing.T, middle, wide, high float64) []string {
	test.Helper()
	tub := block(0, middle, 0, wide, high, 1.5)
	tub.Cockpit = true
	var hints []string
	for _, one := range foundBy(test, assess.LiningCriterion,
		model(test, block(0, .5, 0, 1, 1, 4), tub)) {
		if one.Code != assess.CodeLiningThrough || one.PartPath != "p1" {
			test.Errorf("found %s on %s", one.Code, one.PartPath)
		}
		hints = append(hints, one.Hint)
	}
	return hints
}

// TestATubWiderThanItsBodyShowsThrough
//
//	tests: LiningCriterion
//	behaviour: a tub that stands a centimetre out of the body's sides is
//	reported, and is told to come in; one that goes a centimetre through
//	the belly is told to come up
//	ft:id=assess.lining.through
//	ft:role=correctness
//	ft:inputs=synthetic
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestATubWiderThanItsBodyShowsThrough(t *testing.T) {
	for word, hints := range map[string][]string{
		"how far out": lining(t, .5, 1.02, .8),
		"how low":     lining(t, .395, .9, .81),
	} {
		if len(hints) != 1 || !strings.Contains(hints[0], word) {
			t.Errorf("hints %q, want one with %q", hints, word)
		}
	}
}

// TestATubInItsBodyIsQuiet
//
//	tests: LiningCriterion
//	behaviour: nothing is said of a tub inside its body, of one whose rim
//	stands up out of the top, or of one with a rail over the strip that
//	would show
//	anti-test of: TestATubWiderThanItsBodyShowsThrough
//	ft:id=assess.lining.quiet
//	ft:role=correctness
//	ft:inputs=synthetic
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestATubInItsBodyIsQuiet(t *testing.T) {
	if hints := lining(t, .5, .9, .8); len(hints) > 0 {
		t.Errorf("inside: %q", hints)
	}
	if hints := lining(t, .65, .9, .8); len(hints) > 0 {
		t.Errorf("a rim: %q", hints)
	}
	tub := block(0, .395, 0, .9, .81, 1.5)
	tub.Cockpit = true
	tray := block(0, -.01, 0, 1, .05, 4)
	found := foundBy(t, assess.LiningCriterion,
		model(t, block(0, .5, 0, 1, 1, 4), tub, tray))
	if len(found) > 0 {
		t.Errorf("over a tray: %s", found[0].Message)
	}
}
