// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package geometry

import (
	"math"
	"testing"
)

// bend is how far a ring turns at one of its places, in degrees.
func bend(ring [][2]float64, at int) float64 {
	n := len(ring)
	a, b, c := ring[(at+n-1)%n], ring[at], ring[(at+1)%n]
	turn := math.Atan2(c[1]-b[1], c[0]-b[0]) - math.Atan2(b[1]-a[1], b[0]-a[0])
	return math.Abs(math.Remainder(turn, 2*math.Pi)) * 180 / math.Pi
}

// TestASectionKeepsItsWidthAndHeight
//
//	tests: Section.Ring
//	behaviour: every section meets its four sides and never leaves its box
//	ft:id=manufacture.geometry.section.a_section_keeps_its_size
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestASectionKeepsItsWidthAndHeight(t *testing.T) {
	for _, one := range []Section{Oval, {1, 2, 1, .5}, {6, 6, 6, .3},
		{12, 1, 2, .9}, {1, 1, 1, .5}} {
		ring := one.Ring(120)
		if len(ring) != 120 {
			t.Fatalf("%+v has %d places", one, len(ring))
		}
		for at, want := range map[int][2]float64{0: {1, one.Waist},
			30: {0, 1}, 60: {-1, one.Waist}, 90: {0, 0}} {
			if math.Hypot(ring[at][0]-want[0], ring[at][1]-want[1]) > 1e-9 {
				t.Errorf("%+v place %d is %v, want %v", one, at, ring[at], want)
			}
		}
		for i, p := range ring {
			if math.Abs(p[0]) > 1+1e-9 || p[1] < -1e-9 || p[1] > 1+1e-9 {
				t.Errorf("%+v place %d is outside: %v", one, i, p)
			}
		}
	}
}

// TestAnOvalSectionIsAnEllipse
//
//	tests: Section.Ring
//	behaviour: with nothing said, every place is on the ellipse
//	anti-test of: TestAFlatSectionFillsItsShoulders
//	ft:id=manufacture.geometry.section.an_oval_is_an_ellipse
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnOvalSectionIsAnEllipse(t *testing.T) {
	for i, p := range Oval.Ring(120) {
		if off := math.Abs(math.Hypot(p[0], 2*p[1]-1) - 1); off > 1e-4 {
			t.Fatalf("place %d is %v off the ellipse", i, off)
		}
	}
}

// TestAFlatSectionFillsItsShoulders
//
//	tests: Section.Ring
//	behaviour: flat top and sides reach further into the corner than an oval
//	ft:id=manufacture.geometry.section.a_flat_section_fills_its_shoulders
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAFlatSectionFillsItsShoulders(t *testing.T) {
	reach := func(one Section) float64 {
		most := 0.0
		for _, p := range one.Ring(120)[:31] {
			most = max(most, p[0]+2*p[1]-1)
		}
		return most
	}
	if oval, flat := reach(Oval), reach(Section{6, 2, 6, .5}); flat < oval+.3 {
		t.Fatalf("shoulder reaches %v, an oval's %v", flat, oval)
	}
}

// TestASharpSideIsAnEdgeAndARoundOneIsNot
//
//	tests: Section.Ring
//	behaviour: side 1 turns hard at the waist only; side 2 turns nowhere
//	ft:id=manufacture.geometry.section.a_sharp_side_is_an_edge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestASharpSideIsAnEdgeAndARoundOneIsNot(t *testing.T) {
	sharp, round := Section{2, 2, 1, .5}.Ring(120), Oval.Ring(120)
	for i := range sharp {
		waist := i == 0 || i == 60
		if turn := bend(sharp, i); waist != (turn > 31) {
			t.Errorf("sharp side turns %.1f at place %d", turn, i)
		}
		if turn := bend(round, i); turn > 10 {
			t.Errorf("round side turns %.1f at place %d", turn, i)
		}
	}
}
