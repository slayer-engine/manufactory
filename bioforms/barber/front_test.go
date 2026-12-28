// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package barber

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// sitter is a chair with a round head in it, which has a parting.
func sitter() *chair {
	head := &Head{Eyes: 0, Brow: .025, Chin: -.11}
	head.at = marks{crown: maths.V(0, .1, 0), middle: maths.V(0, .027, 0),
		whorl: maths.V(0, .1, -.03), up: .1, tall: .21}
	return &chair{Head: head}
}

// combedAside is hair on both sides of the chair's parting, combed off it, that
// leaves a stripe so many metres wide between.
func (chair *chair) combedAside(stripe float64) []strandSeen {
	const deep, rows, hair, long = .16, 320, .001, .03
	var all []strandSeen
	for row := range rows {
		at := chair.at.whorl.Add(maths.V(0, 0, deep*(float64(row)+.5)/rows))
		at.X = chair.partingAt(at)
		for _, side := range [...]float64{1, -1} {
			from := at.Add(maths.V(side*stripe/2, 0, 0))
			all = append(all, strandSeen{root: from, wide: hair, long: long,
				places: []maths.Vec{from.Add(maths.V(side*long, 0, 0))}})
		}
	}
	return all
}

// TestAPartingIsAsWideAsItLooks
//
//	tests: chair.partOver
//	behaviour: a ruler over the parting reads the stripe of scalp that was left
//	  there, to a millimetre, and nothing where hair meets
//	ft:id=bioforms.barber.a_parting_is_as_wide_as_it_looks
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAPartingIsAsWideAsItLooks(t *testing.T) {
	made := sitter()
	for _, stripe := range [...]float64{0, 2, 6} {
		if got := made.partOver(made.combedAside(stripe * mm)); math.Abs(got-stripe) > 1 {
			t.Errorf("a stripe of %g mm reads %.1f", stripe, got)
		}
	}
}

// TestHairWithNoPartingHasNone
//
//	tests: chair.partOver
//	behaviour: where the hair is not parted, bare skin on the crown is no
//	  parting
//	anti-test of: TestAPartingIsAsWideAsItLooks
//	ft:id=bioforms.barber.hair_with_no_parting_has_none
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestHairWithNoPartingHasNone(t *testing.T) {
	made := sitter()
	all := made.combedAside(6 * mm)
	made.parting.None = true
	if got := made.partOver(all); got != 0 {
		t.Errorf("it reads %.1f mm", got)
	}
}

// edged is hair along a hairline: a few hairs at each step round the front, as
// high over the eyes as the line is there, and as long as it says, in metres.
func edged(line, long func(round float64) float64) []strandSeen {
	const each, apart = 10, .002 // hairs to a step, and metres
	var all []strandSeen
	for step := range 2 * stepsHalf {
		round := (float64(step-stepsHalf) + .5) * stepRound
		sine, cosine := math.Sincos(round)
		for i := range each {
			at := maths.V(edgeGirth*sine, line(math.Abs(round))+float64(i)*apart,
				edgeGirth*cosine)
			all = append(all, strandSeen{root: at, long: long(math.Abs(round))})
		}
	}
	return all
}

// TestCropBetweenLongPiecesIsAGap
//
//	tests: chair.gapOf
//	behaviour: a fringe and two locks with crop between them read as that far
//	  apart along the hairline
//	ft:id=bioforms.barber.crop_between_long_pieces_is_a_gap
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestCropBetweenLongPiecesIsAGap(t *testing.T) {
	const from, to = .5, .9 // radians round, of the crop
	level := func(float64) float64 { return .05 }
	got := sitter().gapOf(edged(level, func(round float64) float64 {
		if round > from && round < to {
			return .003
		}
		return .12
	}))
	if want := (to - from) * edgeGirth / mm; math.Abs(got-want) > 5 {
		t.Errorf("%.0f mm of crop read %.0f", want, got)
	}
}

// TestHairLeftLongAllAlongHasNoGap
//
//	tests: chair.gapOf
//	behaviour: long hair all along the hairline has no gap, and neither has a
//	  head that is cropped all over
//	anti-test of: TestCropBetweenLongPiecesIsAGap
//	ft:id=bioforms.barber.hair_left_long_all_along_has_no_gap
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestHairLeftLongAllAlongHasNoGap(t *testing.T) {
	level := func(float64) float64 { return .05 }
	for _, long := range [...]float64{.12, .003} {
		all := edged(level, func(float64) float64 { return long })
		if got := sitter().gapOf(all); got != 0 {
			t.Errorf("hair %g long all along has a gap of %.0f mm", long, got)
		}
	}
}

// TestASquareTempleStandsOut
//
//	tests: chair.cornerOf
//	behaviour: a hairline that runs level to the temple and falls there stands
//	  far out from the straight way, twenty millimetres and more
//	ft:id=bioforms.barber.a_square_temple_stands_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestASquareTempleStandsOut(t *testing.T) {
	const turns, high, low = .85, .06, .008 // radians round, and metres
	all := edged(func(round float64) float64 {
		if round < turns {
			return high
		}
		return low
	}, func(float64) float64 { return .02 })
	if got := sitter().cornerOf(all); got < 20 {
		t.Errorf("a square temple stands out %.0f mm", got)
	}
}

// TestACurvedTempleStandsOutLittle
//
//	tests: chair.cornerOf
//	behaviour: a hairline that comes down in a curve stands out by a few
//	  millimetres, and one that is not there by none
//	anti-test of: TestASquareTempleStandsOut
//	ft:id=bioforms.barber.a_curved_temple_stands_out_little
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestACurvedTempleStandsOutLittle(t *testing.T) {
	const high, falls = .06, .05 // metres, and metres to a radian squared
	all := edged(func(round float64) float64 { return high - falls*round*round },
		func(float64) float64 { return .02 })
	if got := sitter().cornerOf(all); got < 1 || got > 8 {
		t.Errorf("a curved temple stands out %.0f mm", got)
	}
	if got := sitter().cornerOf(nil); got != 0 {
		t.Errorf("no hairline stands out %.0f mm", got)
	}
}

// TestCropIsNotPulledIntoLocks
//
//	tests: chair.gathers
//	behaviour: a crop a finger thick or less keeps to no lock, and long hair to
//	  its own as closely as it is worn
//	ft:id=bioforms.barber.crop_is_not_pulled_into_locks
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestCropIsNotPulledIntoLocks(t *testing.T) {
	made := sitter()
	made.worn.Gather = .6
	if got := made.gathers(.012); got != 0 {
		t.Errorf("a crop gathers %.2f", got)
	}
	if got := made.gathers(.2); got != made.worn.Gather {
		t.Errorf("long hair gathers %.2f", got)
	}
}
