// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// floored is what the sag check says of a floor .8 m wide each side, held at
// .2 by its rails, that hangs so far below them half way out.
func floored(test *testing.T, drop float64) []sassess.Finding {
	test.Helper()
	return floorWith(test, drop, 0)
}

// floorWith is the same with a leg past the last rail, that goes so far down.
func floorWith(test *testing.T, drop, leg float64) []sassess.Finding {
	test.Helper()
	part := assess.LookPart{Glossy: true,
		Lines: flankRails(maths.V(.8, .2, 0), false)}
	for z := -1.0; z <= 1; z += .25 {
		var row []maths.Vec
		for i := range 11 {
			share := float64(i) / 10
			row = append(row, maths.V(.8*share,
				.2-drop*math.Sin(math.Pi*share), z))
		}
		if leg > 0 {
			row = append(row, maths.V(.9, .2-leg, z), maths.V(1, .2, z))
		}
		part.Keel = append(part.Keel, row)
	}
	subject, err := assess.SubjectFromParts("a body", []sassess.PartRef{{
		Path: "body/shell", Value: part}})
	if err != nil {
		test.Fatal(err)
	}
	criterion, err := assess.SagCriterion()
	if err != nil {
		test.Fatal(err)
	}
	found, err := criterion.Assess(context.Background(), subject)
	if err != nil {
		test.Fatal(err)
	}
	return found
}

// TestAFloorThatHangsBelowItsRailsIsNamed
//
//	tests: SagCriterion
//	behaviour: a floor 7 cm under its rails is named, with the rail that holds it, whole
//	ft:id=assess.sag.a_floor_that_hangs_below_its_rails_is_named
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAFloorThatHangsBelowItsRailsIsNamed(test *testing.T) {
	found := only(test, assess.CodeSag, floored(test, .07))
	for _, words := range []string{"70 mm below", "between sill and floor",
		"- {name: sill-hold, points: [[-1.000,0.760,0.200]"} {
		if !strings.Contains(found.Message+found.Hint, words) {
			test.Errorf("does not say %q: %s %s", words, found.Message,
				found.Hint)
		}
	}
}

// TestALevelFloorIsLeft
//
//	tests: SagCriterion
//	behaviour: a level floor, one that hangs 5 mm, one that arches up and a hoop with its legs down all pass
//	anti-test of: TestAFloorThatHangsBelowItsRailsIsNamed
//	ft:id=assess.sag.a_level_floor_is_left
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALevelFloorIsLeft(test *testing.T) {
	for _, drop := range []float64{0, .005, -.05} {
		if found := floored(test, drop); len(found) > 0 {
			test.Errorf("%v: %s", drop, found[0].Message)
		}
	}
	if found := floorWith(test, 0, .3); len(found) > 0 {
		test.Errorf("a hoop: %s", found[0].Message)
	}
}
