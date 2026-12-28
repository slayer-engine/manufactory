package solid

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// coneLine is a small cone's outline, from its foot up.
func coneLine() [][2]float64 { return [][2]float64{{0, 0}, {.004, 0}, {.0006, .009}, {0, .0095}} }

// holds is how much a shape holds, less than nought when it is inside out,
// and how many of its sides belong to one triangle only.
func holds(shape *Shape) (volume float64, open int) {
	sides := map[[2]maths.Vec]int{}
	for _, face := range shape.Faces {
		a, b, c := shape.Points[face[0]], shape.Points[face[1]], shape.Points[face[2]]
		volume += a.Dot(b.Cross(c)) / 6
		for k := range face {
			one, two := shape.Points[face[k]], shape.Points[face[(k+1)%3]]
			sides[[2]maths.Vec{one, two}]++
			sides[[2]maths.Vec{two, one}]--
		}
	}
	for _, spare := range sides {
		if spare > 0 {
			open++
		}
	}
	return volume, open
}

// TestAConeIsTurnedWhole
//
//	tests: Turned
//	behaviour: a cone is closed, faces out, and holds about what a cone holds
//	added: 2026-12-24
func TestAConeIsTurnedWhole(test *testing.T) {
	made := Turned(coneLine(), 28)
	volume, open := holds(made)
	want := math.Pi / 3 * .009 * (.004*.004 + .004*.0006 + .0006*.0006)
	if open > 0 || volume < .95*want || volume > 1.05*want {
		test.Errorf("it has %d open sides and holds %g, not %g", open, volume, want)
	}
	for _, face := range made.Faces {
		a, b, c := made.Points[face[0]], made.Points[face[1]], made.Points[face[2]]
		if b.Sub(a).Cross(c.Sub(a)).Dot(made.Out[face[0]]) <= 0 {
			test.Fatalf("the triangle %v faces away from its own way out", face)
		}
	}
}

// TestAConeDrawnFromTheTopIsInsideOut
//
//	tests: Turned
//	behaviour: an outline given from the top down holds less than nothing
//	anti-test of: TestAConeIsTurnedWhole
//	added: 2026-12-24
func TestAConeDrawnFromTheTopIsInsideOut(test *testing.T) {
	line := coneLine()
	for i, j := 0, len(line)-1; i < j; i, j = i+1, j-1 {
		line[i], line[j] = line[j], line[i]
	}
	if volume, _ := holds(Turned(line, 28)); volume >= 0 {
		test.Errorf("it holds %g", volume)
	}
}
