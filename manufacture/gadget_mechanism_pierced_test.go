// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// piercedTolerance is how far a length or an area may stray from the
// number worked by hand. It was picked by the cockpit work, 2026-12-15:
// the lengths are under a metre, so doubles hold them to a part in 1e15,
// and 1e-12 passes rounding and fails a wrong corner.
const piercedTolerance = 1e-12

// piercedRelative is how far a volume may stray from the number worked by
// hand, as a share of it. It was picked by the cockpit work, 2026-12-15:
// a few products of lengths, well within a part in 1e9.
const piercedRelative = 1e-9

// The size of the plate the tests cut. Each was picked by the cockpit
// work, 2026-12-15: a small instrument's face plate, twenty centimetres
// by ten and four millimetres thick, and a disc half as wide as it is
// long.
const (
	plateWidth  = .2
	plateHeight = .1
	plateThick  = .004
	discRadius  = .05
)

// The way a cut is made coarse and fine. Picked by the cockpit work,
// 2026-12-15: twelve is under piercedAround and so gives its floor, 24;
// 48 is the quick view's cut and above it.
const (
	piercedCoarse = 12
	piercedFine   = 48
)

// boxPlate is a pierced plate given as a box, twenty by ten centimetres
// and four millimetres thick, with the holes.
func boxPlate(holes ...mechanismHole) mechanismSolid {
	return mechanismSolid{Kind: mechanismPierced, Finish: "steel",
		Size: [3]float64{plateWidth, plateHeight, plateThick}, Holes: holes}
}

// discPlate is a pierced plate given as a disc of a radius of five
// centimetres and four millimetres thick, with the holes.
func discPlate(holes ...mechanismHole) mechanismSolid {
	return mechanismSolid{Kind: mechanismPierced, Finish: "steel",
		Radius: discRadius, Length: plateThick, Holes: holes}
}

// elEdge is an L: twenty centimetres wide and ten high with its upper
// right quarter, ten by five, taken away; wound anticlockwise, its corner
// at the origin. Its area is 0.2 x 0.1 less 0.1 x 0.05: 0.015.
var elEdge = [][2]float64{{0, 0}, {.2, 0}, {.2, .05}, {.1, .05}, {.1, .1},
	{0, .1}}

// elPlate is a pierced plate given as the outline elEdge, four
// millimetres thick, with the holes.
func elPlate(holes ...mechanismHole) mechanismSolid {
	return mechanismSolid{Kind: mechanismPierced, Finish: "steel",
		Outline: elEdge, Length: plateThick, Holes: holes}
}

// squareHole is a rectangular hole four centimetres wide and two high,
// with its middle at (5 cm, 1 cm) in the plate: it spans x from 3 to 7 cm
// and y from 0 to 2 cm. Its area is 0.04 x 0.02 = 0.0008.
var squareHole = mechanismHole{At: [2]float64{.05, .01},
	Size: [2]float64{.04, .02}}

// roundHole is a round hole of a radius of one centimetre, with its middle
// at (-5 cm, 0) in the plate.
var roundHole = mechanismHole{At: [2]float64{-.05, 0}, Radius: .01}

// sameRing is whether two rings have the same corners in the same order,
// to piercedTolerance.
func sameRing(got, want [][2]float64) bool {
	if len(got) != len(want) {
		return false
	}
	for index := range got {
		if math.Abs(got[index][0]-want[index][0]) > piercedTolerance ||
			math.Abs(got[index][1]-want[index][1]) > piercedTolerance {
			return false
		}
	}
	return true
}

// ringArea is the area a ring encloses, by the shoelace sum: positive for
// a ring wound anticlockwise.
func ringArea(one [][2]float64) float64 {
	sum := 0.0
	for index, a := range one {
		b := one[(index+1)%len(one)]
		sum += a[0]*b[1] - b[0]*a[1]
	}
	return sum / 2
}

// closedSkin is whether every directed edge of a skin's faces is met by
// its reverse once, and only once, on another face: a skin without holes
// or seams.
func closedSkin(skin surface) bool {
	type edge struct{ from, to maths.Vec }
	count := map[edge]int{}
	for _, one := range skin {
		for index, from := range one {
			count[edge{from, one[(index+1)%3]}]++
		}
	}
	for each, times := range count {
		if times != 1 || count[edge{each.to, each.from}] != 1 {
			return false
		}
	}
	return true
}

// holesGrid is count holes, round with a radius of four millimetres or
// square eight millimetres across, seventeen to a row, two centimetres
// apart, the first at (-17 cm, -17 cm).
func holesGrid(count int, round bool) []mechanismHole {
	const perRow, pitch, first, radius = 17, .02, -.17, .004
	holes := make([]mechanismHole, count)
	for index := range holes {
		at := [2]float64{first + pitch*float64(index%perRow),
			first + pitch*float64(index/perRow)}
		holes[index] = mechanismHole{At: at, Size: [2]float64{2 * radius,
			2 * radius}}
		if round {
			holes[index] = mechanismHole{At: at, Radius: radius}
		}
	}
	return holes
}

// TestAPlateGivenAsABoxADiscOrAnOutlineIsAccepted
//
//	tests: mechanismSolid.validPierced
//	behaviour: a box, a disc and an outline, each with a round and a square hole, are accepted
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_plate_given_as_a_box_a_disc_or_an_outline_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPlateGivenAsABoxADiscOrAnOutlineIsAccepted(t *testing.T) {
	for name, solid := range map[string]mechanismSolid{
		"a box":  boxPlate(roundHole, squareHole),
		"a disc": discPlate(mechanismHole{At: [2]float64{.02, 0}, Radius: .01}),
		"an outline": elPlate(mechanismHole{At: [2]float64{.03, .03},
			Size: [2]float64{.02, .02}}),
		"no holes": boxPlate(),
	} {
		if err := solid.validPierced(); err != nil {
			t.Errorf("%s was refused: %v", name, err)
		}
	}
}

// TestAPlateGivenInNoWayOrInTheWrongFieldsIsRefused
//
//	tests: mechanismSolid.validPierced
//	behaviour: no edge, two edges, or a field of another way, is refused
//	anti-test of: TestAPlateGivenAsABoxADiscOrAnOutlineIsAccepted
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_plate_given_in_no_way_or_in_the_wrong_fields_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPlateGivenInNoWayOrInTheWrongFieldsIsRefused(t *testing.T) {
	box, disc, el := boxPlate(), discPlate(), elPlate()
	with := func(solid mechanismSolid, change func(*mechanismSolid)) mechanismSolid {
		change(&solid)
		return solid
	}
	for name, solid := range map[string]mechanismSolid{
		"no edge": {Kind: mechanismPierced, Finish: "steel"},
		"a box with a radius": with(box,
			func(s *mechanismSolid) { s.Radius = discRadius }),
		"a box with a length": with(box,
			func(s *mechanismSolid) { s.Length = plateThick }),
		"a box with an outline": with(box,
			func(s *mechanismSolid) { s.Outline = elEdge }),
		"a disc with a size": with(disc,
			func(s *mechanismSolid) { s.Size = box.Size }),
		"a disc with an outline": with(disc,
			func(s *mechanismSolid) { s.Outline = elEdge }),
		"a disc with no length": with(disc,
			func(s *mechanismSolid) { s.Length = 0 }),
		"an outline with a size": with(el,
			func(s *mechanismSolid) { s.Size = box.Size }),
		"an outline with a radius": with(el,
			func(s *mechanismSolid) { s.Radius = discRadius }),
		"an outline with no length": with(el,
			func(s *mechanismSolid) { s.Length = 0 }),
	} {
		if solid.validPierced() == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

// TestAnOutlineOfThreeOrFiveHundredAndTwelveCornersIsAccepted
//
//	tests: mechanismSolid.validPierced
//	behaviour: an outline of 3 corners and one of piercedMostCorners, 512, are accepted
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.an_outline_of_three_or_five_hundred_and_twelve_corners_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOutlineOfThreeOrFiveHundredAndTwelveCornersIsAccepted(
	t *testing.T) {
	many := make([][2]float64, piercedMostCorners)
	for index := range many {
		sin, cos := math.Sincos(2 * math.Pi * float64(index) /
			float64(len(many)))
		many[index] = [2]float64{discRadius * cos, discRadius * sin}
	}
	for name, outline := range map[string][][2]float64{
		"three corners": {{0, 0}, {.1, 0}, {0, .1}},
		"512 corners":   many,
	} {
		solid := mechanismSolid{Kind: mechanismPierced, Finish: "steel",
			Outline: outline, Length: plateThick}
		if err := solid.validPierced(); err != nil {
			t.Errorf("%s was refused: %v", name, err)
		}
	}
}

// TestAnOutlineOfTwoOrFiveHundredAndThirteenCornersIsRefused
//
//	tests: mechanismSolid.validPierced
//	behaviour: an outline of 2 corners and one of 513, one over piercedMostCorners, are refused
//	anti-test of: TestAnOutlineOfThreeOrFiveHundredAndTwelveCornersIsAccepted
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.an_outline_of_two_or_five_hundred_and_thirteen_corners_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOutlineOfTwoOrFiveHundredAndThirteenCornersIsRefused(
	t *testing.T) {
	many := make([][2]float64, piercedMostCorners+1)
	for index := range many {
		sin, cos := math.Sincos(2 * math.Pi * float64(index) /
			float64(len(many)))
		many[index] = [2]float64{discRadius * cos, discRadius * sin}
	}
	for name, outline := range map[string][][2]float64{
		"two corners": {{0, 0}, {.1, 0}},
		"513 corners": many,
	} {
		solid := mechanismSolid{Kind: mechanismPierced, Finish: "steel",
			Outline: outline, Length: plateThick}
		if solid.validPierced() == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

// TestLengthsAtTheEdgesOfWhatASolidMayHaveAreAccepted
//
//	tests: mechanismSolid.validPierced
//	behaviour: a thickness of 1e-5, and a size, radius and length of 1000, are accepted
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.lengths_at_the_edges_of_what_a_solid_may_have_are_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestLengthsAtTheEdgesOfWhatASolidMayHaveAreAccepted(t *testing.T) {
	// A solid may have a length from a hundredth of a millimetre, 1e-5
	// metres, to a thousand metres, as validate's own check has it.
	const least, most = .00001, 1000.0
	for name, solid := range map[string]mechanismSolid{
		"a thin box": {Kind: mechanismPierced, Finish: "steel",
			Size: [3]float64{plateWidth, plateHeight, least}},
		"a thin disc": {Kind: mechanismPierced, Finish: "steel",
			Radius: discRadius, Length: least},
		"a huge box": {Kind: mechanismPierced, Finish: "steel",
			Size: [3]float64{most, most, most}},
		"a huge disc": {Kind: mechanismPierced, Finish: "steel",
			Radius: most, Length: most},
	} {
		if err := solid.validPierced(); err != nil {
			t.Errorf("%s was refused: %v", name, err)
		}
	}
}

// TestLengthsBeyondWhatASolidMayHaveAreRefused
//
//	tests: mechanismSolid.validPierced
//	behaviour: a length under 1e-5 or over 1000, or a radius below nought, is refused
//	anti-test of: TestLengthsAtTheEdgesOfWhatASolidMayHaveAreAccepted
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.lengths_beyond_what_a_solid_may_have_are_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestLengthsBeyondWhatASolidMayHaveAreRefused(t *testing.T) {
	// Just beyond the limits: nine millionths of a metre, and a thousand
	// and a half metres. Picked by the cockpit work, 2026-12-15.
	const under, over = .000009, 1000.5
	for name, solid := range map[string]mechanismSolid{
		"a box too thin": {Kind: mechanismPierced, Finish: "steel",
			Size: [3]float64{plateWidth, plateHeight, under}},
		"a box too narrow": {Kind: mechanismPierced, Finish: "steel",
			Size: [3]float64{under, plateHeight, plateThick}},
		"a box too tall": {Kind: mechanismPierced, Finish: "steel",
			Size: [3]float64{plateWidth, over, plateThick}},
		"a box with a negative size": {Kind: mechanismPierced,
			Finish: "steel", Size: [3]float64{plateWidth, -1, plateThick}},
		"a disc too wide": {Kind: mechanismPierced, Finish: "steel",
			Radius: over, Length: plateThick},
		"a disc of a negative radius": {Kind: mechanismPierced,
			Finish: "steel", Radius: -discRadius, Length: plateThick},
		"a disc too thick": {Kind: mechanismPierced, Finish: "steel",
			Radius: discRadius, Length: over},
		"an outline too thin": {Kind: mechanismPierced, Finish: "steel",
			Outline: elEdge, Length: under},
	} {
		if solid.validPierced() == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

// TestCornersWithinAThousandMetresAreAccepted
//
//	tests: mechanismSolid.validPierced
//	behaviour: an outline with a corner at x = 999 is accepted
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.corners_within_a_thousand_metres_are_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestCornersWithinAThousandMetresAreAccepted(t *testing.T) {
	solid := mechanismSolid{Kind: mechanismPierced, Finish: "steel",
		Outline: [][2]float64{{0, 0}, {999, 0}, {0, 1}}, Length: plateThick}
	if err := solid.validPierced(); err != nil {
		t.Errorf("a corner at 999 m was refused: %v", err)
	}
}

// TestCornersNotFiniteOrBeyondAThousandMetresAreRefused
//
//	tests: mechanismSolid.validPierced
//	behaviour: an outline corner that is nan, infinite or at x = 1001 or y = -1001 is refused
//	anti-test of: TestCornersWithinAThousandMetresAreAccepted
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.corners_not_finite_or_beyond_a_thousand_metres_are_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestCornersNotFiniteOrBeyondAThousandMetresAreRefused(t *testing.T) {
	for name, outline := range map[string][][2]float64{
		"nan":           {{0, 0}, {math.NaN(), 0}, {0, 1}},
		"infinite":      {{0, 0}, {1, math.Inf(1)}, {0, 1}},
		"too far in x":  {{0, 0}, {1001, 0}, {0, 1}},
		"too far in -y": {{0, 0}, {1, 0}, {0, -1001}},
	} {
		solid := mechanismSolid{Kind: mechanismPierced, Finish: "steel",
			Outline: outline, Length: plateThick}
		if solid.validPierced() == nil {
			t.Errorf("an outline with a corner %s was accepted", name)
		}
	}
}

// TestAPlateWithNoBoreSweepTaperProfileOrPathIsAccepted
//
//	tests: mechanismSolid.validPierced
//	behaviour: the box plate, with its bore, sweep, taper, profile and path nought, is accepted
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_plate_with_no_bore_sweep_taper_profile_or_path_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPlateWithNoBoreSweepTaperProfileOrPathIsAccepted(t *testing.T) {
	if err := boxPlate(squareHole).validPierced(); err != nil {
		t.Errorf("the plain plate was refused: %v", err)
	}
}

// TestAPlateWithABoreSweepTaperProfileOrPathIsRefused
//
//	tests: mechanismSolid.validPierced
//	behaviour: each of bore, sweep, taper, profile and path, given alone, is refused
//	anti-test of: TestAPlateWithNoBoreSweepTaperProfileOrPathIsAccepted
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_plate_with_a_bore_sweep_taper_profile_or_path_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPlateWithABoreSweepTaperProfileOrPathIsRefused(t *testing.T) {
	for name, change := range map[string]func(*mechanismSolid){
		"a bore":    func(s *mechanismSolid) { s.Bore = .01 },
		"a sweep":   func(s *mechanismSolid) { s.SweepDeg = 90 },
		"a taper":   func(s *mechanismSolid) { s.Taper = .5 },
		"a profile": func(s *mechanismSolid) { s.Profile = [][2]float64{{0, 0}, {1, 0}, {1, 1}} },
		"a path":    func(s *mechanismSolid) { s.Path = [][3]float64{{0, 0, 0}, {0, 0, 1}} },
	} {
		solid := boxPlate(squareHole)
		change(&solid)
		if solid.validPierced() == nil {
			t.Errorf("a plate with %s was accepted", name)
		}
	}
}

// TestHolesThatAreRoundOrSquareAreAccepted
//
//	tests: mechanismSolid.validPierced
//	behaviour: a hole with only a radius, and a hole with only a size, are accepted
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.holes_that_are_round_or_square_are_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestHolesThatAreRoundOrSquareAreAccepted(t *testing.T) {
	if err := boxPlate(roundHole, squareHole).validPierced(); err != nil {
		t.Errorf("good holes were refused: %v", err)
	}
}

// TestAHoleThatIsNeitherRoundNorSquareIsRefusedByItsPlace
//
//	tests: mechanismSolid.validPierced
//	behaviour: a bad second hole is refused and the error says hole 1, counted from nought
//	anti-test of: TestHolesThatAreRoundOrSquareAreAccepted
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_hole_that_is_neither_round_nor_square_is_refused_by_its_place
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHoleThatIsNeitherRoundNorSquareIsRefusedByItsPlace(t *testing.T) {
	// The second hole, number one counting from nought, is wrong each way
	// in turn; the first, number nought, is wrong once.
	at := [2]float64{.05, .01}
	for name, bad := range map[string]mechanismHole{
		"both a radius and a size": {At: at, Radius: .01,
			Size: [2]float64{.01, .01}},
		"neither":                  {At: at},
		"a negative radius":        {At: at, Radius: -.01},
		"a size with a nought":     {At: at, Size: [2]float64{.01, 0}},
		"a size under a hundredth": {At: at, Size: [2]float64{.000009, .01}},
		"a radius over a thousand": {At: at, Radius: 1000.5},
	} {
		err := boxPlate(roundHole, bad).validPierced()
		if err == nil {
			t.Errorf("a hole with %s was accepted", name)
		} else if !strings.Contains(err.Error(), "hole 1") {
			t.Errorf("the refusal of %s, %q, does not say hole 1", name, err)
		}
	}
	err := boxPlate(mechanismHole{At: at}, squareHole).validPierced()
	if err == nil || !strings.Contains(err.Error(), "hole 0") {
		t.Errorf("a bad first hole was told as %v, not hole 0", err)
	}
}

// TestAsManyHolesAsTheLimitAreAccepted
//
//	tests: mechanismSolid.validPierced
//	behaviour: 256 holes, geometry.PierceMostHoles, are accepted
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.as_many_holes_as_the_limit_are_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAsManyHolesAsTheLimitAreAccepted(t *testing.T) {
	solid := mechanismSolid{Kind: mechanismPierced, Finish: "steel",
		Size:  [3]float64{.4, .4, plateThick},
		Holes: holesGrid(geometry.PierceMostHoles, false)}
	if err := solid.validPierced(); err != nil {
		t.Errorf("256 holes were refused: %v", err)
	}
}

// TestMoreHolesThanTheLimitAreRefused
//
//	tests: mechanismSolid.validPierced
//	behaviour: 257 holes, one over geometry.PierceMostHoles, are refused
//	anti-test of: TestAsManyHolesAsTheLimitAreAccepted
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.more_holes_than_the_limit_are_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestMoreHolesThanTheLimitAreRefused(t *testing.T) {
	solid := mechanismSolid{Kind: mechanismPierced, Finish: "steel",
		Size:  [3]float64{.4, .4, plateThick},
		Holes: holesGrid(geometry.PierceMostHoles+1, false)}
	if solid.validPierced() == nil {
		t.Error("257 holes were accepted")
	}
}

// TestAWebTwiceTheLeastIsAcceptedBetweenHolesAndAtTheEdge
//
//	tests: mechanismSolid.validPierced
//	behaviour: a web of 2e-5 m, twice piercedWeb, between two holes and at the edge is accepted
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_web_twice_the_least_is_accepted_between_holes_and_at_the_edge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWebTwiceTheLeastIsAcceptedBetweenHolesAndAtTheEdge(t *testing.T) {
	const web = 2 * piercedWeb
	if err := boxPlate(thinBetween(web)...).validPierced(); err != nil {
		t.Errorf("a web of %g between holes was refused: %v", web, err)
	}
	if err := boxPlate(thinAtEdge(web)).validPierced(); err != nil {
		t.Errorf("a web of %g at the edge was refused: %v", web, err)
	}
}

// TestAWebHalfTheLeastIsRefusedBetweenHolesAndAtTheEdge
//
//	tests: mechanismSolid.validPierced
//	behaviour: a web of 5e-6 m, half piercedWeb, between two holes or at the edge is refused
//	anti-test of: TestAWebTwiceTheLeastIsAcceptedBetweenHolesAndAtTheEdge
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_web_half_the_least_is_refused_between_holes_and_at_the_edge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWebHalfTheLeastIsRefusedBetweenHolesAndAtTheEdge(t *testing.T) {
	const web = piercedWeb / 2
	if boxPlate(thinBetween(web)...).validPierced() == nil {
		t.Errorf("a web of %g between holes was accepted", web)
	}
	if boxPlate(thinAtEdge(web)).validPierced() == nil {
		t.Errorf("a web of %g at the edge was accepted", web)
	}
}

// thinBetween is two square holes a centimetre wide with a gap of metal
// of the width between them, about the middle of a box plate: each has its
// middle half a centimetre and half the gap from the middle, so their
// near edges are half the gap either side of it.
func thinBetween(gap float64) []mechanismHole {
	const side = .01
	off := side/2 + gap/2
	size := [2]float64{side, side}
	return []mechanismHole{
		{At: [2]float64{-off, 0}, Size: size},
		{At: [2]float64{off, 0}, Size: size},
	}
}

// thinAtEdge is a square hole a centimetre wide with a gap of metal of the
// width between it and the plate's right edge at x = 10 cm.
func thinAtEdge(gap float64) mechanismHole {
	const side = .01
	return mechanismHole{At: [2]float64{plateWidth/2 - side/2 - gap, 0},
		Size: [2]float64{side, side}}
}

// TestHolesApartAndInsideThePlateAreAccepted
//
//	tests: mechanismSolid.validPierced
//	behaviour: holes clear of each other and the edge, in a box, and one in an L's body, are accepted
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.holes_apart_and_inside_the_plate_are_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestHolesApartAndInsideThePlateAreAccepted(t *testing.T) {
	size := [2]float64{.01, .01}
	apart := boxPlate(mechanismHole{At: [2]float64{-.02, 0}, Size: size},
		mechanismHole{At: [2]float64{.02, 0}, Size: size})
	if err := apart.validPierced(); err != nil {
		t.Errorf("holes apart were refused: %v", err)
	}
	inside := elPlate(mechanismHole{At: [2]float64{.03, .03},
		Size: [2]float64{.02, .02}})
	if err := inside.validPierced(); err != nil {
		t.Errorf("a hole in the L was refused: %v", err)
	}
}

// TestHolesThatOverlapOrLeaveThePlateAreRefusedWithTheirReason
//
//	tests: mechanismSolid.validPierced
//	behaviour: overlapping holes, a hole in a hole, and one off the edge or in the notch are refused
//	anti-test of: TestHolesApartAndInsideThePlateAreAccepted
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.holes_that_overlap_or_leave_the_plate_are_refused_with_their_reason
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestHolesThatOverlapOrLeaveThePlateAreRefusedWithTheirReason(
	t *testing.T) {
	size := [2]float64{.01, .01}
	for name, solid := range map[string]mechanismSolid{
		"overlapping holes": boxPlate(
			mechanismHole{At: [2]float64{-.002, 0}, Size: size},
			mechanismHole{At: [2]float64{.002, 0}, Size: size}),
		"a hole in a hole": boxPlate(
			mechanismHole{Size: [2]float64{.03, .03}},
			mechanismHole{Size: size}),
		"a hole across the edge": boxPlate(
			mechanismHole{At: [2]float64{plateWidth / 2, 0}, Size: size}),
		"a hole wholly outside": boxPlate(
			mechanismHole{At: [2]float64{.2, 0}, Size: size}),
		"a hole in the notch": elPlate(mechanismHole{
			At: [2]float64{.15, .075}, Size: [2]float64{.02, .02}}),
	} {
		err := solid.validPierced()
		if err == nil {
			t.Errorf("%s was accepted", name)
		} else if err.Error() == "" {
			t.Errorf("%s was refused with no reason", name)
		}
	}
}

// TestAPiercedSolidIsValidAndItsSkinIsClosedWithItsVolume
//
//	tests: mechanismSolid.validate, mechanismSolid.skin
//	behaviour: an L plate with a hole validates and its skin is closed, holding 0.0146 x 0.004
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_pierced_solid_is_valid_and_its_skin_is_closed_with_its_volume
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPiercedSolidIsValidAndItsSkinIsClosedWithItsVolume(t *testing.T) {
	// The L is 0.2 x 0.1 less 0.1 x 0.05: 0.015. The hole, 0.02 x 0.02, is
	// 0.0004. The area is 0.0146 and the plate is 0.004 thick: 5.84e-5.
	const want = 5.84e-5
	solid := elPlate(mechanismHole{At: [2]float64{.03, .03},
		Size: [2]float64{.02, .02}})
	if err := solid.validate(); err != nil {
		t.Fatal(err)
	}
	skin := solid.skin(cut{around: piercedFine})
	if !closedSkin(skin) {
		t.Error("the plate's skin is not closed")
	}
	if got := geometry.Volume(skin); math.Abs(got-want) > piercedRelative*want {
		t.Errorf("the plate holds %g, not %g", got, want)
	}
}

// TestAPiercedSolidWithABadHoleIsRefusedByValidateWithTheReason
//
//	tests: mechanismSolid.validate
//	behaviour: validate refuses a hole of no shape, and its message holds validPierced's
//	anti-test of: TestAPiercedSolidIsValidAndItsSkinIsClosedWithItsVolume
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_pierced_solid_with_a_bad_hole_is_refused_by_validate_with_the_reason
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPiercedSolidWithABadHoleIsRefusedByValidateWithTheReason(
	t *testing.T) {
	solid := boxPlate(roundHole, mechanismHole{At: [2]float64{.05, .01}})
	reason := solid.validPierced()
	if reason == nil {
		t.Fatal("validPierced took a hole of no shape")
	}
	err := solid.validate()
	if err == nil || !strings.Contains(err.Error(), reason.Error()) {
		t.Errorf("validate gave %v, which does not hold %q", err, reason)
	}
}

// TestAPiercedPartsSweptBoxIsItsOutlinesLeastAndMostCorners
//
//	tests: mechanismPart.swept
//	behaviour: an L plate's swept box runs from its least corner to its most, 2 mm either side in z
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_pierced_parts_swept_box_is_its_outlines_least_and_most_corners
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPiercedPartsSweptBoxIsItsOutlinesLeastAndMostCorners(t *testing.T) {
	// The L's corners run from (0, 0) to (0.2, 0.1); half of 0.004 is 0.002.
	want := maths.NewBox(maths.V(0, 0, -.002), maths.V(.2, .1, .002))
	got := mechanismPart{solid: elPlate()}.swept()
	if got != want {
		t.Errorf("the L plate sweeps %v, not %v", got, want)
	}
}

// TestAPiercedBoxPartSweptBoxIsCentredOnTheOrigin
//
//	tests: mechanismPart.swept
//	behaviour: a box plate's swept box is 10 cm and 5 cm either side in x and y, 2 mm in z
//	anti-test of: TestAPiercedPartsSweptBoxIsItsOutlinesLeastAndMostCorners
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_pierced_box_part_swept_box_is_centred_on_the_origin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPiercedBoxPartSweptBoxIsCentredOnTheOrigin(t *testing.T) {
	// Half of 0.2, half of 0.1, half of 0.004.
	want := maths.NewBox(maths.V(-.1, -.05, -.002), maths.V(.1, .05, .002))
	got := mechanismPart{solid: boxPlate(roundHole)}.swept()
	if got != want {
		t.Errorf("the box plate sweeps %v, not %v", got, want)
	}
}

// TestABoxAndADiscPlateFillTheirBoundsAboutTheOrigin
//
//	tests: mechanismSolid.piercedBounds
//	behaviour: a box fills 10 by 5 cm either side, a disc its 5 cm radius, each 2 mm in z
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_box_and_a_disc_plate_fill_their_bounds_about_the_origin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABoxAndADiscPlateFillTheirBoundsAboutTheOrigin(t *testing.T) {
	// Box: half 0.2, half 0.1. Disc: its radius, 0.05, either side.
	// Both: half of 0.004, which is 0.002, in z.
	box := boxPlate().piercedBounds()
	wantBox := maths.NewBox(maths.V(-.1, -.05, -.002), maths.V(.1, .05, .002))
	if box != wantBox {
		t.Errorf("the box fills %v, not %v", box, wantBox)
	}
	disc := discPlate().piercedBounds()
	wantDisc := maths.NewBox(maths.V(-.05, -.05, -.002),
		maths.V(.05, .05, .002))
	if disc != wantDisc {
		t.Errorf("the disc fills %v, not %v", disc, wantDisc)
	}
}

// TestAnOutlinePlateFillsTheLeastAndMostOfItsCorners
//
//	tests: mechanismSolid.piercedBounds
//	behaviour: an outline off the origin fills from its least corner to its most, 2 mm in z
//	anti-test of: TestABoxAndADiscPlateFillTheirBoundsAboutTheOrigin
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.an_outline_plate_fills_the_least_and_most_of_its_corners
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOutlinePlateFillsTheLeastAndMostOfItsCorners(t *testing.T) {
	// Corners from x = 0.01 to 0.21 and y = 0.02 to 0.12; not centred.
	solid := mechanismSolid{Kind: mechanismPierced, Finish: "steel",
		Outline: [][2]float64{{.01, .02}, {.21, .02}, {.01, .12}},
		Length:  plateThick}
	want := maths.NewBox(maths.V(.01, .02, -.002), maths.V(.21, .12, .002))
	if got := solid.piercedBounds(); got != want {
		t.Errorf("the outline fills %v, not %v", got, want)
	}
}

// TestABoxsEdgeIsItsFourCornersFromTheLeastXAndY
//
//	tests: mechanismSolid.piercedRings
//	behaviour: a box 20 by 10 cm has corners (-.1,-.05), (.1,-.05), (.1,.05), (-.1,.05)
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_boxs_edge_is_its_four_corners_from_the_least_x_and_y
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABoxsEdgeIsItsFourCornersFromTheLeastXAndY(t *testing.T) {
	// Half the width 0.2 is 0.1; half the height 0.1 is 0.05.
	want := [][2]float64{{-.1, -.05}, {.1, -.05}, {.1, .05}, {-.1, .05}}
	edge, holes := boxPlate().piercedRings(cut{around: piercedCoarse})
	if !sameRing(edge, want) || len(holes) != 0 {
		t.Errorf("the box's edge is %v with %d holes, not %v", edge,
			len(holes), want)
	}
}

// TestABoxsEdgeIsWoundAnticlockwiseWithItsAreaInside
//
//	tests: mechanismSolid.piercedRings
//	behaviour: a box's edge encloses 0.2 x 0.1 = 0.02 and is wound anticlockwise, so positive
//	anti-test of: TestABoxsEdgeIsItsFourCornersFromTheLeastXAndY
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_boxs_edge_is_wound_anticlockwise_with_its_area_inside
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABoxsEdgeIsWoundAnticlockwiseWithItsAreaInside(t *testing.T) {
	const want = .02
	edge, _ := boxPlate().piercedRings(cut{around: piercedCoarse})
	if got := ringArea(edge); math.Abs(got-want) > piercedTolerance {
		t.Errorf("the box's edge winds to an area of %g, not %g", got, want)
	}
}

// discCorner is where corner k of a ring of corners on a circle is, by
// the sine and cosine of k turns in the count, for a circle of the radius
// about the middle.
func discCorner(k, count int, radius float64, middle [2]float64) [2]float64 {
	sin, cos := math.Sincos(2 * math.Pi * float64(k) / float64(count))
	return [2]float64{middle[0] + radius*cos, middle[1] + radius*sin}
}

// TestADiscCutCoarselyHasTwentyFourCornersFromItsRight
//
//	tests: mechanismSolid.piercedRings
//	behaviour: a disc cut 12 round has 24 corners, the first at (r, 0), a quarter at (0, r)
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_disc_cut_coarsely_has_twenty_four_corners_from_its_right
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADiscCutCoarselyHasTwentyFourCornersFromItsRight(t *testing.T) {
	// piercedAround is 24 and 12 is under it. A quarter of 24 is 6, half
	// is 12, three quarters 18: (0.05, 0), (0, 0.05), (-0.05, 0), (0, -0.05).
	const corners = piercedAround
	edge, _ := discPlate().piercedRings(cut{around: piercedCoarse})
	if len(edge) != corners {
		t.Fatalf("%d corners, not %d", len(edge), corners)
	}
	for index, want := range map[int][2]float64{0: {discRadius, 0},
		6: {0, discRadius}, 12: {-discRadius, 0}, 18: {0, -discRadius}} {
		if !sameRing(edge[index:index+1], [][2]float64{want}) {
			t.Errorf("corner %d is %v, not %v", index, edge[index], want)
		}
	}
	if got := ringArea(edge); got <= 0 {
		t.Errorf("the disc's edge winds to %g, not anticlockwise", got)
	}
}

// TestADiscCutFinelyHasAsManyCornersAsTheCut
//
//	tests: mechanismSolid.piercedRings
//	behaviour: a disc cut 48 round has 48 corners, a quarter, the 12th, at (0, r)
//	anti-test of: TestADiscCutCoarselyHasTwentyFourCornersFromItsRight
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_disc_cut_finely_has_as_many_corners_as_the_cut
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADiscCutFinelyHasAsManyCornersAsTheCut(t *testing.T) {
	// A quarter of 48 is 12, and half is 24.
	edge, _ := discPlate().piercedRings(cut{around: piercedFine})
	if len(edge) != piercedFine {
		t.Fatalf("%d corners, not %d", len(edge), piercedFine)
	}
	for index, want := range map[int][2]float64{0: {discRadius, 0},
		12: {0, discRadius}, 24: {-discRadius, 0}} {
		if !sameRing(edge[index:index+1], [][2]float64{want}) {
			t.Errorf("corner %d is %v, not %v", index, edge[index], want)
		}
	}
}

// TestARoundHoleHasTwentyFourCornersFromItsRight
//
//	tests: mechanismSolid.piercedRings
//	behaviour: a round hole cut 12 round has 24 corners from its middle's right, anticlockwise
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_round_hole_has_twenty_four_corners_from_its_right
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoundHoleHasTwentyFourCornersFromItsRight(t *testing.T) {
	// The hole's radius is 0.01 about (-0.05, 0): corner 0 is
	// (-0.04, 0), 6 is (-0.05, 0.01), 12 is (-0.06, 0), 18 is (-0.05, -0.01).
	_, holes := boxPlate(roundHole).piercedRings(cut{around: piercedCoarse})
	if len(holes) != 1 || len(holes[0]) != piercedAround {
		t.Fatalf("holes %v, not one of %d corners", holes, piercedAround)
	}
	ring := holes[0]
	for index, want := range map[int][2]float64{0: {-.04, 0}, 6: {-.05, .01},
		12: {-.06, 0}, 18: {-.05, -.01}} {
		if !sameRing(ring[index:index+1], [][2]float64{want}) {
			t.Errorf("corner %d is %v, not %v", index, ring[index], want)
		}
	}
	if got := ringArea(ring); got <= 0 {
		t.Errorf("the hole winds to %g, not anticlockwise", got)
	}
}

// TestARoundHoleCutFinelyHasAsManyCornersAsTheCut
//
//	tests: mechanismSolid.piercedRings
//	behaviour: a round hole cut 48 round has 48 corners, the first still to its right
//	anti-test of: TestARoundHoleHasTwentyFourCornersFromItsRight
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_round_hole_cut_finely_has_as_many_corners_as_the_cut
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoundHoleCutFinelyHasAsManyCornersAsTheCut(t *testing.T) {
	_, holes := boxPlate(roundHole).piercedRings(cut{around: piercedFine})
	if len(holes) != 1 || len(holes[0]) != piercedFine {
		t.Fatalf("holes %v, not one of %d corners", holes, piercedFine)
	}
	want := discCorner(0, piercedFine, .01, roundHole.At)
	if !sameRing(holes[0][:1], [][2]float64{want}) {
		t.Errorf("the first corner is %v, not %v", holes[0][0], want)
	}
}

// TestASquareHoleIsItsFourCornersFromTheLeastXAndY
//
//	tests: mechanismSolid.piercedRings
//	behaviour: a 4 by 2 cm hole at (5, 1) cm has corners from (3, 0) cm, anticlockwise
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_square_hole_is_its_four_corners_from_the_least_x_and_y
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASquareHoleIsItsFourCornersFromTheLeastXAndY(t *testing.T) {
	// Middle (0.05, 0.01), size (0.04, 0.02): x from 0.03 to 0.07, y from 0
	// to 0.02. Its area is 0.0008.
	want := [][2]float64{{.03, 0}, {.07, 0}, {.07, .02}, {.03, .02}}
	_, holes := boxPlate(squareHole).piercedRings(cut{around: piercedCoarse})
	if len(holes) != 1 || !sameRing(holes[0], want) {
		t.Errorf("the hole is %v, not %v", holes, want)
	}
	if got := ringArea(holes[0]); math.Abs(got-.0008) > piercedTolerance {
		t.Errorf("the hole winds to %g, not .0008", got)
	}
}

// TestARoundHolesFirstCornerIsToItsRightNotAtItsLeastXAndY
//
//	tests: mechanismSolid.piercedRings
//	behaviour: a round hole begins at its right, (r, 0) from its middle, not at its lower left
//	anti-test of: TestASquareHoleIsItsFourCornersFromTheLeastXAndY
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_round_holes_first_corner_is_to_its_right_not_at_its_least_x_and_y
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoundHolesFirstCornerIsToItsRightNotAtItsLeastXAndY(t *testing.T) {
	// The ring's middle is (-0.05, 0), radius 0.01: the first corner is
	// (-0.04, 0), not the lower left (-0.06, -0.01).
	_, holes := boxPlate(roundHole).piercedRings(cut{around: piercedCoarse})
	first := holes[0][0]
	if math.Abs(first[0]+.04) > piercedTolerance ||
		math.Abs(first[1]) > piercedTolerance {
		t.Errorf("the first corner is %v, not (-0.04, 0)", first)
	}
}

// TestAnOutlineGivenAnticlockwiseIsItsCornersAsGiven
//
//	tests: mechanismSolid.piercedRings
//	behaviour: an outline wound anticlockwise comes back with its corners as given
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.an_outline_given_anticlockwise_is_its_corners_as_given
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOutlineGivenAnticlockwiseIsItsCornersAsGiven(t *testing.T) {
	edge, _ := elPlate().piercedRings(cut{around: piercedCoarse})
	if !sameRing(edge, elEdge) {
		t.Errorf("the edge is %v, not %v", edge, elEdge)
	}
}

// TestAnOutlineGivenClockwiseIsTurnedAbout
//
//	tests: mechanismSolid.piercedRings
//	behaviour: an outline given clockwise comes back in the reverse order, anticlockwise
//	anti-test of: TestAnOutlineGivenAnticlockwiseIsItsCornersAsGiven
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.an_outline_given_clockwise_is_turned_about
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOutlineGivenClockwiseIsTurnedAbout(t *testing.T) {
	// elEdge reversed: its last corner first. Turned about is read here as
	// the corners in the reverse order.
	clockwise := make([][2]float64, len(elEdge))
	for index, corner := range elEdge {
		clockwise[len(elEdge)-1-index] = corner
	}
	solid := mechanismSolid{Kind: mechanismPierced, Finish: "steel",
		Outline: clockwise, Length: plateThick}
	edge, _ := solid.piercedRings(cut{around: piercedCoarse})
	if !sameRing(edge, elEdge) {
		t.Errorf("the edge is %v, not %v", edge, elEdge)
	}
	if ringArea(edge) <= 0 {
		t.Error("the edge is not anticlockwise")
	}
}

// TestHolesAreInTheOrderThePlateListsThem
//
//	tests: mechanismSolid.piercedRings
//	behaviour: a square hole listed before a round one has 4 corners first, then 24
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.holes_are_in_the_order_the_plate_lists_them
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestHolesAreInTheOrderThePlateListsThem(t *testing.T) {
	_, holes := boxPlate(squareHole, roundHole).piercedRings(
		cut{around: piercedCoarse})
	if len(holes) != 2 || len(holes[0]) != 4 || len(holes[1]) != piercedAround {
		t.Errorf("the holes are %d, with their corners %v", len(holes), holes)
	}
}

// TestHolesListedTheOtherWayComeOutTheOtherWay
//
//	tests: mechanismSolid.piercedRings
//	behaviour: a round hole listed before a square one has 24 corners first, then 4
//	anti-test of: TestHolesAreInTheOrderThePlateListsThem
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.holes_listed_the_other_way_come_out_the_other_way
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestHolesListedTheOtherWayComeOutTheOtherWay(t *testing.T) {
	_, holes := boxPlate(roundHole, squareHole).piercedRings(
		cut{around: piercedCoarse})
	if len(holes) != 2 || len(holes[0]) != piercedAround || len(holes[1]) != 4 {
		t.Errorf("the holes are %d, with their corners %v", len(holes), holes)
	}
}

// TestABoxPlateWithASquareHoleHoldsItsAreaTimesItsThickness
//
//	tests: mechanismSolid.pierced
//	behaviour: a 0.2 by 0.1 plate with a 0.04 by 0.02 hole, 4 mm thick, holds 7.68e-5
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_box_plate_with_a_square_hole_holds_its_area_times_its_thickness
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABoxPlateWithASquareHoleHoldsItsAreaTimesItsThickness(t *testing.T) {
	// The area is 0.2 x 0.1 less 0.04 x 0.02: 0.02 - 0.0008 = 0.0192. Times
	// 0.004 is 7.68e-5.
	const want = 7.68e-5
	skin := boxPlate(squareHole).pierced(cut{around: piercedCoarse})
	if got := geometry.Volume(skin); math.Abs(got-want) > piercedRelative*want {
		t.Errorf("the plate holds %g, not %g", got, want)
	}
	if !closedSkin(skin) {
		t.Error("the skin is not closed")
	}
}

// TestABoxPlateWithNoHoleHoldsTheHolesVolumeMore
//
//	tests: mechanismSolid.pierced
//	behaviour: the same plate with no hole holds 0.02 x 0.004 = 8e-5, the hole's 3.2e-6 more
//	anti-test of: TestABoxPlateWithASquareHoleHoldsItsAreaTimesItsThickness
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_box_plate_with_no_hole_holds_the_holes_volume_more
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABoxPlateWithNoHoleHoldsTheHolesVolumeMore(t *testing.T) {
	// 0.2 x 0.1 x 0.004 is 8e-5. The hole's 0.0008 x 0.004 is 3.2e-6.
	const want = 8e-5
	skin := boxPlate().pierced(cut{around: piercedCoarse})
	if got := geometry.Volume(skin); math.Abs(got-want) > piercedRelative*want {
		t.Errorf("the plate holds %g, not %g", got, want)
	}
}

// TestADiscPlateWithARoundHoleHoldsTheAreasOfTheirPolygons
//
//	tests: mechanismSolid.pierced
//	behaviour: a disc and a hole cut 24 sided hold 12 sin(15 deg) (R^2 - r^2) x thickness
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_disc_plate_with_a_round_hole_holds_the_areas_of_their_polygons
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADiscPlateWithARoundHoleHoldsTheAreasOfTheirPolygons(t *testing.T) {
	// A regular polygon of n sides in a circle of radius r has the area
	// (n/2) r^2 sin(2 pi / n). At n = 24 that is 12 r^2 sin(15 degrees),
	// the disc's r being 0.05 and the hole's 0.01.
	hole := mechanismHole{At: [2]float64{.02, 0}, Radius: .01}
	factor := 12 * math.Sin(15*math.Pi/180)
	want := factor * (discRadius*discRadius - .01*.01) * plateThick
	skin := discPlate(hole).pierced(cut{around: piercedCoarse})
	if got := geometry.Volume(skin); math.Abs(got-want) > piercedRelative*want {
		t.Errorf("the plate holds %g, not %g", got, want)
	}
}

// TestADiscPlateCutFinerHoldsMoreButUnderTheCircle
//
//	tests: mechanismSolid.pierced
//	behaviour: a disc cut 48 sided holds 24 sin(7.5 deg) R^2 x thickness, more than 24 sided
//	anti-test of: TestADiscPlateWithARoundHoleHoldsTheAreasOfTheirPolygons
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_disc_plate_cut_finer_holds_more_but_under_the_circle
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADiscPlateCutFinerHoldsMoreButUnderTheCircle(t *testing.T) {
	// n = 48: (48/2) R^2 sin(2 pi / 48) = 24 R^2 sin(7.5 degrees).
	want := 24 * math.Sin(7.5*math.Pi/180) * discRadius * discRadius *
		plateThick
	skin := discPlate().pierced(cut{around: piercedFine})
	got := geometry.Volume(skin)
	if math.Abs(got-want) > piercedRelative*want {
		t.Errorf("the disc holds %g, not %g", got, want)
	}
	if circle := math.Pi * discRadius * discRadius * plateThick; got >= circle {
		t.Errorf("the disc holds %g, not under the circle's %g", got, circle)
	}
}

// piercedPanel is a profile with a box plate and an outline plate, the
// box with a round and a square hole.
const piercedPanel = `version: gadget-assembly/v1
name: pierced-panel
title: "A pierced panel"
sources: ["https://en.wikipedia.org/wiki/Instrument_panel"]
geometry-notes: "Picked: a panel 0.2 m by 0.1 m, 4 mm thick, with a round and a square hole; and an L plate."
parts:
  - id: panel
    solid:
      kind: pierced
      finish: steel
      size: [0.2, 0.1, 0.004]
      holes:
        - {at: [-0.05, 0], radius: 0.01}
        - {at: [0.05, 0.01], size: [0.04, 0.02]}
  - id: bracket
    solid:
      kind: pierced
      finish: steel
      length: 0.004
      outline: [[0, 0], [0.2, 0], [0.2, 0.05], [0.1, 0.05], [0.1, 0.1], [0, 0.1]]
`

// TestAProfileWithAPiercedPlateAndItsHolesIsRead
//
//	tests: readMechanism, mechanismSelection
//	behaviour: kind pierced, with holes and an outline, is read into the solid's own fields
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_profile_with_a_pierced_plate_and_its_holes_is_read
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAProfileWithAPiercedPlateAndItsHolesIsRead(t *testing.T) {
	spec, err := readMechanism([]byte(piercedPanel))
	if err != nil {
		t.Fatal(err)
	}
	if len(spec.Parts) != 2 || spec.Parts[0].Solid == nil ||
		spec.Parts[1].Solid == nil {
		t.Fatalf("the profile has %d parts", len(spec.Parts))
	}
	panel, bracket := *spec.Parts[0].Solid, *spec.Parts[1].Solid
	if panel.Kind != mechanismPierced ||
		!reflect.DeepEqual(panel.Holes, []mechanismHole{roundHole, squareHole}) {
		t.Errorf("the panel was read as %+v", panel)
	}
	if bracket.Kind != mechanismPierced ||
		!reflect.DeepEqual(bracket.Outline, elEdge) || bracket.Length != plateThick {
		t.Errorf("the bracket was read as %+v", bracket)
	}
	if _, err := mechanismSelection(spec, "assembled"); err != nil {
		t.Errorf("the profile was not laid out: %v", err)
	}
}

// TestAProfileWithAMisspeltHoleKeyIsRefusedWhenRead
//
//	tests: readMechanism
//	behaviour: a hole with the key raduis in place of radius is refused as unknown
//	anti-test of: TestAProfileWithAPiercedPlateAndItsHolesIsRead
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_profile_with_a_misspelt_hole_key_is_refused_when_read
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAProfileWithAMisspeltHoleKeyIsRefusedWhenRead(t *testing.T) {
	spelt := strings.Replace(piercedPanel, "radius: 0.01", "raduis: 0.01", 1)
	if spelt == piercedPanel {
		t.Fatal("the test's profile has no radius to misspell")
	}
	if _, err := readMechanism([]byte(spelt)); err == nil {
		t.Error("a hole with a key the profile does not have was read")
	}
}

// TestAnOutlineOrHolesOnAnotherKindOfSolidAreRefusedByValidate
//
//	tests: mechanismSolid.validate
//	behaviour: a box, a cylinder and a turned solid given holes or an outline are refused
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.an_outline_or_holes_on_another_kind_of_solid_are_refused_by_validate
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOutlineOrHolesOnAnotherKindOfSolidAreRefusedByValidate(
	t *testing.T) {
	box := mechanismSolid{Kind: "box", Finish: "steel",
		Size: [3]float64{1, 1, 1}}
	cylinder := mechanismSolid{Kind: "cylinder", Finish: "steel",
		Radius: 1, Length: 1}
	withHoles, withOutline := box, cylinder
	withHoles.Holes = []mechanismHole{roundHole}
	withOutline.Outline = elEdge
	cylinder.Holes = []mechanismHole{squareHole}
	for name, solid := range map[string]mechanismSolid{
		"a box with a hole": withHoles, "a cylinder with an outline": withOutline,
		"a cylinder with a hole": cylinder} {
		if solid.validate() == nil {
			t.Errorf("%s was taken", name)
		}
	}
}

// TestTheSameHolesAndOutlineOnAPiercedPlateAreAcceptedByValidate
//
//	tests: mechanismSolid.validate
//	behaviour: a pierced plate with an outline and a round and a square hole is accepted
//	anti-test of: TestAnOutlineOrHolesOnAnotherKindOfSolidAreRefusedByValidate
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.the_same_holes_and_outline_on_a_pierced_plate_are_accepted_by_validate
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameHolesAndOutlineOnAPiercedPlateAreAcceptedByValidate(
	t *testing.T) {
	plate := elPlate(mechanismHole{At: [2]float64{.03, .03}, Radius: .01},
		mechanismHole{At: [2]float64{.15, .02}, Size: [2]float64{.02, .02}})
	if err := plate.validate(); err != nil {
		t.Errorf("the plate was refused: %v", err)
	}
}

// roundPanel is a box plate twenty by twenty centimetres with that many
// round holes, in holesGrid's places.
func roundPanel(count int) mechanismSolid {
	return mechanismSolid{Kind: mechanismPierced, Finish: "steel",
		Size: [3]float64{.4, .4, plateThick}, Holes: holesGrid(count, true)}
}

// TestRoundHolesWithinTheCornerLimitAtTheFinestCutAreAccepted
//
//	tests: mechanismSolid.validPierced
//	behaviour: 255 round holes, 255 x 64 + 4 = 16324 corners at the finest cut, are accepted
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.round_holes_within_the_corner_limit_at_the_finest_cut_are_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestRoundHolesWithinTheCornerLimitAtTheFinestCutAreAccepted(
	t *testing.T) {
	// The finest cut is 64 sides, mostAround. 255 holes of 64 corners and
	// the box's 4 are 16320 + 4 = 16324, under 16384.
	if err := roundPanel(255).validPierced(); err != nil {
		t.Errorf("255 round holes were refused: %v", err)
	}
}

// TestRoundHolesOverTheCornerLimitAtTheFinestCutAreRefused
//
//	tests: mechanismSolid.validPierced
//	behaviour: 256 round holes, 256 x 64 + 4 = 16388 corners at the finest cut, are refused
//	anti-test of: TestRoundHolesWithinTheCornerLimitAtTheFinestCutAreAccepted
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.round_holes_over_the_corner_limit_at_the_finest_cut_are_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestRoundHolesOverTheCornerLimitAtTheFinestCutAreRefused(t *testing.T) {
	// 256 x 64 = 16384, and the box's 4 make 16388: four over the limit,
	// though at 24 sides the plate has only 6148 corners.
	if roundPanel(geometry.PierceMostHoles).validPierced() == nil {
		t.Error("256 round holes were accepted")
	}
}

// TestAPlateThatValidatesHasASkinAtEveryCut
//
//	tests: mechanismSolid.pierced
//	behaviour: a disc, a box and an outline that validate are closed skins at every cut from 3 to 64
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_plate_that_validates_has_a_skin_at_every_cut
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPlateThatValidatesHasASkinAtEveryCut(t *testing.T) {
	// Every number of sides cutInto gives, leastAround up to mostAround.
	round := mechanismHole{At: [2]float64{.02, 0}, Radius: .01}
	for name, solid := range map[string]mechanismSolid{
		"a disc": discPlate(round),
		"a box":  boxPlate(roundHole, squareHole),
		"an outline": elPlate(mechanismHole{At: [2]float64{.03, .03},
			Radius: .01}),
	} {
		if err := solid.validPierced(); err != nil {
			t.Fatalf("%s was refused: %v", name, err)
		}
		for around := leastAround; around <= mostAround; around++ {
			skin := solid.pierced(cut{around: around})
			if len(skin) == 0 || !closedSkin(skin) {
				t.Errorf("%s has no closed skin at %d sides", name, around)
			}
		}
	}
}

// TestAPlateThatIsRefusedHasNoSkinAtTheFinestCut
//
//	tests: mechanismSolid.pierced
//	behaviour: 256 round holes, refused for their corners, give an empty surface at 64 sides
//	anti-test of: TestAPlateThatValidatesHasASkinAtEveryCut
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_plate_that_is_refused_has_no_skin_at_the_finest_cut
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPlateThatIsRefusedHasNoSkinAtTheFinestCut(t *testing.T) {
	solid := roundPanel(geometry.PierceMostHoles)
	if solid.validPierced() == nil {
		t.Fatal("the plate validates")
	}
	if skin := solid.pierced(cut{around: mostAround}); len(skin) != 0 {
		t.Errorf("a plate with too many corners has %d faces", len(skin))
	}
}

// instrumentPanel is the panel the plates are for: a box 0.6 by 0.4
// metres, 4 mm thick, with sixty round holes of a radius of 2 cm, ten to
// a row and six rows, 5 cm apart, the first at (-22.5 cm, -12.5 cm).
// Picked by the cockpit work, 2026-12-15: gauges 4 cm across, a centimetre
// of metal between them and 5.5 cm of margin to the sides.
func instrumentPanel(moved bool) mechanismSolid {
	const across, rows, pitch, radius = 10, 6, .05, .02
	solid := mechanismSolid{Kind: mechanismPierced, Finish: "steel",
		Size: [3]float64{.6, .4, plateThick}}
	for row := range rows {
		for column := range across {
			solid.Holes = append(solid.Holes, mechanismHole{
				At: [2]float64{-.225 + pitch*float64(column),
					-.125 + pitch*float64(row)}, Radius: radius})
		}
	}
	if moved {
		// The first hole slid 4 cm along x: onto its neighbour, 5 cm from
		// it, so that the two 2 cm holes overlap.
		solid.Holes[0].At[0] += .04
	}
	return solid
}

// TestAnInstrumentPanelIsCutIntoTheTrianglesTheFormulaSays
//
//	tests: mechanismSolid.piercedRings, mechanismSolid.validPierced
//	behaviour: sixty 48-sided holes in a 0.6 by 0.4 box give 3002 triangles covering the box less them
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.an_instrument_panel_is_cut_into_the_triangles_the_formula_says
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentPanelIsCutIntoTheTrianglesTheFormulaSays(t *testing.T) {
	// Corners 4 + 60 x 48 = 2884, plus twice sixty holes, less two: 3002.
	// A regular 48-gon in a circle of radius r has the area (48/2) r^2
	// sin(2 pi / 48) = 24 r^2 sin(7.5 degrees): with r = 0.02, about
	// 24 x 0.0004 x 0.13053 = 0.001253. Sixty of them are 0.07518, and the
	// box is 0.6 x 0.4 = 0.24: about 0.16482 is left.
	const count, tolerance = 3002, 1e-9
	hole := 24 * math.Sin(7.5*math.Pi/180) * .02 * .02
	want := .6*.4 - 60*hole
	panel := instrumentPanel(false)
	if err := panel.validPierced(); err != nil {
		t.Fatalf("the panel was refused: %v", err)
	}
	edge, holes := panel.piercedRings(cut{around: piercedFine})
	tris, err := geometry.Pierced(edge, holes)
	if err != nil {
		t.Fatal(err)
	}
	area := 0.0
	for _, tri := range tris {
		a, b, c := tri[0], tri[1], tri[2]
		area += ((b[0]-a[0])*(c[1]-a[1]) - (b[1]-a[1])*(c[0]-a[0])) / 2
	}
	if len(tris) != count || math.Abs(area-want) > tolerance {
		t.Errorf("%d triangles covering %g, not %d covering %g", len(tris),
			area, count, want)
	}
}

// TestAnInstrumentPanelWithTwoHolesOverlappingIsRefused
//
//	tests: mechanismSolid.piercedRings, mechanismSolid.validPierced
//	behaviour: the same panel with one hole slid onto its neighbour is refused whole
//	anti-test of: TestAnInstrumentPanelIsCutIntoTheTrianglesTheFormulaSays
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.an_instrument_panel_with_two_holes_overlapping_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentPanelWithTwoHolesOverlappingIsRefused(t *testing.T) {
	panel := instrumentPanel(true)
	if panel.validPierced() == nil {
		t.Error("the panel with overlapping holes validates")
	}
	edge, holes := panel.piercedRings(cut{around: piercedFine})
	if _, err := geometry.Pierced(edge, holes); err == nil {
		t.Error("the overlapping holes were cut")
	}
}

// TestACutOfNinetySixSidesGivesARoundRingItsMostSides
//
//	tests: mechanismSolid.piercedRings
//	behaviour: a cut of 96 gives a disc and a round hole 64 corners each, piercedMost
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_cut_of_ninety_six_sides_gives_a_round_ring_its_most_sides
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACutOfNinetySixSidesGivesARoundRingItsMostSides(t *testing.T) {
	// 96 is the most sides a choices file gives at demo detail, picked by
	// the cockpit work, 2026-12-15; the rings are cut no finer than 64.
	const asked, want = 96, 64
	edge, holes := discPlate(roundHole).piercedRings(cut{around: asked})
	if len(edge) != want || len(holes) != 1 || len(holes[0]) != want {
		t.Errorf("a cut of %d gave %d corners and %v, not %d", asked, len(edge),
			holes, want)
	}
}

// TestACutOfFortyEightSidesGivesARoundRingFortyEightCorners
//
//	tests: mechanismSolid.piercedRings
//	behaviour: a cut of 48 gives a disc and a round hole 48 corners each, under piercedMost
//	anti-test of: TestACutOfNinetySixSidesGivesARoundRingItsMostSides
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_cut_of_forty_eight_sides_gives_a_round_ring_forty_eight_corners
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACutOfFortyEightSidesGivesARoundRingFortyEightCorners(t *testing.T) {
	const asked, want = 48, 48
	edge, holes := discPlate(roundHole).piercedRings(cut{around: asked})
	if len(edge) != want || len(holes) != 1 || len(holes[0]) != want {
		t.Errorf("a cut of %d gave %d corners and %v, not %d", asked, len(edge),
			holes, want)
	}
}

// TestAPlateAtTheCornerLimitKeepsAClosedSkinAtACutOfNinetySix
//
//	tests: mechanismSolid.pierced
//	behaviour: 255 round holes, 16324 corners at most, have a closed skin at a cut of 96
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_plate_at_the_corner_limit_keeps_a_closed_skin_at_a_cut_of_ninety_six
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPlateAtTheCornerLimitKeepsAClosedSkinAtACutOfNinetySix(
	t *testing.T) {
	// 255 x 64 + 4 = 16324 corners, under 16384, however fine the cut.
	solid := roundPanel(255)
	if err := solid.validPierced(); err != nil {
		t.Fatal(err)
	}
	skin := solid.pierced(cut{around: 96})
	if len(skin) == 0 || !closedSkin(skin) {
		t.Errorf("the plate has %d faces, closed or not, at a cut of 96",
			len(skin))
	}
}

// TestAPlateOverTheCornerLimitHasNoSkinAtACutOfNinetySix
//
//	tests: mechanismSolid.pierced
//	behaviour: 256 round holes, refused, give an empty surface at a cut of 96
//	anti-test of: TestAPlateAtTheCornerLimitKeepsAClosedSkinAtACutOfNinetySix
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_pierced.a_plate_over_the_corner_limit_has_no_skin_at_a_cut_of_ninety_six
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPlateOverTheCornerLimitHasNoSkinAtACutOfNinetySix(t *testing.T) {
	solid := roundPanel(geometry.PierceMostHoles)
	if skin := solid.pierced(cut{around: 96}); len(skin) != 0 {
		t.Errorf("a refused plate has %d faces", len(skin))
	}
}
