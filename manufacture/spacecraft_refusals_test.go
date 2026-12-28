// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture_test

import (
	_ "embed"
	"testing"

	"github.com/janearc/celestial/measure"
	"github.com/janearc/puzzlemouth/yamlfile"
	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
)

// unsown uses the public return type without naming its private Go type.
// Sow(0) is a valid seed; this instead clears the seed's sown state.
func unsown[Seed any](_ Seed) Seed {
	var empty Seed
	return empty
}

// TestSpacecraftRejectsAnUnsownSeedFromThePublicAPI
//
//	tests: manufacture.Spacecraft, manufacture.MakeWithComplexity
//	behaviour: an unsown seed makes no spacecraft at any detail, and nothing of it can be placed
//	ft:id=manufacture.spacecraft_refusals.spacecraft_rejects_an_unsown_seed_from_the_public_api
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestSpacecraftRejectsAnUnsownSeedFromThePublicAPI(test *testing.T) {
	data := readSpacecraftContract(test)
	for _, profile := range data.Profiles {
		row, err := manufacture.Spacecraft(profile.Design,
			measure.Metres(profile.Aperture))
		if err != nil {
			test.Fatal(err)
		}
		seed := unsown(manufacture.Sow(data.Seed))
		for _, detail := range manufacture.Complexities() {
			made, err := manufacture.MakeWithComplexity(*row, seed, detail)
			if err == nil {
				test.Fatal("unsown seed made a spacecraft", profile.Design, detail)
			}
			parts, placementError := made.Things(maths.Local())
			if placementError == nil || len(parts) != spacecraftNear {
				test.Fatal("refused construction exposed geometry", parts)
			}
		}
	}
}

//go:embed testdata/spacecraft-refusals.yaml
var spacecraftRefusalsRaw []byte

// TestTinySpacecraftFailsCleanlyBeforeRendering
//
//	tests: manufacture.Spacecraft, manufacture.MakeWithComplexity
//	behaviour: a spacecraft too small to hold its numbers never yields placeable meshes
//	ft:id=manufacture.spacecraft_refusals.tiny_spacecraft_fails_cleanly_before_rendering
//	ft:role=correctness
//	ft:inputs=seeded-rng;fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestTinySpacecraftFailsCleanlyBeforeRendering(test *testing.T) {
	var data struct {
		Design   string
		Aperture float64
		Seed     uint64
	}
	if err := yamlfile.Read("spacecraft-refusals.yaml", spacecraftRefusalsRaw, &data); err != nil {
		test.Fatal(err)
	}
	row, err := manufacture.Spacecraft(data.Design, measure.Metres(data.Aperture))
	if err != nil {
		return // An earlier checked-constructor refusal is also valid.
	}
	for _, detail := range manufacture.Complexities() {
		made, err := manufacture.MakeWithComplexity(*row,
			manufacture.Sow(data.Seed), detail)
		if err != nil {
			continue
		}
		if _, err := made.Things(maths.Local()); err == nil {
			test.Fatal("numerically collapsed spacecraft exposed a mesh", detail)
		}
	}
}
