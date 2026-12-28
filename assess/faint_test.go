// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"context"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// lettered is what the faint check says of three strokes on a red band across
// the tail of a car 4.2 metres long, its paint far brighter than the band.
func lettered(test *testing.T, name string, bright,
	wide float64) []sassess.Finding {
	test.Helper()
	at := func(path string, low, high maths.Vec, part assess.LookPart) sassess.PartRef {
		part.Faces = cube(low, high)
		return sassess.PartRef{Path: path, Bounds: maths.NewBox(low, high),
			Value: part}
	}
	refs := []sassess.PartRef{
		at("body/shell", maths.V(-.9, .2, -2.1), maths.V(.9, 1, 2.1),
			assess.LookPart{Glossy: true, Bright: .5}),
		at("lamp/band", maths.V(-.7, .6, 2.1), maths.V(.7, .75, 2.11),
			assess.LookPart{Mark: true, Bright: .09,
				Tint: maths.V(.94, .03, .03)})}
	for i := range 3 {
		x := .04 * float64(i)
		refs = append(refs, at(name, maths.V(x, .66, 2.11),
			maths.V(x+max(wide, .03), .70, 2.115), assess.LookPart{Mark: true,
				Bright: bright, Wide: wide,
				Tint: maths.V(.55, .35, .10)}))
	}
	subject, err := assess.SubjectFromParts("a car", refs)
	if err != nil {
		test.Fatal(err)
	}
	criterion, err := assess.FaintCriterion()
	if err != nil {
		test.Fatal(err)
	}
	found, err := criterion.Assess(context.Background(), subject)
	if err != nil {
		test.Fatal(err)
	}
	return found
}

// TestLetteringLikeItsGroundIsNamed
//
//	tests: FaintCriterion
//	behaviour: badge lettering as dim as the band behind it is reported with the brightness it needs
//	ft:id=assess.faint.lettering_like_its_ground_is_named
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestLetteringLikeItsGroundIsNamed(test *testing.T) {
	found := only(test, assess.CodeMarkFaint, lettered(test, "badge/p", .07, .006))
	for _, words := range []string{"the badge at", "its brightness is 0.07",
		"lies on is 0.09", "darker than 0.04, or brighter than 0.16"} {
		if !strings.Contains(found.Message+found.Hint, words) {
			test.Errorf("does not say %q: %s %s", words, found.Message,
				found.Hint)
		}
	}
}

// TestLetteringTooThinIsNamed
//
//	tests: FaintCriterion
//	behaviour: black letters drawn 3.5 mm wide on a car of 4.2 metres are named, with the width to give them
//	ft:id=assess.faint.lettering_too_thin_is_named
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestLetteringTooThinIsNamed(test *testing.T) {
	found := only(test, assess.CodeMarkFaint, lettered(test, "badge/p", .02,
		.0035))
	if !strings.Contains(found.Hint, "Set wide: 0.0040 or more") {
		test.Error(found.Hint)
	}
}

// TestLetteringThatCanBeReadIsLeft
//
//	tests: FaintCriterion
//	behaviour: dark or white letters, a gold patch and faint lens ribs are not reported as hard to read
//	anti-test of: TestLetteringLikeItsGroundIsNamed
//	ft:id=assess.faint.lettering_that_can_be_read_is_left
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestLetteringThatCanBeReadIsLeft(test *testing.T) {
	for name, one := range map[string]struct {
		path         string
		bright, wide float64
	}{"black": {"badge/p", .02, .006}, "white": {"badge/p", .8, .006},
		"a gold patch": {"badge/crest", .09, 0},
		"ribs":         {"lamp/rib", .09, .002}} {
		if found := lettered(test, one.path, one.bright, one.wide); len(found) > 0 {
			test.Errorf("%s: %s", name, found[0].Message)
		}
	}
}
