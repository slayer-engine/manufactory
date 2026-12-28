// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package citrus

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// ringed is one row of the ship's first lemon tree: a thing drawn once, from
// a place to a place in the plane through the trunk, and set round it.
type ringed struct {
	from, to [2]float64
	count    int
}

// The ship's first lemon tree, as its room's file had it on 2026-12-23. The
// first number of a place is metres out from the trunk and the second up.
var (
	firstLeaves = []ringed{
		{[2]float64{.262, 1.338}, [2]float64{.190, 1.242}, 24},
		{[2]float64{.320, 1.415}, [2]float64{.276, 1.304}, 31},
		{[2]float64{.357, 1.504}, [2]float64{.343, 1.385}, 35},
		{[2]float64{.370, 1.600}, [2]float64{.387, 1.482}, 37},
		{[2]float64{.357, 1.696}, [2]float64{.405, 1.586}, 35},
		{[2]float64{.320, 1.785}, [2]float64{.395, 1.691}, 31},
		{[2]float64{.262, 1.862}, [2]float64{.358, 1.790}, 25},
		{[2]float64{.185, 1.920}, [2]float64{.296, 1.876}, 18},
		{[2]float64{.096, 1.957}, [2]float64{.215, 1.943}, 10},
		{[2]float64{.015, 1.970}, [2]float64{.140, 1.990}, 6},
		{[2]float64{.343, 1.461}, [2]float64{.315, 1.330}, 29},
		{[2]float64{.366, 1.651}, [2]float64{.400, 1.537}, 31},
		{[2]float64{.292, 1.828}, [2]float64{.378, 1.745}, 23},
	}
	firstFruit = []ringed{
		{[2]float64{.438, 1.545}, [2]float64{.446, 1.443}, 6},
		{[2]float64{.410, 1.800}, [2]float64{.438, 1.698}, 4},
		{[2]float64{.320, 1.300}, [2]float64{.324, 1.206}, 4},
	}
	firstWood = []ringed{
		{[2]float64{0, .42}, [2]float64{0, 1.62}, 1},
		{[2]float64{0, 1.32}, [2]float64{.08, 1.45}, 7},
		{[2]float64{.08, 1.45}, [2]float64{.20, 1.56}, 7},
		{[2]float64{.20, 1.56}, [2]float64{.29, 1.66}, 7},
	}
)

// set is every copy of a row's thing, as its two ends.
func (one ringed) set() [][2]maths.Vec {
	var all [][2]maths.Vec
	for i := range one.count {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(one.count))
		at := func(place [2]float64) maths.Vec {
			return maths.V(place[0]*cos, place[1], place[0]*sin)
		}
		all = append(all, [2]maths.Vec{at(one.from), at(one.to)})
	}
	return all
}

// firstTree is what an eye saw of the ship's first lemon tree.
func firstTree() Stand {
	var stand Stand
	for _, row := range firstLeaves {
		for _, one := range row.set() {
			stand.Leaves = append(stand.Leaves,
				Pose{one[0], one[1].Sub(one[0])})
		}
	}
	for _, row := range firstFruit {
		for _, one := range row.set() {
			stand.Hung = append(stand.Hung, one[0])
		}
	}
	for _, row := range firstWood {
		stand.Wood = append(stand.Wood, row.set()...)
	}
	return stand
}

// measured logs what a tree measures against each limit.
func measured(t *testing.T, name string, stand Stand) {
	t.Helper()
	t.Logf("%s: alike %.2f of %.2f; heights %.2f of %.2f; fruit %.1f mm of"+
		" %.1f; loose leaves %.2f of %.2f", name, stand.alike(), scalesMost,
		stand.spread(), rowsLeast, 1000*stand.pinned(), 1000*pinnedMost,
		stand.unborne(), bareShare)
}

// TestAGrownTreeHasNoneOfTheFaults
//
//	tests: Faults, StandOf
//	behaviour: a grown lemon has no scales, rows, pinned fruit or bare inside
//	ft:id=manufacture.plants.citrus.faults.a_grown_tree_has_none
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAGrownTreeHasNoneOfTheFaults(t *testing.T) {
	for seed := range uint64(4) {
		stand, err := StandOf(lemon(t), seed)
		if err != nil {
			t.Fatal(err)
		}
		measured(t, "grown", stand)
		for _, one := range Faults(stand) {
			t.Errorf("seed %d: %s", seed, one)
		}
	}
}

// TestTheFirstTreeHasEveryFault
//
//	tests: Faults
//	behaviour: the tree that was built and not grown is told all four faults
//	anti-test of: TestAGrownTreeHasNoneOfTheFaults
//	ft:id=manufacture.plants.citrus.faults.the_first_tree_has_every_fault
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheFirstTreeHasEveryFault(t *testing.T) {
	stand := firstTree()
	measured(t, "built", stand)
	told := map[string]bool{}
	for _, one := range Faults(stand) {
		told[one.Name] = true
	}
	for _, name := range []string{FaultScales, FaultArtichoke, FaultPinned,
		FaultBare} {
		if !told[name] {
			t.Errorf("the first tree is not told of %s", name)
		}
	}
}
