// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/manufacture/larder"
)

// taughtFiles are the whole files a guide's text gives, in order.
func taughtFiles(text string) []string {
	var files []string
	for i, part := range strings.Split(text, "```") {
		if body, is := strings.CutPrefix(part, "yaml\n"); is && i%2 == 1 {
			files = append(files, body)
		}
	}
	return files
}

// TestTheLarderGuidesExamplesLoad
//
//	tests: larderGuide
//	behaviour: each of the guide's five files is read and made as it stands
//	ft:id=assess.larder_guide.the_larder_guides_examples_load
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheLarderGuidesExamplesLoad(test *testing.T) {
	guide, err := assess.GuideTo(assess.GuideLarder)
	if err != nil {
		test.Fatal(err)
	}
	if err := guide.Validate(); err != nil {
		test.Fatal(err)
	}
	files := taughtFiles(guide.Summary)
	if len(files) != 5 {
		test.Fatalf("the guide gives %d files, not five", len(files))
	}
	for i, file := range files {
		row, err := manufacture.ReadVehicleProfile(
			fmt.Sprintf("guide-%d.yaml", i+1), []byte(file))
		if err != nil {
			test.Errorf("%v", err)
			continue
		}
		if _, err := manufacture.Make(row, manufacture.Sow(1)); err != nil {
			test.Errorf("file %d: %v", i+1, err)
		}
	}
}

// TestTheLarderGuideTeachesEveryKind
//
//	tests: larderGuide
//	behaviour: the guide names every kind of piece, way to lie and form of
//	ware there is, and none in the first column of its table that there is not
//	anti-test of: TestTheLarderGuidesExamplesLoad
//	ft:id=assess.larder_guide.the_larder_guide_teaches_every_kind
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheLarderGuideTeachesEveryKind(test *testing.T) {
	guide, err := assess.GuideTo(assess.GuideLarder)
	if err != nil {
		test.Fatal(err)
	}
	known := map[string]bool{}
	for _, name := range append(larder.Kinds(), larder.Lays()...) {
		known[name] = true
		if !strings.Contains(guide.Summary, "`"+name+"`") {
			test.Errorf("the guide does not say %q", name)
		}
	}
	for _, line := range strings.Split(guide.Summary, "\n") {
		cells := strings.Split(line, "|")
		if len(cells) < 3 || !strings.Contains(cells[1], "`") {
			continue
		}
		for _, name := range strings.Split(cells[1], ",") {
			if name = strings.Trim(name, " `"); !known[name] {
				test.Errorf("the guide teaches %q, which there is not", name)
			}
		}
	}
}
