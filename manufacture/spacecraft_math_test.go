//ninja:vow dojo the private inverse has a contract beyond the shipped layout
// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	_ "embed"
	"testing"

	"github.com/janearc/puzzlemouth/yamlfile"
	"pgregory.net/rapid"
)

//go:embed testdata/hex-rings.yaml
var hexRingContractRaw []byte

// firstRing is defined as the first ring outside the empty centre.
const firstRing = 1

type hexRingContract struct {
	Neighbors, Minimum, Maximum int
}

// TestHexRingInverseAgreesWithCountingSuccessiveRings
//
//	tests: spacecraft_math
//	behaviour: hex ring inverse agrees with counting successive rings
//	ft:id=manufacture.spacecraft_math.hex_ring_inverse_agrees_with_counting_successive_rings
//	ft:role=property
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestHexRingInverseAgreesWithCountingSuccessiveRings(test *testing.T) {
	var data hexRingContract
	if err := yamlfile.Read("hex-rings.yaml", hexRingContractRaw, &data); err != nil {
		test.Fatal(err)
	}
	rapid.Check(test, data.countRings)
}

func (data hexRingContract) countRings(test *rapid.T) {
	rings := rapid.IntRange(data.Minimum, data.Maximum).Draw(test, "rings")
	population := spaceZero
	// Count the cells geometrically, without the inverse's quadratic.
	for level := range rings {
		population += data.Neighbors * (level + firstRing)
	}
	if got := hexRings(population); got != rings {
		test.Fatalf("%d cells: inverse gave %d rings, want %d",
			population, got, rings)
	}
}
