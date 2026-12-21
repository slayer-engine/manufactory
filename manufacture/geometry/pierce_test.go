// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package geometry_test

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// pierceTolerance is how far a sum of areas or a volume may stray from the
// number worked by hand. It was picked by the cockpit work, 2026-12-15: the
// sums are of a few products of numbers under ten, which doubles hold to
// better than a part in 1e12, so 1e-9 is loose enough to pass rounding and
// tight enough to fail a missing triangle.
const pierceTolerance = 1e-9

// A ring is a list of corners, x then y.
type ring = [][2]float64

// outerSquare is a square four on a side with its corner at the origin,
// wound anticlockwise. Picked by the cockpit work, 2026-12-15, for sums
// that are easy to do by hand: its area is 4 x 4 = 16.
var outerSquare = square(0, 0, 4, 4)

// middleHole is a square hole two on a side in the middle of outerSquare.
// Picked by the cockpit work, 2026-12-15: its area is 2 x 2 = 4, and it
// is a metre clear of every edge of outerSquare.
var middleHole = square(1, 1, 3, 3)

// lowerHole and upperHole are two holes a metre on a side, near opposite
// corners of outerSquare and clear of each other and of its edges. Picked
// by the cockpit work, 2026-12-15: each has area 1 x 1 = 1.
var (
	lowerHole = square(.5, .5, 1.5, 1.5)
	upperHole = square(2.5, 2.5, 3.5, 3.5)
)

// elOutline is an L-shaped, concave outline: outerSquare with its upper
// right quarter, the square from (2, 2) to (4, 4), taken away. Picked by
// the cockpit work, 2026-12-15, so that the notch lies inside the box of
// the corners. Its area, by the shoelace sum, is 16 - 4 = 12.
var elOutline = ring{{0, 0}, {4, 0}, {4, 2}, {2, 2}, {2, 4}, {0, 4}}

// square is the ring of a rectangle's four corners from the least x and
// least y, wound anticlockwise.
func square(x0, y0, x1, y1 float64) ring {
	return ring{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}
}

// reversed is a ring wound the other way.
func reversed(one ring) ring {
	other := make(ring, len(one))
	for index, corner := range one {
		other[len(one)-1-index] = corner
	}
	return other
}

// circlePoints is a regular polygon of count corners on a circle of the
// radius about the origin, wound anticlockwise.
func circlePoints(count int, radius float64) ring {
	one := make(ring, count)
	for index := range one {
		sin, cos := math.Sincos(2 * math.Pi * float64(index) / float64(count))
		one[index] = [2]float64{radius * cos, radius * sin}
	}
	return one
}

// gridOfHoles is count square holes a metre on a side, twenty to a row,
// four metres apart, the first with its corner at (2, 2): all inside a
// square a hundred metres wide with its corner at the origin.
func gridOfHoles(count int) []ring {
	const (
		perRow = 20
		pitch  = 4
		first  = 2
	)
	holes := make([]ring, count)
	for index := range holes {
		x := float64(first + pitch*(index%perRow))
		y := float64(first + pitch*(index/perRow))
		holes[index] = square(x, y, x+1, y+1)
	}
	return holes
}

// signedArea is a triangle's area, positive when its corners go
// anticlockwise: half the cross product of two sides.
func signedArea(tri [3][2]float64) float64 {
	a, b, c := tri[0], tri[1], tri[2]
	return ((b[0]-a[0])*(c[1]-a[1]) - (b[1]-a[1])*(c[0]-a[0])) / 2
}

// centroid is the middle of a triangle's three corners.
func centroid(tri [3][2]float64) [2]float64 {
	return [2]float64{(tri[0][0] + tri[1][0] + tri[2][0]) / 3,
		(tri[0][1] + tri[1][1] + tri[2][1]) / 3}
}

// within is whether a point is inside a ring, by counting the ring's edges
// a ray to the right of the point crosses: odd is inside. It serves a ring
// wound either way, and is for points clear of the ring's edges.
func within(one ring, point [2]float64) bool {
	inside := false
	for index, a := range one {
		b := one[(index+1)%len(one)]
		if (a[1] > point[1]) == (b[1] > point[1]) {
			continue
		}
		cross := a[0] + (point[1]-a[1])/(b[1]-a[1])*(b[0]-a[0])
		if cross > point[0] {
			inside = !inside
		}
	}
	return inside
}

// cutRings is the triangles of rings the test expects to be cut, or the end of
// the test.
func cutRings(t *testing.T, outline ring, holes []ring) [][3][2]float64 {
	t.Helper()
	tris, err := geometry.Pierced(outline, holes)
	if err != nil {
		t.Fatalf("rings that should be cut were refused: %v", err)
	}
	return tris
}

// refuses is whether Pierced refuses the rings, with an error that wraps
// ErrPierce.
func refuses(t *testing.T, outline ring, holes []ring) bool {
	t.Helper()
	tris, err := geometry.Pierced(outline, holes)
	if err == nil {
		return false
	}
	if tris != nil {
		t.Errorf("a refusal gave %d triangles as well", len(tris))
	}
	if !errors.Is(err, geometry.ErrPierce) {
		t.Errorf("the refusal %q does not wrap ErrPierce", err)
	}
	return true
}

// sumArea is the signed areas of the triangles added up.
func sumArea(tris [][3][2]float64) float64 {
	total := 0.0
	for _, tri := range tris {
		total += signedArea(tri)
	}
	return total
}

// checkCovers fails the test unless the triangles number count, add up to
// area, are each anticlockwise with area, and each have their centroid
// inside the outline and inside no hole.
func checkCovers(t *testing.T, tris [][3][2]float64, outline ring,
	holes []ring, count int, area float64) {
	t.Helper()
	if len(tris) != count {
		t.Errorf("%d triangles, not %d", len(tris), count)
	}
	if got := sumArea(tris); math.Abs(got-area) > pierceTolerance {
		t.Errorf("the triangles cover %g, not %g", got, area)
	}
	for index, tri := range tris {
		if signedArea(tri) <= 0 {
			t.Errorf("triangle %d %v is not anticlockwise with area", index, tri)
		}
		middle := centroid(tri)
		if !within(outline, middle) {
			t.Errorf("triangle %d %v is outside the outline", index, tri)
		}
		for which, hole := range holes {
			if within(hole, middle) {
				t.Errorf("triangle %d %v is inside hole %d", index, tri, which)
			}
		}
	}
}

// TestASquareWithASquareHoleIsEightTriangles
//
//	tests: Pierced
//	behaviour: four corners and a hole of four give 4 + 4 + 2 - 2 = 8 triangles
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_square_with_a_square_hole_is_eight_triangles
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASquareWithASquareHoleIsEightTriangles(t *testing.T) {
	// Corners 4 + 4, plus twice one hole, less two: 8 + 2 - 2 = 8.
	const want = 8
	tris := cutRings(t, outerSquare, []ring{middleHole})
	if len(tris) != want {
		t.Errorf("%d triangles, not %d", len(tris), want)
	}
}

// TestASquareWithNoHoleIsTwoTriangles
//
//	tests: Pierced
//	behaviour: the same square with no hole is 4 + 0 - 2 = 2 triangles, covering 16
//	anti-test of: TestASquareWithASquareHoleIsEightTriangles
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_square_with_no_hole_is_two_triangles
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASquareWithNoHoleIsTwoTriangles(t *testing.T) {
	// Corners 4, no hole, less two: 2 triangles, the whole 4 x 4 = 16.
	const wantCount, wantArea = 2, 16.0
	checkCovers(t, cutRings(t, outerSquare, nil), outerSquare, nil,
		wantCount, wantArea)
}

// TestTrianglesCoverTheSquareLessItsHole
//
//	tests: Pierced
//	behaviour: triangles are anticlockwise, cover 16 - 4 = 12 and none sits in the hole
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.triangles_cover_the_square_less_its_hole
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTrianglesCoverTheSquareLessItsHole(t *testing.T) {
	// The outline's 4 x 4 = 16 less the hole's 2 x 2 = 4 is 12.
	const wantCount, wantArea = 8, 12.0
	holes := []ring{middleHole}
	checkCovers(t, cutRings(t, outerSquare, holes), outerSquare, holes,
		wantCount, wantArea)
}

// TestASecondHoleTakesAnotherAreaOff
//
//	tests: Pierced
//	behaviour: two holes of area 1 leave 16 - 1 - 1 = 14 in 14 triangles, none in a hole
//	anti-test of: TestTrianglesCoverTheSquareLessItsHole
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_second_hole_takes_another_area_off
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASecondHoleTakesAnotherAreaOff(t *testing.T) {
	// Corners 4 + 4 + 4 = 12, plus twice two holes, less two: 14. The area
	// is 16 less 1 x 1 twice: 14.
	const wantCount, wantArea = 14, 14.0
	holes := []ring{lowerHole, upperHole}
	checkCovers(t, cutRings(t, outerSquare, holes), outerSquare, holes,
		wantCount, wantArea)
}

// TestEveryTriangleCornerIsAnInputCorner
//
//	tests: Pierced
//	behaviour: no triangle has a corner that is not a corner of the outline or a hole
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.every_triangle_corner_is_an_input_corner
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEveryTriangleCornerIsAnInputCorner(t *testing.T) {
	holes := []ring{lowerHole}
	given := map[[2]float64]bool{}
	for _, corner := range elOutline {
		given[corner] = true
	}
	for _, corner := range lowerHole {
		given[corner] = true
	}
	for index, tri := range cutRings(t, elOutline, holes) {
		for _, corner := range tri {
			if !given[corner] {
				t.Errorf("triangle %d has the corner %v, which was not given",
					index, corner)
			}
		}
	}
}

// TestEveryInputCornerIsUsed
//
//	tests: Pierced
//	behaviour: every corner of the outline and of a hole is a corner of some triangle
//	anti-test of: TestEveryTriangleCornerIsAnInputCorner
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.every_input_corner_is_used
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEveryInputCornerIsUsed(t *testing.T) {
	holes := []ring{lowerHole}
	used := map[[2]float64]bool{}
	for _, tri := range cutRings(t, elOutline, holes) {
		for _, corner := range tri {
			used[corner] = true
		}
	}
	for _, one := range []ring{elOutline, lowerHole} {
		for _, corner := range one {
			if !used[corner] {
				t.Errorf("the corner %v was given and no triangle has it", corner)
			}
		}
	}
}

// TestAnElOutlineWithAHoleIsCutInsideTheEl
//
//	tests: Pierced
//	behaviour: an L-shaped outline less a hole covers 12 - 1 = 11 in 6 + 4 + 2 - 2 = 10 triangles
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.an_el_outline_with_a_hole_is_cut_inside_the_el
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnElOutlineWithAHoleIsCutInsideTheEl(t *testing.T) {
	// The L is 16 less its 2 x 2 notch: 12. The hole is 1 x 1. Corners 6 + 4,
	// plus twice one hole, less two: 10. No centroid may be in the notch,
	// which checkCovers finds as being outside the outline.
	const wantCount, wantArea = 10, 11.0
	holes := []ring{lowerHole}
	checkCovers(t, cutRings(t, elOutline, holes), elOutline, holes,
		wantCount, wantArea)
}

// TestAnElOutlineWithNoHoleIsFourTriangles
//
//	tests: Pierced
//	behaviour: the L-shaped outline alone covers 12 in 6 - 2 = 4 triangles, none in its notch
//	anti-test of: TestAnElOutlineWithAHoleIsCutInsideTheEl
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.an_el_outline_with_no_hole_is_four_triangles
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnElOutlineWithNoHoleIsFourTriangles(t *testing.T) {
	const wantCount, wantArea = 4, 12.0
	checkCovers(t, cutRings(t, elOutline, nil), elOutline, nil,
		wantCount, wantArea)
}

// TestAClockwiseOutlineGivesAnticlockwiseTriangles
//
//	tests: Pierced
//	behaviour: an outline wound clockwise is cut into 2 anticlockwise triangles covering 16
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_clockwise_outline_gives_anticlockwise_triangles
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAClockwiseOutlineGivesAnticlockwiseTriangles(t *testing.T) {
	// The same square wound the other way: 4 - 2 = 2 triangles, 4 x 4 = 16.
	const wantCount, wantArea = 2, 16.0
	clockwise := reversed(outerSquare)
	checkCovers(t, cutRings(t, clockwise, nil), clockwise, nil,
		wantCount, wantArea)
}

// TestACrossedOutlineIsRefusedWhicheverWayItIsWound
//
//	tests: Pierced
//	behaviour: an outline whose edges cross is refused though its net area is not nought
//	anti-test of: TestAClockwiseOutlineGivesAnticlockwiseTriangles
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_crossed_outline_is_refused_whichever_way_it_is_wound
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACrossedOutlineIsRefusedWhicheverWayItIsWound(t *testing.T) {
	// The last edge, (1, 3) to (1, -1), crosses the first, (0, 0) to
	// (4, 0), at (1, 0). The shoelace sum is 17, so the net area is 8.5.
	crossed := ring{{0, 0}, {4, 0}, {4, 3}, {1, 3}, {1, -1}}
	if !refuses(t, crossed, nil) {
		t.Error("an outline that crosses itself was cut")
	}
	if !refuses(t, reversed(crossed), nil) {
		t.Error("the same crossed outline, reversed, was cut")
	}
}

// TestAHoleWoundEitherWayTakesItsOwnAreaOff
//
//	tests: Pierced
//	behaviour: a hole wound either way leaves 16 - 4 = 12 in 8 triangles
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_hole_wound_either_way_takes_its_own_area_off
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHoleWoundEitherWayTakesItsOwnAreaOff(t *testing.T) {
	// 4 x 4 less 2 x 2, whichever way the hole is wound.
	const wantCount, wantArea = 8, 12.0
	for name, hole := range map[string]ring{
		"anticlockwise": middleHole, "clockwise": reversed(middleHole)} {
		holes := []ring{hole}
		t.Run(name, func(t *testing.T) {
			checkCovers(t, cutRings(t, outerSquare, holes), outerSquare,
				holes, wantCount, wantArea)
		})
	}
}

// TestAHoleNeverAddsItsAreaBack
//
//	tests: Pierced
//	behaviour: a hole of either winding never gives 16 + 4 = 20 or the whole 16
//	anti-test of: TestAHoleWoundEitherWayTakesItsOwnAreaOff
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_hole_never_adds_its_area_back
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHoleNeverAddsItsAreaBack(t *testing.T) {
	// Adding the hole's 4 to the outline's 16 would be 20, and forgetting
	// it would be 16: neither may be the total.
	const added, forgotten = 20.0, 16.0
	for _, hole := range []ring{middleHole, reversed(middleHole)} {
		got := sumArea(cutRings(t, outerSquare, []ring{hole}))
		if math.Abs(got-added) < pierceTolerance ||
			math.Abs(got-forgotten) < pierceTolerance {
			t.Errorf("the hole %v changes the area to %g", hole, got)
		}
	}
}

// TestTheSameRingsGiveTheSameTrianglesInTheSameOrder
//
//	tests: Pierced
//	behaviour: cutting the same rings twice gives equal lists of triangles
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.the_same_rings_give_the_same_triangles_in_the_same_order
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameRingsGiveTheSameTrianglesInTheSameOrder(t *testing.T) {
	holes := []ring{lowerHole}
	first := cutRings(t, elOutline, holes)
	second := cutRings(t, elOutline, holes)
	if !reflect.DeepEqual(first, second) {
		t.Errorf("the same rings gave %v and then %v", first, second)
	}
}

// TestOtherRingsGiveOtherTriangles
//
//	tests: Pierced
//	behaviour: the same outline with its hole moved a quarter metre gives different triangles
//	anti-test of: TestTheSameRingsGiveTheSameTrianglesInTheSameOrder
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.other_rings_give_other_triangles
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestOtherRingsGiveOtherTriangles(t *testing.T) {
	// The hole's corners move a quarter of a metre along x, picked by the
	// cockpit work, 2026-12-15: a move that keeps it inside the L.
	const moved = .25
	shifted := square(.5+moved, .5, 1.5+moved, 1.5)
	first := cutRings(t, elOutline, []ring{lowerHole})
	second := cutRings(t, elOutline, []ring{shifted})
	if reflect.DeepEqual(first, second) {
		t.Error("a moved hole gave the same triangles")
	}
}

// TestRingsWithFewerThanThreeCornersAreRefused
//
//	tests: Pierced
//	behaviour: an outline or a hole of two corners is refused, wrapping ErrPierce
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.rings_with_fewer_than_three_corners_are_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestRingsWithFewerThanThreeCornersAreRefused(t *testing.T) {
	two := ring{{1, 1}, {2, 2}}
	if !refuses(t, two, nil) {
		t.Error("an outline of two corners was cut")
	}
	if !refuses(t, outerSquare, []ring{two}) {
		t.Error("a hole of two corners was cut")
	}
	if !refuses(t, outerSquare, []ring{middleHole, {}}) {
		t.Error("a hole of no corners was cut")
	}
}

// TestRingsOfThreeCornersAreAccepted
//
//	tests: Pierced
//	behaviour: an outline of three corners and a hole of three are cut into 1 and 3 triangles
//	anti-test of: TestRingsWithFewerThanThreeCornersAreRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.rings_of_three_corners_are_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestRingsOfThreeCornersAreAccepted(t *testing.T) {
	// A triangle alone: 3 - 2 = 1 triangle. A triangle in a square, with a
	// triangle hole: 4 + 3 + 2 - 2 = 7.
	three := ring{{1, 1}, {2, 1}, {2, 2}}
	if got := len(cutRings(t, ring{{0, 0}, {4, 0}, {0, 4}}, nil)); got != 1 {
		t.Errorf("a triangle gave %d triangles, not 1", got)
	}
	if got := len(cutRings(t, outerSquare, []ring{three})); got != 7 {
		t.Errorf("a square with a triangular hole gave %d, not 7", got)
	}
}

// TestACornerThatIsNotFiniteIsRefused
//
//	tests: Pierced
//	behaviour: a nan or an infinite corner, in the outline or a hole, is refused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_corner_that_is_not_finite_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACornerThatIsNotFiniteIsRefused(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	for name, outline := range map[string]ring{
		"nan x":     {{nan, 0}, {4, 0}, {4, 4}, {0, 4}},
		"nan y":     {{0, 0}, {4, nan}, {4, 4}, {0, 4}},
		"infinite":  {{0, 0}, {4, 0}, {4, inf}, {0, 4}},
		"minus inf": {{0, 0}, {4, 0}, {4, 4}, {-inf, 4}},
	} {
		if !refuses(t, outline, nil) {
			t.Errorf("an outline with %s was cut", name)
		}
	}
	if !refuses(t, outerSquare, []ring{{{1, 1}, {3, nan}, {3, 3}, {1, 3}}}) {
		t.Error("a hole with a nan corner was cut")
	}
	if !refuses(t, outerSquare, []ring{{{1, 1}, {inf, 1}, {3, 3}, {1, 3}}}) {
		t.Error("a hole with an infinite corner was cut")
	}
}

// TestALargeCornerThatIsFiniteIsAccepted
//
//	tests: Pierced
//	behaviour: a square a million metres wide, all its corners finite, is cut into 2 triangles
//	anti-test of: TestACornerThatIsNotFiniteIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_large_corner_that_is_finite_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALargeCornerThatIsFiniteIsAccepted(t *testing.T) {
	// A million metres, picked by the cockpit work, 2026-12-15: far larger
	// than any plate, and its area, 1e12, a number a double holds exactly.
	const wide = 1e6
	if got := len(cutRings(t, square(0, 0, wide, wide), nil)); got != 2 {
		t.Errorf("%d triangles, not 2", got)
	}
}

// TestARingThatEnclosesNoAreaIsRefused
//
//	tests: Pierced
//	behaviour: three collinear corners, or three repeated, in the outline or a hole, are refused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_ring_that_encloses_no_area_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARingThatEnclosesNoAreaIsRefused(t *testing.T) {
	line := ring{{0, 0}, {1, 0}, {2, 0}}
	point := ring{{1, 1}, {1, 1}, {1, 1}}
	if !refuses(t, line, nil) {
		t.Error("an outline along a line was cut")
	}
	if !refuses(t, point, nil) {
		t.Error("an outline of one point was cut")
	}
	if !refuses(t, outerSquare, []ring{{{1, 1}, {2, 1}, {3, 1}}}) {
		t.Error("a hole along a line was cut")
	}
	if !refuses(t, outerSquare, []ring{point}) {
		t.Error("a hole of one point was cut")
	}
}

// TestAThinRingThatEnclosesAreaIsAccepted
//
//	tests: Pierced
//	behaviour: a triangle four metres by a millimetre, area 0.002, is cut into 1 triangle
//	anti-test of: TestARingThatEnclosesNoAreaIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_thin_ring_that_encloses_area_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAThinRingThatEnclosesAreaIsAccepted(t *testing.T) {
	// Half of 4 x 0.001 is 0.002. A millimetre, picked by the cockpit work,
	// 2026-12-15: the thinnest sliver a plate's web is ever cut to is a
	// hundredth of that.
	const thin = .001
	tris := cutRings(t, ring{{0, 0}, {4, 0}, {0, thin}}, nil)
	if len(tris) != 1 || math.Abs(sumArea(tris)-.002) > pierceTolerance {
		t.Errorf("a thin triangle gave %v", tris)
	}
}

// TestMoreHolesThanTheLimitAreRefused
//
//	tests: Pierced
//	behaviour: 257 holes, one over PierceMostHoles, are refused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.more_holes_than_the_limit_are_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestMoreHolesThanTheLimitAreRefused(t *testing.T) {
	// Each hole is whole and clear of the rest: only the count is wrong.
	big := square(0, 0, 100, 100)
	if !refuses(t, big, gridOfHoles(geometry.PierceMostHoles+1)) {
		t.Error("257 holes were cut")
	}
}

// TestAsManyHolesAsTheLimitAreAccepted
//
//	tests: Pierced
//	behaviour: 256 holes cut a hundred-metre square into 4 + 1024 + 512 - 2 = 1538 triangles
//	anti-test of: TestMoreHolesThanTheLimitAreRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.as_many_holes_as_the_limit_are_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAsManyHolesAsTheLimitAreAccepted(t *testing.T) {
	// Corners 4 + 256 x 4 = 1028, plus twice 256 holes, less two: 1538.
	const want = 1538
	big := square(0, 0, 100, 100)
	if got := len(cutRings(t, big, gridOfHoles(geometry.PierceMostHoles))); got != want {
		t.Errorf("%d triangles, not %d", got, want)
	}
}

// TestMoreCornersThanTheLimitAreRefusedBetweenThem
//
//	tests: Pierced
//	behaviour: an outline of 16381 corners and a hole of four, one over PierceMostPoints, is refused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.more_corners_than_the_limit_are_refused_between_them
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestMoreCornersThanTheLimitAreRefusedBetweenThem(t *testing.T) {
	// 16381 + 4 = 16385, one over 16384. The hole is a metre across, in a
	// polygon a thousand metres in radius.
	outline := circlePoints(geometry.PierceMostPoints-3, 1000)
	hole := square(-.5, -.5, .5, .5)
	if !refuses(t, outline, []ring{hole}) {
		t.Error("16385 corners between the rings were cut")
	}
}

// TestAsManyCornersAsTheLimitAreAcceptedBetweenThem
//
//	tests: Pierced
//	behaviour: 16380 corners and a hole of four cut into 16380 + 4 + 2 - 2 = 16384 triangles
//	anti-test of: TestMoreCornersThanTheLimitAreRefusedBetweenThem
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.as_many_corners_as_the_limit_are_accepted_between_them
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAsManyCornersAsTheLimitAreAcceptedBetweenThem(t *testing.T) {
	// 16380 + 4 = 16384 corners, plus twice one hole, less two.
	const want = 16384
	outline := circlePoints(geometry.PierceMostPoints-4, 1000)
	hole := square(-.5, -.5, .5, .5)
	if got := len(cutRings(t, outline, []ring{hole})); got != want {
		t.Errorf("%d triangles, not %d", got, want)
	}
}

// TestAHoleThatCrossesItselfIsRefused
//
//	tests: Pierced
//	behaviour: a hole whose edges cross each other is refused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_hole_that_crosses_itself_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHoleThatCrossesItselfIsRefused(t *testing.T) {
	// In a square eight metres wide. The hole's fourth edge, (3, 5) to
	// (3, 1), crosses its first, (2, 2) to (6, 2), at (3, 2).
	big := square(0, 0, 8, 8)
	crossed := ring{{2, 2}, {6, 2}, {6, 5}, {3, 5}, {3, 1}}
	if !refuses(t, big, []ring{crossed}) {
		t.Error("a hole that crosses itself was cut")
	}
}

// TestAHoleWhoseEdgesStopShortOfEachOtherIsAccepted
//
//	tests: Pierced
//	behaviour: the same hole with its last corner at (3, 2.5) is cut into 4 + 5 + 2 - 2 = 9 triangles
//	anti-test of: TestAHoleThatCrossesItselfIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_hole_whose_edges_stop_short_of_each_other_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHoleWhoseEdgesStopShortOfEachOtherIsAccepted(t *testing.T) {
	// Corners 4 + 5, plus twice one hole, less two: 9.
	const want = 9
	big := square(0, 0, 8, 8)
	open := ring{{2, 2}, {6, 2}, {6, 5}, {3, 5}, {3, 2.5}}
	if got := len(cutRings(t, big, []ring{open})); got != want {
		t.Errorf("%d triangles, not %d", got, want)
	}
}

// TestAHoleThatTouchesTheOutlineIsRefused
//
//	tests: Pierced
//	behaviour: a hole with a corner on an edge of the outline is refused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_hole_that_touches_the_outline_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHoleThatTouchesTheOutlineIsRefused(t *testing.T) {
	// The corner (0, 1) lies on the outline's edge from (0, 4) to (0, 0).
	touching := ring{{0, 1}, {1, 1}, {1, 2}}
	if !refuses(t, outerSquare, []ring{touching}) {
		t.Error("a hole touching the outline was cut")
	}
}

// TestAHoleHalfAMetreFromTheOutlineIsAccepted
//
//	tests: Pierced
//	behaviour: the same hole moved half a metre clear of the edge is cut into 4 + 3 + 2 - 2 = 7
//	anti-test of: TestAHoleThatTouchesTheOutlineIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_hole_half_a_metre_from_the_outline_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHoleHalfAMetreFromTheOutlineIsAccepted(t *testing.T) {
	// Corners 4 + 3, plus twice one hole, less two: 7.
	const want = 7
	clear := ring{{.5, 1}, {1.5, 1}, {1.5, 2}}
	if got := len(cutRings(t, outerSquare, []ring{clear})); got != want {
		t.Errorf("%d triangles, not %d", got, want)
	}
}

// TestTwoHolesThatShareAnEdgeAreRefused
//
//	tests: Pierced
//	behaviour: two holes with the edge x = 2 in common are refused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.two_holes_that_share_an_edge_are_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoHolesThatShareAnEdgeAreRefused(t *testing.T) {
	left, right := square(1, 1, 2, 2), square(2, 1, 3, 2)
	if !refuses(t, outerSquare, []ring{left, right}) {
		t.Error("two holes sharing an edge were cut")
	}
}

// TestTwoHolesHalfAMetreApartAreAccepted
//
//	tests: Pierced
//	behaviour: the second hole moved to x = 2.5 gives 4 + 8 + 4 - 2 = 14 triangles
//	anti-test of: TestTwoHolesThatShareAnEdgeAreRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.two_holes_half_a_metre_apart_are_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoHolesHalfAMetreApartAreAccepted(t *testing.T) {
	// Corners 4 + 4 + 4, plus twice two holes, less two: 14.
	const want = 14
	left, right := square(1, 1, 2, 2), square(2.5, 1, 3.5, 2)
	if got := len(cutRings(t, outerSquare, []ring{left, right})); got != want {
		t.Errorf("%d triangles, not %d", got, want)
	}
}

// TestAHoleNotWhollyInsideTheOutlineIsRefused
//
//	tests: Pierced
//	behaviour: holes wholly outside, across an edge, or in the L's notch are refused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_hole_not_wholly_inside_the_outline_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHoleNotWhollyInsideTheOutlineIsRefused(t *testing.T) {
	// Outside: from x = 5 to 6, beyond the square's x = 4. Across: from
	// x = 3 to 5. The notch: the square from (2.5, 2.5) to (3.5, 3.5) is
	// inside the box of the L's corners and clear of its edges, and yet
	// outside the L.
	if !refuses(t, outerSquare, []ring{square(5, 1, 6, 2)}) {
		t.Error("a hole wholly outside was cut")
	}
	if !refuses(t, outerSquare, []ring{square(3, 1, 5, 2)}) {
		t.Error("a hole across the edge was cut")
	}
	if !refuses(t, elOutline, []ring{upperHole}) {
		t.Error("a hole in the L's notch was cut")
	}
}

// TestAHoleWhollyInsideTheOutlineIsAccepted
//
//	tests: Pierced
//	behaviour: a hole inside the L, clear of its edges, gives 6 + 4 + 2 - 2 = 10 triangles
//	anti-test of: TestAHoleNotWhollyInsideTheOutlineIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_hole_wholly_inside_the_outline_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHoleWhollyInsideTheOutlineIsAccepted(t *testing.T) {
	// Corners 6 + 4, plus twice one hole, less two: 10.
	const want = 10
	if got := len(cutRings(t, elOutline, []ring{lowerHole})); got != want {
		t.Errorf("%d triangles, not %d", got, want)
	}
}

// TestAHoleInsideAnotherHoleIsRefused
//
//	tests: Pierced
//	behaviour: a hole from 2 to 4 inside a hole from 1 to 5, edges clear, is refused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_hole_inside_another_hole_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHoleInsideAnotherHoleIsRefused(t *testing.T) {
	wide := square(0, 0, 6, 6)
	if !refuses(t, wide, []ring{square(1, 1, 5, 5), square(2, 2, 4, 4)}) {
		t.Error("a hole inside a hole was cut")
	}
	if !refuses(t, wide, []ring{square(2, 2, 4, 4), square(1, 1, 5, 5)}) {
		t.Error("a hole inside a hole, listed first, was cut")
	}
}

// TestAHoleBesideAnotherHoleIsAccepted
//
//	tests: Pierced
//	behaviour: the small hole moved out beside the large one gives 4 + 8 + 4 - 2 = 14 triangles
//	anti-test of: TestAHoleInsideAnotherHoleIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_hole_beside_another_hole_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHoleBesideAnotherHoleIsAccepted(t *testing.T) {
	// The large hole runs to x = 5 and the plate to x = 6; the small hole
	// lies between, from x = 5.25 to 5.75. Corners 4 + 4 + 4, plus twice two
	// holes, less two: 14.
	const want = 14
	wide := square(0, 0, 6, 6)
	holes := []ring{square(1, 1, 5, 5), square(5.25, 2, 5.75, 4)}
	if got := len(cutRings(t, wide, holes)); got != want {
		t.Errorf("%d triangles, not %d", got, want)
	}
}

// plateFaces is a pierced plate's skin, or the end of the test.
func plateFaces(t *testing.T, outline ring, holes []ring,
	thick float64) [][3]maths.Vec {
	t.Helper()
	skin, err := geometry.PiercedPlate[[3]maths.Vec](outline, holes, thick)
	if err != nil {
		t.Fatalf("a plate that should be cut was refused: %v", err)
	}
	return skin
}

// faceNormal is a face's normal, as the cross product of two sides: its
// length is twice the face's area.
func faceNormal(face [3]maths.Vec) maths.Vec {
	return face[1].Sub(face[0]).Cross(face[2].Sub(face[0]))
}

// wall is the line of a vertical face in the plane: its axis, 'x' for a
// face with every corner at one x, and where along that axis.
type wall struct {
	axis byte
	at   float64
}

// wallOf is the wall a vertical face is part of, and whether it is in
// one: its corners all at one x or all at one y.
func wallOf(face [3]maths.Vec) (wall, bool) {
	if face[0].X == face[1].X && face[1].X == face[2].X {
		return wall{'x', face[0].X}, true
	}
	if face[0].Y == face[1].Y && face[1].Y == face[2].Y {
		return wall{'y', face[0].Y}, true
	}
	return wall{}, false
}

// outlineWalls is the way each wall of outerSquare faces, out of the
// plate: the left wall at x = 0 faces -x, the right at x = 4 faces +x,
// the front at y = 0 faces -y and the far at y = 4 faces +y.
var outlineWalls = map[wall]maths.Vec{
	{'x', 0}: maths.V(-1, 0, 0), {'x', 4}: maths.V(1, 0, 0),
	{'y', 0}: maths.V(0, -1, 0), {'y', 4}: maths.V(0, 1, 0),
}

// holeWalls is the way each wall of middleHole faces, into the hole: the
// wall at x = 1 is the hole's left, and faces +x, towards the hole's
// middle; at x = 3 it faces -x; at y = 1 it faces +y; at y = 3 it faces -y.
var holeWalls = map[wall]maths.Vec{
	{'x', 1}: maths.V(1, 0, 0), {'x', 3}: maths.V(-1, 0, 0),
	{'y', 1}: maths.V(0, 1, 0), {'y', 3}: maths.V(0, -1, 0),
}

// checkWalls fails the test unless there are count vertical faces in the
// skin on the walls in the table, each facing the way the table says.
func checkWalls(t *testing.T, skin [][3]maths.Vec, table map[wall]maths.Vec,
	count int) {
	t.Helper()
	seen := 0
	for _, face := range skin {
		line, vertical := wallOf(face)
		want, listed := table[line]
		if !vertical || !listed {
			continue
		}
		seen++
		normal := faceNormal(face)
		if got := normal.Scale(1 / normal.Len()); got.Sub(want).Len() >
			pierceTolerance {
			t.Errorf("the wall %c = %g has a face facing %v, not %v",
				line.axis, line.at, got, want)
		}
	}
	if seen != count {
		t.Errorf("%d faces on those walls, not %d", seen, count)
	}
}

// TestAPlatesVolumeIsItsAreaTimesItsThickness
//
//	tests: PiercedPlate
//	behaviour: a 4 by 4 plate with a 2 by 2 hole, half a metre thick, holds 12 x 0.5 = 6
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_plates_volume_is_its_area_times_its_thickness
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPlatesVolumeIsItsAreaTimesItsThickness(t *testing.T) {
	// The region is 16 - 4 = 12 and the plate is half a metre thick: 6.
	const thick, want = .5, 6.0
	skin := plateFaces(t, outerSquare, []ring{middleHole}, thick)
	if got := geometry.Volume(skin); math.Abs(got-want) > pierceTolerance {
		t.Errorf("the plate holds %g, not %g", got, want)
	}
}

// TestAPlatesHoleIsVoidAndItsThicknessCounts
//
//	tests: PiercedPlate
//	behaviour: the plate holds neither 16 x 0.5 = 8 with the hole filled nor 12 with no thickness
//	anti-test of: TestAPlatesVolumeIsItsAreaTimesItsThickness
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_plates_hole_is_void_and_its_thickness_counts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPlatesHoleIsVoidAndItsThicknessCounts(t *testing.T) {
	// Filled, the 4 x 4 plate would hold 16 x 0.5 = 8; its area alone is 12.
	const thick, filled, area = .5, 8.0, 12.0
	skin := plateFaces(t, outerSquare, []ring{middleHole}, thick)
	got := geometry.Volume(skin)
	if math.Abs(got-filled) < pierceTolerance ||
		math.Abs(got-area) < pierceTolerance {
		t.Errorf("the plate holds %g", got)
	}
}

// TestTheFrontAndBackFaceAlongZAndAgainstIt
//
//	tests: PiercedPlate
//	behaviour: 8 faces at z = +0.25 face +z and 8 at z = -0.25 face -z
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.the_front_and_back_face_along_z_and_against_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheFrontAndBackFaceAlongZAndAgainstIt(t *testing.T) {
	// Half a metre thick, its middle at z nought: the front at +0.25, the
	// back at -0.25, each of the 8 triangles of the region once.
	const thick, half, want = .5, .25, 8
	front, back := 0, 0
	for _, face := range plateFaces(t, outerSquare, []ring{middleHole}, thick) {
		normal := faceNormal(face)
		switch {
		case face[0].Z == half && face[1].Z == half && face[2].Z == half:
			front++
			if normal.Z <= 0 {
				t.Errorf("the front face %v faces %v", face, normal)
			}
		case face[0].Z == -half && face[1].Z == -half && face[2].Z == -half:
			back++
			if normal.Z >= 0 {
				t.Errorf("the back face %v faces %v", face, normal)
			}
		}
	}
	if front != want || back != want {
		t.Errorf("%d front faces and %d back, not %d each", front, back, want)
	}
}

// TestNoFaceLiesBetweenTheFrontAndTheBackButWalls
//
//	tests: PiercedPlate
//	behaviour: every face is flat at z = +-0.25 or a vertical wall, and none lies out of range
//	anti-test of: TestTheFrontAndBackFaceAlongZAndAgainstIt
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.no_face_lies_between_the_front_and_the_back_but_walls
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNoFaceLiesBetweenTheFrontAndTheBackButWalls(t *testing.T) {
	const thick, half = .5, .25
	for _, face := range plateFaces(t, outerSquare, []ring{middleHole}, thick) {
		flat := math.Abs(face[0].Z) == half && face[1].Z == face[0].Z &&
			face[2].Z == face[0].Z
		_, vertical := wallOf(face)
		if !flat && !vertical {
			t.Errorf("the face %v is neither flat at the front or back nor "+
				"a wall", face)
		}
		for _, corner := range face {
			if math.Abs(corner.Z) > half {
				t.Errorf("the corner %v is beyond the plate", corner)
			}
		}
	}
}

// TestTheOutlinesWallsFaceOutOfThePlate
//
//	tests: PiercedPlate
//	behaviour: the 8 faces on the outline's four walls face away from the region, either winding
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.the_outlines_walls_face_out_of_the_plate
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheOutlinesWallsFaceOutOfThePlate(t *testing.T) {
	// Four edges, each a wall of two triangles: 8 faces.
	const thick, want = .5, 8
	for name, outline := range map[string]ring{
		"anticlockwise": outerSquare, "clockwise": reversed(outerSquare)} {
		t.Run(name, func(t *testing.T) {
			skin := plateFaces(t, outline, []ring{middleHole}, thick)
			checkWalls(t, skin, outlineWalls, want)
		})
	}
}

// TestTheHolesWallsFaceIntoTheHole
//
//	tests: PiercedPlate
//	behaviour: the 8 faces on a hole's four walls face into the hole, either winding
//	anti-test of: TestTheOutlinesWallsFaceOutOfThePlate
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.the_holes_walls_face_into_the_hole
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheHolesWallsFaceIntoTheHole(t *testing.T) {
	// Four edges, each a wall of two triangles: 8 faces. Out of the plate
	// there is into the hole, the other way from the outline's.
	const thick, want = .5, 8
	for name, hole := range map[string]ring{
		"anticlockwise": middleHole, "clockwise": reversed(middleHole)} {
		t.Run(name, func(t *testing.T) {
			skin := plateFaces(t, outerSquare, []ring{hole}, thick)
			checkWalls(t, skin, holeWalls, want)
		})
	}
}

// TestAPlateHasTwiceTheTrianglesAndTwiceTheEdgesInFaces
//
//	tests: PiercedPlate
//	behaviour: 8 triangles and 8 edges make 2 x 8 + 2 x 8 = 32 faces
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_plate_has_twice_the_triangles_and_twice_the_edges_in_faces
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPlateHasTwiceTheTrianglesAndTwiceTheEdgesInFaces(t *testing.T) {
	// The region is 8 triangles and the outline and hole have 4 + 4 edges:
	// 16 for front and back, and 16 for the walls.
	const thick, want = .5, 32
	skin := plateFaces(t, outerSquare, []ring{middleHole}, thick)
	if len(skin) != want {
		t.Errorf("%d faces, not %d", len(skin), want)
	}
}

// TestAPlateWithNoHoleHasTwelveFaces
//
//	tests: PiercedPlate
//	behaviour: 2 triangles and 4 edges make 2 x 2 + 2 x 4 = 12 faces
//	anti-test of: TestAPlateHasTwiceTheTrianglesAndTwiceTheEdgesInFaces
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_plate_with_no_hole_has_twelve_faces
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPlateWithNoHoleHasTwelveFaces(t *testing.T) {
	const thick, want = .5, 12
	if got := len(plateFaces(t, outerSquare, nil, thick)); got != want {
		t.Errorf("%d faces, not %d", got, want)
	}
}

// TestAThicknessThatIsNotFiniteAndAboveNoughtIsRefused
//
//	tests: PiercedPlate
//	behaviour: a thickness of 0, -1, nan or infinity is refused, wrapping ErrPierce
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_thickness_that_is_not_finite_and_above_nought_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAThicknessThatIsNotFiniteAndAboveNoughtIsRefused(t *testing.T) {
	for _, thick := range []float64{0, -1, math.NaN(), math.Inf(1),
		math.Inf(-1)} {
		skin, err := geometry.PiercedPlate[[3]maths.Vec](outerSquare, nil, thick)
		if err == nil || !errors.Is(err, geometry.ErrPierce) {
			t.Errorf("a thickness of %g gave %v", thick, err)
		}
		if skin != nil {
			t.Errorf("a thickness of %g gave %d faces as well", thick, len(skin))
		}
	}
}

// TestAThicknessJustAboveNoughtIsAccepted
//
//	tests: PiercedPlate
//	behaviour: a plate 1e-5 metres thick holds 16 x 1e-5 = 1.6e-4 in 12 faces
//	anti-test of: TestAThicknessThatIsNotFiniteAndAboveNoughtIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_thickness_just_above_nought_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAThicknessJustAboveNoughtIsAccepted(t *testing.T) {
	// A hundredth of a millimetre, picked by the cockpit work, 2026-12-15,
	// as the thinnest plate that a solid may be. 4 x 4 x 1e-5 = 1.6e-4.
	const thick, want = 1e-5, 1.6e-4
	skin := plateFaces(t, outerSquare, nil, thick)
	if got := geometry.Volume(skin); math.Abs(got-want) > pierceTolerance*want {
		t.Errorf("the thin plate holds %g, not %g", got, want)
	}
}

// TestAPlateOfRingsThatCannotBeCutIsRefused
//
//	tests: PiercedPlate
//	behaviour: an outline of two corners, or a hole across the edge, is refused, wrapping ErrPierce
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_plate_of_rings_that_cannot_be_cut_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPlateOfRingsThatCannotBeCutIsRefused(t *testing.T) {
	const thick = .5
	for name, rings := range map[string]struct {
		outline ring
		holes   []ring
	}{
		"two corners":     {ring{{0, 0}, {4, 0}}, nil},
		"across the edge": {outerSquare, []ring{square(3, 1, 5, 2)}},
	} {
		skin, err := geometry.PiercedPlate[[3]maths.Vec](rings.outline,
			rings.holes, thick)
		if err == nil || !errors.Is(err, geometry.ErrPierce) || skin != nil {
			t.Errorf("a plate with %s gave %d faces and %v", name, len(skin), err)
		}
	}
}

// TestAPlateOfThreeCornersIsAccepted
//
//	tests: PiercedPlate
//	behaviour: an outline of three corners, 4 by 4 at the legs, half thick holds 8 x 0.5 = 4
//	anti-test of: TestAPlateOfRingsThatCannotBeCutIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_plate_of_three_corners_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPlateOfThreeCornersIsAccepted(t *testing.T) {
	// A right triangle with legs of four: area 4 x 4 / 2 = 8; half a
	// metre thick it holds 4. Faces: 2 x 1 + 2 x 3 = 8.
	const thick, wantVolume, wantFaces = .5, 4.0, 8
	skin := plateFaces(t, ring{{0, 0}, {4, 0}, {0, 4}}, nil, thick)
	if got := geometry.Volume(skin); math.Abs(got-wantVolume) > pierceTolerance {
		t.Errorf("the plate holds %g, not %g", got, wantVolume)
	}
	if len(skin) != wantFaces {
		t.Errorf("%d faces, not %d", len(skin), wantFaces)
	}
}

// TestARingThatRepeatsACornerIsRefused
//
//	tests: Pierced
//	behaviour: an outline whose second corner is its first again is refused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_ring_that_repeats_a_corner_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARingThatRepeatsACornerIsRefused(t *testing.T) {
	// The edge from the first corner to the second is a single point.
	repeated := ring{{0, 0}, {0, 0}, {4, 0}, {0, 4}}
	if !refuses(t, repeated, nil) {
		t.Error("an outline that repeats a corner was cut")
	}
}

// TestTheSameRingWithoutTheRepeatedCornerIsAccepted
//
//	tests: Pierced
//	behaviour: the same outline with the repeated corner taken out is 1 triangle covering 8
//	anti-test of: TestARingThatRepeatsACornerIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.the_same_ring_without_the_repeated_corner_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameRingWithoutTheRepeatedCornerIsAccepted(t *testing.T) {
	// A right triangle with legs of four: 4 x 4 / 2 = 8, 3 - 2 = 1 triangle.
	const wantCount, wantArea = 1, 8.0
	plain := ring{{0, 0}, {4, 0}, {0, 4}}
	checkCovers(t, cutRings(t, plain, nil), plain, nil, wantCount, wantArea)
}

// pointedHole is a triangular hole whose apex, at (9, 5), is its rightmost
// corner, in a square ten wide. Picked by the cockpit work, 2026-12-15:
// its area is half a base of 2 and a height of 1, so 1, and its apex is
// the corner a smaller hole beside it will be joined to. It is given
// anticlockwise.
var pointedHole = ring{{8, 4}, {9, 5}, {8, 6}}

// TestAHoleJoinedToACornerAlreadyJoinedIsCutWithoutOverlap
//
//	tests: Pierced
//	behaviour: a small hole above a pointed one, nearest its apex, gives 13 triangles covering 98.99
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_hole_joined_to_a_corner_already_joined_is_cut_without_overlap
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHoleJoinedToACornerAlreadyJoinedIsCutWithoutOverlap(t *testing.T) {
	// The pointed hole is joined to the square's corner (10, 0) first, as
	// its rightmost corner reaches furthest. The small hole, 0.1 square
	// from (8.85, 5.5), has the apex (9, 5) as the nearest corner it sees,
	// which is on two edges of the one ring now, and it lies on the side
	// of the bridge that the second of them opens to. Corners 4 + 3 + 4,
	// plus twice two holes, less two: 13. Area 100 less 1 less 0.01.
	const wantCount, wantArea = 13, 98.99
	big := square(0, 0, 10, 10)
	small := square(8.85, 5.5, 8.95, 5.6)
	holes := []ring{pointedHole, small}
	checkCovers(t, cutRings(t, big, holes), big, holes, wantCount, wantArea)
}

// TestAHoleBelowThePointedHoleIsCutWithoutOverlapToo
//
//	tests: Pierced
//	behaviour: a small hole below the pointed one gives 13 triangles covering 98.99
//	anti-test of: TestAHoleJoinedToACornerAlreadyJoinedIsCutWithoutOverlap
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_hole_below_the_pointed_hole_is_cut_without_overlap_too
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHoleBelowThePointedHoleIsCutWithoutOverlapToo(t *testing.T) {
	// The same count and area: the small hole's place changes nothing
	// about what is cut, only the corner it is joined to.
	const wantCount, wantArea = 13, 98.99
	big := square(0, 0, 10, 10)
	small := square(8.85, 3.4, 8.95, 3.5)
	holes := []ring{pointedHole, small}
	checkCovers(t, cutRings(t, big, holes), big, holes, wantCount, wantArea)
}

// cupHole is a C-shaped hole: a wall one wide from (5, 0) to (6, 10), and
// an arm one thick along the bottom and another along the top, each to
// x = 9, so that its pocket opens to the right. Picked by the cockpit
// work, 2026-12-15, so that corners inside the pocket are nearer a place
// to its left than the cup's outer corners, and are hidden by its wall.
// Wound anticlockwise. Its area is the wall 1 x 10 and two arms 3 x 1:
// 16.
var cupHole = ring{{5, 0}, {9, 0}, {9, 1}, {6, 1}, {6, 9}, {9, 9}, {9, 10},
	{5, 10}}

// TestAHoleWhoseNearestCornersAreHiddenIsJoinedToACornerItSees
//
//	tests: Pierced
//	behaviour: a small hole left of a cup, whose near corners are behind its wall, gives 18 triangles
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_hole_whose_nearest_corners_are_hidden_is_joined_to_a_corner_it_sees
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHoleWhoseNearestCornersAreHiddenIsJoinedToACornerItSees(
	t *testing.T) {
	// The small hole is 0.5 by 0.2 from (2.5, 4.9). Seen from its corner
	// (3, 4.9) the cup's inner corners (6, 1) and (6, 9) are nearest, 4.92
	// and 5.08 away, and the cup's own wall is in the way of both. The
	// outer corners (5, 0) and (5, 10) are 5.29 away and in view. Corners
	// 4 + 8 + 4, plus twice two holes, less two: 18. Area 14 x 14 = 196 less 16 less
	// 0.5 x 0.2: 179.9.
	const wantCount, wantArea = 18, 179.9
	big := square(-1, -1, 13, 13)
	small := square(2.5, 4.9, 3, 5.1)
	holes := []ring{cupHole, small}
	checkCovers(t, cutRings(t, big, holes), big, holes, wantCount, wantArea)
}

// TestAHoleInTheCupsPocketIsCutWithOverlapNowhere
//
//	tests: Pierced
//	behaviour: the same small hole inside the cup's pocket gives 18 triangles covering 179.9
//	anti-test of: TestAHoleWhoseNearestCornersAreHiddenIsJoinedToACornerItSees
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_hole_in_the_cups_pocket_is_cut_with_overlap_nowhere
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHoleInTheCupsPocketIsCutWithOverlapNowhere(t *testing.T) {
	// From (7, 4.9) to (7.5, 5.1), between the arms and clear of the wall:
	// the same counts and area, 18 and 179.9, with the cup's corners in
	// plain view.
	const wantCount, wantArea = 18, 179.9
	big := square(-1, -1, 13, 13)
	small := square(7, 4.9, 7.5, 5.1)
	holes := []ring{cupHole, small}
	checkCovers(t, cutRings(t, big, holes), big, holes, wantCount, wantArea)
}

// notchedOutline is a square from (-1, -1) to (13, 13) with a thin notch
// cut into its right side, to a tip at (5.5, 5): from (13, 4.5) in, and
// out to (13, 5.5). Picked by the cockpit work, 2026-12-15, so that the
// tip is a corner a hole to its left is nearest, and that sees it round
// a wall. Wound anticlockwise. Its area is 14 x 14 = 196 less the notch,
// half a base of 1 and a height of 7.5: 3.75, so 192.25.
var notchedOutline = ring{{-1, -1}, {13, -1}, {13, 4.5}, {5.5, 5}, {13, 5.5},
	{13, 13}, {-1, 13}}

// wallHole is a tall thin hole, 0.1 by 10, in front of the notch's tip:
// from (5, 0) to (5.1, 10), a little to the tip's left.
var wallHole = square(5, 0, 5.1, 10)

// TestAHoleWhoseNearestCornerIsBehindAWallIsJoinedToACornerItSees
//
//	tests: Pierced
//	behaviour: a small hole left of a wall, nearest a tip behind it, gives 17 triangles covering 191.15
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_hole_whose_nearest_corner_is_behind_a_wall_is_joined_to_a_corner_it_sees
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHoleWhoseNearestCornerIsBehindAWallIsJoinedToACornerItSees(
	t *testing.T) {
	// The wall is joined to the tip first, being furthest right, so the tip
	// is on two edges of the ring. The small hole, 0.5 by 0.2 from (2.5,
	// 4.9), has the tip 2.5 away, nearer than the wall's corners, 5.3, and
	// the tip opens to it, but the wall is in the way. Corners 7 + 4 + 4,
	// plus twice two holes, less two: 17. Area 192.25 less the wall's
	// 0.1 x 10 = 1 less the small hole's 0.5 x 0.2 = 0.1: 191.15.
	const wantCount, wantArea = 17, 191.15
	small := square(2.5, 4.9, 3, 5.1)
	holes := []ring{wallHole, small}
	checkCovers(t, cutRings(t, notchedOutline, holes), notchedOutline, holes,
		wantCount, wantArea)
}

// TestAHoleBesideTheNotchWithNothingInTheWayIsCutTheSame
//
//	tests: Pierced
//	behaviour: the small hole moved to the right of the wall, clear of the notch, gives 17 triangles
//	anti-test of: TestAHoleWhoseNearestCornerIsBehindAWallIsJoinedToACornerItSees
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_hole_beside_the_notch_with_nothing_in_the_way_is_cut_the_same
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHoleBesideTheNotchWithNothingInTheWayIsCutTheSame(t *testing.T) {
	// From (7, 1.9) to (7.5, 2.1), below the notch and in plain view of the
	// outline's corners: the same counts and area, 17 and 191.15.
	const wantCount, wantArea = 17, 191.15
	small := square(7, 1.9, 7.5, 2.1)
	holes := []ring{wallHole, small}
	checkCovers(t, cutRings(t, notchedOutline, holes), notchedOutline, holes,
		wantCount, wantArea)
}

// TestACornerBeyondTheReachIsRefused
//
//	tests: Pierced
//	behaviour: a corner past PierceMostReach in x or y, in the outline or a hole, is refused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_corner_beyond_the_reach_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACornerBeyondTheReachIsRefused(t *testing.T) {
	// Twice the reach, picked by the cockpit work, 2026-12-15: well
	// beyond it, in each sense of each axis.
	far := 2 * geometry.PierceMostReach
	for name, outline := range map[string]ring{
		"+x": {{0, 0}, {far, 0}, {0, 4}}, "-x": {{0, 0}, {4, 0}, {-far, 4}},
		"+y": {{0, 0}, {4, 0}, {0, far}}, "-y": {{0, 0}, {4, -far}, {0, 4}},
	} {
		if !refuses(t, outline, nil) {
			t.Errorf("an outline with a corner at %s was cut", name)
		}
	}
	if !refuses(t, outerSquare, []ring{{{1, 1}, {far, 1}, {1, 2}}}) {
		t.Error("a hole with a corner out of reach was cut")
	}
}

// TestACornerAtTheReachIsAccepted
//
//	tests: Pierced
//	behaviour: a square from -PierceMostReach to +PierceMostReach is cut into 2 triangles
//	anti-test of: TestACornerBeyondTheReachIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.pierce.a_corner_at_the_reach_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACornerAtTheReachIsAccepted(t *testing.T) {
	const reach = geometry.PierceMostReach
	if got := len(cutRings(t, square(-reach, -reach, reach, reach), nil)); got != 2 {
		t.Errorf("%d triangles, not 2", got)
	}
}
