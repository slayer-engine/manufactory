// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package weathering

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// carbonCloth is a cloth with tows as wide as a yacht's.
var carbonCloth = Carbon{Base: maths.RGB(.02, .02, .02),
	Along: maths.V(0, 0, 1), Across: maths.V(1, 0, 0), Tow: .004}

// TestCarbonIsWovenCloseUp
//
//	tests: Carbon.At
//	behaviour: close up the cloth is lighter and darker by turns, comes again
//	after four tows, and steps one tow aside on the next, which is a twill
//	ft:id=weathering.carbon.carbon_is_woven_close_up
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestCarbonIsWovenCloseUp(t *testing.T) {
	const middle, repeat = .5, 4
	at := func(across, along int) maths.Light {
		return carbonCloth.At(maths.V((float64(across)+middle)*carbonCloth.Tow,
			0, (float64(along)+middle)*carbonCloth.Tow))
	}
	if at(0, 0).G <= at(2, 0).G {
		t.Error("a tow that runs across is as light as one that runs along")
	}
	for i := range repeat {
		if at(i, 0) != at(i+repeat, 0) || at(i+1, 0) != at(i, 1) {
			t.Errorf("tow %d does not step as a twill does", i)
		}
	}
}

// TestCarbonIsOneDarkFarOff
//
//	tests: Carbon.Within
//	behaviour: under a pixel wider than a few tows there is no weave at all,
//	only the cloth's own dark, so nothing crawls on a hull seen whole
//	anti-test of: TestCarbonIsWovenCloseUp
//	ft:id=weathering.carbon.carbon_is_one_dark_far_off
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestCarbonIsOneDarkFarOff(t *testing.T) {
	const pixel, places = .02, 40
	for i := range places {
		p := maths.V(float64(i)*.0013, 0, float64(i)*.0031)
		if got := carbonCloth.Within(p, pixel); got != carbonCloth.Base {
			t.Fatalf("at %v the cloth is %v", p, got)
		}
	}
}
