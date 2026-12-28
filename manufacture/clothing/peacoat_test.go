// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package clothing_test

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/primates"
	"github.com/slayer-engine/manufactory/manufacture/clothing"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// sailor is the posed adult male.
func sailor(test *testing.T) *primates.HumanPose {
	test.Helper()
	made, err := primates.Study{Male: true, BareScalp: true}.Make(1, primates.Gaze{})
	if err != nil {
		test.Fatal(err)
	}
	return made.Pose
}

// TestACoatHasEightButtonsAndClosedCloth
//
//	tests: Peacoat.Dress
//	behaviour: eight brass buttons in two columns, and every piece a closed skin
//	ft:id=manufacture.clothing.eight_buttons_and_closed_cloth
//	ft:role=correctness
//	ft:inputs=seeded-rng:1
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestACoatHasEightButtonsAndClosedCloth(test *testing.T) {
	worn, err := clothing.DefaultPeacoat().Dress(sailor(test))
	if err != nil {
		test.Fatal(err)
	}
	left, right := 0, 0
	for _, one := range worn {
		shape, ok := one.Shape.(*mesh.Mesh)
		if !ok || !shape.Closed() {
			test.Fatalf("%s is not a closed mesh", one.Material.Name)
		}
		if one.Material.Name != clothing.BrassName {
			continue
		}
		box := shape.Bounds()
		if wide := box.Max.X - box.Min.X; wide < .028 || wide > .034 {
			test.Errorf("a button is %.3f m across", wide)
		}
		if box.Min.X > 0 {
			left++
		} else if box.Max.X < 0 {
			right++
		}
	}
	if left != 4 || right != 4 {
		test.Fatalf("%d buttons on the left and %d on the right", left, right)
	}
}

// TestNoPoseIsNoCoat
//
//	tests: Peacoat.Dress
//	behaviour: a missing pose and a cloth of no thickness are refused
//	anti-test of: TestACoatHasEightButtonsAndClosedCloth
//	ft:id=manufacture.clothing.no_pose_is_no_coat
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestNoPoseIsNoCoat(test *testing.T) {
	if _, err := clothing.DefaultPeacoat().Dress(nil); !errors.Is(err, clothing.ErrCoat) {
		test.Fatalf("no pose: %v", err)
	}
	thin := clothing.DefaultPeacoat()
	thin.Thickness = 0
	if _, err := thin.Dress(sailor(test)); !errors.Is(err, clothing.ErrCoat) {
		test.Fatalf("no thickness: %v", err)
	}
}

// brightest is the most red the paint has round the coat at a height.
func brightest(wool clothing.Wool, height float64) float64 {
	most := 0.0
	for i := range 400 {
		angle := float64(i) * .0157
		for k := range 9 {
			at := maths.V(.18*math.Cos(angle), height+.004*float64(k-4), .18*math.Sin(angle))
			most = max(most, wool.At(at).R)
		}
	}
	return most
}

// TestOldWoolIsSaltedAtTheHem
//
//	tests: Wool.At
//	behaviour: worn wool is far paler in places near the hem than at the chest
//	ft:id=manufacture.clothing.old_wool_is_salted_at_the_hem
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestOldWoolIsSaltedAtTheHem(test *testing.T) {
	old := clothing.Wool{Seed: 1, Wear: 1}
	if hem, chest := brightest(old, .755), brightest(old, 1.10); hem < 2.5*chest {
		test.Fatalf("the hem is %.3f and the chest %.3f", hem, chest)
	}
}

// TestNewWoolIsDarkNavy
//
//	tests: Wool.At
//	behaviour: unworn wool has no salt, and is dark at the hem as at the chest
//	anti-test of: TestOldWoolIsSaltedAtTheHem
//	ft:id=manufacture.clothing.new_wool_is_dark_navy
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestNewWoolIsDarkNavy(test *testing.T) {
	young := clothing.Wool{Seed: 1}
	if hem, chest := brightest(young, .755), brightest(young, 1.10); hem > .03 || chest > .03 {
		test.Fatalf("the hem is %.3f and the chest %.3f", hem, chest)
	}
}
