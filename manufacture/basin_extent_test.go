// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestBasinExtentsRejectsOutOfBoundsBox
//
//	tests: holds
//	behaviour: holds returns false when the inner box extends outside the declared outer extent
//	anti-test of: TestBasinExtentsHoldWhatIsMade
//	added: 2026-12-20
//
//	ft:id=manufacture.basin_extent.basin_extents_rejects_out_of_bounds_box
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestBasinExtentsRejectsOutOfBoundsBox(t *testing.T) {
	outer := maths.NewBox(maths.V(-1, 0, -1), maths.V(1, 2, 1))
	inner := maths.NewBox(maths.V(-1, 0, -1), maths.V(1.5, 2, 1))
	if holds(outer, inner) {
		t.Fatalf("outer %+v must not hold overflowing inner %+v", outer, inner)
	}
}

// TestBasinTreesKeepTheirExtentAcrossDetails checks that the boxes used
// by the catalogue are the boxes used by the planner, even when the
// hull drops branches or draws a different crown.
//
//	tests: basin_extent
//	behaviour: basin trees keep their extent across details
//	ft:id=manufacture.basin_extent.basin_trees_keep_their_extent_across_details
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestBasinTreesKeepTheirExtentAcrossDetails(t *testing.T) {
	for _, name := range []string{"american-elm", "american-elm-autumn",
		"american-elm-bare", "yoshino-cherry", "yoshino-cherry-autumn",
		"yoshino-cherry-bare"} {
		t.Run(name, func(t *testing.T) {
			from := Sow(1)
			row, err := KindNamed(name)
			if err != nil {
				t.Fatal(err)
			}
			want, err := ExtentOf(row, from)
			if err != nil {
				t.Fatal(err)
			}
			for _, detail := range Complexities() {
				made, err := MakeWithComplexity(row, from, detail)
				if err != nil {
					t.Fatal(err)
				}
				if got, ok := made.FramingBounds(); !ok || got != want {
					t.Errorf("%s framing bounds = %+v, want %+v", detail, got, want)
				}
			}
		})
	}
}

// TestAnExtentThatIsTooSmallIsReported is the anti-test of the check: a
// box that leaves out part of what is made is not held to hold it.
//
//	tests: basin_extent
//	behaviour: an extent that is too small is reported
//	ft:id=manufacture.basin_extent.an_extent_that_is_too_small_is_reported
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestAnExtentThatIsTooSmallIsReported(t *testing.T) {
	made, err := yoshinoCherry{}.made(sow(1))
	if err != nil {
		t.Fatal(err)
	}
	small := maths.Box{Min: maths.V(-1, 0, -1), Max: maths.V(1, 1, 1)}
	if holds(small, made.Bounds()) {
		t.Error("a box a metre wide was said to hold a tree")
	}
	if !holds(made.Bounds(), made.Bounds()) {
		t.Error("a box did not hold itself")
	}
}
