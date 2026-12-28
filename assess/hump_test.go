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

// roofed is a roof between a middle rail at 1.30 and an edge rail half a
// metre out at 1.26, its height at each share of the way out given.
func roofed(high func(share float64) float64) assess.LookPart {
	made := assess.LookPart{Glossy: true}
	for _, one := range []struct {
		name  string
		x, up float64
	}{{"top", 0, 1.30}, {"roof-edge", .5, 1.26}} {
		made.Lines = append(made.Lines, assess.SkinLine{Name: one.name,
			Points: []maths.Vec{maths.V(one.x, one.up, -1),
				maths.V(one.x, one.up, 1)}})
	}
	for z := -1.0; z <= 1; z += .25 {
		var row []maths.Vec
		for i := range 11 {
			share := float64(i) / 10
			row = append(row, maths.V(.5*share, high(share), z))
		}
		made.Deck = append(made.Deck, row)
	}
	return made
}

// humps is what the hump check says of one body.
func humps(test *testing.T, part assess.LookPart) []sassess.Finding {
	test.Helper()
	subject, err := assess.SubjectFromParts("a body", []sassess.PartRef{{
		Path: "body/shell", Value: part}})
	if err != nil {
		test.Fatal(err)
	}
	criterion, err := assess.HumpCriterion()
	if err != nil {
		test.Fatal(err)
	}
	found, err := criterion.Assess(context.Background(), subject)
	if err != nil {
		test.Fatal(err)
	}
	return found
}

// TestAValleyDownTheRoofIsNamed
//
//	tests: HumpCriterion
//	behaviour: a roof that swells 17 mm between its middle and its edge is named, with the rail to add
//	ft:id=assess.hump.a_valley_down_the_roof_is_named
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAValleyDownTheRoofIsNamed(test *testing.T) {
	found := only(test, assess.CodeHump, humps(test, roofed(
		func(share float64) float64 {
			return 1.30 - .04*share + .037*math.Sin(math.Pi*share)
		})))
	if rise := found.Measurement.Measured; math.Abs(rise-.0192) > .0005 {
		test.Errorf("rises %.4f", rise)
	}
	for _, words := range []string{"between top and roof-edge",
		"- {name: top-dome, points: [[-1.000,0.250,1.290]", "from along -1.00 to 1.00"} {
		if !strings.Contains(found.Message+found.Hint, words) {
			test.Errorf("does not say %q: %s %s", words, found.Message,
				found.Hint)
		}
	}
}

// TestADomeOrAFlatRoofIsLeft
//
//	tests: HumpCriterion
//	behaviour: a dome, a roof straight across and one that swells 4 mm all pass
//	anti-test of: TestAValleyDownTheRoofIsNamed
//	ft:id=assess.hump.a_dome_or_a_flat_roof_is_left
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestADomeOrAFlatRoofIsLeft(test *testing.T) {
	for name, high := range map[string]func(float64) float64{
		"a dome":   func(share float64) float64 { return 1.30 - .04*share*share },
		"straight": func(share float64) float64 { return 1.30 - .04*share },
		"a swell": func(share float64) float64 {
			return 1.30 - .04*share*share + .008*math.Sin(math.Pi*share)
		},
	} {
		if found := humps(test, roofed(high)); len(found) > 0 {
			test.Errorf("%s: %s", name, found[0].Message)
		}
	}
}
