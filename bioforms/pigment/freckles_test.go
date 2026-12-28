// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package pigment

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// strewn is freckles of a person's size, two millimetres and under.
var strewn = Freckles{Seed: 9, Spacing: .0016, Least: .00045, Most: .00095, Waver: .5}

// overall is the mean of the freckles over sheets of skin that lie askew in
// their lattice, one for each of several seeds, so that few are still enough.
func overall(all Freckles, footprint, chance float64) float64 {
	const seeds, count, step = 12, 200, .00041 // metres
	across, up := maths.V(.8, .1, -.59).Unit(), maths.V(.1, .9, .3).Unit()
	sum := 0.0
	for seed := range uint64(seeds) {
		all.Seed = scramble(seed + 9)
		for i := range count {
			for k := range count {
				at := across.Scale(step * float64(i)).Add(up.Scale(step * float64(k)))
				sum += all.At(at, footprint, chance)
			}
		}
	}
	return sum / (seeds * count * count)
}

// TestFrecklesKeepTheirToneFromAfar
//
//	tests: Freckles.At, Freckles.mean, freckleBody
//	behaviour: skin has as much freckle in it whether a pixel is far finer than a
//	  mark, as wide as one, or as wide as many
//	ft:id=bioforms.pigment.freckles.freckles_keep_their_tone_from_afar
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestFrecklesKeepTheirToneFromAfar(t *testing.T) {
	const off = .1 // of the tone itself
	for _, chance := range []float64{.1, .4, .9} {
		near := overall(strewn, 0, chance)
		for _, footprint := range []float64{.0003, .0006, .0012, .004} {
			if far := overall(strewn, footprint, chance); math.Abs(far-near) > off*near {
				t.Errorf("chance %g: %.4f at a pixel of %g m, and %.4f near", chance, far, footprint, near)
			}
		}
	}
}

// TestAScatterGoesOutFromAfar
//
//	tests: overall, Scatter
//	behaviour: the ruler finds the tone gone where marks fade as they grow finer
//	  than a pixel, as a scatter's do
//	anti-test of: TestFrecklesKeepTheirToneFromAfar
//	ft:id=bioforms.pigment.freckles.a_scatter_goes_out_from_afar
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAScatterGoesOutFromAfar(t *testing.T) {
	marks, err := NewScatter(Scatter{Seed: 9, Spacing: .002, Radius: .00095, Density: .9, Feather: .6})
	if err != nil {
		t.Fatal(err)
	}
	near, far := 0.0, 0.0
	for i := range 4000 {
		at := maths.V(float64(i%80)*.00031, float64(i/80)*.00031, .0007)
		near += marks.Coverage(at, 0)
		far += marks.Coverage(at, .004)
	}
	if near == 0 || far > .1*near {
		t.Errorf("the scatter is %.3f near and %.3f far", near, far)
	}
}

// TestNoTwoFrecklesAreAlike
//
//	tests: Freckles.mark
//	behaviour: marks differ in darkness and in size, the small are more than the
//	  large, and an edge is not a circle
//	ft:id=bioforms.pigment.freckles.no_two_freckles_are_alike
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestNoTwoFrecklesAreAlike(t *testing.T) {
	const marks, turns = 400, 24
	small, round := 0, 0
	for number := range uint64(marks) {
		h := scramble(number + 77)
		middle := middleOf(h)
		least, most := math.Inf(1), 0.0
		for turn := range turns {
			sine, cosine := math.Sincos(2 * math.Pi * float64(turn) / turns)
			far := 0.0
			for step := range 200 {
				off := float64(step) * strewn.Most / 100
				at := middle.Add(maths.V(cosine, sine, 0).Scale(off))
				if strewn.mark(h, at, 0) > 0 {
					far = off
				}
			}
			least, most = min(least, far), max(most, far)
		}
		if most < (strewn.Least+strewn.Most)/2 {
			small++
		}
		if most < 1.05*least {
			round++
		}
	}
	if small < marks/2 || small > marks*95/100 {
		t.Errorf("%d of %d are small", small, marks)
	}
	if round > marks/20 {
		t.Errorf("%d of %d are round", round, marks)
	}
}

// middleOf is where the mark of a cell has its middle, in metres from the
// cell's corner.
func middleOf(h uint64) maths.Vec {
	var at [3]float64
	for i := range at {
		h = scramble(h + 1)
		at[i] = fraction(h)
	}
	return maths.V(at[0], at[1], at[2]).Scale(strewn.Spacing)
}

// TestNoChanceIsNoFreckle
//
//	tests: Freckles.At, Freckles.Valid
//	behaviour: where there is no chance of one there is none, near or far, nor
//	  from numbers that describe none
//	anti-test of: TestNoTwoFrecklesAreAlike
//	ft:id=bioforms.pigment.freckles.no_chance_is_no_freckle
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestNoChanceIsNoFreckle(t *testing.T) {
	wide := strewn
	wide.Most = 2 * wide.Spacing
	for i := range 2000 {
		at := maths.V(float64(i)*.00037, .1, .2)
		for _, footprint := range []float64{0, .01} {
			if strewn.At(at, footprint, 0) != 0 || (Freckles{}).At(at, footprint, 1) != 0 ||
				wide.At(at, footprint, 1) != 0 {
				t.Fatalf("there is a freckle at %v", at)
			}
		}
	}
}
