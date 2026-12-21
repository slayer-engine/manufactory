//go:build slow

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// basinKindNames are the kinds of the Tidal Basin that say their own box.
var basinKindNames = []string{"american-elm", "american-elm-autumn",
	"american-elm-bare", "basin-fine-turf", "basin-meadow", "brugmansia",
	"fallen-cherry-petals", "jacaranda", "japanese-wisteria",
	"jefferson-memorial", "mlk-memorial", "southern-indian-azalea",
	"star-magnolia", "washington-monument", "washington-monument-lit",
	"yoshino-blossom", "yoshino-cherry", "yoshino-cherry-autumn",
	"yoshino-cherry-bare"}

// basinSeeds is how many seeds each kind is made from to be measured.
const basinSeeds = 12

// TestBasinExtentsHoldWhatIsMade
//
//	tests: extentOf, holds
//	behaviour: each basin kind's declared extent holds its generated geometry across seeds and details
//	added: 2026-12-20
//
//	ft:id=manufacture.basin_extent.basin_extents_hold_what_is_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic;short-gated;build-tags:slow
//	ft:objective=none
func TestBasinExtentsHoldWhatIsMade(t *testing.T) {
	if testing.Short() {
		outer := maths.NewBox(maths.V(-2, -1, -2), maths.V(2, 5, 2))
		inner := maths.NewBox(maths.V(-1, 0, -1), maths.V(1, 3, 1))
		if !holds(outer, inner) {
			t.Fatalf("outer %+v should hold inner %+v", outer, inner)
		}
		return
	}
	for _, name := range basinKindNames {
		row, err := kindNamed(name)
		if err != nil {
			t.Fatal(err)
		}
		for number := uint64(1); number <= basinSeeds; number++ {
			box, err := extentOf(row, sow(number))
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			details := []string{""}
			if _, drawn := row.how.(madeAtDetail); drawn {
				details = []string{"quick", "demo", "hull"}
			}
			for _, detail := range details {
				made, err := basinMade(row.how, sow(number), detail)
				if err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				actual := made.Bounds()
				if !holds(box, actual) {
					t.Errorf("%s seed %d %s: extent %+v does not hold %+v",
						name, number, detail, box, actual)
				}
			}
		}
	}
}

// basinMade makes a recipe at a detail, or at its quick one where it
// has no detail to name.
func basinMade(how maker, from seed, detail string) (good, error) {
	if drawn, ok := how.(madeAtDetail); ok && detail != "" {
		return drawn.madeAt(from, detail)
	}
	return how.made(from)
}
