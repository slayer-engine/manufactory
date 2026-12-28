package headwear_test

import (
	"errors"
	"testing"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/form"
	"github.com/slayer-engine/manufactory/manufacture/clothing/headwear"
	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// high is how far over the pupils a head is looked at for what comes through
// a hat's crown, in metres.
const high = .07

// through is the points of a head that are outside a hat's crown.
func through(hat *headwear.Hat, skin []maths.Vec) []maths.Vec {
	const reach, hair = .06, .0005
	crown := hat.Parts()[0].Shape
	round := solid.NewSkin(crown.Points, crown.Faces, func(maths.Vec) bool { return true })
	heart := maths.V(0, .03, -.09) // inside any head
	var found []maths.Vec
	for _, at := range skin {
		if at.Y < high {
			continue
		}
		// under the crown, the way out of it nearest points inward
		if far, out := round.Off(at, reach); far > hair && out.Dot(at.Sub(heart)) > 0 {
			found = append(found, at)
		}
	}
	return found
}

// TestEveryHatGoesOnEveryHead
//
//	tests: Named, Fit, Hat.Parts, Hat.Things
//	behaviour: both hats are made for three heads in pieces that can be drawn, with no head through them
//	added: 2026-12-24
func TestEveryHatGoesOnEveryHead(test *testing.T) {
	for build, one := range form.HeadBuilds {
		skin, _, pupils := one.Head()
		for _, name := range []string{"bobble-hat", "cap-backwards"} {
			row, err := headwear.Named(name)
			if err != nil {
				test.Fatal(err)
			}
			hat, err := headwear.Fit(row, skin, pupils)
			if err != nil {
				test.Fatal(err)
			}
			if _, err := hat.Things(func(at maths.Vec) maths.Vec { return at }); err != nil {
				test.Errorf("%s on the %s head: %v", name, build, err)
			}
			if out := through(hat, skin); len(out) > 0 {
				test.Errorf("the %s head is through its %s at %d points, %.3f and %.3f", build, name, len(out), out[0], out[len(out)-1])
			}
		}
	}
}

// TestAHatForASmallerHeadIsFoundOut
//
//	tests: Fit
//	behaviour: a head a fifth larger than its hat is found through it, and a body with no head has no hat
//	anti-test of: TestEveryHatGoesOnEveryHead
//	added: 2026-12-24
func TestAHatForASmallerHeadIsFoundOut(test *testing.T) {
	const larger = 1.2
	skin, _, pupils := form.HeadBuilds["middling"].Head()
	row, err := headwear.Named("cap-backwards")
	if err != nil {
		test.Fatal(err)
	}
	hat, err := headwear.Fit(row, skin, pupils)
	if err != nil {
		test.Fatal(err)
	}
	grown := make([]maths.Vec, len(skin))
	for i, at := range skin {
		grown[i] = maths.V(at.X*larger, at.Y*larger, at.Z*larger)
	}
	if len(through(hat, grown)) == 0 {
		test.Error("a head too big for its hat is not found out")
	}
	if _, err := headwear.Fit(row, nil, pupils); !errors.Is(err, headwear.ErrHeadwear) {
		test.Errorf("a hat for nobody gives %v", err)
	}
}
