// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// darkBox is a dark box in the arched body, this far along each way and from
// one height to another.
func darkBox(half, low, high float64) sassess.PartRef {
	const out = .4
	a, b := maths.V(-out, high, -half), maths.V(out, high, -half)
	c, d := maths.V(out, high, half), maths.V(-out, high, half)
	faces := slices.Concat(upright(-out, -half, half, low, high),
		upright(out, -half, half, low, high),
		[][3]maths.Vec{{a, c, b}, {a, d, c}})
	return sassess.PartRef{Path: "cabin/interior#4",
		Bounds: maths.NewBox(maths.V(-out, low, -half),
			maths.V(out, high, half)),
		Value: assess.LookPart{Faces: faces}}
}

// TestABareArchIsGivenItsWall
//
//	tests: DaylightCriterion
//	behaviour: an empty wheel arch gets one finding that offers a single thin wall to paste in
//	ft:id=assess.daylight.a_bare_arch_is_given_its_wall
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABareArchIsGivenItsWall(test *testing.T) {
	found := only(test, assess.CodeDaylight, daylights(test, false))
	for _, words := range []string{"{name: arch/wall-1, shape: body",
		"[-0.33,0.012,0.000,0.6", "[0.33,0.012,0.000,0.6"} {
		if !strings.Contains(found.Hint, words) {
			test.Errorf("does not say %q: %s", words, found.Hint)
		}
	}
	if walls := strings.Count(found.Hint, "arch/wall-"); walls != 1 {
		test.Errorf("%d walls for one arch", walls)
	}
}

// TestABoxThatSwallowsTheBodyIsNamed
//
//	tests: DaylightCriterion
//	behaviour: a dark box poking through the roof is to be removed, and the hint offers an arch wall instead
//	ft:id=assess.daylight.a_box_that_swallows_the_body_is_named
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABoxThatSwallowsTheBodyIsNamed(test *testing.T) {
	found := only(test, assess.CodeSwallowed,
		daylights(test, false, darkBox(.9, 0, 1.1)))
	for _, words := range []string{"Take cabin/interior out",
		"arch/wall-1"} {
		if !strings.Contains(found.Hint, words) {
			test.Errorf("does not say %q: %s", words, found.Hint)
		}
	}
}

// TestABoxUnderTheSkinIsLeft
//
//	tests: DaylightCriterion
//	behaviour: a box kept under the roof raises nothing, even beside a tall engine or a roof rack
//	anti-test of: TestABoxThatSwallowsTheBodyIsNamed
//	ft:id=assess.daylight.a_box_under_the_skin_is_left
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABoxUnderTheSkinIsLeft(test *testing.T) {
	under := darkBox(.9, 0, .9)
	engine, rack := darkBox(.2, .1, 1.1), darkBox(.9, 1, 1.1)
	engine.Path, rack.Path = "engine/blower#5", "roof/rack#6"
	for _, others := range [][]sassess.PartRef{{under}, {under, engine},
		{under, rack}} {
		if found := daylights(test, false, others...); len(found) > 0 {
			test.Errorf("%s: %+v", others[len(others)-1].Path, found)
		}
	}
}

// TestAnArchCutThroughTheTopIsNotGivenAWall
//
//	tests: DaylightCriterion
//	behaviour: an opening that cuts the roof gets advice on oval half sizes and no wall to paste
//	anti-test of: TestABareArchIsGivenItsWall
//	ft:id=assess.daylight.an_arch_cut_through_the_top_is_not_given_a_wall
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAnArchCutThroughTheTopIsNotGivenAWall(test *testing.T) {
	cut := archedSides(true)
	cut.Lines = append(cut.Lines, assess.SkinLine{Name: "waist",
		Points: []maths.Vec{maths.V(.8, .5, -1), maths.V(.8, .5, 1)}})
	// a strip of roof is left along the middle
	a, b := maths.V(-.4, 1, -1), maths.V(.4, 1, -1)
	c, d := maths.V(.4, 1, 1), maths.V(-.4, 1, 1)
	cut.Faces = append(cut.Faces, [3]maths.Vec{a, c, b},
		[3]maths.Vec{a, d, c})
	found := only(test, assess.CodeDaylight, lookedAt(test,
		assess.DaylightCriterion, sassess.PartRef{Path: "body/shell",
			Value:  cut,
			Bounds: maths.NewBox(maths.V(-.8, 0, -1), maths.V(.8, 1, 1))}))
	if !strings.Contains(found.Hint, "HALF its length") ||
		strings.Contains(found.Hint, "arch/wall-") {
		test.Error(found.Hint)
	}
}

// TestAFloorUnderAnOpenCockpitIsLeft
//
//	tests: DaylightCriterion
//	behaviour: a floor over the belly of a body with no top stands out of nothing
//	anti-test of: TestABoxThatSwallowsTheBodyIsNamed
//	ft:id=assess.daylight.a_floor_under_an_open_cockpit_is_left
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAFloorUnderAnOpenCockpitIsLeft(test *testing.T) {
	body := archedSides(true)
	a, b := maths.V(-.8, 0, -1), maths.V(.8, 0, -1)
	c, d := maths.V(.8, 0, 1), maths.V(-.8, 0, 1)
	body.Faces = append(body.Faces, [3]maths.Vec{a, b, c},
		[3]maths.Vec{a, c, d})
	floor := darkBox(.9, 0, .15)
	floor.Path = "cockpit/floor#7"
	found := lookedAt(test, assess.DaylightCriterion, floor,
		sassess.PartRef{Path: "body/shell", Value: body,
			Bounds: maths.NewBox(maths.V(-.8, 0, -1), maths.V(.8, 1, 1))})
	if len(found) > 0 {
		test.Errorf("%+v", found)
	}
}
