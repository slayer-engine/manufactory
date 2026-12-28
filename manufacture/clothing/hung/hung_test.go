package hung_test

import (
	"errors"
	"testing"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/drape"
	"github.com/slayer-engine/manufactory/manufacture/clothing/form"
	"github.com/slayer-engine/manufactory/manufacture/clothing/hung"
	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
)

// bare is a form with nothing on, and its outside.
func bare(test *testing.T) (*measure.Body, *drape.Over) {
	test.Helper()
	body, err := form.New("middling", form.Standing)
	if err != nil {
		test.Fatal(err)
	}
	return body, drape.NewOver(drape.Shod(body), nil)
}

// parts is a thing of the wardrobe on a form.
func parts(test *testing.T, name string) ([]hung.Part, *drape.Over) {
	test.Helper()
	body, over := bare(test)
	row, err := hung.Named(name)
	if err != nil {
		test.Fatal(err)
	}
	made, err := hung.Parts(row, body, over)
	if err != nil {
		test.Fatal(err)
	}
	return made, over
}

// deepest is how far the farthest in of some places is.
func deepest(over *drape.Over, all []maths.Vec) float64 {
	worst := 0.0
	for _, at := range all {
		far, _ := over.At(at)
		worst = max(worst, -far)
	}
	return worst
}

// TestWhatIsHungLiesOnItsWearer
//
//	tests: Named, Parts, Things
//	behaviour: every thing can be drawn, hangs below the nape, and is no more than a hair in the skin
//	added: 2026-12-24
func TestWhatIsHungLiesOnItsWearer(test *testing.T) {
	const hair = .0025
	for _, name := range []string{"pearls", "pearls-two", "lanyard", "watch", "rope"} {
		made, over := parts(test, name)
		body, _ := bare(test)
		if _, err := hung.Things(name, body, over); err != nil {
			test.Error(err)
		}
		for _, part := range made {
			if in := deepest(over, part.Shape.Points); in > hair {
				test.Errorf("%s: the %s is %.1f mm in the wearer", name, part.Name, 1000*in)
			}
		}
	}
}

// TestTheLongerStrandHangsLower
//
//	tests: Parts
//	behaviour: of two strands of pearls the longer comes lower in front
//	added: 2026-12-24
func TestTheLongerStrandHangsLower(test *testing.T) {
	made, _ := parts(test, "pearls-two")
	low := func(part hung.Part) float64 {
		least := part.Shape.Points[0].Y
		for _, at := range part.Shape.Points {
			least = min(least, at.Y)
		}
		return least
	}
	if len(made) != 2 || low(made[1]) > low(made[0])-.02 {
		test.Errorf("%d strands, their lowest at %.3f and %.3f", len(made), low(made[0]), low(made[len(made)-1]))
	}
}

// TestAThingPushedInIsFoundIn
//
//	tests: Over.At, Named
//	behaviour: pearls moved 30 mm back into the chest are found in it, and a thing there is not is refused
//	anti-test of: TestWhatIsHungLiesOnItsWearer
//	added: 2026-12-24
func TestAThingPushedInIsFoundIn(test *testing.T) {
	made, over := parts(test, "pearls")
	moved := make([]maths.Vec, len(made[0].Shape.Points))
	for i, at := range made[0].Shape.Points {
		moved[i] = at.Sub(maths.V(0, 0, .03))
	}
	if in := deepest(over, moved); in < .01 {
		test.Errorf("pearls pushed in are found only %.1f mm in", 1000*in)
	}
	if _, err := hung.Named("nothing"); !errors.Is(err, hung.ErrHung) {
		test.Errorf("a thing there is not gives %v", err)
	}
}

// TestTwoAlikeHangAlike
//
//	tests: Parts
//	behaviour: strands of one length hang at one height, so it is length that lowers them
//	anti-test of: TestTheLongerStrandHangsLower
//	added: 2026-12-24
func TestTwoAlikeHangAlike(test *testing.T) {
	body, over := bare(test)
	row, err := hung.Named("pearls-two")
	if err != nil {
		test.Fatal(err)
	}
	row.Strand.Long[1] = row.Strand.Long[0]
	made, err := hung.Parts(row, body, over)
	if err != nil {
		test.Fatal(err)
	}
	for i, at := range made[0].Shape.Points {
		if at != made[1].Shape.Points[i] {
			test.Fatal("two strands of one length do not hang alike")
		}
	}
}
