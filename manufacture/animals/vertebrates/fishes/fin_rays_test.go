// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package fishes

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestWebRays
//
//	tests: finPaint.At, finPaint.Within
//	behaviour: a ray shows on either side, fades with distance and ends at the tip
//	ft:id=fishes.web_rays
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=checks-beyond-the-tip-and-outside-the-membrane
//	added: 2026-12-26
func TestWebRays(t *testing.T) {
	p := finPaint{base: maths.Grey(.4), width: .01, rays: []finStroke{
		{axis: maths.XAxis, normal: maths.ZAxis, inverse: 1},
	}}
	top := maths.V(.25, 0, .003)
	if p.At(top) != p.At(maths.V(.25, 0, -.003)) || p.At(top).R >= p.base.R {
		t.Fatal("ray must darken both faces")
	}
	for _, point := range []maths.Vec{maths.V(1.1, 0, 0), maths.V(.5, 0, .02), maths.V(.5, .03, 0)} {
		if p.At(point) != p.base {
			t.Errorf("ray extended to %v", point)
		}
	}
	if p.Within(top, .1) != p.base || p.At(maths.V(.9, .005, 0)).R <= p.At(maths.V(.1, .005, 0)).R {
		t.Fatal("unresolved or tapering ray is too dark")
	}
}
