// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// prism is a closed prism of so many sides about Z, one in radius and
// four long, shaded flat.
func prism(sides int) assess.RoundPart {
	var part assess.RoundPart
	corner := func(i int, z float64) maths.Vec {
		s, c := math.Sincos(2 * math.Pi * float64(i%sides) / float64(sides))
		return maths.V(c, s, z)
	}
	for i := range sides {
		a, b := corner(i, 0), corner(i+1, 0)
		c, d := corner(i+1, 4), corner(i, 4)
		part.Faces = append(part.Faces, [3]maths.Vec{a, b, c},
			[3]maths.Vec{a, c, d},
			[3]maths.Vec{maths.V(0, 0, 0), b, a},
			[3]maths.Vec{maths.V(0, 0, 4), d, c})
	}
	part.Axis = maths.ZAxis
	return part
}

// rounded shades a prism's sides by the cylinder they stand for.
func rounded(part assess.RoundPart) assess.RoundPart {
	for _, face := range part.Faces {
		var normals [3]maths.Vec
		across := face[1].Sub(face[0]).Cross(face[2].Sub(face[0])).Unit()
		for k, p := range face {
			normals[k] = across
			if math.Abs(across.Z) < .5 {
				normals[k] = maths.V(p.X, p.Y, 0).Unit()
			}
		}
		part.Normals = append(part.Normals, normals)
	}
	return part
}

// judged is what the roundness check says of one part.
func judged(test *testing.T, part assess.RoundPart) []sassess.Finding {
	test.Helper()
	criterion, err := assess.RoundnessCriterion()
	if err != nil {
		test.Fatal(err)
	}
	subject, err := assess.SubjectFromParts("a thing", []sassess.PartRef{{
		Path: "one", Value: part,
		Bounds: maths.NewBox(maths.V(-1, -1, 0), maths.V(1, 1, 4))}})
	if err != nil {
		test.Fatal(err)
	}
	found, err := criterion.Assess(context.Background(), subject)
	if err != nil {
		test.Fatal(err)
	}
	return found
}

// TestAHexagonAndAnOctagonAreMeant
//
//	tests: RoundnessCriterion
//	behaviour: prisms of eight sides or fewer are left alone
//	ft:id=assess.round.a_hexagon_and_an_octagon_are_meant
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAHexagonAndAnOctagonAreMeant(test *testing.T) {
	for _, sides := range []int{4, 6, 8} {
		if found := judged(test, prism(sides)); len(found) != 0 {
			test.Errorf("%d sides: %+v", sides, found)
		}
	}
}

// TestTwelveSidesAreAskedAbout
//
//	tests: RoundnessCriterion
//	behaviour: a prism of twelve sides is advice that asks which is meant
//	anti-test of: TestAHexagonAndAnOctagonAreMeant
//	ft:id=assess.round.twelve_sides_are_asked_about
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTwelveSidesAreAskedAbout(test *testing.T) {
	one := only(test, assess.CodePartFaceted, judged(test, prism(12)))
	if one.Severity != sassess.SeverityAdvisory ||
		!strings.Contains(one.Hint, "meant to be round or faceted") {
		test.Fatalf("%v: %s", one.Severity, one.Hint)
	}
}

// TestFourteenSidesAreFlagged
//
//	tests: RoundnessCriterion
//	behaviour: a prism of fourteen sides ought to be round
//	ft:id=assess.round.fourteen_sides_are_flagged
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestFourteenSidesAreFlagged(test *testing.T) {
	one := only(test, assess.CodePartFaceted, judged(test, prism(14)))
	if one.Severity != sassess.SeverityWarning {
		test.Fatalf("%v: %s", one.Severity, one.Hint)
	}
}

// TestFacetedSilencesTheCheck
//
//	tests: RoundnessCriterion
//	behaviour: a part that says its flats are wanted is not asked about
//	anti-test of: TestFourteenSidesAreFlagged
//	ft:id=assess.round.faceted_silences_the_check
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestFacetedSilencesTheCheck(test *testing.T) {
	part := prism(14)
	part.Faceted = true
	if found := judged(test, part); len(found) != 0 {
		test.Fatalf("%+v", found)
	}
}

// squared is a prism whose recipe gives it flat sides and tight corners.
func squared(sides int) assess.RoundPart {
	part := prism(sides)
	part.Square = true
	return part
}

// TestASquarePartsCornersAreMeant
//
//	tests: RoundnessCriterion
//	behaviour: ten turns of 36 degrees are asked about on a plain part, and
//	left alone on one that says it is square
//	ft:id=assess.round.a_square_parts_corners_are_meant
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASquarePartsCornersAreMeant(test *testing.T) {
	const sides = 10
	if found := judged(test, prism(sides)); len(found) != 1 {
		test.Errorf("plain: %+v", found)
	}
	if found := judged(test, squared(sides)); len(found) != 0 {
		test.Errorf("square: %+v", found)
	}
}

// TestASquarePartsCurveIsStillFlagged
//
//	tests: RoundnessCriterion
//	behaviour: a part that says it is square, and turns by many small flats,
//	is still found
//	anti-test of: TestASquarePartsCornersAreMeant
//	ft:id=assess.round.a_square_parts_curve_is_still_flagged
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASquarePartsCurveIsStillFlagged(test *testing.T) {
	const sides = 24
	if found := judged(test, squared(sides)); len(found) != 1 {
		test.Errorf("%+v", found)
	}
}

// TestTheHintTeachesHowManySides
//
//	tests: RoundnessCriterion
//	behaviour: a flat thirty-two sided part is told to use ninety-six
//	ft:id=assess.round.the_hint_teaches_how_many_sides
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheHintTeachesHowManySides(test *testing.T) {
	one := only(test, assess.CodePartFaceted, judged(test, prism(32)))
	for _, want := range []string{"32 sides, turning evenly", "Use 96",
		"faceted: true"} {
		if !strings.Contains(one.Hint, want) {
			test.Errorf("no %q in %s", want, one.Hint)
		}
	}
}

// TestASmoothSkinIsJudgedByItsOutline
//
//	tests: RoundnessCriterion
//	behaviour: 48 smooth-shaded sides are round; 48 flat ones are not
//	anti-test of: TestTheHintTeachesHowManySides
//	ft:id=assess.round.a_smooth_skin_is_judged_by_its_outline
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestASmoothSkinIsJudgedByItsOutline(test *testing.T) {
	if found := judged(test, rounded(prism(48))); len(found) != 0 {
		test.Fatalf("%+v", found)
	}
	only(test, assess.CodePartFaceted, judged(test, prism(48)))
	only(test, assess.CodePartFaceted, judged(test, rounded(prism(16))))
}

// capped is a short tube with flat caps, so many sides round, growing from
// an oval at one end to a circle at the other. Its side meets one cap at
// more than sixty degrees in places and at less in others.
func capped(sides int) assess.RoundPart {
	part := assess.RoundPart{Axis: maths.ZAxis}
	corner := func(i int, high, z float64) maths.Vec {
		s, c := math.Sincos(2 * math.Pi * float64(i%sides) / float64(sides))
		return maths.V(c, high*s, z)
	}
	const oval, long = .6, .35
	for i := range sides {
		a, b := corner(i, oval, 0), corner(i+1, oval, 0)
		c, d := corner(i+1, 1, long), corner(i, 1, long)
		part.Faces = append(part.Faces, [3]maths.Vec{a, b, c},
			[3]maths.Vec{a, c, d},
			[3]maths.Vec{maths.V(0, 0, 0), b, a},
			[3]maths.Vec{maths.V(0, 0, long), d, c})
	}
	return part
}

// capPulled shades a capped tube smooth, then leans the rim normal of
// every other side toward its cap, as averaging by angle does where the
// cap falls inside the angle for one face and outside it for the next.
func capPulled(part assess.RoundPart) assess.RoundPart {
	part = flatShaded(part)
	for i, face := range part.Faces {
		if face[0].Z == face[1].Z && face[1].Z == face[2].Z {
			continue // a cap keeps its own normal
		}
		for k, p := range face {
			part.Normals[i][k] = maths.V(p.X, p.Y, 0).Unit()
			// four faces to a side, so this is every other side
			if p.Z == 0 && (i/4)%2 == 1 {
				part.Normals[i][k] = part.Normals[i][k].
					Add(maths.V(0, 0, -1)).Unit()
			}
		}
	}
	return part
}

// flatShaded gives every corner its own face's normal, as a mesh shaded
// flat carries them.
func flatShaded(part assess.RoundPart) assess.RoundPart {
	for _, face := range part.Faces {
		own := face[1].Sub(face[0]).Cross(face[2].Sub(face[0])).Unit()
		part.Normals = append(part.Normals, [3]maths.Vec{own, own, own})
	}
	return part
}

// TestASmoothTubeWithFlatCapsIsNotFlagged
//
//	tests: RoundnessCriterion
//	behaviour: a cap's pull on a rim normal does not make sides flat
//	ft:id=assess.round.a_smooth_tube_with_flat_caps_is_not_flagged
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestASmoothTubeWithFlatCapsIsNotFlagged(test *testing.T) {
	if found := judged(test, capPulled(capped(48))); len(found) != 0 {
		test.Fatalf("%s: %+v", found[0].Hint, found[0].Measurement)
	}
}

// TestAFlatFourteenSidedTubeWithCapsIsFlagged
//
//	tests: RoundnessCriterion
//	behaviour: fourteen flat-shaded sides between caps are still found
//	anti-test of: TestASmoothTubeWithFlatCapsIsNotFlagged
//	ft:id=assess.round.a_flat_fourteen_sided_tube_with_caps_is_flagged
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAFlatFourteenSidedTubeWithCapsIsFlagged(test *testing.T) {
	only(test, assess.CodePartFaceted, judged(test, flatShaded(capped(14))))
}

// plates is two or three flat plates, each turned from the one before by
// so many degrees.
func plates(turns ...float64) assess.RoundPart {
	var part assess.RoundPart
	angle, x, y := 0.0, 0.0, 0.0
	for _, turn := range append([]float64{0}, turns...) {
		angle += turn * math.Pi / 180
		nx, ny := x+math.Cos(angle), y+math.Sin(angle)
		a, b := maths.V(x, y, 0), maths.V(nx, ny, 0)
		c, d := maths.V(nx, ny, 4), maths.V(x, y, 4)
		part.Faces = append(part.Faces, [3]maths.Vec{a, b, c},
			[3]maths.Vec{a, c, d})
		x, y = nx, ny
	}
	return part
}

// TestALoneChineIsLeftAlone
//
//	tests: RoundnessCriterion
//	behaviour: one turn between two plates is a crease
//	ft:id=assess.round.a_lone_chine_is_left_alone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestALoneChineIsLeftAlone(test *testing.T) {
	if found := judged(test, plates(20)); len(found) != 0 {
		test.Fatalf("%+v", found)
	}
}

// TestARunOfTurnsIsACurveCutCoarsely
//
//	tests: RoundnessCriterion
//	behaviour: two like turns the same way are flagged; a zigzag is not
//	anti-test of: TestALoneChineIsLeftAlone
//	ft:id=assess.round.a_run_of_turns_is_a_curve_cut_coarsely
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestARunOfTurnsIsACurveCutCoarsely(test *testing.T) {
	only(test, assess.CodePartFaceted, judged(test, plates(20, 18)))
	if found := judged(test, plates(20, -20)); len(found) != 0 {
		test.Fatalf("a zigzag: %+v", found)
	}
}

// TestAFlatShadedPartIsToldToShadeSmooth
//
//	tests: RoundnessCriterion
//	behaviour: 48 flat sides need only shading; 16 need shading and more sides; a smooth part is not told to shade
//	ft:id=assess.round.a_flat_shaded_part_is_told_to_shade_smooth
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAFlatShadedPartIsToldToShadeSmooth(test *testing.T) {
	enough, more := "shade it smooth, and that is enough", "creased mesh) and use"
	fine := only(test, assess.CodePartFaceted, judged(test, prism(48))).Hint
	if !strings.Contains(fine, enough) {
		test.Errorf("48 sides: %s", fine)
	}
	coarse := only(test, assess.CodePartFaceted, judged(test, prism(16))).Hint
	if !strings.Contains(coarse, more) || strings.Contains(coarse, enough) {
		test.Errorf("16 sides: %s", coarse)
	}
	smooth := only(test, assess.CodePartFaceted,
		judged(test, rounded(prism(16)))).Hint
	if strings.Contains(smooth, "shade it smooth") {
		test.Errorf("a smooth part: %s", smooth)
	}
}
