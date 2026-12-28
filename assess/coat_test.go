// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"context"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/manufacture/clothing"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// slab is a square of cloth facing +Z, a metre out from the middle line by
// the depth given, or a button-sized one when half is small.
func slab(test *testing.T, z, half float64) *mesh.Mesh {
	test.Helper()
	made, err := mesh.New([]maths.Vec{maths.V(-half, -half, z), maths.V(half, -half, z),
		maths.V(half, half, z), maths.V(-half, half, z)},
		[][3]int{{0, 1, 2}, {0, 2, 3}}, nil, false)
	if err != nil {
		test.Fatal(err)
	}
	return made
}

// flatCoat is one place of skin, cloth at gap from it, and a button on it.
func flatCoat(test *testing.T, gap float64) assess.CoatPart {
	return assess.CoatPart{
		Skin:    []assess.Place{{At: maths.V(0, 0, 0), Out: maths.ZAxis}},
		Cloth:   []*mesh.Mesh{slab(test, gap, .2)},
		Buttons: []*mesh.Mesh{slab(test, gap+.001, .016)},
		Coat:    clothing.DefaultPeacoat(),
	}
}

// coatAsked assesses one coat.
func coatAsked(test *testing.T, part assess.CoatPart) []sassess.Finding {
	test.Helper()
	suite, err := assess.CoatSuite()
	if err != nil {
		test.Fatal(err)
	}
	subject, err := assess.SubjectFromParts("a coat", []sassess.PartRef{{Path: "coat", Value: part,
		Bounds: maths.NewBox(maths.V(-1, -1, -1), maths.V(1, 1, 1))}})
	if err != nil {
		test.Fatal(err)
	}
	report, err := suite.Assess(context.Background(), subject)
	if err != nil {
		test.Fatal(err)
	}
	return report.Findings()
}

// TestASoundCoatHasNoFindings
//
//	tests: CoatSuite
//	behaviour: cloth with room over the skin and its button on it is left alone
//	ft:id=assess.coat.a_sound_coat_has_no_findings
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestASoundCoatHasNoFindings(test *testing.T) {
	if found := coatAsked(test, flatCoat(test, .012)); len(found) != 0 {
		test.Fatalf("%+v", found)
	}
}

// TestSkinThroughTheCoatIsFound
//
//	tests: CoatSuite, fitted
//	behaviour: skin standing outside its cloth is a violation with a clearance to set
//	anti-test of: TestASoundCoatHasNoFindings
//	ft:id=assess.coat.skin_through_the_coat_is_found
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestSkinThroughTheCoatIsFound(test *testing.T) {
	found := coatAsked(test, flatCoat(test, -.01))
	one := only(test, assess.CodeSkinThrough, found)
	if one.Severity != sassess.SeverityViolation || !strings.Contains(one.Hint, "set clearance: 0.022") {
		test.Fatalf("%+v", one)
	}
}

// TestTightClothIsFound
//
//	tests: CoatSuite, roomy
//	behaviour: cloth a millimetre from the skin is called tight
//	anti-test of: TestARoomyCoatIsNotTight
//	ft:id=assess.coat.tight_cloth_is_found
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTightClothIsFound(test *testing.T) {
	one := only(test, assess.CodeCoatTight, coatAsked(test, flatCoat(test, .001)))
	if !strings.Contains(one.Hint, "clearance: 0.016") {
		test.Fatal(one.Hint)
	}
}

// TestARoomyCoatIsNotTight
//
//	tests: CoatSuite, roomy
//	behaviour: cloth five millimetres from the skin is neither tight nor loose
//	ft:id=assess.coat.a_roomy_coat_is_not_tight
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestARoomyCoatIsNotTight(test *testing.T) {
	if found := coatAsked(test, flatCoat(test, .005)); len(found) != 0 {
		test.Fatalf("%+v", found)
	}
}

// TestATentIsCalledLoose
//
//	tests: CoatSuite, roomy
//	behaviour: cloth a tenth of a metre off the skin is called loose
//	anti-test of: TestARoomyCoatIsNotTight
//	ft:id=assess.coat.a_tent_is_called_loose
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestATentIsCalledLoose(test *testing.T) {
	only(test, assess.CodeCoatLoose, coatAsked(test, flatCoat(test, .1)))
}

// TestAFloatingButtonIsFound
//
//	tests: CoatSuite, buttoned
//	behaviour: a button three centimetres off its cloth is found
//	anti-test of: TestASoundCoatHasNoFindings
//	ft:id=assess.coat.a_floating_button_is_found
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAFloatingButtonIsFound(test *testing.T) {
	part := flatCoat(test, .012)
	part.Buttons = []*mesh.Mesh{slab(test, .042, .016)}
	only(test, assess.CodeButtonOff, coatAsked(test, part))
}

// TestAThinCoatIsCalledOdd
//
//	tests: CoatSuite, oddCoat
//	behaviour: a one millimetre cloth is called odd, with melton's own value
//	anti-test of: TestASoundCoatHasNoFindings
//	ft:id=assess.coat.a_thin_coat_is_called_odd
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAThinCoatIsCalledOdd(test *testing.T) {
	part := flatCoat(test, .012)
	part.Coat.Thickness = .001
	one := only(test, assess.CodeOddValue, coatAsked(test, part))
	if !strings.Contains(one.Hint, "Set thickness: 0.005") {
		test.Fatal(one.Hint)
	}
}

// TestThingsWithNoCoatAreRefused
//
//	tests: CoatSubject
//	behaviour: nothing worn is not a subject
//	anti-test of: TestTheMadeCoatFitsItsWearer
//	ft:id=assess.coat.things_with_no_coat_are_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestThingsWithNoCoatAreRefused(test *testing.T) {
	if _, err := assess.CoatSubject(nil, clothing.DefaultPeacoat()); err == nil {
		test.Fatal("a coat of nothing was taken")
	}
}
