// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package pinnipeds

import (
	"github.com/slayer-engine/scrith/maths"
	"testing"
)

// TestBaySealRetainsOriginalPaint
//
//	tests: Bay, HarborSealCoat, baySealWetPaint.At
//	behaviour: the bay seal is still painted with harbor seal coat 407 at three body points
//	ft:id=manufacture.bay_paint.bay_seal_retains_original_paint
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-24
func TestBaySealRetainsOriginalPaint(t *testing.T) {
	result, err := Bay()
	if err != nil {
		t.Fatal(err)
	}
	coat := result.Parts[0].Material
	// Check retained paint at separated body points.
	original := baySealWetPaint{spots: HarborSealCoat(407)}
	for _, p := range []maths.Vec{maths.V(0, .2, 0), maths.V(-.4, .1, .12), maths.V(.81, .059, .02)} {
		if coat.Texture.At(p) != original.At(p) {
			t.Fatalf("paint differs at %v", p)
		}
	}
}
