// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"cmp"
	"os"
	"slices"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
)

// The engine room's low fences, in metres.
const (
	engineFile  = "machines/propulsion-plants/nuclear/architeuthis-engine.yaml"
	engineWalk  = -1.0775 // the top of the catwalk's boards
	engineFloor = -3.595  // and of the floor's
	engineFence = .45     // the least a fence goes up: a small dog's ears, at .40
	engineGap   = .045    // the widest gap in one, as in the dogs' lift
)

// fenceSide is a stretch of fence by the longest part of it: which component it
// is in, where its middle is and how long it is, from the least to the most.
type fenceSide struct {
	name, component string
	deck            float64
	alongZ          bool
	middle, long    [2]float64
}

// fenceSides are the four stretches there are.
func fenceSides() []fenceSide {
	return []fenceSide{
		{"outboard", "assembled/walk-fence", engineWalk, true,
			[2]float64{4.0, 4.2}, [2]float64{15.0, 15.1}},
		{"inboard", "assembled/walk-fence", engineWalk, true,
			[2]float64{3.0, 3.1}, [2]float64{13.8, 14.0}},
		{"aft", "assembled/walk-fence", engineWalk, false,
			[2]float64{14.7, 14.8}, [2]float64{.5, .7}},
		{"floor", "assembled/floor-fence", engineFloor, false,
			[2]float64{9.5, 9.6}, [2]float64{5.9, 6.1}},
	}
}

// holds is whether a part's box is one of the long parts of this stretch.
func (side fenceSide) holds(box maths.Box) bool {
	long, middle := box.Max.X-box.Min.X, (box.Min.Z+box.Max.Z)/2
	if side.alongZ {
		long, middle = box.Max.Z-box.Min.Z, (box.Min.X+box.Max.X)/2
	}
	return long >= side.long[0] && long <= side.long[1] &&
		middle >= side.middle[0] && middle <= side.middle[1]
}

// gaps are the widest gap up a stretch of fence, from the deck, and how high it
// goes.
func (side fenceSide) gaps(t *testing.T, raw []byte) (widest, high float64) {
	t.Helper()
	row, err := ReadGadgetAssembly(engineFile, raw, side.component)
	if err != nil {
		t.Fatal(err)
	}
	parts, err := WaysParts(row, maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	var bars [][2]float64
	for _, part := range parts {
		if box := part.Bounds; side.holds(box) {
			bars = append(bars, [2]float64{box.Min.Y, box.Max.Y})
		}
	}
	slices.SortFunc(bars, func(a, b [2]float64) int {
		return cmp.Compare(a[0], b[0])
	})
	top := side.deck
	for _, bar := range bars {
		widest, top = max(widest, bar[0]-top), max(top, bar[1])
	}
	return widest, top - side.deck
}

// TestADogCannotFallFromTheEnginesCatwalk
//
//	tests: ReadGadgetAssembly, WaysParts
//	behaviour: down both sides of the catwalk, across its after end and across the
//	end of the floor there is a fence as high as a small dog's ears, with no gap
//	in it over three quarters of its skull
//	ft:id=manufacture.architeuthis_engine.the_catwalk_is_fenced
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestADogCannotFallFromTheEnginesCatwalk(t *testing.T) {
	raw, err := os.ReadFile(engineFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, side := range fenceSides() {
		if widest, high := side.gaps(t, raw); widest > engineGap ||
			high < engineFence {
			t.Errorf("%s: it is %.3f m high, with a gap of %.4f m", side.name,
				high, widest)
		}
	}
	if dog := massess.SmallDog(); engineGap >= dog.Skull {
		t.Errorf("a gap of %g m lets a skull of %g m through", engineGap,
			dog.Skull)
	}
}

// TestAFenceShortOfWiresIsSeen is the anti-test.
//
//	tests: fenceSide.gaps
//	behaviour: with five wires where there were seven, the gap is said
//	anti-test of: TestADogCannotFallFromTheEnginesCatwalk
//	ft:id=manufacture.architeuthis_engine.a_missing_wire_is_seen
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAFenceShortOfWiresIsSeen(t *testing.T) {
	raw, err := os.ReadFile(engineFile)
	if err != nil {
		t.Fatal(err)
	}
	fewer := strings.ReplaceAll(string(raw), "count: 7, step: [0,0.0437,0]",
		"count: 5, step: [0,0.0437,0]")
	for _, side := range fenceSides() {
		if widest, _ := side.gaps(t, []byte(fewer)); widest <= engineGap {
			t.Errorf("%s: two wires are gone and the widest gap is %.4f m",
				side.name, widest)
		}
	}
}
