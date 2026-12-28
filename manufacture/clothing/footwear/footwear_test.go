package footwear_test

import (
	"errors"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"

	"github.com/slayer-engine/manufactory/manufacture/clothing/footwear"
	"github.com/slayer-engine/manufactory/manufacture/clothing/form"
	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// standing is a form's skin and its two ankles.
func standing(test *testing.T, build string) ([]maths.Vec, [][3]int, [2]maths.Vec) {
	test.Helper()
	body, err := form.New(build, form.Standing)
	if err != nil {
		test.Fatal(err)
	}
	ankle := func(side string) maths.Vec { return body.Bones[measure.Side(side, measure.Shin)].To }
	return body.Posed, body.Faces, [2]maths.Vec{ankle(measure.Left), ankle(measure.Right)}
}

// shown is the points of a foot that are outside a shoe's upper by more than
// a hair, under its opening.
func shown(upper *solid.Shape, skin []maths.Vec, faces [][3]int, ankle maths.Vec) []maths.Vec {
	const reach, low, high, hair = .15, .004, .052, .0004
	round := solid.NewSkin(upper.Points, upper.Faces, func(maths.Vec) bool { return true })
	worn := make([]bool, len(skin))
	for _, face := range faces {
		for _, id := range face {
			worn[id] = true
		}
	}
	var found []maths.Vec
	for id, at := range skin {
		if !worn[id] || at.Sub(maths.V(ankle.X, at.Y, ankle.Z+.05)).Len() > reach || at.X*ankle.X < 0 || at.Y < low || at.Y > high {
			continue
		}
		// a foot in the opening is outside the leather too, on the inner side
		away := maths.V(at.X-ankle.X, 0, at.Z-ankle.Z)
		if far, out := round.Off(at, .02); far > hair && out.Dot(away) > 0 {
			found = append(found, at.Sub(ankle))
		}
	}
	return found
}

// TestEveryShoeGoesOnTheMiddlingFoot
//
//	tests: Named, Seen, Fit, Shoe.Parts, Shoe.Things
//	behaviour: each shoe closes around the middling foot without skin through its upper
//	added: 2026-12-27
func TestEveryShoeGoesOnTheMiddlingFoot(test *testing.T) {
	checkShoes(test, "middling")
}

// TestEveryShoeGoesOnTheSlightFoot
//
//	tests: Named, Seen, Fit, Shoe.Parts, Shoe.Things
//	behaviour: each shoe closes around the slight foot without skin through its upper
//	added: 2026-12-27
func TestEveryShoeGoesOnTheSlightFoot(test *testing.T) {
	checkShoes(test, "slight")
}

// TestEveryShoeGoesOnTheTallFoot
//
//	tests: Named, Seen, Fit, Shoe.Parts, Shoe.Things
//	behaviour: each shoe closes around the tall foot without skin through its upper
//	added: 2026-12-27
func TestEveryShoeGoesOnTheTallFoot(test *testing.T) {
	checkShoes(test, "tall-broad")
}

// TestEveryShoeGoesOnTheRoundFoot
//
//	tests: Named, Seen, Fit, Shoe.Parts, Shoe.Things
//	behaviour: each shoe closes around the round foot without skin through its upper
//	added: 2026-12-27
func TestEveryShoeGoesOnTheRoundFoot(test *testing.T) {
	checkShoes(test, "round")
	for build := range form.Builds {
		switch build {
		case "middling", "round", "slight", "tall-broad":
		default:
			test.Errorf("add a fit test for %s", build)
		}
	}
}

// checkShoes checks the meshes as drawn, including the upper used to test fit.
func checkShoes(test *testing.T, build string) {
	test.Helper()
	skin, faces, ankles := standing(test, build)
	foot, err := footwear.Seen(skin, ankles[0], ankles[1])
	if err != nil {
		test.Fatal(err)
	}
	for _, name := range []string{"trainers", "brogues", "work-boots", "flower-low", "star-low", "silver-loafers", "glitter-low"} {
		row, err := footwear.Named(name)
		if err != nil {
			test.Fatal(err)
		}
		shoe := footwear.Fit(row, foot)
		things, err := shoe.Things()
		if err != nil {
			test.Errorf("the %s form's %s: %v", build, name, err)
			continue
		}
		if len(things) == 0 {
			test.Fatalf("empty %s on %s", name, build)
		}
		var upper *solid.Shape
		seen := map[*mesh.Mesh]bool{}
		for _, part := range things {
			body := part.Shape.(*mesh.Mesh)
			if seen[body] {
				continue
			}
			seen[body] = true
			shape := &solid.Shape{Points: body.Points(), Faces: body.Faces()}
			if upper == nil {
				upper = shape
			}
			if open := unmatched(shape); open > 0 {
				test.Errorf("the %s form's %s: %s has %d open sides", build, name, part.Material.Name, open)
			}
		}
		if through := shown(upper, skin, faces, ankles[0]); len(through) > 0 {
			test.Errorf("the %s form's foot is through its %s at %d points, from the ankle %.3f and %.3f", build, name,
				len(through), through[0], through[len(through)-1])
		}
	}
}

// unmatched is how many sides of a shape's triangles no other goes along the
// other way. Points in one place are one point.
func unmatched(shape *solid.Shape) int {
	sides := map[[2]maths.Vec]int{}
	for _, face := range shape.Faces {
		for k := range face {
			a, b := shape.Points[face[k]], shape.Points[face[(k+1)%3]]
			sides[[2]maths.Vec{a, b}]++
			sides[[2]maths.Vec{b, a}]--
		}
	}
	open := 0
	for _, spare := range sides {
		if spare > 0 {
			open++
		}
	}
	return open
}

// TestAShoeForASmallerFootIsFoundOut
//
//	tests: Seen, Fit
//	behaviour: an enlarged foot in the original shoe is through it, and a foot in the air has no shoe
//	anti-test of: TestEveryShoeGoesOnTheMiddlingFoot
//	added: 2026-12-24
func TestAShoeForASmallerFootIsFoundOut(test *testing.T) {
	skin, faces, ankles := standing(test, "middling")
	foot, err := footwear.Seen(skin, ankles[0], ankles[1])
	if err != nil {
		test.Fatal(err)
	}
	row, err := footwear.Named("brogues")
	if err != nil {
		test.Fatal(err)
	}
	const larger = 1.15
	grown := make([]maths.Vec, len(skin))
	for i, at := range skin {
		grown[i] = maths.V(ankles[0].X+(at.X-ankles[0].X)*larger, at.Y, ankles[0].Z+(at.Z-ankles[0].Z)*larger)
	}
	if len(shown(footwear.Fit(row, foot).Parts()[0].Shape, grown, faces, ankles[0])) == 0 {
		test.Error("a foot too big for its shoe is not found out")
	}
	body, err := form.New("middling", form.Standing)
	if err != nil {
		test.Fatal(err)
	}
	if _, err := footwear.Seen(body.Between(0), ankles[0], ankles[1]); !errors.Is(err, footwear.ErrFootwear) {
		test.Errorf("a foot with its toes pointed down gives %v", err)
	}
}
