// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"slices"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// TestABeamBeginsAtItsLamp
//
//	tests: BeamsBegin
//	behaviour: a beam out of the lens the way the lamp points is not named; one
//	  that begins two metres off is adrift, and one that goes sideways into the
//	  cowl is blocked
//	ft:id=assess.beams.a_beam_begins_at_its_lamp
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestABeamBeginsAtItsLamp(test *testing.T) {
	lens := assess.Placed{Name: "lenses", Parts: []sassess.PartRef{
		boxed("lens", block(0, 0, 0, .8, .8, .02))}}
	cowl := assess.Placed{Name: "ship", Parts: []sassess.PartRef{
		boxed("cowl/port", block(-.5, 0, -.5, .05, 1, 1)),
		boxed("cowl/stbd", block(.5, 0, -.5, .05, 1, 1))}}
	for _, one := range []struct {
		name string
		beam assess.Beam
		want []string
	}{
		{"out of the lamp", assess.Beam{At: maths.V(0, 0, -.05),
			Aim: maths.V(0, 0, -1), Arc: 14}, nil},
		{"before the lamp", assess.Beam{At: maths.V(0, 0, -2),
			Aim: maths.V(0, 0, -1), Arc: 14}, []string{assess.CodeBeamAdrift}},
		{"to one side", assess.Beam{At: maths.V(0, 0, -.05),
			Aim: maths.V(1, 0, -1), Arc: 14}, []string{assess.CodeBeamBlocked}},
	} {
		found, err := assess.BeamsBegin([]assess.Beam{one.beam}, lens, cowl)
		if err != nil {
			test.Fatal(err)
		}
		if got := codesOf(found); !slices.Equal(got, one.want) {
			test.Errorf("%s: %v, want %v: %+v", one.name, got, one.want, found)
		}
	}
}
