package eyewear_test

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/eyewear"
	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// partsOnHead fits the pair once for all its parts.
func partsOnHead(test *testing.T, name string) []eyewear.Part {
	test.Helper()
	parts, err := fitted(test, name, headed(test, "middling")).Parts()
	if err != nil {
		test.Fatal(err)
	}
	return parts
}

// parted finds the parts whose names have this ending.
func parted(test *testing.T, parts []eyewear.Part, ending string) []eyewear.Part {
	test.Helper()
	var found []eyewear.Part
	for _, part := range parts {
		if strings.HasSuffix(part.Stuff.Name, ending) {
			found = append(found, part)
		}
	}
	if len(found) == 0 {
		test.Fatalf("no part ending in %q", ending)
	}
	return found
}

// TestFlowersArePiledOverBothBrows
//
//	tests: Glasses.Parts
//	behaviour: each brow has as many flowers, above the lens bottom and ahead of the frame back
//	added: 2026-12-24
func TestFlowersArePiledOverBothBrows(test *testing.T) {
	parts := partsOnHead(test, "sun-silver-flowers")
	petals := parted(test, parts, " petals")[0]
	low, high := math.Inf(1), math.Inf(-1)
	back := math.Inf(1)
	for _, at := range parted(test, parts, " front")[0].Shape.Points {
		low, high, back = min(low, at.Y), max(high, at.Y), min(back, at.Z)
	}
	sides := [2]int{}
	for _, one := range petals.Each {
		if one.Origin.Y < (low+high)/2-.004 || one.Origin.Z < back {
			test.Errorf("a flower is at %.3f", one.Origin)
		}
		if one.Origin.X > 0 {
			sides[0]++
		} else {
			sides[1]++
		}
	}
	if sides[0] != sides[1] || sides[0] < 12 {
		test.Errorf("there are %v flowers", sides)
	}
}

// TestAStoneIsCutInFlats
//
//	tests: solid.Cut, solid.Marquise, solid.Brilliant
//	behaviour: a stone is closed, holds a volume, and every corner of a face looks the way the face does
//	added: 2026-12-24
func TestAStoneIsCutInFlats(test *testing.T) {
	for name, stone := range map[string]*solid.Shape{"petal": solid.Marquise(.34), "round": solid.Brilliant(8)} {
		if volume, open := held(stone); volume <= 0 || open > 0 {
			test.Errorf("a %s stone holds %.3f and has %d open sides", name, volume, open)
		}
		for _, face := range stone.Faces {
			a, b, c := stone.Points[face[0]], stone.Points[face[1]], stone.Points[face[2]]
			if stone.Out[face[2]].Dot(b.Sub(a).Cross(c.Sub(a)).Unit()) < .999 {
				test.Errorf("a face of a %s stone is not flat", name)
			}
		}
	}
}

// TestAStoneWithAFaceGoneIsOpen
//
//	tests: solid.Cut
//	behaviour: a stone cut with one face left out is found to be open
//	anti-test of: TestAStoneIsCutInFlats
//	added: 2026-12-24
func TestAStoneWithAFaceGoneIsOpen(test *testing.T) {
	places := []maths.Vec{{}, {X: 1}, {Y: 1}, {Z: 1}}
	if _, open := held(solid.Cut(places, [][]int{{0, 1, 2}, {0, 1, 3}, {0, 2, 3}})); open == 0 {
		test.Error("three faces of four are closed")
	}
}

// TestAShieldIsOneLens
//
//	tests: Fit, Glasses.Parts
//	behaviour: a shield has one lens that goes over both eyes, and a usual pair has two
//	added: 2026-12-24
func TestAShieldIsOneLens(test *testing.T) {
	one := parted(test, partsOnHead(test, "sun-sport-shield"), " lens")
	if len(one) != 1 {
		test.Fatalf("it has %d lenses", len(one))
	}
	left, right := math.Inf(1), math.Inf(-1)
	for _, at := range one[0].Shape.Points {
		left, right = min(left, at.X), max(right, at.X)
	}
	if right < .05 || left > -.05 {
		test.Errorf("it goes from %.3f to %.3f", left, right)
	}
	if two := parted(test, partsOnHead(test, "sun-black-cat"), " lens"); len(two) != 2 {
		test.Errorf("a pair has %d lenses", len(two))
	}
}
