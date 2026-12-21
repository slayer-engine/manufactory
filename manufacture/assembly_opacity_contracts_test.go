// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"
)

// TestSmokeScatteringAcceptsBothClosedEndpoints
//
//	tests: assembly_opacity_contracts
//	behaviour: smoke scattering accepts both closed endpoints
//	ft:id=manufacture.assembly_opacity_contracts.smoke_scattering_accepts_both_closed_endpoints
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestSmokeScatteringAcceptsBothClosedEndpoints(t *testing.T) {
	for _, albedo := range []float64{0, 1} {
		spec := burnerFixture()
		if spec.Smoke == nil {
			t.Fatal("endpoint fixture has no smoke")
		}
		spec.Albedo = albedo
		if _, err := Burn(spec); err != nil {
			t.Fatalf("scattering share %g refused: %v", albedo, err)
		}
	}
}

// TestFiniteModelValuesExcludeBothInfinitySigns
//
//	tests: assembly_opacity_contracts
//	behaviour: finite model values exclude both infinity signs
//	ft:id=manufacture.assembly_opacity_contracts.finite_model_values_exclude_both_infinity_signs
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestFiniteModelValuesExcludeBothInfinitySigns(t *testing.T) {
	for _, value := range []float64{math.Inf(-1), math.Inf(1), math.NaN()} {
		if burnFinite(value) {
			t.Fatalf("nonfinite model value accepted: %g", value)
		}
	}
	for _, value := range []float64{-math.MaxFloat64, 0, math.MaxFloat64} {
		if !burnFinite(value) {
			t.Fatalf("finite model value refused: %g", value)
		}
	}
}
