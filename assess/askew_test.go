// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
)

// hoop is a flat ring about a hub, its axle so many degrees over the level
// in the plane of up and aft.
func hoop(hub maths.Vec, radius, over float64) assess.SolidPart {
	const sides = 48
	sine, cosine := math.Sincos(over * math.Pi / 180)
	axle := maths.V(0, sine, cosine)
	up := maths.V(0, cosine, -sine)
	at := func(i int, far, along float64) maths.Vec {
		s, c := math.Sincos(2 * math.Pi * float64(i) / sides)
		return hub.Add(maths.XAxis.Scale(far * c)).Add(up.Scale(far * s)).
			Add(axle.Scale(along))
	}
	var faces [][3]maths.Vec
	quad := func(a, b, c, d maths.Vec) {
		faces = append(faces, [3]maths.Vec{a, b, c}, [3]maths.Vec{a, c, d})
	}
	outer, inner, half := radius, .8*radius, .05*radius
	for i := range sides {
		quad(at(i, outer, -half), at(i+1, outer, -half),
			at(i+1, outer, half), at(i, outer, half))
		quad(at(i, inner, half), at(i+1, inner, half),
			at(i+1, inner, -half), at(i, inner, -half))
		quad(at(i, outer, half), at(i+1, outer, half),
			at(i+1, inner, half), at(i, inner, half))
		quad(at(i, inner, -half), at(i+1, inner, -half),
			at(i+1, outer, -half), at(i, outer, -half))
	}
	return assess.SolidPart{Faces: faces}
}

// TestAskewWiresAreNamed
//
//	tests: AskewCriterion
//	behaviour: a ring that leans 42 degrees across the larger ring on its hub
//	is named, with the turn that puts it right
//	ft:id=assess.askew.wires_are_named
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAskewWiresAreNamed(test *testing.T) {
	hub := maths.V(0, .8, 1.5)
	found := only(test, assess.CodePartAskew, looked(test,
		assess.AskewCriterion, hoop(hub, .35, 42), hoop(hub, .24, 0)))
	if lean := found.Measurement.Measured; math.Abs(lean-42) > .5 {
		test.Errorf("leans %.1f degrees, want 42", lean)
	}
	for _, want := range []string{"[0, -48, 90]", "[-42, 0, 0]"} {
		if !strings.Contains(found.Hint, want) {
			test.Errorf("the hint does not say %s: %s", want, found.Hint)
		}
	}
}

// TestAskewIsQuietOnATrueWheel
//
//	tests: AskewCriterion
//	behaviour: rings on one hub that lie alike are not named, nor a ring at
//	another hub, nor two rings square across each other
//	anti-test of: TestAskewWiresAreNamed
//	ft:id=assess.askew.quiet_on_a_true_wheel
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAskewIsQuietOnATrueWheel(test *testing.T) {
	hub := maths.V(0, .8, 1.5)
	for name, parts := range map[string][]assess.SolidPart{
		"a wheel":   {hoop(hub, .35, 42), hoop(hub, .24, 42)},
		"two hubs":  {hoop(hub, .35, 42), hoop(maths.V(0, .3, 0), .24, 0)},
		"a gimbal":  {hoop(hub, .35, 0), hoop(hub, .30, 90)},
		"a hub cap": {hoop(hub, .35, 42), hoop(hub, .05, 0)},
	} {
		if found := looked(test, assess.AskewCriterion,
			parts...); len(found) != 0 {
			test.Errorf("%s: %s", name, found[0].Message)
		}
	}
}
