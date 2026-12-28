// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"
)

// quiltSeed is the seed the cabin's quilt falls from.
const quiltSeed = 971

// cabinQuilt is the quilt on the cabin's bed, as its file has it.
func cabinQuilt(t *testing.T) vehicleBedding {
	t.Helper()
	return *roomParts(roomProfile(t, cabinRoom), "bed/quilt")[0].spec.Quilt
}

// blownQuilt is the cabin's quilt as it was when it looked like a raft.
func blownQuilt(t *testing.T) vehicleBedding {
	t.Helper()
	was := cabinQuilt(t)
	was.Puff, was.Loose, was.Heft, was.Slept = .009, .17, 0, .30
	was.Shift, was.Patches = [2]float64{.13, .36}, [2]int{37, 27}
	return was
}

// lies measures a fallen quilt: how high it stands over the mattress on the
// whole, and how far over the sole its lowest corner hangs.
func lies(q vehicleBedding) (high, corner float64) {
	net, count := q.fallen(quiltSeed), 0.0
	corner = q.Frame[2]
	for _, p := range net.at {
		x, z := math.Abs(p.X)-q.Bed[0]/2, math.Abs(p.Z)-q.Bed[1]/2
		if x < -quiltRound && z < -quiltRound {
			high, count = high+p.Y, count+1
		}
		corner = min(corner, p.Y+q.Frame[2])
	}
	return high / count, corner
}

// A quilt somebody slept under, in metres: how high it may stand on the whole,
// how low it must not lie, and how far off the sole its corner stays. Picked
// between the raft it was and a bed made for inspection.
const (
	quiltMost   = .014
	quiltLeast  = .003
	cornerClear = .06
)

// TestTheQuiltLiesDown
//
//	tests: vehicleBedding.fallen, vehicleBedding.weight
//	behaviour: the cabin's quilt lies low on the bed, not flat, and none of it
//	is on the sole
//	ft:id=manufacture.architeuthis_cabin_bed.the_quilt_lies_down
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheQuiltLiesDown(t *testing.T) {
	t.Parallel()
	high, corner := lies(cabinQuilt(t))
	t.Logf("it stands %.1f mm over the bed; its corner is %.0f mm off the sole",
		1000*high, 1000*corner)
	if high > quiltMost || high < quiltLeast || corner < cornerClear {
		t.Errorf("%.4f m high, a corner %.3f m off the sole", high, corner)
	}
}

// TestTheRaftIsSeen
//
//	tests: lies
//	behaviour: the quilt as it was stands higher than a quilt may, and its
//	corner lies on the sole
//	anti-test of: TestTheQuiltLiesDown
//	ft:id=manufacture.architeuthis_cabin_bed.the_raft_is_seen
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheRaftIsSeen(t *testing.T) {
	t.Parallel()
	high, corner := lies(blownQuilt(t))
	t.Logf("it stood %.1f mm over the bed; its corner was %.0f mm off the sole",
		1000*high, 1000*corner)
	if high <= quiltMost || corner >= cornerClear {
		t.Errorf("a raft %.3f m high, its corner %.3f m up, passes", high,
			corner)
	}
}

// bareMattress is the share of a mattress's top that its sheet leaves uncovered.
func bareMattress(sheet vehicleBedding) float64 {
	covers := sheet.heights(sheet.fallen(quiltSeed + 1))
	open := 0
	for _, high := range covers.high {
		if high < -quiltRound {
			open++
		}
	}
	return float64(open) / float64(len(covers.high))
}

// TestTheSheetCoversTheMattress
//
//	tests: vehicleBedding.heights
//	behaviour: no part of the cabin's mattress is bare
//	ft:id=manufacture.architeuthis_cabin_bed.the_sheet_covers
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheSheetCoversTheMattress(t *testing.T) {
	if share := bareMattress(*cabinQuilt(t).Sheet); share > .001 {
		t.Errorf("%.3f of the mattress is bare", share)
	}
}

// TestHalfASheetLeavesItBare
//
//	tests: bare
//	behaviour: the sheet as it was, for the head of the bed only, is told
//	anti-test of: TestTheSheetCoversTheMattress
//	ft:id=manufacture.architeuthis_cabin_bed.half_a_sheet
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestHalfASheetLeavesItBare(t *testing.T) {
	was := *cabinQuilt(t).Sheet
	was.Patches, was.Patch = [2]int{30, 11}, .083
	was.Shift, was.Loose, was.Heft = [2]float64{0, -.62}, .12, 0
	share := bareMattress(was)
	t.Logf("%.2f of the mattress was bare", share)
	if share < .2 {
		t.Errorf("half a sheet leaves %.3f bare", share)
	}
}
