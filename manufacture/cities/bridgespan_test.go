// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import "testing"

// TestAWideBridgeOfDepthTwoCanBeDrawnForManySeeds
//
//	tests: Bridge.Design
//	behaviour: a 2000 m bridge of depth two can be designed from six seeds
//	ft:id=manufacture.bridgespan.a_wide_bridge_of_depth_two_can_be_drawn_for_many_seeds
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAWideBridgeOfDepthTwoCanBeDrawnForManySeeds(t *testing.T) {
	for seed := range Seed(6) {
		bridge := bridgeOf(t, seed, 0.5, 2000, 2)
		if _, err := bridge.Design("quick", 0); err != nil {
			t.Errorf("seed %d: %v", seed, err)
		}
	}
}
