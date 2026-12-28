package eyewear_test

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/eyewear"
	"github.com/slayer-engine/manufactory/manufacture/clothing/form"
	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// everyPair is what the wardrobe has.
func everyPair(test *testing.T) []string {
	test.Helper()
	names, err := eyewear.Names()
	if err != nil || len(names) < 19 {
		test.Fatalf("there are %d pairs: %v", len(names), err)
	}
	return names
}

// headed is a plain head as glasses see it.
func headed(test *testing.T, name string) eyewear.Face {
	test.Helper()
	skin, faces, pupils := form.HeadBuilds[name].Head()
	face, err := eyewear.Seen(skin, faces, pupils)
	if err != nil {
		test.Fatal(err)
	}
	return face
}

// fitted is a pair of the wardrobe on a face.
func fitted(test *testing.T, name string, face eyewear.Face) *eyewear.Glasses {
	test.Helper()
	row, err := eyewear.Named(name)
	if err != nil {
		test.Fatal(err)
	}
	made, err := eyewear.Fit(row, face)
	if err != nil {
		test.Fatal(err)
	}
	return made
}

// TestEveryPairSitsOnEveryHead
//
//	tests: Seen, Fit
//	behaviour: on three plain heads each pair clears the skin, its pads find the nose, its arms go behind the ears
//	added: 2026-12-23
func TestEveryPairSitsOnEveryHead(test *testing.T) {
	for head := range form.HeadBuilds {
		face := headed(test, head)
		for _, name := range everyPair(test) {
			sits := fitted(test, name, face).Sits
			test.Logf("%s on %s: %+.2v", name, head, sits)
			if sits.Clear < .3 || sits.Pressed > .5 {
				test.Errorf("%s on %s is %.2f mm off the skin and its arms %.2f mm in it", name, head, sits.Clear, sits.Pressed)
			}
			if min(sits.Pads[0], sits.Pads[1]) < 0 || max(sits.Pads[0], sits.Pads[1]) > 8 {
				test.Errorf("%s on %s has pads that reach %.1f mm", name, head, sits.Pads)
			}
			if min(sits.Behind[0], sits.Behind[1]) < 15 {
				test.Errorf("%s on %s goes %.0f mm behind the ears", name, head, sits.Behind)
			}
		}
	}
}

// TestAHeadWithNoEarsIsRefused
//
//	tests: Seen
//	behaviour: a plain ball with pupils on it has nothing to hang arms on, and is refused
//	anti-test of: TestEveryPairSitsOnEveryHead
//	added: 2026-12-23
func TestAHeadWithNoEarsIsRefused(test *testing.T) {
	const rows, sides, radius = 24, 48, .09
	var skin []maths.Vec
	var faces [][3]int
	for row := range rows + 1 {
		high, round := math.Sincos(math.Pi * (float64(row)/rows - .5))
		for k := range sides {
			sine, cosine := math.Sincos(2 * math.Pi * float64(k) / sides)
			skin = append(skin, maths.V(radius*round*sine, radius*high, radius*(round*cosine-1)))
			if row < rows {
				a, b := row*sides+k, row*sides+(k+1)%sides
				faces = append(faces, [3]int{a, b, b + sides}, [3]int{a, b + sides, a + sides})
			}
		}
	}
	_, err := eyewear.Seen(skin, faces, [2]maths.Vec{maths.V(.03, 0, 0), maths.V(-.03, 0, 0)})
	if !errors.Is(err, eyewear.ErrEyewear) {
		test.Errorf("a ball was given ears: %v", err)
	}
}

// spotted is a place to a hundredth of a micrometre, to tell one from another.
func spotted(at maths.Vec) [3]int64 {
	return [3]int64{int64(math.Round(at.X * 1e8)), int64(math.Round(at.Y * 1e8)), int64(math.Round(at.Z * 1e8))}
}

// held is what a shape holds, in cubic metres, and how many sides of its
// triangles have no other against them.
func held(shape *solid.Shape) (volume float64, open int) {
	sides := map[[2][3]int64]int{}
	for _, face := range shape.Faces {
		a, b, c := shape.Points[face[0]], shape.Points[face[1]], shape.Points[face[2]]
		volume += a.Dot(b.Cross(c)) / 6
		corners := [3][3]int64{spotted(a), spotted(b), spotted(c)}
		for k := range corners {
			from, to := corners[k], corners[(k+1)%3]
			if from != to {
				sides[[2][3]int64{from, to}]++
				sides[[2][3]int64{to, from}]--
			}
		}
	}
	for _, spare := range sides {
		if spare > 0 {
			open++
		}
	}
	return volume, open
}

// TestAPairIsClosedAndFacesOut
//
//	tests: Glasses.Parts, Glasses.Things
//	behaviour: every part of every pair holds a volume, and no side of a triangle is left open
//	added: 2026-12-23
func TestAPairIsClosedAndFacesOut(test *testing.T) {
	face := headed(test, "narrow")
	for _, name := range everyPair(test) {
		made := fitted(test, name, face)
		parts, err := made.Parts()
		if err != nil {
			test.Fatal(err)
		}
		if _, err := made.Things(func(at maths.Vec) maths.Vec { return at }); err != nil {
			test.Error(err)
		}
		for _, part := range parts {
			volume, open := held(part.Shape)
			if volume <= 0 || open > 0 {
				test.Errorf("%s holds %.1f mm3 and has %d open sides", part.Stuff.Name, 1e9*volume, open)
			}
		}
	}
}

// TestAPairWithATriangleOutIsOpen
//
//	tests: Glasses.Parts
//	behaviour: a front with one of its triangles taken away is found to be open
//	anti-test of: TestAPairIsClosedAndFacesOut
//	added: 2026-12-23
func TestAPairWithATriangleOutIsOpen(test *testing.T) {
	parts, err := fitted(test, "black-rectangle", headed(test, "middling")).Parts()
	if err != nil {
		test.Fatal(err)
	}
	shape := *parts[0].Shape
	shape.Faces = shape.Faces[1:]
	if _, open := held(&shape); open == 0 {
		test.Error("a front with a hole in it is taken for whole")
	}
}

// TestAFadedTintIsPaleAtTheFoot
//
//	tests: Glasses.Parts, Row.Check
//	behaviour: a lens whose tint fades is thinner at the foot than at the top by just so much
//	added: 2026-12-23
func TestAFadedTintIsPaleAtTheFoot(test *testing.T) {
	face := headed(test, "middling")
	made := fitted(test, "aviator-gold", face)
	parts, err := made.Parts()
	if err != nil {
		test.Fatal(err)
	}
	lens := parts[len(parts)-1].Shape
	low, high := math.Inf(1), math.Inf(-1)
	for _, at := range lens.Points {
		low, high = min(low, at.Y), max(high, at.Y)
	}
	thick := func(share float64) float64 {
		near, far := math.Inf(1), math.Inf(-1)
		for _, at := range lens.Points {
			if want := low + share*(high-low); math.Abs(at.Y-want) < .0012 && math.Abs(at.X-lens.Points[0].X) < .0012 {
				near, far = min(near, at.Z), max(far, at.Z)
			}
		}
		return far - near
	}
	if foot, top := thick(.08), thick(.92); foot > .6*top {
		test.Errorf("the foot is %.2f mm thick and the top %.2f", 1000*foot, 1000*top)
	}
}

// TestALensOfOneThicknessCannotFade
//
//	tests: Row.Check
//	behaviour: a tint asked to fade further than glass can be ground is refused, and one within it is not
//	anti-test of: TestAFadedTintIsPaleAtTheFoot
//	added: 2026-12-23
func TestALensOfOneThicknessCannotFade(test *testing.T) {
	row, err := eyewear.Named("aviator-gold")
	if err != nil {
		test.Fatal(err)
	}
	if err := row.Check(); err != nil {
		test.Errorf("the wardrobe's own are refused: %v", err)
	}
	row.Tint.Fade = .05
	if !errors.Is(row.Check(), eyewear.ErrEyewear) {
		test.Error("a tint that fades to a twentieth is let by")
	}
}
