// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"context"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
)

// platedIn is what the check says of two bumpers and a door, the bumpers in
// one finish.
func platedIn(t *testing.T, finish string) []sassess.Finding {
	t.Helper()
	subject, err := assess.SubjectFromParts("car", []sassess.PartRef{
		{Path: "front/bumper#0", Value: assess.LookPart{Finish: finish}},
		{Path: "rear/bumper#1", Value: assess.LookPart{Finish: finish}},
		{Path: "rear/bumper#2", Value: assess.LookPart{Finish: finish}},
		{Path: "lamp/head-bowl#4", Value: assess.LookPart{Finish: finish}},
		{Path: "door/skin#3", Value: assess.LookPart{Finish: "lacquer"}}})
	if err != nil {
		t.Fatal(err)
	}
	criterion, err := assess.PlateCriterion()
	if err != nil {
		t.Fatal(err)
	}
	found, err := criterion.Assess(context.Background(), subject)
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// TestChromeIsToldAboutPlate
//
//	tests: PlateCriterion
//	behaviour: bumpers in chrome are named once between them, with the finishes to write
//	ft:id=assess.plate.chrome_is_told_about_plate
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestChromeIsToldAboutPlate(t *testing.T) {
	found := platedIn(t, "chrome")
	if len(found) != 1 || !strings.Contains(found[0].Message, "front/bumper, rear/bumper") || strings.Contains(found[0].Message, "bowl") ||
		!strings.Contains(found[0].Hint, "finish: plate") {
		t.Errorf("got %+v", found)
	}
}

// TestPlateIsLeft
//
//	tests: PlateCriterion
//	behaviour: bumpers in plate or nickel are not asked about
//	ft:id=assess.plate.plate_is_left
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestPlateIsLeft(t *testing.T) {
	for _, finish := range []string{"plate", "nickel"} {
		if found := platedIn(t, finish); len(found) != 0 {
			t.Errorf("%s: got %+v", finish, found)
		}
	}
}
