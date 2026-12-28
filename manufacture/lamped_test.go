// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import "testing"

// TestATerraceAtTheDemoLevelCarriesALightForEachLampAndNoOtherLevelDoes
//
//	tests: terraceRow.madeAt, spectrum.made
//	behaviour: a terrace has lamp lights at demo and none at hull or quick
//	ft:id=manufacture.lamped.a_terrace_at_the_demo_level_carries_a_light_for_each_lamp_and_no_other_level_does
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestATerraceAtTheDemoLevelCarriesALightForEachLampAndNoOtherLevelDoes(
	t *testing.T) {
	row := terraceRow{culture: "portofino"}
	for _, level := range []string{"hull", "quick"} {
		made, err := row.madeAt(sow(3), level)
		if err != nil {
			t.Fatal(err)
		}
		if len(made.lights) != 0 {
			t.Errorf("%d lights at %s", len(made.lights), level)
		}
	}
	made, err := row.madeAt(sow(3), "demo")
	if err != nil {
		t.Fatal(err)
	}
	if len(made.lights) == 0 {
		t.Fatal("no light at the demo level, where lit windows have lamps")
	}
	for _, one := range made.lights {
		if !one.made.colour.made() || one.beyond.InMetres() != lampBeyond {
			t.Errorf("a lamp light %+v", one)
		}
	}
}
