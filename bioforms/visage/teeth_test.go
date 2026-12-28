// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package visage

import (
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// bareNeck is how far the gum is from the front of the tooth whose neck it
// leaves barest, in millimetres.
func bareNeck(all *row, gum Skin) float64 {
	const front = crownRound / 4 // the place of a round that is straight ahead
	most := 0.0
	stay := func(at maths.Vec) maths.Vec { return at }
	for i, far := range all.middles() {
		crown := all.crown(i, far, stay)
		neck := all.Teeth[i].Edge - all.down*all.Teeth[i].Tall
		at := crown.Points[front]
		for step := range crownRows {
			next := crown.Points[step*crownRound+front]
			if math.Abs(next.Y-neck) < math.Abs(at.Y-neck) {
				at = next
			}
		}
		near := math.Inf(1)
		for _, point := range gum.Points {
			near = min(near, point.Sub(at).Len())
		}
		most = max(most, near)
	}
	return most
}

// TestTheGumMeetsEveryTooth
//
//	tests: row.gum, row.neck, tooth.leant
//	behaviour: the gum's edge lies on the neck of every tooth of both jaws,
//	  whichever way the tooth leans, so that no dark gap shows over it
//	ft:id=bioforms.visage.the_gum_meets_every_tooth
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheGumMeetsEveryTooth(t *testing.T) {
	const most = .8 // millimetres
	usual, err := theMouthful()
	if err != nil {
		t.Fatal(err)
	}
	stay := func(at maths.Vec) maths.Vec { return at }
	for name, all := range map[string]*row{"upper": &usual.Upper, "lower": &usual.Lower} {
		if bare := bareNeck(all, all.gum(stay)); bare > most {
			t.Errorf("the %s gum is %.2f mm from a tooth", name, bare)
		}
	}
}

// TestABareNeckIsFound
//
//	tests: bareNeck
//	behaviour: a gum made as though every tooth stood upright, as gums were
//	  before, leaves some of the leaning ones bare in both jaws
//	anti-test of: TestTheGumMeetsEveryTooth
//	ft:id=bioforms.visage.a_bare_neck_is_found
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestABareNeckIsFound(t *testing.T) {
	const least = 1.1 // millimetres
	usual, err := theMouthful()
	if err != nil {
		t.Fatal(err)
	}
	stay := func(at maths.Vec) maths.Vec { return at }
	for name, all := range map[string]*row{"upper": &usual.Upper, "lower": &usual.Lower} {
		upright := *all
		upright.Teeth = slices.Clone(all.Teeth)
		for i := range upright.Teeth {
			upright.Teeth[i].Lean = 0
		}
		if bare := bareNeck(all, upright.gum(stay)); bare < least {
			t.Errorf("the %s gum is only %.2f mm from every tooth", name, bare)
		}
	}
}
