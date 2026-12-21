// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package geometry

import (
	"errors"
	"testing"
)

// TestTheClipperStopsWithAnErrorOnARingWithNoEar
//
//	tests: earCut
//	behaviour: a square wound clockwise has no corner that turns left, so it is refused, wrapping ErrPierce
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce_inner.the_clipper_stops_with_an_error_on_a_ring_with_no_ear
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheClipperStopsWithAnErrorOnARingWithNoEar(t *testing.T) {
	// Wound clockwise every corner turns right, so no corner is an ear and
	// a pass round the whole ring finds none.
	clockwise := []corner{{0, 0}, {0, 4}, {4, 4}, {4, 0}}
	triangles, err := earCut(clockwise, nil)
	if err == nil || !errors.Is(err, ErrPierce) {
		t.Errorf("a ring with no ear gave %v and %v", triangles, err)
	}
	if triangles != nil {
		t.Errorf("the refusal gave %d triangles as well", len(triangles))
	}
}

// TestTheClipperCutsTheSameRingWoundAnticlockwise
//
//	tests: earCut
//	behaviour: the same square wound anticlockwise is cut into 4 - 2 = 2 triangles
//	anti-test of: TestTheClipperStopsWithAnErrorOnARingWithNoEar
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce_inner.the_clipper_cuts_the_same_ring_wound_anticlockwise
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheClipperCutsTheSameRingWoundAnticlockwise(t *testing.T) {
	// Four corners, less two: two triangles.
	const want = 2
	anticlockwise := []corner{{0, 0}, {4, 0}, {4, 4}, {0, 4}}
	triangles, err := earCut(anticlockwise, nil)
	if err != nil || len(triangles) != want {
		t.Errorf("%d triangles and %v, not %d", len(triangles), err, want)
	}
}

// TestAHoleNoCornerOfTheRingSeesIsRefusedNotPanicked
//
//	tests: bridged
//	behaviour: a hole wholly right of the ring has no corner to join, and gives an error wrapping ErrPierce
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce_inner.a_hole_no_corner_of_the_ring_sees_is_refused_not_panicked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHoleNoCornerOfTheRingSeesIsRefusedNotPanicked(t *testing.T) {
	// The hole's rightmost corner is at x = 11, and every corner of the
	// ring is at x = 4 or less, so none lies to its right.
	ring := []corner{{0, 0}, {4, 0}, {0, 4}}
	hole := []corner{{10, 0}, {10, 1}, {11, 1}, {11, 0}}
	joined, err := bridged(ring, hole)
	if err == nil || !errors.Is(err, ErrPierce) || joined != nil {
		t.Errorf("a hole out of sight gave %v and %v", joined, err)
	}
}

// TestAHoleInsideTheRingIsJoinedToACorner
//
//	tests: bridged
//	behaviour: a small hole inside the triangle is joined, 3 + 4 + 2 = 9 corners
//	anti-test of: TestAHoleNoCornerOfTheRingSeesIsRefusedNotPanicked
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce_inner.a_hole_inside_the_ring_is_joined_to_a_corner
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHoleInsideTheRingIsJoinedToACorner(t *testing.T) {
	// The ring's corners, the hole's, and the two the bridge repeats.
	const want = 9
	ring := []corner{{0, 0}, {4, 0}, {0, 4}}
	hole := reversed([]corner{{.5, .5}, {1, .5}, {1, 1}, {.5, 1}})
	joined, err := bridged(ring, hole)
	if err != nil || len(joined) != want {
		t.Errorf("%d corners and %v, not %d", len(joined), err, want)
	}
}

// TestAnErrorFromJoiningAHoleGoesUpThroughJoined
//
//	tests: joined
//	behaviour: joined passes on the refusal of a hole nothing sees
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce_inner.an_error_from_joining_a_hole_goes_up_through_joined
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnErrorFromJoiningAHoleGoesUpThroughJoined(t *testing.T) {
	rings := [][]corner{{{0, 0}, {4, 0}, {0, 4}},
		{{10, 1}, {11, 1}, {11, 0}, {10, 0}}}
	if merged, err := joined(rings); err == nil || merged != nil {
		t.Errorf("a hole out of sight gave %v and %v", merged, err)
	}
}

// TestJoinedMergesAHoleThatIsSeen
//
//	tests: joined
//	behaviour: a hole inside the triangle is merged into one ring of 9 corners
//	anti-test of: TestAnErrorFromJoiningAHoleGoesUpThroughJoined
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce_inner.joined_merges_a_hole_that_is_seen
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestJoinedMergesAHoleThatIsSeen(t *testing.T) {
	const want = 9
	rings := [][]corner{{{0, 0}, {4, 0}, {0, 4}},
		{{.5, 1}, {1, 1}, {1, .5}, {.5, .5}}}
	if merged, err := joined(rings); err != nil || len(merged) != want {
		t.Errorf("%d corners and %v, not %d", len(merged), err, want)
	}
}

// TestTheClipperPassesOnTheErrorOfJoining
//
//	tests: earCut
//	behaviour: an error given with a ring comes back as it was, with no triangles
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce_inner.the_clipper_passes_on_the_error_of_joining
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheClipperPassesOnTheErrorOfJoining(t *testing.T) {
	fault := refusal("a hole nothing sees")
	triangles, err := earCut([]corner{{0, 0}, {4, 0}, {0, 4}}, fault)
	if err != fault || triangles != nil {
		t.Errorf("the error came back as %v with %v", err, triangles)
	}
}

// TestTheClipperCutsATriangleWhenJoiningGaveNoError
//
//	tests: earCut
//	behaviour: the same ring with no error given is cut into 3 - 2 = 1 triangle
//	anti-test of: TestTheClipperPassesOnTheErrorOfJoining
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce_inner.the_clipper_cuts_a_triangle_when_joining_gave_no_error
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheClipperCutsATriangleWhenJoiningGaveNoError(t *testing.T) {
	triangles, err := earCut([]corner{{0, 0}, {4, 0}, {0, 4}}, nil)
	if err != nil || len(triangles) != 1 {
		t.Errorf("%d triangles and %v, not 1", len(triangles), err)
	}
}
