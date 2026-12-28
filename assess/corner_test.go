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

// flankRails are an upright flank, a sill and a floor, two metres long.
func flankRails(sill maths.Vec, edge bool) []assess.SkinLine {
	line := func(name string, x, y float64) assess.SkinLine {
		return assess.SkinLine{Name: name, Points: []maths.Vec{
			maths.V(x, y, -1), maths.V(x, y, 0), maths.V(x, y, 1)}}
	}
	made := []assess.SkinLine{line("waist", .8, .6), line("sill", sill.X, sill.Y),
		line("floor", 0, .2)}
	made[1].Edge = edge
	return made
}

// corners is what the corner check says of a body of these rails.
func corners(test *testing.T, glossy bool,
	lines []assess.SkinLine) []sassess.Finding {
	test.Helper()
	subject, err := assess.SubjectFromParts("a body", []sassess.PartRef{{
		Path: "body/shell", Value: assess.LookPart{Glossy: glossy,
			Lines: lines}}})
	if err != nil {
		test.Fatal(err)
	}
	criterion, err := assess.CornerCriterion()
	if err != nil {
		test.Fatal(err)
	}
	found, err := criterion.Assess(context.Background(), subject)
	if err != nil {
		test.Fatal(err)
	}
	return found
}

// TestAPaintedKnifeEdgeIsNamed
//
//	tests: CornerCriterion
//	behaviour: a hard painted corner is reported at 90 degrees, with the new rails that would ease it
//	ft:id=assess.corner.a_painted_knife_edge_is_named
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAPaintedKnifeEdgeIsNamed(test *testing.T) {
	found := only(test, assess.CodeCornerHard, corners(test, true,
		flankRails(maths.V(.8, .2, 0), true)))
	if math.Abs(found.Measurement.Measured-90) > 1e-9 {
		test.Errorf("turns %v degrees", found.Measurement.Measured)
	}
	for _, words := range []string{"rail sill", "name: sill,",
		"[0.000,0.800,0.220]", "name: sill-under,", "[0.000,0.780,0.200]",
		"name: sill-floor,", "[0.000,0.740,0.200]"} {
		if !strings.Contains(found.Message+found.Hint, words) {
			test.Errorf("does not say %q: %s", words, found.Hint)
		}
	}
}

// TestASoftOrShallowOrUnpaintedCornerIsLeft
//
//	tests: CornerCriterion
//	behaviour: no edge, no paint, a thin lip or a 30 degree crease each raise no corner finding
//	anti-test of: TestAPaintedKnifeEdgeIsNamed
//	ft:id=assess.corner.a_soft_or_shallow_or_unpainted_corner_is_left
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASoftOrShallowOrUnpaintedCornerIsLeft(test *testing.T) {
	square := maths.V(.8, .2, 0)
	if found := corners(test, true, flankRails(square, false)); len(found) > 0 {
		test.Errorf("no edge asked for: %+v", found)
	}
	if found := corners(test, false, flankRails(square, true)); len(found) > 0 {
		test.Errorf("not painted: %+v", found)
	}
	// a wing 2 cm thick, its lip hanging at the sill
	sheet := flankRails(square, true)
	for i := range sheet[2].Points {
		sheet[2].Points[i] = square.Add(maths.V(-.02, 0, float64(i)-1))
	}
	if found := corners(test, true, sheet); len(found) > 0 {
		test.Errorf("a sheet: %+v", found)
	}
	// halfway down the slope from waist to floor, pushed out a little
	if found := corners(test, true, flankRails(maths.V(.45, .48, 0),
		true)); len(found) > 0 {
		test.Errorf("a crease: %+v", found)
	}
}

// TestTheTwoRailsForACornerDoNotCross
//
//	tests: CornerCriterion
//	behaviour: a rail only 6 mm away limits how far the new rail goes, so the two do not cross
//	ft:id=assess.corner.the_two_rails_for_a_corner_do_not_cross
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheTwoRailsForACornerDoNotCross(test *testing.T) {
	lines := flankRails(maths.V(.8, .2, 0), true)
	lines[0].Points[0] = maths.V(.8, .206, -1)
	found := only(test, assess.CodeCornerHard, corners(test, true, lines))
	if !strings.Contains(found.Hint, "[-1.000,0.800,0.202]") {
		test.Error(found.Hint)
	}
}
