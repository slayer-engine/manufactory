// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/manufacture"
)

// clothFile is the one whole file the cloth guide gives.
func clothFile(test *testing.T) string {
	test.Helper()
	guide, err := assess.GuideTo(assess.GuideCloth)
	if err != nil {
		test.Fatal(err)
	}
	if err := guide.Validate(); err != nil {
		test.Fatal(err)
	}
	files := taughtFiles(guide.Summary)
	if len(files) != 1 {
		test.Fatalf("the guide gives %d files, not one", len(files))
	}
	return files[0]
}

// TestTheClothGuidesExampleLoads
//
//	tests: clothGuide
//	behaviour: the guide's file is read and made as it stands
//	ft:id=assess.cloth_guide.the_cloth_guides_example_loads
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheClothGuidesExampleLoads(test *testing.T) {
	row, err := manufacture.ReadVehicleProfile("cloth.yaml",
		[]byte(clothFile(test)))
	if err != nil {
		test.Fatal(err)
	}
	if _, err := manufacture.Make(row, manufacture.Sow(1)); err != nil {
		test.Fatal(err)
	}
}

// TestAWeaveTheGuideDoesNotTeachIsRefused
//
//	tests: clothGuide
//	behaviour: the same file with felt for terry is refused by name
//	anti-test of: TestTheClothGuidesExampleLoads
//	ft:id=assess.cloth_guide.a_weave_the_guide_does_not_teach_is_refused
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAWeaveTheGuideDoesNotTeachIsRefused(test *testing.T) {
	file := strings.Replace(clothFile(test), "weave: terry", "weave: felt", 1)
	_, err := manufacture.ReadVehicleProfile("cloth.yaml", []byte(file))
	if err == nil || !strings.Contains(err.Error(), "felt") {
		test.Errorf("felt: %v", err)
	}
}
