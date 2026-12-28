// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/primates"
)

// frecklesOf are the freckles some values ask for.
func frecklesOf(values map[string]float64) primates.HumanSpec {
	return primates.AdultHuman().WithFreckles(primates.Freckling{Seed: 1,
		Many: values["many"], Dark: values["dark"], Spread: values["spread"]})
}

// TestAllTheFrecklesTheGuideOffersCanBeHad
//
//	tests: frecklesGuide, primates.HumanSpec.WithFreckles
//	behaviour: an adult takes each preset, and both ends of each key
//	ft:id=assess.freckles_guide.all_the_freckles_the_guide_offers_can_be_had
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAllTheFrecklesTheGuideOffersCanBeHad(t *testing.T) {
	guide := guided(t, assess.GuideFreckles)
	for _, preset := range guide.Presets {
		if err := frecklesOf(spelt(preset.Values)).Validate(); err != nil {
			t.Errorf("%s: %v", preset.Name, err)
		}
	}
	for _, param := range guide.Params {
		for _, end := range []float64{param.Min, param.Max} {
			if err := frecklesOf(map[string]float64{param.Name: end}).Validate(); err != nil {
				t.Errorf("the guide offers %s %g: %v", param.Name, end, err)
			}
		}
	}
}

// TestPastTheGuideThereAreNoFreckles
//
//	tests: frecklesGuide, primates.HumanSpec.WithFreckles
//	behaviour: a little past either end of each key an adult refuses it, so that
//	  the guide's ends are the maker's own
//	anti-test of: TestAllTheFrecklesTheGuideOffersCanBeHad
//	ft:id=assess.freckles_guide.past_the_guide_there_are_no_freckles
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestPastTheGuideThereAreNoFreckles(t *testing.T) {
	const past = .01
	for _, param := range guided(t, assess.GuideFreckles).Params {
		for _, end := range []float64{param.Min - past, param.Max + past} {
			if frecklesOf(map[string]float64{param.Name: end}).Validate() == nil {
				t.Errorf("%s %g was taken", param.Name, end)
			}
		}
	}
}
