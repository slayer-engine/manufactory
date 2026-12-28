// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import "testing"

// TestCassiniAndHuygensAreSeparateDetailedKinds
//
//	tests: kindNamed, makeOf, part.skin
//	behaviour: cassini, huygens and cassini-huygens each build with at least 1000 triangles
//	ft:id=manufacture.cassini_huygens.cassini_and_huygens_are_separate_detailed_kinds
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-18
func TestCassiniAndHuygensAreSeparateDetailedKinds(t *testing.T) {
	for _, name := range []string{"cassini", "huygens", "cassini-huygens"} {
		row, err := kindNamed(name)
		if err != nil {
			t.Fatal(name, err)
		}
		made, err := makeOf(row, sow(1))
		if err != nil {
			t.Fatal(name, err)
		}
		total := 0
		for _, p := range made.parts {
			total += len(p.skin())
		}
		t.Logf("%s: %d parts, %d triangles", name, len(made.parts), total)
		if total < 1000 {
			t.Fatalf("%s: only %d faces", name, total)
		}
	}
}
