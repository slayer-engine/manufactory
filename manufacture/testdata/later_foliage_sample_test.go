// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"fmt"
	"testing"

	"github.com/janearc/celestial/measure"
)

// TestDiagnosticPrintLaterFoliageSamples
//
//	tests: foliageSpray.skin, newTube
//	behaviour: corner points of six later faces from three styles of 32-count spray are printed
//	ft:id=manufacture.later_foliage_sample.diagnostic_print_later_foliage_samples
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestDiagnosticPrintLaterFoliageSamples(t *testing.T) {
	axis, err := newTube(measure.Metres(1), measure.Metres(.1), measure.Metres(.02))
	if err != nil {
		t.Fatal(err)
	}
	for _, style := range []int{0, 1, 2} {
		spray := foliageSpray{envelope: axis, count: 32, seed: Sow(5), style: style}
		skin := spray.skin(cut{})
		for _, i := range []int{64, 67, 92, 95, 124, 127} {
			for j, p := range skin[i] {
				fmt.Printf("{32, %d, %d, %d, maths.V(%.17g, %.17g, %.17g)},\n", style, i, j, p.X, p.Y, p.Z)
			}
		}
	}
}
