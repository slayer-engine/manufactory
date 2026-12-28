// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/slayer-engine/scrith/maths"
)

// The Yoshino's bark is a reflectance, so every channel is from nought to
// one at any point and any footprint. Before this held, a pixel narrow
// enough to show the bark's grain, skin and lenticels at once (4 rays a
// pixel on the seawall's cherry trunks, 2026-12-07) could darken a channel
// below nought, which shading took silently and paint refused.
//
//	tests: yoshinoBark.Within
//	behaviour: Yoshino bark colour lies in 0 to 1 at any seed, place and footprint
//	ft:id=manufacture.yoshino_bark.yoshino_bark_is_a_reflectance_at_every_footprint
//	ft:role=property
//	ft:inputs=inline
//	ft:objective=none
//	added: 2026-12-07
func TestYoshinoBarkIsAReflectanceAtEveryFootprint(t *testing.T) {
	rapid.Check(t, func(draw *rapid.T) {
		bark := yoshinoBark{seed: rapid.Uint64().Draw(draw, "seed")}
		at := maths.V(rapid.Float64Range(-3, 3).Draw(draw, "x"),
			rapid.Float64Range(0, 9).Draw(draw, "y"),
			rapid.Float64Range(-3, 3).Draw(draw, "z"))
		footprint := rapid.SampledFrom([]float64{0, .0005, .002, .006,
			.02, .1, 1}).Draw(draw, "footprint")
		got := bark.Within(at, footprint)
		for _, channel := range []float64{got.R, got.G, got.B} {
			if !(channel >= 0 && channel <= 1) {
				draw.Fatalf("bark at %v, footprint %g, is %v", at, footprint, got)
			}
		}
	})
}

// darkestBark is the darkest red of the bark over a dense patch of its
// surface, for each of a few seeds, with all its detail shown.
func darkestBark() float64 {
	darkest := 1.0
	for seed := range uint64(4) {
		bark := yoshinoBark{seed: seed + 1}
		for x := range 300 {
			for y := range 300 {
				at := maths.V(float64(x)*.0021, float64(y)*.0013, .3)
				darkest = min(darkest, bark.Within(at, 0).R)
			}
		}
	}
	return darkest
}

// The same as the property above, over a fixed patch, so it fails every
// run and not only when rapid draws a deep lenticel.
//
//	tests: yoshinoBark.Within
//	behaviour: the darkest bark red over a patch is not below zero
//	ft:id=manufacture.yoshino_bark.yoshino_bark_never_darkens_below_black
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-07
func TestYoshinoBarkNeverDarkensBelowBlack(t *testing.T) {
	if darkest := darkestBark(); darkest < 0 {
		t.Fatalf("the darkest red over the patch is %g, below nought", darkest)
	}
}

// anti-test: the bark's darkest marks must reach the bottom of the range
// with the detail all shown, or the tests above prove nothing about them.
//
//	tests: yoshinoBark.Within
//	behaviour: the darkest bark red over a patch is at most .005
//	ft:id=manufacture.yoshino_bark.yoshino_barks_darkest_marks_are_black_at_the_finest_footprint
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-07
func TestYoshinoBarksDarkestMarksAreBlackAtTheFinestFootprint(t *testing.T) {
	if darkest := darkestBark(); darkest > .005 {
		t.Fatalf("the darkest red over the patch is %g; the marks never "+
			"reach black", darkest)
	}
}
