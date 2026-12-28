// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"strings"
	"testing"
)

// cavitationBlockConfig is a trail that fits the cloud's bounds.
func cavitationBlockConfig() (CavitationConfig, CavitationPose) {
	return CavitationConfig{Count: 3, Seed: 7052026, SpeedMPS: 20,
			TrailSeconds: 1.4, RiseMPS: 3, LengthM: 81.4, ScrewAftM: 79.6,
			ScrewOffsetM: 0.8, ScrewUpM: 4.75, SpreadM: 3.4,
			RadiusMinM: 0.18, RadiusMaxM: 0.6},
		CavitationPose{EastM: -1500, KeelUpM: -18.24, HeadingDegrees: 340}
}

// propellerBlockConfig is a field that fits the medium's bounds.
func propellerBlockConfig() PropellerFieldConfig {
	return PropellerFieldConfig{Blades: 5, FragmentScaleM: 0.5,
		FragmentSeed: 705, EastM: -1486.6954, NorthM: -36.554, UpM: -55.25,
		AxisEast: 0.342, AxisNorth: -0.94, TipRadiusM: 2.1, RPM: 300,
		SlipstreamMPS: 20, LengthM: 40, CoreRadiusM: 0.2, DensityPerM: 0.8,
		PressureDeficitPa: 12000, RecoveryPaPerM: 600}
}

// TestCavitationSphereBlockIsSeededAndNamed
//
//	tests: CavitationSphereBlock
//	behaviour: a seeded scene block repeats exactly and names three air bubbles for the eye
//	ft:id=manufacture.cavitation_blocks.cavitation_sphere_block_is_seeded_and_named
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
func TestCavitationSphereBlockIsSeededAndNamed(t *testing.T) {
	config, pose := cavitationBlockConfig()
	first, err := CavitationSphereBlock(config, pose)
	if err != nil {
		t.Fatal(err)
	}
	second, _ := CavitationSphereBlock(config, pose)
	if first != second {
		t.Fatal("the same seed wrote two different blocks")
	}
	for _, want := range []string{"# Authored scene geometry", "spheres:",
		"cavitation-01:", "cavitation-03:", "material: air-bubble",
		"source: eye"} {
		if !strings.Contains(first, want) {
			t.Errorf("sphere block lacks %q:\n%s", want, first)
		}
	}
	if strings.Contains(first, "cavitation-04:") {
		t.Error("the block holds more spheres than the count")
	}
}

// TestCavitationSphereBlockRefusesAnOverBudgetCloud
//
//	tests: CavitationSphereBlock
//	behaviour: a bubble block of one more than the maximum count is refused
//	ft:id=manufacture.cavitation_blocks.cavitation_sphere_block_refuses_an_over_budget_cloud
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
func TestCavitationSphereBlockRefusesAnOverBudgetCloud(t *testing.T) {
	config, pose := cavitationBlockConfig()
	config.Count = cavitationMaxCount + 1
	if _, err := CavitationSphereBlock(config, pose); err == nil {
		t.Fatal("an over-budget cloud was written")
	}
}

// TestPropellerFieldBlockWritesTheSceneKeys
//
//	tests: PropellerFieldBlock
//	behaviour: the propeller block writes its blades, seed, tip radius, rpm and source for the scene
//	ft:id=manufacture.cavitation_blocks.propeller_field_block_writes_the_scene_keys
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
func TestPropellerFieldBlockWritesTheSceneKeys(t *testing.T) {
	block, err := PropellerFieldBlock(propellerBlockConfig())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"vapor-cavities:", "main-screw:",
		"blades: 5", "fragment-seed: 705", "tip-radius: 2.1", "rpm: 300",
		"visual-onset: true", "clear-water: true", "source: eye"} {
		if !strings.Contains(block, want) {
			t.Errorf("field block lacks %q:\n%s", want, block)
		}
	}
}

// TestPropellerFieldBlockRefusesWhatTheMediumRefuses
//
//	tests: PropellerFieldBlock
//	behaviour: a screw with 0 or 17 blades, tiny fragments, a huge seed or 601 rpm is refused
//	ft:id=manufacture.cavitation_blocks.propeller_field_block_refuses_what_the_medium_refuses
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
func TestPropellerFieldBlockRefusesWhatTheMediumRefuses(t *testing.T) {
	for name, change := range map[string]func(*PropellerFieldConfig){
		"no blades":           func(c *PropellerFieldConfig) { c.Blades = 0 },
		"seventeen blades":    func(c *PropellerFieldConfig) { c.Blades = 17 },
		"fine fragments":      func(c *PropellerFieldConfig) { c.FragmentScaleM = 0.0001 },
		"an unsafe seed":      func(c *PropellerFieldConfig) { c.FragmentSeed = 1<<53 + 1 },
		"a phase rate of 601": func(c *PropellerFieldConfig) { c.RPM = 601 },
	} {
		config := propellerBlockConfig()
		change(&config)
		if _, err := PropellerFieldBlock(config); err == nil {
			t.Errorf("%s was written", name)
		}
	}
}
