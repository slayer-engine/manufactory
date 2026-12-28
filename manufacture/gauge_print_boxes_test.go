package manufacture

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"testing"

	"github.com/slayer-engine/ninjafilm/display/artwork"
)

// laidTestMarks is a mark of every kind, each with the widths and turns
// that reach furthest out of the points it is said by: a letter as the
// gauges set it, a stroke, a bent stroke, arcs through each of the four
// directions, a disc, a ring, a plain polygon and one drawn round.
func laidTestMarks(t *testing.T) []artwork.Mark {
	t.Helper()
	marks, err := artwork.Lettered("Rg8", "", 4, artwork.Point{X: -3, Y: 2},
		artwork.Middle, typeOutliner{})
	if err != nil {
		t.Fatal(err)
	}
	corners := []artwork.Point{{X: 6, Y: 6}, {X: 9, Y: 7}, {X: 7, Y: 9}}
	return append(marks,
		artwork.Mark{Kind: artwork.Line, Width: 1.5,
			Points: []artwork.Point{{X: -8, Y: -8}, {X: -4, Y: -5}}},
		artwork.Mark{Kind: artwork.Line, Width: 0.5, Points: corners},
		artwork.Mark{Kind: artwork.Arc, Radius: 9, Width: 1,
			StartDeg: -100, SweepDeg: 200},
		artwork.Mark{Kind: artwork.Arc, Radius: 7, Width: 0.5,
			StartDeg: 200, SweepDeg: -50},
		artwork.Mark{Kind: artwork.Circle, Radius: 2,
			Centre: artwork.Point{X: 5, Y: -6}},
		artwork.Mark{Kind: artwork.Circle, Radius: 3, Width: 0.75,
			Centre: artwork.Point{X: 5, Y: -6}},
		artwork.Mark{Kind: artwork.Polygon, Points: corners},
		artwork.Mark{Kind: artwork.Polygon, Points: corners, Width: 0.5},
	)
}

// TestALaidMarkCoversWhatItsMarkCovers
//
//	tests: layMarks, laidMark.covers, printedInk.covers
//	behaviour: over a fine grid and at its box's edges each mark covers the same
//	ft:id=manufacture.gauge_print.a_laid_mark_covers_what_its_mark_covers
//	ft:role=regression
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALaidMarkCoversWhatItsMarkCovers(t *testing.T) {
	const reach, step = 11.0, 0.05
	marks := laidTestMarks(t)
	ink := printedInk{marks: layMarks(marks...)}
	for i, laid := range ink.marks {
		low, high := marks[i].Bounds()
		places := []artwork.Point{low, high, {X: low.X, Y: high.Y},
			{X: (low.X + high.X) / 2, Y: high.Y},
			{X: high.X, Y: (low.Y + high.Y) / 2}}
		for x := -reach; x <= reach; x += step {
			for y := -reach; y <= reach; y += step {
				places = append(places, artwork.Point{X: x, Y: y})
			}
		}
		for _, at := range places {
			if got, want := laid.covers(at), marks[i].Covers(at); got != want {
				t.Fatalf("mark %d at %v: laid says %t, the mark %t", i, at,
					got, want)
			}
		}
	}
}

// TestALaidMarkIsNotAskedFarAway
//
//	tests: laidMark.covers, printedInk.covers
//	behaviour: a place outside its box is not covered, whatever the mark would say
//	anti-test of: TestALaidMarkCoversWhatItsMarkCovers
//	ft:id=manufacture.gauge_print.a_laid_mark_is_not_asked_far_away
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALaidMarkIsNotAskedFarAway(t *testing.T) {
	disc := artwork.Mark{Kind: artwork.Circle, Radius: 5}
	laid := laidMark{mark: disc, low: artwork.Point{X: -1, Y: -1},
		high: artwork.Point{X: 1, Y: 1}}
	ink := printedInk{marks: []laidMark{laid}}
	if !ink.covers(artwork.Point{X: 0.5, Y: 0.5}) {
		t.Error("a place in the box and the disc is not covered")
	}
	for _, at := range []artwork.Point{{X: 2}, {X: -2}, {Y: 2}, {Y: -2}} {
		if ink.covers(at) {
			t.Errorf("the mark was asked at %v, outside its box", at)
		}
	}
}
