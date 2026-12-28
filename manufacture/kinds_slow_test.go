//go:build slow

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import "testing"

// TestEveryHeavyLookIsAShareOfTheLight
//
//	tests: kindNames, looksAreSharesOfTheLight
//	behaviour: every look of the kinds that are heavy to make is a share of the light
//	ft:id=manufacture.kinds.every_heavy_look_is_a_share_of_the_light
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic;build-tags:slow
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-21
func TestEveryHeavyLookIsAShareOfTheLight(t *testing.T) {
	t.Parallel()
	for _, name := range kindNames() {
		if !heavyLook(name) {
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			looksAreSharesOfTheLight(t, name)
		})
	}
}
