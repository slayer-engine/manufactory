// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cluster_test

import (
	"math"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/slayer-engine/manufactory/cluster"
)

// The numbers the lighting tests use, each picked by the cockpit work,
// 2026-12-15, unless it says it is defined.
const (
	// lightingOwn is the Level of a lighting that has one of its own.
	// Picked: two, a plain level that is not the one of the outer.
	lightingOwn = 2.0
	// lightingOuter is the Level of the outer instrument's lighting.
	// Picked: three, apart from lightingOwn so the two are told apart.
	lightingOuter = 3.0
	// lightingBelow is a Level just below nought. Picked: minus a
	// micron, the nearest bad Level to the nought that is good.
	lightingBelow = -0.001
	// lightingNone is the Level that is no light. Defined: nought.
	lightingNone = 0.0
)

// lightingYes is a Lighting with a Level of its own and the role given.
func lightingYes(level float64, role string) cluster.Lighting {
	return cluster.Lighting{Level: level, Role: role}
}

// lightingWith is the good tachometer given a lighting.
func lightingWith(light cluster.Lighting) cluster.Instrument {
	made := instrumentGood()
	made.Lighting = light
	return made
}

// lightingRead reads a piece of yaml as an instrument, as a profile's
// reader does: a key the instrument has not is an error.
func lightingRead(raw string) (cluster.Instrument, error) {
	var made cluster.Instrument
	decoder := yaml.NewDecoder(strings.NewReader(raw))
	decoder.KnownFields(true)
	err := decoder.Decode(&made)
	return made, err
}

// TestALightingWithALevelOfItsOwnStaysItsOwnWhenLit
//
//	tests: Lighting.Lit
//	behaviour: a lighting with a Level keeps its Level and its Role against the outer one
//	added: 2026-12-15
//
//	ft:id=cluster.lighting.a_lighting_with_a_level_of_its_own_stays_its_own_when_lit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALightingWithALevelOfItsOwnStaysItsOwnWhenLit(t *testing.T) {
	// The own lighting has a Level of 2, so it is its own whole, role
	// and all, and the outer's 3 and its role do not show.
	own := lightingYes(lightingOwn, cluster.RoleInk)
	outer := lightingYes(lightingOuter, cluster.RoleLit)
	if got := own.Lit(outer); got != own {
		t.Errorf("Lit = %+v, want its own %+v", got, own)
	}
}

// TestALightingWithNoLevelTakesTheOuterOneWhenLit
//
//	tests: Lighting.Lit
//	behaviour: a lighting with no Level, even with a Role, is the outer one whole
//	anti-test of: TestALightingWithALevelOfItsOwnStaysItsOwnWhenLit
//	added: 2026-12-15
//
//	ft:id=cluster.lighting.a_lighting_with_no_level_takes_the_outer_one_when_lit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALightingWithNoLevelTakesTheOuterOneWhenLit(t *testing.T) {
	// The Level is nought, so the Role it names is not kept either: the
	// result is the outer lighting, Level 3 and role lit.
	own := lightingYes(lightingNone, cluster.RoleInk)
	outer := lightingYes(lightingOuter, cluster.RoleLit)
	if got := own.Lit(outer); got != outer {
		t.Errorf("Lit = %+v, want the outer %+v", got, outer)
	}
}

// TestAnInstrumentWithALevelOfNoughtOrMoreIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: a Lighting Level of nought, and one above nought, validates
//	added: 2026-12-15
//
//	ft:id=cluster.lighting.an_instrument_with_a_level_of_nought_or_more_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentWithALevelOfNoughtOrMoreIsAccepted(t *testing.T) {
	for _, level := range []float64{lightingNone, lightingOwn} {
		instrumentAccepted(t, "level",
			lightingWith(lightingYes(level, "")).Validate())
	}
}

// TestAnInstrumentWithALevelBelowNoughtIsRefused
//
//	tests: Instrument.Validate
//	behaviour: a Lighting Level just below nought is refused, and the error names the lighting
//	anti-test of: TestAnInstrumentWithALevelOfNoughtOrMoreIsAccepted
//	added: 2026-12-15
//
//	ft:id=cluster.lighting.an_instrument_with_a_level_below_nought_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentWithALevelBelowNoughtIsRefused(t *testing.T) {
	err := lightingWith(lightingYes(lightingBelow, "")).Validate()
	instrumentRefused(t, "level below nought", err)
	if err != nil && !strings.Contains(err.Error(), "lighting level") {
		t.Errorf("the error %q does not say it is the lighting level", err)
	}
}

// TestAnInstrumentWithALevelThatIsNotFiniteIsRefused
//
//	tests: Instrument.Validate
//	behaviour: a Lighting Level that is not a number or is infinite is refused
//	added: 2026-12-15
//
//	ft:id=cluster.lighting.an_instrument_with_a_level_that_is_not_finite_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentWithALevelThatIsNotFiniteIsRefused(t *testing.T) {
	for _, level := range []float64{math.NaN(), math.Inf(1)} {
		instrumentRefused(t, "level",
			lightingWith(lightingYes(level, "")).Validate())
	}
}

// TestAnInstrumentWithAVeryLargeButFiniteLevelIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: the largest finite Lighting Level validates
//	anti-test of: TestAnInstrumentWithALevelThatIsNotFiniteIsRefused
//	added: 2026-12-15
//
//	ft:id=cluster.lighting.an_instrument_with_a_very_large_but_finite_level_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentWithAVeryLargeButFiniteLevelIsAccepted(t *testing.T) {
	// math.MaxFloat64 is the nearest finite number to infinity.
	instrumentAccepted(t, "level", lightingWith(
		lightingYes(math.MaxFloat64, "")).Validate())
}

// TestAnInstrumentWhoseLightingRoleTheSchemeLacksIsRefused
//
//	tests: Instrument.Validate
//	behaviour: a Lighting Role the scheme has not is refused, even with a Level of nought
//	added: 2026-12-15
//
//	ft:id=cluster.lighting.an_instrument_whose_lighting_role_the_scheme_lacks_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentWhoseLightingRoleTheSchemeLacksIsRefused(t *testing.T) {
	// The fixture scheme without the lit role, so lit is a role it
	// lacks. The Level of nought shows the role is checked all the same.
	for _, level := range []float64{lightingOwn, lightingNone} {
		made := lightingWith(lightingYes(level, cluster.RoleLit))
		made.Scheme = instrumentSchemeWithout(cluster.RoleLit)
		err := made.Validate()
		instrumentRefused(t, "lighting role", err)
		if err != nil && !strings.Contains(err.Error(), "lighting role") {
			t.Errorf("the error %q does not say it is the lighting role", err)
		}
	}
}

// TestAnInstrumentWhoseLightingRoleTheSchemeHasIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: a Lighting Role the scheme has, or none, validates
//	anti-test of: TestAnInstrumentWhoseLightingRoleTheSchemeLacksIsRefused
//	added: 2026-12-15
//
//	ft:id=cluster.lighting.an_instrument_whose_lighting_role_the_scheme_has_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentWhoseLightingRoleTheSchemeHasIsAccepted(t *testing.T) {
	for _, role := range []string{cluster.RoleLit, ""} {
		instrumentAccepted(t, "lighting role",
			lightingWith(lightingYes(lightingOwn, role)).Validate())
	}
}

// TestALightingIsReadFromTheKeysLevelAndRole
//
//	tests: Lighting
//	behaviour: yaml of lighting with level and role is read into the Level and the Role
//	added: 2026-12-15
//
//	ft:id=cluster.lighting.a_lighting_is_read_from_the_keys_level_and_role
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALightingIsReadFromTheKeysLevelAndRole(t *testing.T) {
	made, err := lightingRead("name: tach\nlighting: {level: 2, role: ink}\n")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if want := lightingYes(lightingOwn, cluster.RoleInk); made.Lighting != want {
		t.Errorf("Lighting = %+v, want %+v", made.Lighting, want)
	}
}

// TestALightingIsNotReadFromOtherKeys
//
//	tests: Lighting
//	behaviour: yaml of lighting with other keys than level and role is refused
//	anti-test of: TestALightingIsReadFromTheKeysLevelAndRole
//	added: 2026-12-15
//
//	ft:id=cluster.lighting.a_lighting_is_not_read_from_other_keys
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALightingIsNotReadFromOtherKeys(t *testing.T) {
	for _, raw := range []string{
		"name: tach\nlighting: {brightness: 2, role: ink}\n",
		"name: tach\nlighting: {level: 2, colour: ink}\n",
		"name: tach\nlights: {level: 2, role: ink}\n",
	} {
		if _, err := lightingRead(raw); err == nil {
			t.Errorf("%q was read", raw)
		}
	}
}
