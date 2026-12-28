//ninja:vow dojo the private maker must preserve its assembly refusal
// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	_ "embed"
	"errors"
	"testing"

	"github.com/janearc/puzzlemouth/yamlfile"
	"github.com/slayer-engine/scrith/maths"
)

//go:embed testdata/ground-refusals.yaml
var groundRefusalRaw []byte

// TestGroundObservatoryMakerReturnsItsAssemblyFailure
//
//	tests: groundObservatory.madeAt, good.Things
//	behaviour: an observatory whose assembly fails gives the radius error and places no parts
//	ft:id=manufacture.ground_refusals.ground_observatory_maker_returns_its_assembly_failure
//	ft:role=correctness
//	ft:inputs=seeded-rng;fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestGroundObservatoryMakerReturnsItsAssemblyFailure(test *testing.T) {
	var data struct {
		Diameter, Height, Aperture float64
		Seed                       uint64
		Detail                     string
	}
	if err := yamlfile.Read("ground-refusals.yaml", groundRefusalRaw,
		&data); err != nil {
		test.Fatal(err)
	}
	row := groundObservatory{diameter: data.Diameter, height: data.Height,
		aperture: data.Aperture}
	object, err := row.madeAt(Sow(data.Seed), data.Detail)
	if !errors.Is(err, errTubeFoot) {
		test.Fatal("lost the assembly's radius refusal", err)
	}
	parts, placementError := object.Things(maths.Local())
	if placementError == nil || len(parts) != spaceZero {
		test.Fatal("failed assembly exposed geometry", parts, placementError)
	}
}
