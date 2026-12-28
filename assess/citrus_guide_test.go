// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/manufacture/plants/citrus"
	"github.com/slayer-engine/scrith/maths"
)

// TestTheCitrusAndRoomGuidesSayTheirKeys
//
//	tests: citrusGuide, roomGuide
//	behaviour: both guides are found by name, and every value a preset or a
//	usual range gives is a key the guide explains
//	ft:id=assess.citrus_guide.guides_say_their_keys
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheCitrusAndRoomGuidesSayTheirKeys(t *testing.T) {
	for _, family := range []string{assess.GuideCitrus, assess.GuideRoom} {
		guide, err := assess.GuideTo(family)
		if err != nil {
			t.Fatal(err)
		}
		known := map[string]bool{}
		for _, one := range guide.Params {
			known[one.Name] = one.Guidance != ""
		}
		for _, preset := range guide.Presets {
			for key := range preset.Values {
				if !known[key] {
					t.Errorf("%s: %s gives %s, which is not explained",
						family, preset.Name, key)
				}
			}
		}
		for _, one := range guide.Usual {
			if !known[one.Key] || one.Good < one.Least || one.Good > one.Most {
				t.Errorf("%s: what is usual of %s does not hold", family,
					one.Key)
			}
		}
	}
}

// TestAGuideNobodyWroteIsRefused
//
//	tests: GuideTo
//	behaviour: a family with no guide is an error
//	anti-test of: TestTheCitrusAndRoomGuidesSayTheirKeys
//	ft:id=assess.citrus_guide.a_guide_nobody_wrote
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAGuideNobodyWroteIsRefused(t *testing.T) {
	if _, err := assess.GuideTo("topiary"); err == nil {
		t.Error("there is a guide to topiary")
	}
}

// ringOfLeaves is a tree that is one row of leaves round nothing, with a lemon
// pinned in the air.
func ringOfLeaves() citrus.Stand {
	stand := citrus.Stand{Wood: [][2]maths.Vec{{{}, maths.V(0, 1, 0)}},
		Hung: []maths.Vec{maths.V(.4, 1, 0)}}
	for i := range 24 {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / 24)
		stand.Leaves = append(stand.Leaves, citrus.Pose{
			Base:  maths.V(.3*cos, 1+.002*float64(i%2), .3*sin),
			Along: maths.V(cos, .2, sin)})
	}
	return stand
}

// TestABuiltTreeIsToldWhatIsWrong
//
//	tests: CrownFindings
//	behaviour: leaves in one ring with a lemon in the air are four findings,
//	each with something to do
//	ft:id=assess.citrus_guide.a_built_tree_is_told
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABuiltTreeIsToldWhatIsWrong(t *testing.T) {
	found := assess.CrownFindings("tree", ringOfLeaves())
	if len(found) != 4 {
		t.Errorf("%d findings, want four", len(found))
	}
	for _, one := range found {
		if one.Hint == "" || !strings.HasPrefix(one.Message, one.Code) {
			t.Errorf("%s says %q and hints %q", one.Code, one.Message,
				one.Hint)
		}
	}
}

// TestAGrownTreeIsToldNothing
//
//	tests: CrownFindings
//	behaviour: the book's lemon has no findings
//	anti-test of: TestABuiltTreeIsToldWhatIsWrong
//	ft:id=assess.citrus_guide.a_grown_tree_is_told_nothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAGrownTreeIsToldNothing(t *testing.T) {
	book, err := citrus.Read(citrus.BookName, citrus.Embedded())
	if err != nil {
		t.Fatal(err)
	}
	row, _ := book.Get("citrus-limon")
	stand, err := citrus.StandOf(row, 3)
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range assess.CrownFindings("tree", stand) {
		t.Errorf("a grown tree is told: %s", one.Message)
	}
}
