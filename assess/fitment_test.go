// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"context"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// roundHull is a round hull along Z, its top at nought: so round, and so long.
func roundHull(radius, long float64) assess.SolidPart {
	const sides = 128
	at := func(i int, z float64) maths.Vec {
		turn := 2 * math.Pi * float64(i%sides) / sides
		return maths.V(radius*math.Sin(turn), radius*math.Cos(turn)-radius, z)
	}
	made := assess.SolidPart{Curved: true}
	fore, aft := maths.V(0, -radius, -long/2), maths.V(0, -radius, long/2)
	for i := range sides {
		a, b := at(i, -long/2), at(i+1, -long/2)
		c, d := at(i, long/2), at(i+1, long/2)
		made.Faces = append(made.Faces, [3]maths.Vec{a, d, b},
			[3]maths.Vec{a, c, d}, [3]maths.Vec{fore, a, b},
			[3]maths.Vec{aft, d, c})
	}
	return made
}

// TestAFlatFloorOnARoundHullIsNamed
//
//	tests: FitmentCriterion
//	behaviour: a flat box on a round hull, mesh or distance shape, is named with its gap and how to seat it
//	ft:id=assess.fitment.a_flat_floor_on_a_round_hull_is_named
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAFlatFloorOnARoundHullIsNamed(test *testing.T) {
	const radius, half, sunk = 5.5, 2.5, .1
	want := radius - math.Sqrt(radius*radius-half*half) - sunk
	ball := assess.SolidPart{Curved: true, Fields: []assess.Field{{
		Shape: shape.Sphere{Radius: radius},
		At:    maths.NewSubspace(maths.V(0, -radius, 0), maths.Identity, 1)}}}
	round := radius - math.Sqrt(radius*radius-2*half*half) - sunk
	for name, one := range map[string]struct {
		host assess.SolidPart
		gap  float64
	}{"a mesh": {roundHull(radius, 40), want}, "a distance": {ball, round}} {
		found := only(test, assess.CodeFitmentGap, fitted(test, one.host,
			block(0, 1.5-sunk, 0, 2*half, 3, 2*half)))
		if off := found.Measurement.Measured - one.gap; math.Abs(off) > .06 {
			test.Errorf("%s: gap %.3f, not %.3f", name,
				found.Measurement.Measured, one.gap)
		}
		for _, words := range []string{"underside of p1", "curve of p0",
			"4 square corners meet nothing", "move p1", "down (-y)", "saddle"} {
			if !strings.Contains(found.Message+found.Hint, words) {
				test.Errorf("%s: does not say %q: %s %s", name, words,
					found.Message, found.Hint)
			}
		}
	}
}

// TestWhatFitsOrStandsOffIsLeft
//
//	tests: FitmentCriterion
//	behaviour: parts propped, sunk, held, standing clear or on a flat deck raise no fitment finding
//	anti-test of: TestAFlatFloorOnARoundHullIsNamed
//	ft:id=assess.fitment.what_fits_or_stands_off_is_left
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestWhatFitsOrStandsOffIsLeft(test *testing.T) {
	round, floor := roundHull(5.5, 40), block(0, 1.4, 0, 5, 3, 5)
	deck := block(0, -5, 0, 11, 10, 40)
	deck.Curved = true
	feet := []assess.SolidPart{round, block(0, 2, 0, 3, 3, 3)}
	for _, x := range []float64{-1.2, 1.2} {
		for _, z := range []float64{-1.2, 1.2} {
			feet = append(feet, block(x, 0, z, .2, 1.2, .2))
		}
	}
	for name, parts := range map[string][]assess.SolidPart{
		"on feet":          feet,
		"on a saddle":      {round, floor, block(0, -.6, 0, 5, 1.2, 5)},
		"sunk":             {round, block(0, .8, 0, 5, 3, 5)},
		"on a flat deck":   {deck, block(0, 1.5, 0, 5, 3, 5)},
		"small":            {round, block(0, .1, 0, .3, .2, .3)},
		"a wing":           {round, block(0, .05, 0, 40, .3, 3)},
		"a strut":          {round, leaning(block(0, 3, 0, .3, 6, .3), 40)},
		"over a step":      {stepped(), block(0, 1.45, 0, 5, 3, 5)},
		"beside":           {round, block(20, 0, 0, 5, 3, 5)},
		"held by another":  {round, floor, block(0, 5, 0, 4.9, 4.4, 30)},
		"a lamp in a hole": {holed(), leaning(block(0, -.95, 0, 1, 1.4, 1), 3)},
		"a loose lamp":     {holed(), leaning(block(0, -.75, 0, 1, 1.2, 1), 3)},
	} {
		if found := fitted(test, parts[0], parts[1:]...); len(found) != 0 {
			test.Errorf("%s: %s", name, found[0].Message)
		}
	}
}

// leaning is a part turned about X by so many degrees.
func leaning(part assess.SolidPart, degrees float64) assess.SolidPart {
	sin, cos := math.Sincos(degrees * math.Pi / 180)
	for i := range part.Faces {
		for k, p := range part.Faces[i] {
			part.Faces[i][k] = maths.V(p.X, p.Y*cos-p.Z*sin, p.Y*sin+p.Z*cos)
		}
	}
	return part
}

// fitted is what the fitment check says of a host and a guest, either of
// which may be known by its distance and have no triangles.
func fitted(test *testing.T, host assess.SolidPart,
	guests ...assess.SolidPart) []sassess.Finding {
	test.Helper()
	refs := []sassess.PartRef{{Path: "p0", Value: host}}
	for i, guest := range guests {
		refs = append(refs, boxed(fmt.Sprintf("p%d", i+1), guest))
	}
	if len(host.Faces) > 0 {
		refs[0] = boxed("p0", host)
	} else {
		refs[0].Bounds = host.Fields[0].Shape.Bounds()
		refs[0].Bounds.Min = host.Fields[0].At.Out(refs[0].Bounds.Min)
		refs[0].Bounds.Max = host.Fields[0].At.Out(refs[0].Bounds.Max)
	}
	subject, err := assess.SubjectFromParts("a thing", refs)
	if err != nil {
		test.Fatal(err)
	}
	criterion, err := assess.FitmentCriterion()
	if err != nil {
		test.Fatal(err)
	}
	found, err := criterion.Assess(context.Background(), subject)
	if err != nil {
		test.Fatal(err)
	}
	return found
}

// bored is a ball with a square hole down from its top.
type bored struct {
	shape.Sphere
	hole maths.Box
}

func (ball bored) Distance(at maths.Vec) float64 {
	middle := ball.hole.Min.Add(ball.hole.Max).Scale(.5)
	half := ball.hole.Max.Sub(ball.hole.Min).Scale(.5)
	out := at.Sub(middle)
	in := max(math.Abs(out.X)-half.X, math.Abs(out.Y)-half.Y,
		math.Abs(out.Z)-half.Z)
	return max(ball.Sphere.Distance(at), -in)
}

// holed is a round hull with a hole in its top, 1.1 m square and 1.5 deep. A
// lamp a metre square stands in it a little askew, its back sunk in the floor.
func holed() assess.SolidPart {
	const radius = 5.5
	return assess.SolidPart{Curved: true, Fields: []assess.Field{{
		Shape: bored{shape.Sphere{Radius: radius}, maths.NewBox(
			maths.V(-.55, radius-1.5, -.55), maths.V(.55, radius+1, .55))},
		At: maths.NewSubspace(maths.V(0, -radius, 0), maths.Identity, 1)}}}
}

// stepped is a round hull that ends under the middle of a floor, with a low
// deck six metres down that runs on.
func stepped() assess.SolidPart {
	made := roundHull(5.5, 40)
	for i := range made.Faces {
		for k, p := range made.Faces[i] {
			made.Faces[i][k] = p.Sub(maths.V(0, 0, 20))
		}
	}
	made.Faces = append(made.Faces, block(0, -7, 0, 11, 2, 60).Faces...)
	return made
}
