//go:build draw

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import "testing"

// Upper wood must remain longer than its diameter. The original
// whole-trunk radius floor made short crown branches wider than they were long.
//
//	tests: makeOf
//	behaviour: in a redwood's top quarter, every branch is longer than twice its foot radius
//	ft:id=manufacture.redwoods_draw.redwood_upper_wood_tapers_with_branch_length
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestRedwoodUpperWoodTapersWithBranchLength(t *testing.T) {
	for _, name := range []string{"coast-redwood", "giant-sequoia"} {
		for number := range uint64(20) {
			made := mustMake(t, name, number)
			height := made.Bounds().Max.Y
			checked := 0
			for _, piece := range made.parts {
				wood, ok := piece.shape.(tube)
				if !ok || piece.of != body || piece.space.Origin.Y < height*0.75 {
					continue
				}
				if 2*wood.foot.InMetres() >= wood.length.InMetres() {
					t.Errorf("%s seed %d, height %.2f: upper branch is too thick: %v",
						name, number, piece.space.Origin.Y, wood)
				}
				checked++
			}
			if checked < 10 {
				t.Fatalf("only checked %d upper branches", checked)
			}
		}
	}
}
