// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import "testing"

// TestSingleFireLayoutAcceptsItsExplicitOneSourceCount
//
//	tests: assembly_single_fire_contracts
//	behaviour: single fire layout accepts its explicit one source count
//	ft:id=manufacture.assembly_single_fire_contracts.single_fire_layout_accepts_its_explicit_one_source_count
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestSingleFireLayoutAcceptsItsExplicitOneSourceCount(t *testing.T) {
	for _, count := range []int{0, 1, 2} {
		spec := burnerFixture()
		spec.Layout = FireLayout{Pattern: "single", Count: count}
		_, err := Burn(spec)
		if count <= 1 && err != nil {
			t.Fatalf("single layout count %d refused: %v", count, err)
		}
		if count > 1 && err == nil {
			t.Fatal("single layout accepted two sources")
		}
	}
}
