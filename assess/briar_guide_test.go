// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/manufacture/briar"
	sassess "github.com/slayer-engine/scrith/assess"
)

// piped is a sound part that carries a pipe's values.
func piped(values map[string]float64) assess.SeawornPart {
	part := seaPart()
	part.Specs = []assess.SeawornSpec{{Family: assess.GuidePipe,
		Where: "pipe", Values: values}}
	return part
}

// TestEveryPipePresetCanBeMade
//
//	tests: pipeGuide, briar.FromValues
//	behaviour: each preset of the pipe's guide is a pipe that can be made
//	ft:id=assess.briar_guide.every_pipe_preset_can_be_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestEveryPipePresetCanBeMade(test *testing.T) {
	guide, err := assess.GuideTo(assess.GuidePipe)
	if err != nil {
		test.Fatal(err)
	}
	if len(guide.Presets) != 3 {
		test.Fatalf("%d presets, want three", len(guide.Presets))
	}
	for _, preset := range guide.Presets {
		values := map[string]float64{}
		for name := range preset.Values {
			values[name] = preset.Values.Float(name, -1)
		}
		if _, err := briar.FromValues(values, 1); err != nil {
			test.Errorf("%s: %v", preset.Name, err)
		}
	}
	for _, param := range guide.Params {
		for _, end := range []float64{param.Min, param.Max} {
			if _, err := briar.FromValues(
				map[string]float64{param.Name: end}, 1); err != nil {
				test.Errorf("the guide offers %s %g: %v", param.Name, end, err)
			}
		}
	}
}

// TestAPipeNoOneHoldsIsRemarkedOn
//
//	tests: pipeGuide, odd
//	behaviour: a bowl 55 mm wide draws advice with a width to try
//	ft:id=assess.briar_guide.a_pipe_no_one_holds_is_remarked_on
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPipeNoOneHoldsIsRemarkedOn(test *testing.T) {
	one := only(test, assess.CodeOddValue,
		asked(test, piped(map[string]float64{briar.KeyWidth: .055})))
	if one.Severity != sassess.SeverityAdvisory ||
		!strings.Contains(one.Hint, "Try 0.042") {
		test.Fatalf("%v: %s: %s", one.Severity, one.Message, one.Hint)
	}
}

// TestTheCaptainsPipeIsNotRemarkedOn
//
//	tests: pipeGuide, odd
//	behaviour: the captain's sizes draw no advice
//	anti-test of: TestAPipeNoOneHoldsIsRemarkedOn
//	ft:id=assess.briar_guide.the_captains_pipe_is_not_remarked_on
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheCaptainsPipeIsNotRemarkedOn(test *testing.T) {
	found := asked(test, piped(map[string]float64{briar.KeyWidth: .042,
		briar.KeyHeight: .05, briar.KeyLength: .145, briar.KeyFill: .5}))
	if len(found) != 0 {
		test.Fatalf("%+v", found)
	}
}

// TestAPresetThatCannotBeMadeIsRefused
//
//	tests: briar.FromValues
//	behaviour: a value past its limit, and a name no pipe has, are refused
//	anti-test of: TestEveryPipePresetCanBeMade
//	ft:id=assess.briar_guide.a_preset_that_cannot_be_made_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPresetThatCannotBeMadeIsRefused(test *testing.T) {
	for _, values := range []map[string]float64{
		{briar.KeyWidth: .2}, {"bowl-depth": .04}} {
		if _, err := briar.FromValues(values, 1); err == nil {
			test.Errorf("%v was taken", values)
		}
	}
}
