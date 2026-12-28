// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package visage

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// standing is how far ahead a head's skin stands at places down an upright
// line, a millimetre apart, seen from the front.
func standing(skin Skin, across, top float64, count int) []float64 {
	made := make([]float64, count)
	for i := range made {
		made[i] = math.Inf(-1)
	}
	for _, face := range skin.Faces {
		a, b, c := skin.Points[face[0]], skin.Points[face[1]], skin.Points[face[2]]
		normal := b.Sub(a).Cross(c.Sub(a))
		if normal.Z <= 0 || min(a.X, b.X, c.X) > across || max(a.X, b.X, c.X) < across {
			continue
		}
		low, high := min(a.Y, b.Y, c.Y), max(a.Y, b.Y, c.Y)
		for i := range made {
			at := maths.V(across, top-float64(i), 0)
			if at.Y < low || at.Y > high {
				continue
			}
			at.Z = a.Z - ((at.X-a.X)*normal.X+(at.Y-a.Y)*normal.Y)/normal.Z
			inside := true
			for _, edge := range [...][2]maths.Vec{{a, b}, {b, c}, {c, a}} {
				inside = inside && edge[1].Sub(edge[0]).Cross(at.Sub(edge[0])).Dot(normal) >= 0
			}
			if inside {
				made[i] = max(made[i], at.Z)
			}
		}
	}
	return made
}

// wavers is how a line down the cheek runs, from beside the nose's wing to
// over the corner of the mouth, in millimetres. Fine is how much its swelling
// over two millimetres either way comes and goes in all, and trench how far it
// dips under a straight line over eight either way.
func wavers(skin Skin, across float64) (fine, trench float64) {
	const top, count, near, far = -32, 34, 2, 8 // millimetres
	line, before := standing(skin, across, top, count), 0.0
	for i := near; i < count-near; i++ {
		off := line[i] - (line[i-near]+line[i+near])/2
		if i > near {
			fine += math.Abs(off - before)
		}
		before = off
		if i >= far && i < count-far {
			trench = max(trench, (line[i-far]+line[i+far])/2-line[i])
		}
	}
	return fine, trench
}

// cheeks are people whose cheeks are made in each way there is, alone and
// together, and one who smiles.
var cheeks = map[string]Person{
	"a usual woman": {}, "a usual man": {Man: 1},
	"full": {Numbers: map[string]float64{"cheek-flesh": 1.2, "cheek-hollow": -.8, "cheekbone-out": 2}},
	"high": {Numbers: map[string]float64{"cheekbone-out": 3, "cheekbone-forward": 2, "cheekbone-height": 3}},
	"all of it": {Numbers: map[string]float64{"cheek-flesh": 1, "cheek-hollow": .6,
		"cheekbone-out": 3, "cheekbone-forward": 2, "cheekbone-height": 3}},
}

// TestCheeksDoNotRipple
//
//	tests: New, Head.Skin
//	behaviour: between the wing of the nose and the corner of the mouth the
//	  cheek neither wavers nor sinks into a trench, on usual people and on
//	  cheeks whose numbers are used together
//	ft:id=bioforms.visage.cheeks_do_not_ripple
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestCheeksDoNotRipple(t *testing.T) {
	// millimetres; a mould held hard to every place wavered by 7 and more, and
	// one held too loosely had a trench of 1.4
	const mostFine, mostTrench = 6, 1.1
	for name, who := range cheeks {
		head, err := New(who)
		if err != nil {
			t.Fatal(err)
		}
		skin, err := head.Skin(Fine)
		if err != nil {
			t.Fatal(err)
		}
		var fine, trench float64
		for across := 24.0; across <= 40; across += 2 {
			one, other := wavers(skin, across)
			fine, trench = fine+one, max(trench, other)
		}
		if fine > mostFine || trench > mostTrench {
			t.Errorf("%s: the cheek wavers %.2f mm and dips %.2f", name, fine, trench)
		}
	}
}

// TestARippleIsFound
//
//	tests: wavers
//	behaviour: the ruler finds nothing on a plain slope, a wavering on one that
//	  ripples by a quarter of a millimetre, and a trench where there is one
//	anti-test of: TestCheeksDoNotRipple
//	ft:id=bioforms.visage.a_ripple_is_found
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestARippleIsFound(t *testing.T) {
	sheet := func(ahead func(up float64) float64) Skin {
		var skin Skin
		const rows, step = 160, .5
		for row := range rows {
			up := -10 - step*float64(row)
			for _, across := range []float64{0, 60} {
				skin.Points = append(skin.Points, maths.V(across, up, ahead(up)))
			}
			if row > 0 {
				a := 2 * (row - 1)
				skin.Faces = append(skin.Faces, [3]int{a, a + 2, a + 1},
					[3]int{a + 1, a + 2, a + 3})
			}
		}
		return skin
	}
	fine, trench := wavers(sheet(func(up float64) float64 { return .4 * up }), 30)
	if fine > 1e-6 || trench > 1e-6 {
		t.Errorf("a plain slope wavers %g and dips %g", fine, trench)
	}
	fine, _ = wavers(sheet(func(up float64) float64 { return .25 * math.Sin(up) }), 30)
	if fine < 3 {
		t.Errorf("a ripple is only %g", fine)
	}
	_, trench = wavers(sheet(func(up float64) float64 {
		return -2 * math.Exp(-math.Pow((up+48)/5, 2))
	}), 30)
	if trench < 1.5 {
		t.Errorf("a trench is only %g", trench)
	}
}
