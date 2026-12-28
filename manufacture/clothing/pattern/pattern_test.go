package pattern_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
)

// square is a garment of two square pieces with a seam between them, the
// second on the fold.
const square = `
says: two squares
cloth: jersey-160
let: {half: (chest + ease) / 4, ease: 0.1, tall: {from: 0.1, to: 0.9, edge: two.side, as: one.side * 1.1}}
pieces:
  one:
    fold: middle
    lay: {on: trunk, side: front}
    points: {a: [0, 0], b: [half, 0], c: [half, 0.3], d: [0, 0.3]}
    from: a
    edges: [{edge: low, to: b}, {edge: side, to: c}, {edge: high, to: d}, {edge: middle, to: a}]
  two:
    fold: middle
    lay: {on: trunk, side: back}
    points: {a: [0, 0], b: [half, 0], c: [half, tall], d: [0, tall]}
    from: a
    edges: [{edge: low, to: b}, {edge: side, to: c}, {edge: high, to: d}, {edge: middle, to: a}]
seams: [[one.side, two.side]]
`

// cut is square cut for a chest.
func cut(test *testing.T, file string, chest float64) *pattern.Cut {
	test.Helper()
	garment, err := pattern.Read("square", []byte(file))
	if err != nil {
		test.Fatal(err)
	}
	made, err := garment.Cut(map[string]float64{"chest": chest}, .02)
	if err != nil {
		test.Fatal(err)
	}
	return made
}

// area is how much cloth a panel is.
func area(panel pattern.Panel) float64 {
	total := 0.0
	for _, face := range panel.Faces {
		a, b, c := panel.Points[face[0]], panel.Points[face[1]], panel.Points[face[2]]
		total += math.Abs((b[0]-a[0])*(c[1]-a[1])-(c[0]-a[0])*(b[1]-a[1])) / 2
	}
	return total
}

// TestAPatternIsCutToItsWearer
//
//	tests: Read, Garment.Cut
//	behaviour: a piece on the fold is twice its half, filled whole, with its seams' points matched
//	added: 2026-12-23
func TestAPatternIsCutToItsWearer(test *testing.T) {
	for _, chest := range []float64{.8, 1.3} {
		made := cut(test, square, chest)
		if want := (chest + .1) / 2 * .3; math.Abs(area(made.Panels[0])-want) > 1e-9 {
			test.Errorf("chest %.1f: the first piece is %.6f square metres, not %.6f", chest, area(made.Panels[0]), want)
		}
		if len(made.Seams) != 2 {
			test.Fatalf("the side seam is sewn %d times, not once a hand", len(made.Seams))
		}
		for _, seam := range made.Seams {
			one, two := made.Panels[seam.One.Panel].Edges[seam.One.Edge], made.Panels[seam.Two.Panel].Edges[seam.Two.Edge]
			if len(one) != len(two) || math.Abs(seam.Long/seam.Short-1.1) > 1e-5 {
				test.Errorf("a seam of %d points to %d, %.3f long to %.3f", len(one), len(two), seam.Long, seam.Short)
			}
		}
	}
}

// looser is a garment cut like the two squares, with more room and no seam.
const looser = `
like: square
says: one looser square
let: {ease: 0.3, tall: 0.2}
pieces: {two: {}}
seams: []
`

// TestAGarmentIsCutLikeAnother
//
//	tests: ReadOver, Like
//	behaviour: what a file says stands over the other's, a piece said as nothing is gone, the rest is kept
//	added: 2026-12-24
func TestAGarmentIsCutLikeAnother(test *testing.T) {
	base, err := pattern.Like([]byte(looser))
	if err != nil || base != "square" {
		test.Fatalf("base %q, error %v", base, err)
	}
	first, err := pattern.Read("square", []byte(square))
	if err != nil {
		test.Fatal(err)
	}
	garment, err := pattern.ReadOver(first, "looser", []byte(looser))
	if err != nil {
		test.Fatal(err)
	}
	made, err := garment.Cut(map[string]float64{"chest": .9}, .02)
	if err != nil {
		test.Fatal(err)
	}
	if want := (.9 + .3) / 2 * .3; len(made.Panels) != 1 || math.Abs(area(made.Panels[0])-want) > 1e-9 {
		test.Errorf("%d pieces, the first of %.4f square metres, not one of %.4f", len(made.Panels), area(made.Panels[0]), want)
	}
	if garment.Name != "looser" || garment.Cloth != "jersey-160" || made.Names["tall"] != .2 {
		test.Errorf("it is %s, of %s, and %.2f tall", garment.Name, garment.Cloth, made.Names["tall"])
	}
}

// TestAGarmentLikeNothingHasNoPieces
//
//	tests: Read
//	behaviour: the same file read over nothing has no pieces, and is refused
//	anti-test of: TestAGarmentIsCutLikeAnother
//	added: 2026-12-24
func TestAGarmentLikeNothingHasNoPieces(test *testing.T) {
	if _, err := pattern.Read("looser", []byte(looser)); !errors.Is(err, pattern.ErrPattern) {
		test.Errorf("read over nothing it gives %v", err)
	}
}

// TestASizeThatWaitsOnItselfIsRefused
//
//	tests: Read, Garment.Cut
//	behaviour: a size worked out from itself is refused, and not taken for nought
//	anti-test of: TestAPatternIsCutToItsWearer
//	added: 2026-12-23
func TestASizeThatWaitsOnItselfIsRefused(test *testing.T) {
	garment, err := pattern.Read("square", []byte(strings.Replace(square, "ease: 0.1", "ease: half / 9", 1)))
	if err != nil {
		test.Fatal(err)
	}
	if _, err := garment.Cut(map[string]float64{"chest": .9}, .02); !errors.Is(err, pattern.ErrPattern) {
		test.Errorf("cut with ease out of half, and half out of ease, gives %v", err)
	}
}
