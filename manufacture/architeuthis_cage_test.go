// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// The cage's own steel is between these from the ship's middle, in metres.
const (
	cageInside  = 6.0
	cageOutside = 8.0
)

// cageCorners are the corners of the cage and of all that is drawn with it, and
// how many of the cage's own stand over the library's glass.
func cageCorners(t *testing.T, spec vehiclePartSpec) (all []maths.Vec, over int) {
	t.Helper()
	made, err := checkTrellis(spec)
	if err != nil {
		t.Fatal(err)
	}
	b := &showcaseBuild{}
	b.trellisCage(made)
	for _, piece := range cornersOf(t, b) {
		all = append(all, piece...)
	}
	for _, at := range all {
		out := math.Hypot(at.X, at.Y)
		level := math.Atan2(at.Y, math.Abs(at.X)) / maths.Degree
		// the bow arch comes down to the sail along her middle, over no glass
		if out > cageInside && out < cageOutside && level > 35 && level < 80 &&
			at.Z > -19.75 && at.Z < glassAft {
			over++
		}
	}
	return all, over
}

// matched counts the corners abaft a place that are still there, and those that
// are not. A weld sets a doubled sheet in by a hair that goes by how many
// corners came before it, so a corner may be off by that and no more.
func matched(was, now []maths.Vec, abaft float64) (kept, gone int) {
	const hair = 2e-4
	left := map[maths.Vec]int{}
	for _, at := range now {
		if at.Z > abaft-hair {
			left[at]++
		}
	}
	take := func(at maths.Vec) {
		kept++
		if left[at]--; left[at] == 0 {
			delete(left, at)
		}
	}
	var lost []maths.Vec
	for _, at := range was {
		switch {
		case at.Z < abaft:
		case left[at] > 0:
			take(at)
		default:
			lost = append(lost, at)
		}
	}
	for _, at := range lost {
		gone++
		for other := range left {
			if at.Near(other, hair) {
				take(other)
				gone--
				break
			}
		}
	}
	return kept, gone
}

// TestTheCageIsClearOfTheGlass
//
//	tests: trellisSpec.over, trellisSpec.footing, showcaseBuild.trellisCage
//	behaviour: none of the cage stands over the library's glass, and with its
//	  top left whole there would be; abaft the first whole ring it has every
//	  corner that it had, but for the doubled sheets inside its welds
//	ft:id=manufacture.architeuthis_cage.the_cage_is_clear_of_the_glass
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheCageIsClearOfTheGlass(t *testing.T) {
	t.Parallel()
	const wholeRing = -10.5 // the third ring, and the welds round it
	const doubled = 2e-4    // of the corners, which a hair may leave unmatched
	cage := roomParts(roomProfile(t, "architeuthis-outer-hull"),
		"exoskeleton/bimota-trellis")[0].spec
	now, over := cageCorners(t, cage)
	cage.OpenTop = nil
	was, before := cageCorners(t, cage)
	if over != 0 || before == 0 {
		t.Errorf("%d corners stand over the glass, and %d did", over, before)
	}
	kept, gone := matched(was, now, wholeRing)
	t.Logf("%d corners abaft the glass are as they were, %d are not", kept, gone)
	if float64(gone) > doubled*float64(kept) {
		t.Errorf("%d corners abaft the glass are gone or moved", gone)
	}
}

// TestTheShuttlesMarkersAreDim
//
//	tests: showcaseBuild.trellisCage
//	behaviour: the marker lamps of the shuttle moored to the cage are lit, and
//	  under half as bright as the ship's own lamps, so that they are no loose
//	  dots on the sea over them; ten times as bright they would not be
//	ft:id=manufacture.architeuthis_cage.the_markers_are_dim
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheShuttlesMarkersAreDim(t *testing.T) {
	t.Parallel()
	const share, was = .5, 10
	made, err := checkTrellis(roomParts(roomProfile(t,
		"architeuthis-outer-hull"), "exoskeleton/bimota-trellis")[0].spec)
	if err != nil {
		t.Fatal(err)
	}
	b := &showcaseBuild{}
	b.trellisCage(made)
	most := share * vehicleFinishes(maths.Light{},
		maths.Light{})[showcaseLamp].Glow.Luminance()
	lit := 0.0
	for _, piece := range b.object.native {
		if piece.Material.Name == "shuttle marker lamp" {
			lit = piece.Material.Glow.Luminance()
		}
	}
	t.Logf("they shine %.2f, and may shine %.2f", lit, most)
	if lit <= 0 || lit >= most {
		t.Errorf("the markers shine %.2f, and her own lamps %.2f", lit,
			most/share)
	}
	if was*lit < most {
		t.Error("ten times as bright would pass too, so this proves nothing")
	}
}

// TestACageWithNoSuchTopIsRefused
//
//	tests: checkTrellis, matched
//	behaviour: an open top past the end of the cage, or straight up, is refused,
//	  and a corner of steel moved by a centimetre is not taken for the same one
//	anti-test of: TestTheCageIsClearOfTheGlass
//	ft:id=manufacture.architeuthis_cage.a_cage_with_no_such_top
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestACageWithNoSuchTopIsRefused(t *testing.T) {
	moved := []maths.Vec{maths.V(0, 0, 1), maths.V(0, .01, 2)}
	if kept, gone := matched([]maths.Vec{maths.V(0, 0, 1), maths.V(0, 0, 2)},
		moved, 0); kept != 1 || gone != 1 {
		t.Errorf("of two corners, one moved a centimetre, %d are kept", kept)
	}
	for _, open := range [][2]float64{{50, 30}, {0, 90}} {
		spec := vehiclePartSpec{Shape: "trellis-cage",
			Size: [3]float64{7, -20, 34}, OpenTop: &open}
		if _, err := checkTrellis(spec); err == nil {
			t.Errorf("an open top of %v was let through", open)
		}
	}
}
