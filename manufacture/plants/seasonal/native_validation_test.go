// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package seasonal

import "testing"

var nativeKinds = []string{"pandanus-tectorius", "scaevola-taccada", "metrosideros-polymorpha", "barringtonia-asiatica", "quercus-ilex", "erica-arborea", "salix-alba"}

// TestANativeProfileWithoutItsLeavesIsRefused
//
//	tests: Profile.valid
//	behaviour: a native plant profile with zero leaf length is refused
//	ft:id=manufacture.native_validation.a_native_profile_without_its_leaves_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestANativeProfileWithoutItsLeavesIsRefused(t *testing.T) {
	for _, name := range nativeKinds {
		profile := plantProfiles[name]
		profile.LeafLength = 0
		if profile.valid() == nil {
			t.Errorf("%s with no leaf length was taken", name)
		}
	}
}

// TestATreeHeathWithMoreBladesThanACellHoldsIsRefused
//
//	tests: Profile.valid
//	behaviour: a tree heath with twice its twigs is refused
//	ft:id=manufacture.native_validation.a_tree_heath_with_more_blades_than_a_cell_holds_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestATreeHeathWithMoreBladesThanACellHoldsIsRefused(t *testing.T) {
	profile := plantProfiles["erica-arborea"]
	profile.TwigCount *= 2
	if profile.valid() == nil {
		t.Error("a tree heath of twice its twigs, past a cell's blades, " +
			"was taken")
	}
}
