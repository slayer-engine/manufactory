// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package scale_test

import (
	"testing"

	"github.com/slayer-engine/manufactory/cluster/scale"
)

// place is a value and the place along the travel it falls, worked by
// hand.
type place struct {
	value, at float64
}

// checkAt fails the test for each value that does not fall where it was
// worked to fall.
func checkAt(t *testing.T, name string, s scale.Scale, places []place) {
	t.Helper()
	for _, want := range places {
		got := s.At(want.value)
		if !near(got, want.at, angleTolerance) {
			t.Errorf("%s: At(%v) = %v, want %v",
				name, want.value, got, want.at)
		}
	}
}

// The degrees each rpm is worth on the tachometer: 270 degrees of travel
// over 8000 rpm is 0.03375 degrees an rpm. Defined by the tachometer's
// own numbers, and used in the working below.
//
// A value v on the tachometer falls at -135 + 0.03375 v degrees.

// tachoPlaces are values on the tachometer and where they fall.
// Picked by the cluster work, 2026-12-14: the ends, the middle, and the
// two quarter points, each worked as -135 + 0.03375 v:
//
//	0    -> -135
//	1000 -> -135 + 33.75  = -101.25
//	2000 -> -135 + 67.5   = -67.5
//	4000 -> -135 + 135    = 0
//	6000 -> -135 + 202.5  = 67.5
//	8000 -> -135 + 270    = 135
var tachoPlaces = []place{
	{0, -135}, {1000, -101.25}, {2000, -67.5},
	{4000, 0}, {6000, 67.5}, {8000, 135},
}

// TestAnEvenScaleFallsInProportionAlongItsTravel
//
//	tests: Scale.At
//	behaviour: on a tachometer from nought to 8000 over 270 degrees from -135, 4000 falls at nought
//	added: 2026-12-14
//
//	ft:id=cluster.scale.reading.an_even_scale_falls_in_proportion_along_its_travel
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnEvenScaleFallsInProportionAlongItsTravel(t *testing.T) {
	checkAt(t, "tachometer", tachometer(), tachoPlaces)
}

// invalidScales are scales that do not validate, each the tachometer
// with one fault. Picked by the cluster work, 2026-12-14: no travel, no
// range, a travel that is not a number, and a wrapping scale of a turn
// below nought. Each keeps a Start, so that a scale which wrongly read
// Start would not fall at nought.
var invalidScales = map[string]scale.Scale{
	"no travel": changed(tachometer(), func(s *scale.Scale) {
		s.Travel = 0
	}),
	"no range": changed(tachometer(), func(s *scale.Scale) {
		s.Least = tachoMost
	}),
	"travel not a number": changed(tachometer(), func(s *scale.Scale) {
		s.Travel = notANumber
	}),
	"a turn below nought": changed(wrapper(), func(s *scale.Scale) {
		s.Per = -wrapPer
	}),
}

// invalidValues are the values asked of the invalid scales. Picked by
// the cluster work, 2026-12-14: the tachometer's ends, its middle, and
// a value below its range, none of which an invalid scale may place.
var invalidValues = []float64{0, 4000, 8000, -1}

// TestAScaleThatDoesNotValidatePutsEverythingAtNought
//
//	tests: Scale.At
//	behaviour: a scale that does not validate places every value at nought, whatever its Start
//	anti-test of: TestAnEvenScaleFallsInProportionAlongItsTravel
//	added: 2026-12-14
//
//	ft:id=cluster.scale.reading.a_scale_that_does_not_validate_puts_everything_at_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAScaleThatDoesNotValidatePutsEverythingAtNought(t *testing.T) {
	for name, s := range invalidScales {
		for _, value := range invalidValues {
			if got := s.At(value); got != 0 {
				t.Errorf("%s: At(%v) = %v, want nought", name, value, got)
			}
		}
	}
}

// The reversed dial, picked by the cluster work, 2026-12-14: it starts
// at the right-hand end and runs back, the other way about from the
// tachometer.
const (
	reverseStart   = 135.0  // picked: where the tachometer ends
	reversedTravel = -270.0 // picked: the tachometer's travel, run back
)

// reversedPlaces are values on the reversed tachometer and where they
// fall: 135 - 0.03375 v.
//
//	0    -> 135
//	2000 -> 135 - 67.5  = 67.5
//	4000 -> 135 - 135   = 0
//	8000 -> 135 - 270   = -135
var reversedPlaces = []place{{0, 135}, {2000, 67.5}, {4000, 0}, {8000, -135}}

// reversed is the tachometer run back, from 135 degrees through -270.
func reversed() scale.Scale {
	return changed(tachometer(), func(s *scale.Scale) {
		s.Start = reverseStart
		s.Travel = reversedTravel
	})
}

// TestANegativeTravelRunsTheScaleBackwards
//
//	tests: Scale.At
//	behaviour: with a travel below nought, rising values fall at falling angles from Start
//	added: 2026-12-14
//
//	ft:id=cluster.scale.reading.a_negative_travel_runs_the_scale_backwards
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANegativeTravelRunsTheScaleBackwards(t *testing.T) {
	checkAt(t, "reversed", reversed(), reversedPlaces)
}

// forwardFromTheSameStart are the places of the same Start with the
// travel above nought: 135 + 0.03375 v.
//
//	0    -> 135
//	2000 -> 135 + 67.5  = 202.5
//	4000 -> 135 + 135   = 270
//	8000 -> 135 + 270   = 405
var forwardFromTheSameStart = []place{
	{0, 135}, {2000, 202.5}, {4000, 270}, {8000, 405},
}

// TestAPositiveTravelFromTheSameStartRunsTheOtherWay
//
//	tests: Scale.At
//	behaviour: the same Start with travel above nought puts 2000 at 202.5, not at 67.5
//	anti-test of: TestANegativeTravelRunsTheScaleBackwards
//	added: 2026-12-14
//
//	ft:id=cluster.scale.reading.a_positive_travel_from_the_same_start_runs_the_other_way
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPositiveTravelFromTheSameStartRunsTheOtherWay(t *testing.T) {
	forward := changed(tachometer(), func(s *scale.Scale) {
		s.Start = reverseStart
	})
	checkAt(t, "forward", forward, forwardFromTheSameStart)
}

// The values far outside the ranges, picked by the cluster work,
// 2026-12-14, so far out that no rounding could bring them back.
const (
	farBelow = -5000.0 // picked: well below every scale's Least
	farAbove = 20000.0 // picked: well above every scale's Most
)

// heldPlaces are the places the ends of each scale hold. The tachometer
// holds -135 below and 135 above; the stopped scale holds its first and
// last stops, -135 and 135.
var heldPlaces = map[string][]place{
	"tachometer": {{farBelow, -135}, {farAbove, 135}},
	"stopped":    {{farBelow, -135}, {farAbove, 135}},
}

// TestAValueBeyondTheEndsIsHeldAtTheEnds
//
//	tests: Scale.At
//	behaviour: a value below Least falls where Least does, and one above Most where Most does
//	added: 2026-12-14
//
//	ft:id=cluster.scale.reading.a_value_beyond_the_ends_is_held_at_the_ends
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAValueBeyondTheEndsIsHeldAtTheEnds(t *testing.T) {
	scales := map[string]scale.Scale{
		"tachometer": tachometer(), "stopped": stopped(),
	}
	for name, places := range heldPlaces {
		checkAt(t, name, scales[name], places)
	}
}

// insidePlaces are values a little inside the ends, and where they
// fall. Picked by the cluster work, 2026-12-14: 8 is a thousandth of
// the tachometer's range inside Least, and 7992 a thousandth inside
// Most; 1 and 99 are a hundredth inside the stopped scale's ends.
//
//	tachometer 8    -> -135 + 0.27         = -134.73
//	tachometer 7992 -> -135 + 269.73       = 134.73
//	stopped 1  -> -135 + 90 * 1/25         = -131.4
//	stopped 99 -> -45 + 180 * 74/75        = 132.6
var insidePlaces = map[string][]place{
	"tachometer": {{8, -134.73}, {7992, 134.73}},
	"stopped":    {{1, -131.4}, {99, 132.6}},
}

// TestAValueJustInsideTheEndsIsNotHeld
//
//	tests: Scale.At
//	behaviour: a value just inside Least or Most falls inside the ends, so holding starts at the ends
//	anti-test of: TestAValueBeyondTheEndsIsHeldAtTheEnds
//	added: 2026-12-14
//
//	ft:id=cluster.scale.reading.a_value_just_inside_the_ends_is_not_held
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAValueJustInsideTheEndsIsNotHeld(t *testing.T) {
	scales := map[string]scale.Scale{
		"tachometer": tachometer(), "stopped": stopped(),
	}
	for name, places := range insidePlaces {
		checkAt(t, name, scales[name], places)
	}
}

// stoppedPlaces are values between the stopped scale's stops. Picked by
// the cluster work, 2026-12-14, each between two stops, on a piece with
// its own slope. The first piece runs from (0, -135) to (25, -45), 3.6
// degrees a unit; the second from (25, -45) to (100, 135), 2.4 a unit.
//
//	10   on the first piece:  -135 + 3.6 * 10          = -99
//	62.5 halfway up the second: -45 + 2.4 * 37.5       = 45
//	75   two thirds up the second: -45 + 2.4 * 50      = 75
var stoppedPlaces = []place{{10, -99}, {62.5, 45}, {75, 75}}

// TestAnUnevenScaleRunsInStraightPiecesBetweenItsStops
//
//	tests: Scale.At
//	behaviour: between two stops a value falls in proportion along the straight piece joining them
//	added: 2026-12-14
//
//	ft:id=cluster.scale.reading.an_uneven_scale_runs_in_straight_pieces_between_its_stops
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnUnevenScaleRunsInStraightPiecesBetweenItsStops(t *testing.T) {
	checkAt(t, "stopped", stopped(), stoppedPlaces)
}

// pastTheKnee are the stops themselves and a value beyond the knee.
// Picked by the cluster work, 2026-12-14: a stop falls at its own place,
// where an even scale from -135 to 135 would put 25 at -67.5; and 60, on
// the second piece, is at -45 + 2.4 * 35 = 39, where the first piece
// carried on would put it at -135 + 3.6 * 60 = 81 and an even scale at
// -135 + 2.7 * 60 = 27.
var pastTheKnee = []place{
	{0, -135}, {25, -45}, {100, 135}, {60, 39},
}

// TestAValueOnAStopFallsAtItsPlaceAndPastItOnTheNextPiece
//
//	tests: Scale.At
//	behaviour: a stop falls exactly at its place, and a value past one follows the next piece
//	anti-test of: TestAnUnevenScaleRunsInStraightPiecesBetweenItsStops
//	added: 2026-12-14
//
//	ft:id=cluster.scale.reading.a_value_on_a_stop_falls_at_its_place_and_past_it_on_the_next_piece
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAValueOnAStopFallsAtItsPlaceAndPastItOnTheNextPiece(t *testing.T) {
	checkAt(t, "stopped", stopped(), pastTheKnee)
}

// wrapPlaces are values on the wrapping scale, sixty to a turn from a
// Start of 30: 30 + 6 v.
//
//	0   -> 30
//	15  -> 30 + 90          = 120
//	90  -> 30 + 540         = 570  (one and a half turns)
//	-30 -> 30 - 180         = -150
//
// Picked by the cluster work, 2026-12-14: a quarter turn, a turn and a
// half, and a value below nought.
var wrapPlaces = []place{{0, 30}, {15, 120}, {90, 570}, {-30, -150}}

// TestAWrappingScaleFallsAtStartPlusATurnForEachPer
//
//	tests: Scale.At
//	behaviour: a wrapping scale puts one and a half turns of value at Start plus 540 degrees
//	added: 2026-12-14
//
//	ft:id=cluster.scale.reading.a_wrapping_scale_falls_at_start_plus_a_turn_for_each_per
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWrappingScaleFallsAtStartPlusATurnForEachPer(t *testing.T) {
	checkAt(t, "wrapping", wrapper(), wrapPlaces)
}

// wrapBeyondPlaces are values a whole turn or more from the start.
// Picked by the cluster work, 2026-12-14: a scale that folded a turn
// back would put 60 at 30 and 120 at 30 as well.
//
//	60   -> 30 + 360        = 390
//	120  -> 30 + 720        = 750
//	-60  -> 30 - 360        = -330
//	600  -> 30 + 3600       = 3630
var wrapBeyondPlaces = []place{{60, 390}, {120, 750}, {-60, -330}, {600, 3630}}

// TestAWrappingScaleHoldsNothingBackAndNeverFoldsATurn
//
//	tests: Scale.At
//	behaviour: a wrapping scale puts a whole turn at 360 degrees on, not back at Start
//	anti-test of: TestAWrappingScaleFallsAtStartPlusATurnForEachPer
//	added: 2026-12-14
//
//	ft:id=cluster.scale.reading.a_wrapping_scale_holds_nothing_back_and_never_folds_a_turn
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWrappingScaleHoldsNothingBackAndNeverFoldsATurn(t *testing.T) {
	checkAt(t, "wrapping", wrapper(), wrapBeyondPlaces)
}

// share is a value and its share of the range, worked by hand.
type share struct {
	value, share float64
}

// checkShare fails the test for each value whose share is not the one
// worked.
func checkShare(t *testing.T, name string, s scale.Scale, shares []share) {
	t.Helper()
	for _, want := range shares {
		got := s.Share(want.value)
		if !near(got, want.share, angleTolerance) {
			t.Errorf("%s: Share(%v) = %v, want %v",
				name, want.value, got, want.share)
		}
	}
}

// tachoShares are values on the tachometer and their shares. Picked by
// the cluster work, 2026-12-14: the ends and the quarter points, each
// worked as v / 8000.
//
//	0    -> 0
//	2000 -> 2000 / 8000 = 0.25
//	4000 -> 0.5
//	6000 -> 0.75
//	8000 -> 1
var tachoShares = []share{
	{0, 0}, {2000, 0.25}, {4000, 0.5}, {6000, 0.75}, {8000, 1},
}

// stoppedShares are values on the stopped scale, whose range is nought
// to a hundred. Picked by the cluster work, 2026-12-14, one on each
// piece. The share is by value, not by place: 25 is a quarter of the
// range, where its place, -45, is a third of the way along the travel.
//
//	25 -> 25 / 100 = 0.25
//	75 -> 0.75
var stoppedShares = []share{{25, 0.25}, {75, 0.75}}

// reversedShares are values on the reversed tachometer. The share is of
// the range from Least, whichever way the travel runs: 2000 / 8000.
var reversedShares = []share{{2000, 0.25}, {6000, 0.75}}

// TestShareRunsFromNoughtAtLeastToOneAtMost
//
//	tests: Scale.Share
//	behaviour: a value's share is nought at Least, one at Most, and its fraction of the range between
//	added: 2026-12-14
//
//	ft:id=cluster.scale.reading.share_runs_from_nought_at_least_to_one_at_most
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestShareRunsFromNoughtAtLeastToOneAtMost(t *testing.T) {
	checkShare(t, "tachometer", tachometer(), tachoShares)
	checkShare(t, "stopped", stopped(), stoppedShares)
	checkShare(t, "reversed", reversed(), reversedShares)
}

// heldShares are values outside, and just inside, the tachometer's
// range. Picked by the cluster work, 2026-12-14: far outside is held at
// nought or one, while 8 and 7992, a thousandth inside each end, are
// 8 / 8000 = 0.001 and 7992 / 8000 = 0.999.
var heldShares = []share{
	{farBelow, 0}, {farAbove, 1}, {8, 0.001}, {7992, 0.999},
}

// TestShareIsHeldAtNoughtAndOneOutsideTheRange
//
//	tests: Scale.Share
//	behaviour: a value outside the range has a share of nought or one, but just inside it does not
//	anti-test of: TestShareRunsFromNoughtAtLeastToOneAtMost
//	added: 2026-12-14
//
//	ft:id=cluster.scale.reading.share_is_held_at_nought_and_one_outside_the_range
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestShareIsHeldAtNoughtAndOneOutsideTheRange(t *testing.T) {
	checkShare(t, "tachometer", tachometer(), heldShares)
}

// wrapShares are values on the wrapping scale, sixty to a turn. Picked
// by the cluster work, 2026-12-14: the part of a turn each is through,
// from nought up to one, as v / 60 less its whole turns. A value below
// nought is through the turn from its own start: -15 / 60 is -0.25,
// which is 0.75 through the turn before.
//
//	0   -> 0
//	15  -> 0.25
//	45  -> 0.75
//	90  -> 1.5 - 1  = 0.5
//	-15 -> -0.25 + 1 = 0.75
var wrapShares = []share{{0, 0}, {15, 0.25}, {45, 0.75}, {90, 0.5}, {-15, 0.75}}

// TestAWrappingShareIsThePartOfATurn
//
//	tests: Scale.Share
//	behaviour: a wrapping scale's share is the part of a turn the value is through
//	added: 2026-12-14
//
//	ft:id=cluster.scale.reading.a_wrapping_share_is_the_part_of_a_turn
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWrappingShareIsThePartOfATurn(t *testing.T) {
	checkShare(t, "wrapping", wrapper(), wrapShares)
}

// wholeTurnShares are values at whole turns and just short of one.
// Picked by the cluster work, 2026-12-14: a whole turn is nought, never
// one, and 59.4 is 59.4 / 60 = 0.99 through.
//
//	60  -> 1 - 1   = 0
//	120 -> 2 - 2   = 0
//	-60 -> -1 + 1  = 0
//	59.4 -> 0.99
var wholeTurnShares = []share{{60, 0}, {120, 0}, {-60, 0}, {59.4, 0.99}}

// TestAWrappingShareNeverReachesOne
//
//	tests: Scale.Share
//	behaviour: a wrapping share starts again at nought at each whole turn and is never held at one
//	anti-test of: TestAWrappingShareIsThePartOfATurn
//	added: 2026-12-14
//
//	ft:id=cluster.scale.reading.a_wrapping_share_never_reaches_one
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWrappingShareNeverReachesOne(t *testing.T) {
	checkShare(t, "wrapping", wrapper(), wholeTurnShares)
}

// roleAt is a value and the role it is in, or none.
type roleAt struct {
	value  float64
	role   string
	banded bool
}

// checkRoles fails the test for each value not in the role worked.
func checkRoles(t *testing.T, name string, s scale.Scale, wants []roleAt) {
	t.Helper()
	for _, want := range wants {
		role, banded := s.Role(want.value)
		if role != want.role || banded != want.banded {
			t.Errorf("%s: Role(%v) = %q, %v, want %q, %v", name,
				want.value, role, banded, want.role, want.banded)
		}
	}
}

// insideBands are values in the tachometer's bands. Picked by the
// cluster work, 2026-12-14: one in the middle of each band, then each
// band's From, which is inside it. The green's To and the yellow's From
// are both 6000, which is yellow, since a band runs up to its To and
// not including it.
//
//	green  [1000, 6000): 3000, and 1000 itself
//	yellow [6000, 7000): 6500, and 6000 itself
//	red    [7000, 7800): 7400, and 7000 itself
var insideBands = []roleAt{
	{3000, greenRole, true}, {6500, yellowRole, true}, {7400, redRole, true},
	{greenFrom, greenRole, true}, {yellowFrom, yellowRole, true},
	{redFrom, redRole, true},
}

// TestAValueInsideABandIsInItsRoleAndSoIsAtItsFrom
//
//	tests: Scale.Role
//	behaviour: a value inside a band, or at its From, is in that band's role and banded
//	added: 2026-12-14
//
//	ft:id=cluster.scale.reading.a_value_inside_a_band_is_in_its_role_and_so_is_at_its_from
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAValueInsideABandIsInItsRoleAndSoIsAtItsFrom(t *testing.T) {
	checkRoles(t, "tachometer", tachometer(), insideBands)
}

// outsideBands are values in no band of the tachometer. Picked by the
// cluster work, 2026-12-14: the red's To, 7800, which is outside it as
// a band stops short of its To; a value just below the green's From;
// nought; and Most, above the red.
var outsideBands = []roleAt{
	{redTo, "", false}, {greenFrom - 1, "", false}, {0, "", false},
	{tachoMost, "", false},
}

// TestAValueAtABandsToOrOutsideEveryBandHasNoRole
//
//	tests: Scale.Role
//	behaviour: a value at a band's To, below the first band or above the last is in no band
//	anti-test of: TestAValueInsideABandIsInItsRoleAndSoIsAtItsFrom
//	added: 2026-12-14
//
//	ft:id=cluster.scale.reading.a_value_at_a_bands_to_or_outside_every_band_has_no_role
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAValueAtABandsToOrOutsideEveryBandHasNoRole(t *testing.T) {
	checkRoles(t, "tachometer", tachometer(), outsideBands)
	checkRoles(t, "plain", plain(), []roleAt{{bandFrom, "", false}})
}
