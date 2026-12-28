// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import "testing"

// These integer branch counts are authored specimen choices, not field data.
// Exercise every promised count and forbid an extra one across seeded draws.
//
//	tests: span.count, seed.draw
//	behaviour: redwood and sequoia draw 3, 4 and 5 lowest-whorl branches over 64 seeds, never others
//	ft:id=manufacture.a_redwood_range_contracts.redwood_family_keeps_its_authored_lowest_whorl_range
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestRedwoodFamilyKeepsItsAuthoredLowestWhorlRange(t *testing.T) {
	for name, row := range map[string]conifer{
		"coast-redwood": redwoodRow(), "giant-sequoia": sequoiaRow(),
	} {
		t.Run(name, func(t *testing.T) {
			seen := map[int]bool{}
			for number := uint64(0); number < 64; number++ {
				count := (span{row.Lowest[0], row.Lowest[1]}).count(Sow(number).draw(picking, 3, 0))
				if count < 3 || count > 5 {
					t.Fatalf("seed %d: lowest whorl has %d branches, want 3..5", number, count)
				}
				seen[count] = true
			}
			for count := 3; count <= 5; count++ {
				if !seen[count] {
					t.Errorf("seeded family never produces %d lowest-whorl branches", count)
				}
			}
		})
	}
}
