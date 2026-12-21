// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"errors"
	"testing"
)

// TestEveryRepresentationPreservesTheLegacyScaffoldRefusal
//
//	tests: assembly_representation_contract
//	behaviour: every representation preserves the legacy scaffold refusal
//	ft:id=manufacture.assembly_representation_contract.every_representation_preserves_the_legacy_scaffold_refusal
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestEveryRepresentationPreservesTheLegacyScaffoldRefusal(t *testing.T) {
	wrong := spruceRow()
	wrong.Lowest = [2]float64{}
	row := kind{name: "a malformed legacy spruce", how: wrong}
	for _, detail := range Complexities() {
		if _, err := MakeWithComplexity(row, Sow(5), detail); !errors.Is(err, errWhorls) {
			t.Fatalf("%s lost the whorl-count cause: %v", detail, err)
		}
	}
}
