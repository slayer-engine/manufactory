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

// upright is an upright sheet at a place out, over a box of along and up.
func upright(out, from, to, low, high float64) [][3]maths.Vec {
	a, b := maths.V(out, low, from), maths.V(out, low, to)
	c, d := maths.V(out, high, to), maths.V(out, high, from)
	return [][3]maths.Vec{{a, b, c}, {a, c, d}}
}

// archTop is how high the arch below is, in metres: between two lines of
// sight, and not on one.
const archTop = .5945

// archedSides are both sides of a body two metres long and one high, open
// from -0.3 to 0.3 along and up to archTop, as at a wheel arch. It has a
// roof unless openTop is said.
func archedSides(openTop bool) assess.LookPart {
	part := assess.LookPart{Glossy: true}
	for _, out := range []float64{-.8, .8} {
		part.Faces = append(part.Faces, upright(out, -1, -.3, 0, 1)...)
		part.Faces = append(part.Faces, upright(out, .3, 1, 0, 1)...)
		part.Faces = append(part.Faces, upright(out, -.3, .3, archTop, 1)...)
	}
	if !openTop {
		a, b := maths.V(-.8, 1, -1), maths.V(.8, 1, -1)
		c, d := maths.V(.8, 1, 1), maths.V(-.8, 1, 1)
		part.Faces = append(part.Faces, [3]maths.Vec{a, c, b},
			[3]maths.Vec{a, d, c})
	}
	for _, up := range []float64{1, 0} {
		part.Lines = append(part.Lines, assess.SkinLine{Name: "a rail",
			Points: []maths.Vec{maths.V(0, up, -1), maths.V(0, up, 1)}})
	}
	return part
}

// daylights is what the daylight check says of an arched body with these
// other parts in it.
func daylights(test *testing.T, openTop bool,
	others ...sassess.PartRef) []sassess.Finding {
	test.Helper()
	body := sassess.PartRef{Path: "body/shell", Value: archedSides(openTop),
		Bounds: maths.NewBox(maths.V(-.8, 0, -1), maths.V(.8, 1, 1))}
	return lookedAt(test, assess.DaylightCriterion, append(others, body)...)
}

// lookedAt runs one check over some parts.
func lookedAt(test *testing.T, build func() (sassess.Criterion, error),
	parts ...sassess.PartRef) []sassess.Finding {
	test.Helper()
	subject, err := assess.SubjectFromParts("a car", parts)
	if err != nil {
		test.Fatal(err)
	}
	criterion, err := build()
	if err != nil {
		test.Fatal(err)
	}
	found, err := criterion.Assess(context.Background(), subject)
	if err != nil {
		test.Fatal(err)
	}
	return found
}

// archWall is a dark sheet behind the arch, as high as is asked.
func archWall(high float64) sassess.PartRef {
	return sassess.PartRef{Path: "arch/wall#2",
		Bounds: maths.NewBox(maths.V(.5, 0, -.35), maths.V(.5, high, .35)),
		Value:  assess.LookPart{Faces: upright(.5, -.35, .35, 0, high)}}
}

// TestSkyOverAWheelIsNamed
//
//	tests: DaylightCriterion
//	behaviour: a hole left over an arch wall is measured, and the hint says how far the wall should run
//	ft:id=assess.daylight.sky_over_a_wheel_is_named
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestSkyOverAWheelIsNamed(test *testing.T) {
	const wide, tall, near = .6, .06, .002
	found := only(test, assess.CodeDaylight,
		daylights(test, false, archWall(archTop-tall)))
	if got := found.Measurement.Measured; math.Abs(got-wide*tall) > near {
		test.Errorf("a hole of %v square metres, want %v", got, wide*tall)
	}
	for _, words := range []string{"arch/wall stands behind", "0.00 to 0.53 up",
		"Make it run from -0.35 to 0.35 along"} {
		if !strings.Contains(found.Hint, words) {
			test.Errorf("does not say %q: %s", words, found.Hint)
		}
	}
}

// TestAShutArchOrAWindowIsLeft
//
//	tests: DaylightCriterion
//	behaviour: a wall to full height, a glass pane or an open top leaves nothing to report
//	anti-test of: TestSkyOverAWheelIsNamed
//	ft:id=assess.daylight.a_shut_arch_or_a_window_is_left
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAShutArchOrAWindowIsLeft(test *testing.T) {
	if found := daylights(test, false, archWall(.65)); len(found) > 0 {
		test.Errorf("a whole wall: %+v", found)
	}
	if found := daylights(test, true, archWall(.3)); len(found) > 0 {
		test.Errorf("open to the sky: %+v", found)
	}
	pane := archWall(.65)
	pane.Path = "glass/door#3"
	pane.Value = assess.LookPart{Clear: true,
		Faces: upright(.5, -.35, .35, 0, .65)}
	if found := daylights(test, false, pane); len(found) > 0 {
		test.Errorf("a window: %+v", found)
	}
}

// TestAWindscreenIsNotABody
//
//	tests: DaylightCriterion
//	behaviour: a pane made of rails, as a windscreen cut to its scuttle is,
//	is seen through and is not asked to be shut
//	anti-test of: TestSkyOverAWheelIsNamed
//	ft:id=assess.daylight.a_windscreen_is_not_a_body
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAWindscreenIsNotABody(test *testing.T) {
	pane := archedSides(false)
	pane.Clear = true
	if found := lookedAt(test, assess.DaylightCriterion, sassess.PartRef{
		Path: "screen/glass", Value: pane, Bounds: maths.NewBox(
			maths.V(-.8, 0, -1), maths.V(.8, 1, 1))}); len(found) > 0 {
		test.Errorf("%+v", found)
	}
}
