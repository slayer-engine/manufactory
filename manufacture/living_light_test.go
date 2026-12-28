// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"
)

// TestLivingLightSpectrumAndFlash
//
//	tests: NewLivingLight, LivingLight.Colour, LivingLight.Flash, LivingLight.Spec, livingLightSpectrum
//	behaviour: the flash peaks blue at its luminance midway, dark outside, half at half width
//	ft:id=manufacture.living_light.living_light_spectrum_and_flash
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-18
func TestLivingLightSpectrumAndFlash(t *testing.T) {
	spec := DinoflagellateLight()
	blue, err := NewLivingLight(spec)
	if err != nil {
		t.Fatal(err)
	}
	peak := blue.Colour()
	if peak.B <= peak.G || peak.B <= peak.R ||
		math.Abs(peak.Luminance()-spec.Luminance) > 1e-12 {
		t.Fatalf("unexpected 475 nm colour or luminance: %+v", peak)
	}
	if blue.Flash(-1).Luminance() != 0 ||
		blue.Flash(spec.FlashSeconds).Luminance() != 0 ||
		math.Abs(blue.Flash(spec.FlashSeconds/2).Luminance()-spec.Luminance) > 1e-12 {
		t.Fatal("flash envelope did not respect its duration and peak")
	}
	if blue.Spec() != spec {
		t.Fatal("spectral evidence and flash parameters were lost")
	}
	if livingLightSpectrum(spec, spec.PeakNanometres) != 1 ||
		math.Abs(livingLightSpectrum(spec, spec.PeakNanometres+spec.FWHMNanometres/2)-.5) > 1e-12 {
		t.Fatal("emission peak or band width is incorrect")
	}
}

// TestLivingLightRejectsInvalidSpec
//
//	tests: DinoflagellateLight, NewLivingLight
//	behaviour: a NaN or zero peak, zero width, negative luminance or zero flash time is refused
//	ft:id=manufacture.living_light.living_light_rejects_invalid_spec
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-18
func TestLivingLightRejectsInvalidSpec(t *testing.T) {
	for _, change := range []func(*LivingLightSpec){
		func(s *LivingLightSpec) { s.PeakNanometres = math.NaN() },
		func(s *LivingLightSpec) { s.PeakNanometres = 0 },
		func(s *LivingLightSpec) { s.FWHMNanometres = 0 },
		func(s *LivingLightSpec) { s.Luminance = -1 },
		func(s *LivingLightSpec) { s.FlashSeconds = 0 },
	} {
		spec := DinoflagellateLight()
		change(&spec)
		if _, err := NewLivingLight(spec); err == nil {
			t.Fatalf("accepted invalid spec %+v", spec)
		}
	}
}
