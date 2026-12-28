// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/clothing"
	"github.com/slayer-engine/scrith/maths"
)

// cloths is how many of a kind's things are the coat's wool, and whether
// all of its things stay inside the box it says it fills.
func cloths(test *testing.T, name string) (int, bool) {
	test.Helper()
	row, err := kindNamed(name)
	if err != nil {
		test.Fatal(err)
	}
	made, err := Make(row, sow(1))
	if err != nil {
		test.Fatal(err)
	}
	box, err := extentOf(row, sow(1))
	if err != nil {
		test.Fatal(err)
	}
	things, err := made.Things(maths.Local())
	if err != nil {
		test.Fatal(err)
	}
	count, inside := 0, true
	for _, one := range things {
		if one.Material.Name != clothing.ClothName {
			continue
		}
		count++
		room, ok := one.Shape.(interface{ Bounds() maths.Box })
		if !ok {
			test.Fatal("cloth with no bounds")
		}
		have := room.Bounds()
		inside = inside && have.Min.X >= box.Min.X && have.Max.X <= box.Max.X &&
			have.Min.Z >= box.Min.Z && have.Max.Z <= box.Max.Z
	}
	return count, inside
}

// TestThePeacoatKindWearsItsCoatInsideItsBox
//
//	tests: dressedStudy.made, dressedStudy.extent
//	behaviour: the peacoat kind has wool cloth, all of it inside the kind's box
//	ft:id=manufacture.coat_kind.wears_its_coat_inside_its_box
//	ft:role=correctness
//	ft:inputs=seeded-rng:1
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestThePeacoatKindWearsItsCoatInsideItsBox(test *testing.T) {
	test.Parallel()
	count, inside := cloths(test, "adult-human-male-peacoat")
	if count == 0 || !inside {
		test.Fatalf("%d pieces of cloth, inside the box: %v", count, inside)
	}
}

// TestTheMaleStudyWearsNothing
//
//	tests: clothedRows
//	behaviour: the plain male study has no cloth
//	anti-test of: TestThePeacoatKindWearsItsCoatInsideItsBox
//	ft:id=manufacture.coat_kind.the_male_study_wears_nothing
//	ft:role=correctness
//	ft:inputs=seeded-rng:1
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheMaleStudyWearsNothing(test *testing.T) {
	test.Parallel()
	if count, _ := cloths(test, "adult-human-male-study"); count != 0 {
		test.Fatalf("%d pieces of cloth", count)
	}
}
