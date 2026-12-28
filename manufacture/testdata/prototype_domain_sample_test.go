// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"
)

// TestDiagnosticCheckTheCompletePrototypeLengthDomain
//
//	tests: planShoot, needleSpacing
//	behaviour: the shoot cell sizes are .025 and .4, and axis and needle counts are logged for each plan
//	ft:id=manufacture.prototype_domain_sample.diagnostic_check_the_complete_prototype_length_domain
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestDiagnosticCheckTheCompletePrototypeLengthDomain(t *testing.T) {
	if shootValue("shoot-minimum-cell") != .025 || shootValue("shoot-cell-length") != .4 {
		t.Fatal("public prototype size domain changed; review this exhaustive producer")
	}
	plans, axes, equalities := 0, 0, 0
	minimumCount := math.MaxInt
	for _, style := range []int{1, 2} {
		for bin := range 5 {
			for variant := range 2 {
				length := .025 * math.Exp2(float64(bin))
				plan := planShoot(style, length, Sow(uint64(variant)))
				lowest := math.Inf(1)
				for i, axis := range plan.Axes {
					axes++
					count := int(axis.Length / needleSpacing(style))
					minimumCount = min(minimumCount, count)
					if i > 0 {
						lowest = math.Min(lowest, axis.Length)
						if axis.Length == 2*needleSpacing(style) {
							equalities++
						}
					}
				}
				t.Logf("style=%d bin=%d variant=%d length=%.17g axes=%d shortest-child=%.17g",
					style, bin, variant, length, len(plan.Axes), lowest)
				plans++
			}
		}
	}
	t.Logf("plans=%d axes=%d exact-cutoff-equalities=%d minimum-needle-count=%d",
		plans, axes, equalities, minimumCount)
}
