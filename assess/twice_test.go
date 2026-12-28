// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
)

// TestAPartDrawnTwiceIsSeen
//
//	tests: TwiceCriterion
//	behaviour: a block laid exactly on another is told of once, by the name of
//	the later of the two, though its faces are in another order; and the
//	showing check, which every vehicle is given, says so too
//	ft:id=assess.twice.seen
//	ft:role=correctness
//	ft:inputs=synthetic
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAPartDrawnTwiceIsSeen(t *testing.T) {
	first, again := block(1, 2, 3, .4, .5, .6), block(1, 2, 3, .4, .5, .6)
	for i, j := 0, len(again.Faces)-1; i < j; i, j = i+1, j-1 {
		again.Faces[i], again.Faces[j] = again.Faces[j], again.Faces[i]
	}
	found := looked(t, assess.TwiceCriterion, hull(), first, again)
	if len(found) != 1 || found[0].Code != assess.CodePartTwice ||
		found[0].PartPath != "p2" || !strings.Contains(found[0].Message, "p1") {
		t.Fatalf("found %v, want p2 on p1", found)
	}
	told := false
	for _, one := range looked(t, assess.ShowingCriterion, first, again) {
		told = told || one.Code == assess.CodePartTwice
	}
	if !told {
		t.Error("the showing check says nothing of it")
	}
}

// TestPartsThatOnlyMeetAreNotTwice
//
//	tests: TwiceCriterion
//	behaviour: nothing is said of a block beside another, one a millimetre
//	bigger round it, one that shares a side with it, or two unlike things that
//	fill the same box
//	anti-test of: TestAPartDrawnTwiceIsSeen
//	ft:id=assess.twice.quiet
//	ft:role=correctness
//	ft:inputs=synthetic
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestPartsThatOnlyMeetAreNotTwice(t *testing.T) {
	first := block(1, 2, 3, .4, .5, .6)
	wedge := block(1, 2, 3, .4, .5, .6)
	wedge.Faces = wedge.Faces[:len(wedge.Faces)-4] // two sides are gone
	for name, other := range map[string]assess.SolidPart{
		"beside":        block(1.4, 2, 3, .4, .5, .6),
		"round it":      block(1, 2, 3, .401, .501, .601),
		"shares a side": block(1, 2.05, 3, .4, .6, .6),
		"unlike":        wedge,
	} {
		if found := looked(t, assess.TwiceCriterion, first, other); len(found) > 0 {
			t.Errorf("%s: %s", name, found[0].Message)
		}
	}
}
