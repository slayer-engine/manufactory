// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cluster_test

import (
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/manufactory/cluster"
	"github.com/slayer-engine/ninjafilm/display/artwork"
)

// The numbers every opening test shares, each picked by the cockpit work,
// 2026-12-15, unless it says it is defined.
const (
	// openingWithin is how far a distance may be from the one worked by
	// hand. Picked: 1e-9 is far above the rounding of a square root of a
	// number near a hundred and far below any gap the tests tell apart.
	openingWithin = 1e-9
	// openingJust is how far past an edge a place is put to be just
	// outside it. Picked: a hundredth of a millimetre, far above
	// rounding and far below the size of any opening here.
	openingJust = 0.01
	// openingRoundRadius is the radius of the round opening the Covers
	// tests ask about. Picked: five, so the 3-4-5 triangle puts (3, 4)
	// from the middle exactly on the edge.
	openingRoundRadius = 5.0
	// openingWide and openingTall are the sides of the square opening the
	// Covers tests ask about. Picked: 10 by 6, so the edges are 5 and 3
	// from the middle, and the corner is 5.83 away, past a radius of 5.
	openingWide = 10.0
	openingTall = 6.0
	// openingThree and openingFour are the short sides of the 3-4-5
	// triangle. Defined: three squared and four squared make five squared.
	openingThree = 3.0
	openingFour  = 4.0
)

// The windows the tests ask for, picked by the cockpit work, 2026-12-15.
const (
	// openingDefaultWindow is the radius of the opening of a horizon of
	// radius 20 that gives no Window. Worked by hand from the comment on
	// HorizonWindow: 0.6 of 20 is 12.
	openingDefaultWindow = 12.0
	// openingGivenWindow is a Window a horizon of radius 20 is given.
	// Picked: 8, unlike 12 and unlike 20, so none can be taken for
	// another.
	openingGivenWindow = 8.0
	// openingBeyond is a Window just above a horizon's radius of 20.
	// Picked: a hundredth of a millimetre more.
	openingBeyond = 20.01
)

// openingAt is the place the Covers tests put their openings' middles.
// Picked: off the middle in both ways, so a missing At would show.
var openingAt = artwork.Point{X: 10, Y: 20}

// openingPlace is a place to ask Covers about, with a name for it.
type openingPlace struct {
	name string
	at   artwork.Point
}

// openingRoundAt is a round opening of a radius about a place.
func openingRoundAt(x, y, radius float64) cluster.Opening {
	return cluster.Opening{ID: "round", At: artwork.Point{X: x, Y: y},
		Radius: radius}
}

// openingSquareAt is a square opening of a size about a place.
func openingSquareAt(x, y, wide, tall float64) cluster.Opening {
	return cluster.Opening{ID: "square", At: artwork.Point{X: x, Y: y},
		Wide: wide, Tall: tall}
}

// openingNear says if two numbers differ by more than the tolerance.
func openingNear(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > openingWithin {
		t.Errorf("%s: got %v, want %v", name, got, want)
	}
}

// openingCovers says for each place if the opening does not cover it
// when it should, or covers it when it should not.
func openingCovers(t *testing.T, hole cluster.Opening, want bool,
	places []openingPlace) {
	t.Helper()
	for _, row := range places {
		if got := hole.Covers(row.at); got != want {
			t.Errorf("%s, %v: covered is %v, want %v", row.name, row.at,
				got, want)
		}
	}
}

// openingRoundRows is places on and inside the round opening at
// openingAt.
func openingRoundRows() []openingPlace {
	at := func(dx, dy float64) artwork.Point {
		return artwork.Point{X: openingAt.X + dx, Y: openingAt.Y + dy}
	}
	return []openingPlace{
		{"the middle", openingAt},
		{"on the edge to the right", at(openingRoundRadius, 0)},
		{"on the edge above", at(0, openingRoundRadius)},
		{"on the edge to the left", at(-openingRoundRadius, 0)},
		{"on the edge by a 3-4-5 triangle", at(openingThree, openingFour)},
		{"just inside", at(openingRoundRadius-openingJust, 0)},
	}
}

// TestARoundOpeningCoversItsMiddleAndEverythingUpToItsEdge
//
//	tests: Opening.Covers
//	behaviour: a round opening covers its middle, its edge and a place just inside, off the origin
//	added: 2026-12-15
//
//	ft:id=cluster.opening.a_round_opening_covers_its_middle_and_everything_up_to_its_edge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoundOpeningCoversItsMiddleAndEverythingUpToItsEdge(t *testing.T) {
	// Worked by hand: the opening is of radius 5 about (10, 20). (13, 24)
	// is 3 and 4 from the middle, 3*3 + 4*4 = 25 = 5*5, exactly on the
	// edge. (15, 20), (10, 25) and (5, 20) are 5 out on an axis. (14.99,
	// 20) is 4.99 out, just inside.
	openingCovers(t, openingRoundAt(openingAt.X, openingAt.Y,
		openingRoundRadius), true, openingRoundRows())
}

// TestARoundOpeningDoesNotCoverWhatIsJustPastItsEdge
//
//	tests: Opening.Covers
//	behaviour: a round opening covers nothing past its radius, even inside its bounding square
//	anti-test of: TestARoundOpeningCoversItsMiddleAndEverythingUpToItsEdge
//	added: 2026-12-15
//
//	ft:id=cluster.opening.a_round_opening_does_not_cover_what_is_just_past_its_edge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoundOpeningDoesNotCoverWhatIsJustPastItsEdge(t *testing.T) {
	// Worked by hand: the radius is 5 about (10, 20). A hundredth past it
	// on an axis is outside. (14, 24) is 4 and 4 out, 16 + 16 = 32, root
	// 5.66, past 5 though inside the square of side 10. (13, 24.01) is 9
	// + 16.08 = 25.08, past 25. The origin is 22.4 from the middle.
	at := func(dx, dy float64) artwork.Point {
		return artwork.Point{X: openingAt.X + dx, Y: openingAt.Y + dy}
	}
	openingCovers(t, openingRoundAt(openingAt.X, openingAt.Y,
		openingRoundRadius), false, []openingPlace{
		{"past the edge to the right",
			at(openingRoundRadius+openingJust, 0)},
		{"past the edge above", at(0, openingRoundRadius+openingJust)},
		{"in a corner of the bounding square", at(openingFour, openingFour)},
		{"just past the 3-4-5 edge", at(openingThree, openingFour+openingJust)},
		{"the origin", artwork.Point{}},
	})
}

// openingSquareRows is places inside and on the edges and corners of the
// square opening at openingAt.
func openingSquareRows() []openingPlace {
	at := func(dx, dy float64) artwork.Point {
		return artwork.Point{X: openingAt.X + dx, Y: openingAt.Y + dy}
	}
	halfWide, halfTall := openingWide/2, openingTall/2
	return []openingPlace{
		{"the middle", openingAt},
		{"on the right edge", at(halfWide, 0)},
		{"on the left edge", at(-halfWide, 0)},
		{"on the top edge", at(0, halfTall)},
		{"on the bottom edge", at(0, -halfTall)},
		{"on a corner", at(halfWide, halfTall)},
		{"just inside a corner",
			at(-halfWide+openingJust, -halfTall+openingJust)},
	}
}

// TestASquareOpeningCoversItsEdgesAndCorners
//
//	tests: Opening.Covers
//	behaviour: a square opening covers its middle, edges, corners and a place just inside a corner
//	added: 2026-12-15
//
//	ft:id=cluster.opening.a_square_opening_covers_its_edges_and_corners
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASquareOpeningCoversItsEdgesAndCorners(t *testing.T) {
	// Worked by hand: 10 wide and 6 tall about (10, 20) is x from 5 to
	// 15 and y from 17 to 23. (15, 20) and (5, 20) are on the sides,
	// (10, 23) and (10, 17) on the top and bottom, (15, 23) on a corner,
	// though 5.83 from the middle, past the 5 of a round one. (5.01,
	// 17.01) is just inside the low corner.
	openingCovers(t, openingSquareAt(openingAt.X, openingAt.Y, openingWide,
		openingTall), true, openingSquareRows())
}

// TestASquareOpeningDoesNotCoverWhatIsJustPastAnEdge
//
//	tests: Opening.Covers
//	behaviour: a square opening covers nothing a hundredth past any edge, nor past a corner
//	anti-test of: TestASquareOpeningCoversItsEdgesAndCorners
//	added: 2026-12-15
//
//	ft:id=cluster.opening.a_square_opening_does_not_cover_what_is_just_past_an_edge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASquareOpeningDoesNotCoverWhatIsJustPastAnEdge(t *testing.T) {
	// Worked by hand: the edges are x 5 and 15, y 17 and 23. A hundredth
	// beyond each is outside, and so is a place beyond a corner in both
	// ways.
	halfWide, halfTall := openingWide/2, openingTall/2
	at := func(dx, dy float64) artwork.Point {
		return artwork.Point{X: openingAt.X + dx, Y: openingAt.Y + dy}
	}
	openingCovers(t, openingSquareAt(openingAt.X, openingAt.Y, openingWide,
		openingTall), false, []openingPlace{
		{"past the right edge", at(halfWide+openingJust, 0)},
		{"past the left edge", at(-halfWide-openingJust, 0)},
		{"past the top edge", at(0, halfTall+openingJust)},
		{"past the bottom edge", at(0, -halfTall-openingJust)},
		{"past a corner", at(halfWide+openingJust, halfTall+openingJust)},
		{"the origin", artwork.Point{}},
	})
}

// TestAnOpeningThatIsNeitherRoundNorSquareCoversNothing
//
//	tests: Opening.Covers
//	behaviour: an opening with no size, a lone side, or a radius with a side does not cover its own middle
//	added: 2026-12-15
//
//	ft:id=cluster.opening.an_opening_that_is_neither_round_nor_square_covers_nothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOpeningThatIsNeitherRoundNorSquareCoversNothing(t *testing.T) {
	// By the comment: a round opening has no Wide or Tall, and a square
	// one has no Radius, so each of these is neither, and covers nothing,
	// not even its own middle.
	for name, hole := range map[string]cluster.Opening{
		"no size":                 {At: openingAt},
		"a width and no height":   {At: openingAt, Wide: openingWide},
		"a height and no width":   {At: openingAt, Tall: openingTall},
		"a radius with a width":   {At: openingAt, Radius: openingRoundRadius, Wide: openingWide},
		"a radius and both sides": {At: openingAt, Radius: openingRoundRadius, Wide: openingWide, Tall: openingTall},
		"a radius below nought":   {At: openingAt, Radius: -openingRoundRadius},
		"a width below nought":    {At: openingAt, Wide: -openingWide, Tall: openingTall},
		"a height of nought":      {At: openingAt, Wide: openingWide, Tall: 0},
	} {
		if hole.Covers(openingAt) {
			t.Errorf("%s: its own middle is covered", name)
		}
	}
}

// TestTheSameMiddleIsCoveredOnceTheOpeningIsRoundOrSquare
//
//	tests: Opening.Covers
//	behaviour: the same middle that a sizeless opening misses is covered once it is round or square
//	anti-test of: TestAnOpeningThatIsNeitherRoundNorSquareCoversNothing
//	added: 2026-12-15
//
//	ft:id=cluster.opening.the_same_middle_is_covered_once_the_opening_is_round_or_square
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameMiddleIsCoveredOnceTheOpeningIsRoundOrSquare(t *testing.T) {
	// The nearest good openings: a radius of 5 alone is round, and a
	// width of 10 with a height of 6 alone is square. Both cover (10, 20),
	// their own middle.
	for name, hole := range map[string]cluster.Opening{
		"round":  {At: openingAt, Radius: openingRoundRadius},
		"square": {At: openingAt, Wide: openingWide, Tall: openingTall},
	} {
		if !hole.Covers(openingAt) {
			t.Errorf("%s: its own middle is not covered", name)
		}
	}
}

// TestTwoRoundOpeningsAreApartByTheirMiddlesLessBothRadii
//
//	tests: Opening.Apart
//	behaviour: round openings are apart by the distance of middles less both radii, nought at a touch
//	added: 2026-12-15
//
//	ft:id=cluster.opening.two_round_openings_are_apart_by_their_middles_less_both_radii
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoRoundOpeningsAreApartByTheirMiddlesLessBothRadii(t *testing.T) {
	// Worked by hand. Radius 2 at the origin and radius 3 at (10, 0):
	// 10 - 2 - 3 = 5. At (5, 0) the middles are 5 apart, 5 - 5 = 0, a
	// touch. Radii 1 and 1 with the second at (3, 4): the middles are 5
	// apart by a 3-4-5 triangle, 5 - 1 - 1 = 3.
	for _, row := range []struct {
		name  string
		other cluster.Opening
		first float64
		want  float64
	}{
		{"along x", openingRoundAt(10, 0, 3), 2, 5},
		{"touching", openingRoundAt(5, 0, 3), 2, 0},
		{"on a diagonal", openingRoundAt(openingThree, openingFour, 1), 1, 3},
	} {
		got := openingRoundAt(0, 0, row.first).Apart(row.other)
		openingNear(t, row.name, got, row.want)
	}
}

// TestTwoRoundOpeningsThatOverlapAreBelowNoughtByHowFarOneReachesIn
//
//	tests: Opening.Apart
//	behaviour: overlapping round openings are below nought by the depth, concentric ones by both radii
//	anti-test of: TestTwoRoundOpeningsAreApartByTheirMiddlesLessBothRadii
//	added: 2026-12-15
//
//	ft:id=cluster.opening.two_round_openings_that_overlap_are_below_nought_by_how_far_one_reaches_in
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoRoundOpeningsThatOverlapAreBelowNoughtByHowFarOneReachesIn(t *testing.T) {
	// Worked by hand. Radius 2 at the origin and radius 3 at (4, 0): the
	// middles are 4 apart, 4 - 5 = -1. Concentric, the middles are 0
	// apart, 0 - 2 - 3 = -5. Neither is clamped to nought.
	for _, row := range []struct {
		name  string
		other cluster.Opening
		want  float64
	}{
		{"overlapping by one", openingRoundAt(4, 0, 3), -1},
		{"concentric", openingRoundAt(0, 0, 3), -5},
	} {
		openingNear(t, row.name, openingRoundAt(0, 0, 2).Apart(row.other),
			row.want)
	}
}

// openingBase is the square opening the square and mixed Apart tests
// start from: 10 wide and 6 tall about the origin, so x from -5 to 5
// and y from -3 to 3. Picked by the cockpit work, 2026-12-15.
func openingBase() cluster.Opening { return openingSquareAt(0, 0, 10, 6) }

// TestTwoSquareOpeningsApartAlongOneWayAreApartByThatGap
//
//	tests: Opening.Apart
//	behaviour: square openings with a gap along x only, along y only, or none at all are apart by that gap
//	added: 2026-12-15
//
//	ft:id=cluster.opening.two_square_openings_apart_along_one_way_are_apart_by_that_gap
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoSquareOpeningsApartAlongOneWayAreApartByThatGap(t *testing.T) {
	// Worked by hand, the base being x -5 to 5 and y -3 to 3.
	// Along x only: the other, 4 wide and 2 tall at (13, 1), is x 11 to
	// 15 and y 0 to 2. The x gap is 11 - 5 = 6. In y it lies inside the
	// base, so its gap is -3 (0 less the base's top, 3), and the greater
	// of 6 and -3 is 6.
	// Along y only: 2 wide and 4 tall at (1, 10) is x 0 to 2 and y 8 to
	// 12. The y gap is 8 - 3 = 5, the x gap -5, and the greater is 5.
	// Touching along x: 4 wide and 4 tall at (7, 0) is x 5 to 9 and y -2
	// to 2, so the x gap is 5 - 5 = 0, the y gap is -5, and the greater
	// is 0.
	for _, row := range []struct {
		name  string
		other cluster.Opening
		want  float64
	}{
		{"a gap along x only", openingSquareAt(13, 1, 4, 2), 6},
		{"a gap along y only", openingSquareAt(1, 10, 2, 4), 5},
		{"touching along x", openingSquareAt(7, 0, 4, 4), 0},
	} {
		openingNear(t, row.name, openingBase().Apart(row.other), row.want)
	}
}

// TestTwoSquareOpeningsApartOnADiagonalOrOverlappingAreCornerAndDepth
//
//	tests: Opening.Apart
//	behaviour: diagonal square openings are apart corner to corner, overlapping ones by the greater gap
//	anti-test of: TestTwoSquareOpeningsApartAlongOneWayAreApartByThatGap
//	added: 2026-12-15
//
//	ft:id=cluster.opening.two_square_openings_apart_on_a_diagonal_or_overlapping_are_corner_and_depth
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoSquareOpeningsApartOnADiagonalOrOverlappingAreCornerAndDepth(t *testing.T) {
	// Worked by hand, the base being x -5 to 5 and y -3 to 3.
	// Diagonal: 4 wide and 4 tall at (10, 9) is x 8 to 12 and y 7 to 11.
	// The x gap is 8 - 5 = 3 and the y gap 7 - 3 = 4, both above nought,
	// so it is the distance between nearest corners, root of 3*3 + 4*4 =
	// 5, and not the greater gap, 4.
	// Overlapping: 4 wide and 4 tall at (3, 0) is x 1 to 5 and y -2 to
	// 2. The x gap is the greater of 1 - 5 = -4 and -5 - 5 = -10, so -4.
	// The y gap is the greater of -2 - 3 = -5 and -3 - 2 = -5, so -5. The
	// greater of the two, -4, is the answer.
	for _, row := range []struct {
		name  string
		other cluster.Opening
		want  float64
	}{
		{"on a diagonal", openingSquareAt(10, 9, 4, 4), 5},
		{"overlapping", openingSquareAt(3, 0, 4, 4), -4},
	} {
		openingNear(t, row.name, openingBase().Apart(row.other), row.want)
	}
}

// TestARoundOpeningWithItsMiddleOutsideASquareOneIsApartByTheEdgeLessItsRadius
//
//	tests: Opening.Apart
//	behaviour: a round opening outside a square one is apart by the distance to the edge less its radius
//	added: 2026-12-15
//
//	ft:id=cluster.opening.a_round_opening_with_its_middle_outside_a_square_one_is_apart_by_the_edge_less_its_radius
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoundOpeningWithItsMiddleOutsideASquareOneIsApartByTheEdgeLessItsRadius(t *testing.T) {
	// Worked by hand, the square being x -5 to 5 and y -3 to 3, the
	// round one of radius 1.
	// At (8, 0) the nearest place on the edge is (5, 0), 3 away, so 3 - 1
	// = 2. At (0, 5) it is (0, 3), 2 away, so 1. At (8, 7) it is the
	// corner (5, 3), root of 3*3 + 4*4 = 5 away, so 4. Of radius 3 at (8,
	// 0) it is 3 - 3 = 0, a touch.
	for _, row := range []struct {
		name  string
		other cluster.Opening
		want  float64
	}{
		{"beside a side", openingRoundAt(8, 0, 1), 2},
		{"above the top", openingRoundAt(0, 5, 1), 1},
		{"off a corner", openingRoundAt(8, 7, 1), 4},
		{"touching", openingRoundAt(8, 0, 3), 0},
	} {
		openingNear(t, row.name, openingBase().Apart(row.other), row.want)
	}
}

// TestARoundOpeningWithItsMiddleInsideASquareOneIsBelowNoughtByDepthAndRadius
//
//	tests: Opening.Apart
//	behaviour: a round opening with its middle inside a square one counts its edge distance below nought
//	anti-test of: TestARoundOpeningWithItsMiddleOutsideASquareOneIsApartByTheEdgeLessItsRadius
//	added: 2026-12-15
//
//	ft:id=cluster.opening.a_round_opening_with_its_middle_inside_a_square_one_is_below_nought_by_depth_and_radius
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoundOpeningWithItsMiddleInsideASquareOneIsBelowNoughtByDepthAndRadius(t *testing.T) {
	// Worked by hand, the square being x -5 to 5 and y -3 to 3, the
	// round one of radius 1. The distance to the nearest edge place is
	// counted below nought, and the radius is then taken off.
	// At (4, 0) the nearest edge is the right, 1 away: -1 - 1 = -2.
	// At (0, 2) it is the top, 1 away: -2 as well.
	// At (0, 0) the top and bottom are 3 away and the sides 5: -3 - 1 =
	// -4.
	// At (5, 0), on the edge, it is 0 away: 0 - 1 = -1.
	for _, row := range []struct {
		name  string
		other cluster.Opening
		want  float64
	}{
		{"near the right side", openingRoundAt(4, 0, 1), -2},
		{"near the top", openingRoundAt(0, 2, 1), -2},
		{"at the middle", openingRoundAt(0, 0, 1), -4},
		{"on the edge", openingRoundAt(5, 0, 1), -1},
	} {
		openingNear(t, row.name, openingBase().Apart(row.other), row.want)
	}
}

// TestApartIsTheSameWhicheverOpeningAsksAboutTheOther
//
//	tests: Opening.Apart
//	behaviour: round and round, square and square, and round and square are apart the same both ways round
//	added: 2026-12-15
//
//	ft:id=cluster.opening.apart_is_the_same_whichever_opening_asks_about_the_other
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestApartIsTheSameWhicheverOpeningAsksAboutTheOther(t *testing.T) {
	// Worked by hand: radius 2 at the origin and radius 3 at (10, 0) are
	// 5 apart. The base square and a 4 by 2 one at (13, 1) are 6 apart,
	// as in the along-x case. The base and a round one of radius 1 at (8,
	// 7) are 4 apart, as in the corner case. Each is asked both ways.
	for _, row := range []struct {
		name       string
		one, other cluster.Opening
		want       float64
	}{
		{"round and round", openingRoundAt(0, 0, 2),
			openingRoundAt(10, 0, 3), 5},
		{"square and square", openingBase(),
			openingSquareAt(13, 1, 4, 2), 6},
		{"square and round", openingBase(), openingRoundAt(8, 7, 1), 4},
	} {
		openingNear(t, row.name+", one way", row.one.Apart(row.other),
			row.want)
		openingNear(t, row.name+", the other", row.other.Apart(row.one),
			row.want)
	}
}

// TestMovingAnOpeningTwoFurtherAlongXRaisesItsApartByTwo
//
//	tests: Opening.Apart
//	behaviour: moving one opening two millimetres further along x raises each kind of gap by two
//	anti-test of: TestApartIsTheSameWhicheverOpeningAsksAboutTheOther
//	added: 2026-12-15
//
//	ft:id=cluster.opening.moving_an_opening_two_further_along_x_raises_its_apart_by_two
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestMovingAnOpeningTwoFurtherAlongXRaisesItsApartByTwo(t *testing.T) {
	// Worked by hand, with each other opening moved from where it was in
	// the cases above to 2 further along x, the gap along x growing by
	// the same: round radius 3 from (10, 0) to (12, 0), 5 to 7. The 4 by
	// 2 square from (13, 1) to (15, 1), 6 to 8. A round one of radius 1
	// beside the base, from (8, 0) to (10, 0), 2 to 4.
	for _, row := range []struct {
		name       string
		one, other cluster.Opening
		want       float64
	}{
		{"round and round", openingRoundAt(0, 0, 2),
			openingRoundAt(12, 0, 3), 7},
		{"square and square", openingBase(),
			openingSquareAt(15, 1, 4, 2), 8},
		{"square and round", openingBase(), openingRoundAt(10, 0, 1), 4},
	} {
		openingNear(t, row.name, row.one.Apart(row.other), row.want)
	}
}

// openingRoundCase is the round case the Inset tests use: 50 across the
// radius with a bezel as given, so the face is 47 from the middle with
// a bezel of 3. Picked by the cockpit work, 2026-12-15.
func openingRoundCase(bezel float64) cluster.Case {
	return cluster.Case{Radius: 50, Depth: 20, Bezel: bezel}
}

// TestAnOpeningInsideARoundFaceIsInsetByTheFacesRadiusLessItsFurthestPlace
//
//	tests: Opening.Inset
//	behaviour: in a round case an opening is inset by the face radius less its furthest place
//	added: 2026-12-15
//
//	ft:id=cluster.opening.an_opening_inside_a_round_face_is_inset_by_the_faces_radius_less_its_furthest_place
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOpeningInsideARoundFaceIsInsetByTheFacesRadiusLessItsFurthestPlace(t *testing.T) {
	// Worked by hand, the case being of radius 50.
	// With a bezel of 3 the face is 47. A round opening of radius 10 at
	// (20, 0) reaches 20 + 10 = 30, so 47 - 30 = 17. At the middle it
	// reaches 10, so 37. With no bezel the face is 50, and 50 - 30 = 20.
	// A square one 6 wide and 8 tall at (21, 3) is x 18 to 24 and y -1
	// to 7; its furthest corner is (24, 7), root of 576 + 49 = 625, 25
	// away, so 47 - 25 = 22. (Neither the middle's 21.2 plus half the
	// diagonal 5, nor the middle's distance plus the box's half-sides,
	// gives 25.)
	for _, row := range []struct {
		name string
		hole cluster.Opening
		bezel,
		want float64
	}{
		{"round, off the middle", openingRoundAt(20, 0, 10), 3, 17},
		{"round, at the middle", openingRoundAt(0, 0, 10), 3, 37},
		{"round, with no bezel", openingRoundAt(20, 0, 10), 0, 20},
		{"square, by its furthest corner",
			openingSquareAt(21, 3, 6, 8), 3, 22},
	} {
		openingNear(t, row.name, row.hole.Inset(openingRoundCase(row.bezel)),
			row.want)
	}
}

// TestAnOpeningReachingTheEdgeOrPastARoundFaceIsInsetByNoughtOrBelow
//
//	tests: Opening.Inset
//	behaviour: in a round case an opening to the face's edge is inset by nought, past it below nought
//	anti-test of: TestAnOpeningInsideARoundFaceIsInsetByTheFacesRadiusLessItsFurthestPlace
//	added: 2026-12-15
//
//	ft:id=cluster.opening.an_opening_reaching_the_edge_or_past_a_round_face_is_inset_by_nought_or_below
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOpeningReachingTheEdgeOrPastARoundFaceIsInsetByNoughtOrBelow(t *testing.T) {
	// Worked by hand, the case being of radius 50 with a bezel of 3, so
	// the face is 47. A round one of radius 10 at (37, 0) reaches 47: 0.
	// Radius 5 at (30, 40), 50 out, reaches 55: 47 - 55 = -8. A square
	// 6 wide and 8 tall at (45, 10) is x 42 to 48 and y 6 to 14, its
	// furthest corner (48, 14), root of 2304 + 196 = 2500, 50 away:
	// 47 - 50 = -3.
	for _, row := range []struct {
		name string
		hole cluster.Opening
		want float64
	}{
		{"round, reaching the edge", openingRoundAt(37, 0, 10), 0},
		{"round, past the edge", openingRoundAt(30, 40, 5), -8},
		{"square, past the edge", openingSquareAt(45, 10, 6, 8), -3},
	} {
		openingNear(t, row.name, row.hole.Inset(openingRoundCase(3)),
			row.want)
	}
}

// TestAnOpeningInsideASquareFaceIsInsetByItsLeastGapToASide
//
//	tests: Opening.Inset
//	behaviour: in a square case an opening is inset by the least gap from its box to a side of the face
//	added: 2026-12-15
//
//	ft:id=cluster.opening.an_opening_inside_a_square_face_is_inset_by_its_least_gap_to_a_side
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOpeningInsideASquareFaceIsInsetByItsLeastGapToASide(t *testing.T) {
	// Worked by hand, the case being 80 by 60, so with a bezel of 3 the
	// face is x -37 to 37 and y -27 to 27; with none, x -40 to 40.
	// A round one of radius 10 at (20, 5) has the box x 10 to 30 and y
	// -5 to 15: the right gap 37 - 30 = 7, the left 10 + 37 = 47, the top
	// 27 - 15 = 12 and the bottom -5 + 27 = 22, the least 7. With no
	// bezel, 40 - 30 = 10.
	// A square one 10 wide and 6 tall at (0, 22) is y 19 to 25: the top
	// gap is 27 - 25 = 2, and the sides 32, so 2. At (-20, 0), a round
	// one of radius 10 is x -30 to -10: the left gap 37 - 30 = 7.
	for _, row := range []struct {
		name string
		hole cluster.Opening
		bezel,
		want float64
	}{
		{"round, nearest the right", openingRoundAt(20, 5, 10), 3, 7},
		{"round, with no bezel", openingRoundAt(20, 5, 10), 0, 10},
		{"square, nearest the top", openingSquareAt(0, 22, 10, 6), 3, 2},
		{"round, nearest the left", openingRoundAt(-20, 0, 10), 3, 7},
	} {
		got := row.hole.Inset(instrumentSquare(row.bezel))
		openingNear(t, row.name, got, row.want)
	}
}

// TestAnOpeningReachingTheEdgeOrPastASquareFaceIsInsetByNoughtOrBelow
//
//	tests: Opening.Inset
//	behaviour: in a square case an opening to a side is inset by nought, past a side below nought
//	anti-test of: TestAnOpeningInsideASquareFaceIsInsetByItsLeastGapToASide
//	added: 2026-12-15
//
//	ft:id=cluster.opening.an_opening_reaching_the_edge_or_past_a_square_face_is_inset_by_nought_or_below
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOpeningReachingTheEdgeOrPastASquareFaceIsInsetByNoughtOrBelow(t *testing.T) {
	// Worked by hand, the case being 80 by 60 with a bezel of 3, so the
	// face is x -37 to 37 and y -27 to 27.
	// 10 wide and 6 tall at (32, 0) is x 27 to 37: 37 - 37 = 0. At (35,
	// 0) it is x 30 to 40: 37 - 40 = -3. At (0, 26) it is y 23 to 29:
	// 27 - 29 = -2. A round one of radius 10 at (0, -20) is y -30 to
	// -10: -30 + 27 = -3.
	for _, row := range []struct {
		name string
		hole cluster.Opening
		want float64
	}{
		{"square, to the right side", openingSquareAt(32, 0, 10, 6), 0},
		{"square, past the right side", openingSquareAt(35, 0, 10, 6), -3},
		{"square, past the top", openingSquareAt(0, 26, 10, 6), -2},
		{"round, past the bottom", openingRoundAt(0, -20, 10), -3},
	} {
		openingNear(t, row.name, row.hole.Inset(instrumentSquare(3)), row.want)
	}
}

// openingFull is the instrument of the Openings tests: instrumentFull,
// which has a readout "lamps", a horizon "horizon", a counter "odo" and
// an inset "manifold", with a second of each added in a place of its
// own. Picked by the cockpit work, 2026-12-15.
func openingFull() cluster.Instrument {
	made := instrumentFull()
	readout := instrumentReadout("second-readout")
	readout.At, readout.Wide, readout.Tall = artwork.Point{X: 5, Y: 7}, 3, 2
	made.Readouts = append(made.Readouts, readout)
	horizon := instrumentHorizon("second-horizon")
	horizon.At, horizon.Radius = artwork.Point{X: -8, Y: -9}, 6
	horizon.Window = 4
	made.Horizons = append(made.Horizons, horizon)
	counter := instrumentCounter("second-counter")
	counter.At, counter.Drums, counter.Wide, counter.Tall =
		artwork.Point{X: 4, Y: 4}, 2, 3, 6
	made.Counters = append(made.Counters, counter)
	inset := instrumentInset("second-inset")
	inset.At = artwork.Point{X: -10, Y: -20}
	inset.Of.Case = cluster.Case{Width: 30, Height: 16,
		Depth: instrumentDepth}
	made.Insets = append(made.Insets, inset)
	return made
}

// TestAnInstrumentsOpeningsAreItsReadoutsHorizonsCountersAndInsetsInOrder
//
//	tests: Instrument.Openings
//	behaviour: openings come readouts, then horizons, counters and insets, each with its size and id
//	added: 2026-12-15
//
//	ft:id=cluster.opening.an_instruments_openings_are_its_readouts_horizons_counters_and_insets_in_order
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentsOpeningsAreItsReadoutsHorizonsCountersAndInsetsInOrder(t *testing.T) {
	// Worked by hand from the fixtures. The readout "lamps" is 10 by 5 at
	// (0, -20); the second, 3 by 2 at (5, 7). The horizon "horizon" has
	// radius 20 and no Window, so its opening is 0.6 of 20, 12, at the
	// middle; the second, radius 6 with a Window of 4, gives 4 at
	// (-8, -9). The counter "odo" has 3 drums of 5 and is 10 tall: 15 by
	// 10 at (0, -20); the second has 2 drums of 3 and is 6 tall: 6 by 6 at
	// (4, 4). The inset "manifold" is a round case of radius 20 at (10,
	// 20); the second is a case 30 by 16 at (-10, -20).
	want := []cluster.Opening{
		{ID: "lamps", At: artwork.Point{Y: -20}, Wide: 10, Tall: 5},
		{ID: "second-readout", At: artwork.Point{X: 5, Y: 7}, Wide: 3,
			Tall: 2},
		{ID: "horizon", Radius: openingDefaultWindow},
		{ID: "second-horizon", At: artwork.Point{X: -8, Y: -9}, Radius: 4},
		{ID: "odo", At: artwork.Point{Y: -20}, Wide: 15, Tall: 10},
		{ID: "second-counter", At: artwork.Point{X: 4, Y: 4}, Wide: 6,
			Tall: 6},
		{ID: "manifold", At: artwork.Point{X: 10, Y: 20}, Radius: 20},
		{ID: "second-inset", At: artwork.Point{X: -10, Y: -20}, Wide: 30,
			Tall: 16},
	}
	got := openingFull().Openings()
	if !slices.Equal(got, want) {
		t.Errorf("openings are\n%+v\nwant\n%+v", got, want)
	}
}

// TestAnInstrumentWithNoReadoutHorizonCounterOrInsetHasNoOpenings
//
//	tests: Instrument.Openings
//	behaviour: a tachometer with a face, a needle and glass but no readout, horizon, counter or inset has none
//	anti-test of: TestAnInstrumentsOpeningsAreItsReadoutsHorizonsCountersAndInsetsInOrder
//	added: 2026-12-15
//
//	ft:id=cluster.opening.an_instrument_with_no_readout_horizon_counter_or_inset_has_no_openings
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentWithNoReadoutHorizonCounterOrInsetHasNoOpenings(t *testing.T) {
	// The cards, tapes and boards of the full instrument are not
	// openings either: the plain tachometer and a copy of the full one
	// with only its readouts, horizons, counters and insets taken away
	// both give none.
	plain := instrumentGood()
	stripped := instrumentFull()
	stripped.Readouts, stripped.Horizons = nil, nil
	stripped.Counters, stripped.Insets = nil, nil
	for name, made := range map[string]cluster.Instrument{
		"plain": plain, "stripped": stripped,
	} {
		if got := made.Openings(); len(got) != 0 {
			t.Errorf("%s: %d openings, %+v, want none", name, len(got), got)
		}
	}
}

// TestAHorizonWithAWindowIsOpenOfItsWindowAtItsPlace
//
//	tests: Instrument.Openings
//	behaviour: a horizon of radius 20 with a Window of 8 has a round opening of radius 8 at its place
//	added: 2026-12-15
//
//	ft:id=cluster.opening.a_horizon_with_a_window_is_open_of_its_window_at_its_place
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHorizonWithAWindowIsOpenOfItsWindowAtItsPlace(t *testing.T) {
	// Worked by hand: the Window is 8, so the opening has radius 8, not
	// the ball's 20 and not the 12 a horizon with no Window has.
	made := instrumentGood()
	horizon := instrumentHorizon("ball")
	horizon.At, horizon.Window = artwork.Point{X: 6, Y: -7}, openingGivenWindow
	made.Horizons = []cluster.Horizon{horizon}
	want := []cluster.Opening{{ID: "ball",
		At: artwork.Point{X: 6, Y: -7}, Radius: openingGivenWindow}}
	if got := made.Openings(); !slices.Equal(got, want) {
		t.Errorf("openings are %+v, want %+v", got, want)
	}
}

// TestAHorizonWithNoWindowIsOpenOfHorizonWindowOfItsRadius
//
//	tests: Instrument.Openings
//	behaviour: a horizon of radius 20 with no Window has a round opening of radius 12 at its place
//	anti-test of: TestAHorizonWithAWindowIsOpenOfItsWindowAtItsPlace
//	added: 2026-12-15
//
//	ft:id=cluster.opening.a_horizon_with_no_window_is_open_of_horizon_window_of_its_radius
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHorizonWithNoWindowIsOpenOfHorizonWindowOfItsRadius(t *testing.T) {
	// Worked by hand: 0.6 of the radius of 20 is 12.
	made := instrumentGood()
	horizon := instrumentHorizon("ball")
	horizon.At = artwork.Point{X: 6, Y: -7}
	made.Horizons = []cluster.Horizon{horizon}
	got := made.Openings()
	if len(got) != 1 {
		t.Fatalf("%d openings, %+v, want one", len(got), got)
	}
	openingNear(t, "radius", got[0].Radius, openingDefaultWindow)
	if got[0].ID != "ball" || got[0].At != horizon.At ||
		got[0].Wide != 0 || got[0].Tall != 0 {
		t.Errorf("opening is %+v, want a round one of ball at %v", got[0],
			horizon.At)
	}
}

// TestACounterOfSeveralDrumsIsOpenAsWideAsAllItsDrumsAndAsTallAsOne
//
//	tests: Instrument.Openings
//	behaviour: a counter of five drums 2.5 wide and 4 tall has a square opening 12.5 by 4
//	added: 2026-12-15
//
//	ft:id=cluster.opening.a_counter_of_several_drums_is_open_as_wide_as_all_its_drums_and_as_tall_as_one
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACounterOfSeveralDrumsIsOpenAsWideAsAllItsDrumsAndAsTallAsOne(t *testing.T) {
	// Worked by hand: five drums of 2.5 side by side are 5 * 2.5 = 12.5
	// across, and the counter's own height is 4.
	made := instrumentGood()
	counter := instrumentCounter("odo")
	counter.At, counter.Drums = artwork.Point{X: 7, Y: -3}, 5
	counter.Wide, counter.Tall = 2.5, 4
	made.Counters = []cluster.Counter{counter}
	want := []cluster.Opening{{ID: "odo", At: artwork.Point{X: 7, Y: -3},
		Wide: 12.5, Tall: 4}}
	if got := made.Openings(); !slices.Equal(got, want) {
		t.Errorf("openings are %+v, want %+v", got, want)
	}
}

// TestACounterOfOneDrumIsOpenAsWideAsThatDrum
//
//	tests: Instrument.Openings
//	behaviour: a counter of one drum 2.5 wide and 4 tall has a square opening 2.5 by 4
//	anti-test of: TestACounterOfSeveralDrumsIsOpenAsWideAsAllItsDrumsAndAsTallAsOne
//	added: 2026-12-15
//
//	ft:id=cluster.opening.a_counter_of_one_drum_is_open_as_wide_as_that_drum
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACounterOfOneDrumIsOpenAsWideAsThatDrum(t *testing.T) {
	// Worked by hand: one drum of 2.5 is 1 * 2.5 = 2.5 across, so the
	// width follows the count of drums and the height does not.
	made := instrumentGood()
	counter := instrumentCounter("odo")
	counter.At, counter.Drums = artwork.Point{X: 7, Y: -3}, 1
	counter.Wide, counter.Tall = 2.5, 4
	made.Counters = []cluster.Counter{counter}
	want := []cluster.Opening{{ID: "odo", At: artwork.Point{X: 7, Y: -3},
		Wide: 2.5, Tall: 4}}
	if got := made.Openings(); !slices.Equal(got, want) {
		t.Errorf("openings are %+v, want %+v", got, want)
	}
}

// TestAnInsetIsOpenAsRoundOrSquareAsItsCaseAtItsPlaceUnderItsName
//
//	tests: Instrument.Openings
//	behaviour: an inset in a round case of radius 20 is round and one in a case 30 by 16 is square
//	added: 2026-12-15
//
//	ft:id=cluster.opening.an_inset_is_open_as_round_or_square_as_its_case_at_its_place_under_its_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetIsOpenAsRoundOrSquareAsItsCaseAtItsPlaceUnderItsName(t *testing.T) {
	// Worked by hand: the first inset's case is round, of radius 20, set
	// at (10, 20); the second's is 30 wide and 16 tall, set at (-10,
	// -20). Each opening is named for the smaller instrument.
	made := instrumentGood()
	second := instrumentInset("gauge")
	second.At = artwork.Point{X: -10, Y: -20}
	second.Of.Case = cluster.Case{Width: 30, Height: 16,
		Depth: instrumentDepth}
	made.Insets = []cluster.Inset{instrumentInset("manifold"), second}
	want := []cluster.Opening{
		{ID: "manifold", At: artwork.Point{X: 10, Y: 20}, Radius: 20},
		{ID: "gauge", At: artwork.Point{X: -10, Y: -20}, Wide: 30,
			Tall: 16},
	}
	if got := made.Openings(); !slices.Equal(got, want) {
		t.Errorf("openings are %+v, want %+v", got, want)
	}
}

// TestAnInsetsOwnReadoutHorizonAndCounterAreNotAmongTheOutersOpenings
//
//	tests: Instrument.Openings
//	behaviour: the openings of an inset's own readout, horizon and counter are not listed by the outer
//	anti-test of: TestAnInsetIsOpenAsRoundOrSquareAsItsCaseAtItsPlaceUnderItsName
//	added: 2026-12-15
//
//	ft:id=cluster.opening.an_insets_own_readout_horizon_and_counter_are_not_among_the_outers_openings
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetsOwnReadoutHorizonAndCounterAreNotAmongTheOutersOpenings(t *testing.T) {
	// The inset's instrument has a readout, a horizon and a counter of
	// its own, three openings of its own instrument. The outer has one
	// opening, the inset's own case, and the inner ones are for the
	// inner instrument to list.
	made := instrumentGood()
	inset := instrumentInset("manifold")
	inset.Of.Readouts = []cluster.Readout{instrumentReadout("inner-lamps")}
	inset.Of.Horizons = []cluster.Horizon{instrumentHorizon("inner-ball")}
	inset.Of.Counters = []cluster.Counter{instrumentCounter("inner-odo")}
	made.Insets = []cluster.Inset{inset}
	want := []cluster.Opening{{ID: "manifold",
		At: artwork.Point{X: 10, Y: 20}, Radius: 20}}
	if got := made.Openings(); !slices.Equal(got, want) {
		t.Errorf("outer openings are %+v, want %+v", got, want)
	}
	if got := inset.Of.Openings(); len(got) != 3 {
		t.Errorf("the inset's own openings are %+v, want its three", got)
	}
}

// TestAHorizonWindowUpToItsRadiusIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: a horizon Window of nought, a micron, half its radius or all of its radius is accepted
//	added: 2026-12-15
//
//	ft:id=cluster.opening.a_horizon_window_up_to_its_radius_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHorizonWindowUpToItsRadiusIsAccepted(t *testing.T) {
	// The horizon's radius is 20 (instrumentBig). Nought asks for the
	// default. A micron is above nought, 10 is half, and 20 is equal to
	// the radius, which the comment allows ("not above its Radius").
	window := func(made *cluster.Instrument, value float64) {
		instrumentAddHorizon(made,
			func(ball *cluster.Horizon) { ball.Window = value })
	}
	rows := []instrumentRow{
		instrumentNumberRow("a Window of nought", window, 0, 0),
		instrumentNumberRow("a Window of a micron", window,
			instrumentLeast, instrumentLeast),
		instrumentNumberRow("a Window of half the radius", window,
			instrumentBig/2, instrumentBig/2),
		instrumentNumberRow("a Window equal to the radius", window,
			instrumentBig, instrumentBig),
	}
	instrumentExpectAccepted(t, rows)
}

// TestAHorizonWindowAboveItsRadiusBelowNoughtOrNotFiniteIsRefused
//
//	tests: Instrument.Validate
//	behaviour: a horizon Window just above its radius, below nought, not a number or infinite is refused
//	anti-test of: TestAHorizonWindowUpToItsRadiusIsAccepted
//	added: 2026-12-15
//
//	ft:id=cluster.opening.a_horizon_window_above_its_radius_below_nought_or_not_finite_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHorizonWindowAboveItsRadiusBelowNoughtOrNotFiniteIsRefused(t *testing.T) {
	// The horizon's radius is 20. 20.01 is just above it, and minus a
	// micron is just below nought. Not a number and either infinity are
	// not finite; infinity is also above the radius, and so is refused
	// twice over, but minus infinity is below nought.
	window := func(made *cluster.Instrument, value float64) {
		instrumentAddHorizon(made,
			func(ball *cluster.Horizon) { ball.Window = value })
	}
	rows := []instrumentRow{
		instrumentNumberRow("a Window just above the radius", window,
			openingBeyond, instrumentBig),
		instrumentNumberRow("a Window just below nought", window,
			-instrumentLeast, instrumentLeast),
		instrumentNumberRow("a Window that is not a number", window,
			math.NaN(), instrumentBig),
		instrumentNumberRow("a Window that is infinite", window,
			math.Inf(1), instrumentBig),
		instrumentNumberRow("a Window that is minus infinity", window,
			math.Inf(-1), instrumentBig),
	}
	instrumentExpectRefused(t, rows)
}

// The balls the Horizon tests ask about, each picked by the cockpit work,
// 2026-12-15.
const (
	// proudRadius and proudWindow are the ball and the opening of the
	// Proud test. Picked: 25 and 15, so the 3-4-5 triangle scaled by
	// five makes the root exact: 25 squared less 15 squared is 400.
	proudRadius = 25.0
	proudWindow = 15.0
	// proudStands is how far that ball stands proud. Worked by hand:
	// 25 - sqrt(625 - 225) = 25 - 20 = 5.
	proudStands = 5.0
	// proudDefaultStands is how far a ball of radius 20 with no Window
	// stands proud. Worked by hand: the opening is 0.6 of 20, 12, and
	// 20 - sqrt(400 - 144) = 20 - 16 = 4.
	proudDefaultStands = 4.0
)

// TestAHorizonsOpeningIsItsWindowWhenItHasOne
//
//	tests: Horizon.Opening
//	behaviour: a ball of radius 20 with a Window of 8 has an opening of radius 8
//	added: 2026-12-15
//
//	ft:id=cluster.opening.a_horizons_opening_is_its_window_when_it_has_one
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHorizonsOpeningIsItsWindowWhenItHasOne(t *testing.T) {
	// Worked by hand: the Window is given, so it is the opening, 8.
	ball := instrumentHorizon("ball")
	ball.Window = openingGivenWindow
	openingNear(t, "opening", ball.Opening(), openingGivenWindow)
}

// TestAHorizonsOpeningIsHorizonWindowOfItsRadiusWithNoWindow
//
//	tests: Horizon.Opening
//	behaviour: a ball of radius 20 with no Window has an opening of radius 12
//	anti-test of: TestAHorizonsOpeningIsItsWindowWhenItHasOne
//	added: 2026-12-15
//
//	ft:id=cluster.opening.a_horizons_opening_is_horizon_window_of_its_radius_with_no_window
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHorizonsOpeningIsHorizonWindowOfItsRadiusWithNoWindow(t *testing.T) {
	// Worked by hand: 0.6 of the radius of 20 is 12, not the 8 a Window
	// would give and not the 20 of the ball.
	ball := instrumentHorizon("ball")
	openingNear(t, "opening", ball.Opening(), openingDefaultWindow)
}

// TestABallStandsProudByItsRadiusLessTheRootOfItsRadiusSquaredLessItsWindowSquared
//
//	tests: Horizon.Proud
//	behaviour: a ball of radius 25 with a Window of 15 stands proud by 5
//	added: 2026-12-15
//
//	ft:id=cluster.opening.a_ball_stands_proud_by_its_radius_less_the_root_of_its_radius_squared_less_its_window_squared
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallStandsProudByItsRadiusLessTheRootOfItsRadiusSquaredLessItsWindowSquared(t *testing.T) {
	// Worked by hand: 25 - sqrt(625 - 225) = 25 - sqrt(400) = 25 - 20 = 5.
	ball := cluster.Horizon{ID: "ball", Attitude: "pose",
		Radius: proudRadius, Window: proudWindow}
	openingNear(t, "proud", ball.Proud(), proudStands)
}

// TestABallWithAWindowAsWideAsItselfStandsProudByItsWholeRadius
//
//	tests: Horizon.Proud
//	behaviour: a ball of radius 25 with a Window of 25 stands proud by 25
//	anti-test of: TestABallStandsProudByItsRadiusLessTheRootOfItsRadiusSquaredLessItsWindowSquared
//	added: 2026-12-15
//
//	ft:id=cluster.opening.a_ball_with_a_window_as_wide_as_itself_stands_proud_by_its_whole_radius
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallWithAWindowAsWideAsItselfStandsProudByItsWholeRadius(t *testing.T) {
	// Worked by hand: 25 - sqrt(625 - 625) = 25 - 0 = 25, not the 5 of
	// a window of 15.
	ball := cluster.Horizon{ID: "ball", Attitude: "pose",
		Radius: proudRadius, Window: proudRadius}
	openingNear(t, "proud", ball.Proud(), proudRadius)
}

// TestABallWithNoWindowStandsProudAsFarAsItsDefaultOpeningLetsIt
//
//	tests: Horizon.Proud
//	behaviour: a ball of radius 20 with no Window stands proud by 4, a fifth of its radius
//	added: 2026-12-15
//
//	ft:id=cluster.opening.a_ball_with_no_window_stands_proud_as_far_as_its_default_opening_lets_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallWithNoWindowStandsProudAsFarAsItsDefaultOpeningLetsIt(t *testing.T) {
	// Worked by hand: the opening is 12, and 20 - sqrt(400 - 144) =
	// 20 - 16 = 4, a fifth of 20.
	ball := instrumentHorizon("ball")
	openingNear(t, "proud", ball.Proud(), proudDefaultStands)
}

// TestABallThatDoesNotValidateStandsProudByNought
//
//	tests: Horizon.Proud
//	behaviour: balls with no radius, a Window above the radius, a negative or unreadable Window stand proud by 0
//	anti-test of: TestABallWithNoWindowStandsProudAsFarAsItsDefaultOpeningLetsIt
//	added: 2026-12-15
//
//	ft:id=cluster.opening.a_ball_that_does_not_validate_stands_proud_by_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallThatDoesNotValidateStandsProudByNought(t *testing.T) {
	// Worked by hand: each of these is refused by Instrument.Validate, a
	// radius of nought or below, a Window above the radius (the root
	// would be of a negative number), a Window below nought, and either
	// not a number. Each is proud by nought, not the 4 of a good ball.
	bad := map[string]cluster.Horizon{
		"no radius":       {Window: proudWindow},
		"negative":        {Radius: -proudRadius},
		"window above":    {Radius: proudWindow, Window: proudRadius},
		"window below":    {Radius: proudRadius, Window: -proudWindow},
		"window not num":  {Radius: proudRadius, Window: math.NaN()},
		"radius not num":  {Radius: math.NaN()},
		"radius infinite": {Radius: math.Inf(1)},
	}
	for name, ball := range bad {
		if got := ball.Proud(); got != 0 {
			t.Errorf("%s: proud by %v, want nought", name, got)
		}
	}
}
