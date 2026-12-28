// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"context"
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// cutClean is what the torn check says of a cube two metres across, stood
// five metres along, with these faces more.
func cutClean(test *testing.T, more ...[3]maths.Vec) []sassess.Finding {
	test.Helper()
	whole := maths.NewBox(maths.V(-1, -1, -1), maths.V(1, 1, 1))
	part := assess.HoledPart{Whole: whole,
		At: maths.NewSubspace(maths.V(0, 0, 5),
			maths.Rotation(maths.YAxis, 0), 1),
		Faces: append(cube(whole.Min, whole.Max), more...)}
	subject, err := assess.SubjectFromParts("a wheel", []sassess.PartRef{{
		Path: "wheel/rim", Bounds: whole, Value: part}})
	if err != nil {
		test.Fatal(err)
	}
	criterion, err := assess.TornCriterion()
	if err != nil {
		test.Fatal(err)
	}
	found, err := criterion.Assess(context.Background(), subject)
	if err != nil {
		test.Fatal(err)
	}
	return found
}

// TestASplinterOfACutIsNamed
//
//	tests: TornCriterion
//	behaviour: a hair of skin 6 cm outside the body it was cut from is named,
//	with how far and where it stands
//	ft:id=assess.torn.a_splinter_is_named
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASplinterOfACutIsNamed(test *testing.T) {
	found := only(test, assess.CodeOpeningTorn, cutClean(test,
		[3]maths.Vec{maths.V(0, 0, 1), maths.V(0, .001, 1),
			maths.V(0, 0, 1.06)}))
	if past := found.Measurement.Measured; math.Abs(past-.06) > 1e-9 {
		test.Errorf("stands %.4f out, want 0.06", past)
	}
	if at := found.Region.Focus; !at.Near(maths.V(0, 0, 6.06), 1e-9) {
		test.Errorf("is at %v, want 6.06 along", at)
	}
}

// TestAnEdgeTurnedInIsNoSplinter
//
//	tests: TornCriterion
//	behaviour: skin inside the body, as a hole's turned-in edge, is not named
//	anti-test of: TestASplinterOfACutIsNamed
//	ft:id=assess.torn.an_edge_turned_in
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAnEdgeTurnedInIsNoSplinter(test *testing.T) {
	found := cutClean(test, [3]maths.Vec{maths.V(.5, 0, 1),
		maths.V(.5, .1, 1), maths.V(.5, 0, 0)})
	if len(found) != 0 {
		test.Errorf("%s", found[0].Message)
	}
}
