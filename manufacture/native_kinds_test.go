// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"strings"
	"testing"
)

// nativeKinds are the profiles of the island and coast sets' own plants,
// in the profile data.
var nativeKinds = []string{"pandanus-tectorius", "scaevola-taccada",
	"metrosideros-polymorpha", "barringtonia-asiatica", "quercus-ilex",
	"erica-arborea", "salix-alba"}

// nativeSeeds is how many different seeds a test grows of each kind.
const nativeSeeds = 6

// TestNativeKindsAreGrownAtEveryDetailFromManySeeds
//
//	tests: Complexities, MakeWithComplexity, Sow
//	behaviour: each native kind is made with an extent at every detail from each of nativeSeeds seeds
//	ft:id=manufacture.native_kinds.native_kinds_are_grown_at_every_detail_from_many_seeds
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestNativeKindsAreGrownAtEveryDetailFromManySeeds(t *testing.T) {
	for _, name := range nativeKinds {
		row, err := testKind(name)
		if err != nil {
			t.Fatalf("%s is not a kind: %v", name, err)
		}
		for number := range uint64(nativeSeeds) {
			for _, detail := range Complexities() {
				made, err := MakeWithComplexity(row, Sow(number+1), detail)
				if err != nil {
					t.Fatalf("%s from seed %d at %s: %v", name, number+1,
						detail, err)
				}
				if made.extent == nil {
					t.Fatalf("%s at %s has no extent", name, detail)
				}
			}
		}
	}
}

// TestEveryNativeProfileSaysWhereItsNumbersWereRead
//
//	tests: plantProfile
//	behaviour: every native plant profile says its numbers were read from the source
//	ft:id=manufacture.native_kinds.every_native_profile_says_where_its_numbers_were_read
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestEveryNativeProfileSaysWhereItsNumbersWereRead(t *testing.T) {
	for _, name := range nativeKinds {
		profile := plantProfiles[name]
		if !strings.Contains(profile.By, "read from the source") {
			t.Errorf("%s says only %q of where its numbers come from", name,
				profile.By)
		}
	}
}

// TestTheHalaStandsOnItsAerialRootsAndOthersOnNone
//
//	tests: plantProfile
//	behaviour: the hala's profile has aerial roots and no other native plant's does
//	ft:id=manufacture.native_kinds.the_hala_stands_on_its_aerial_roots_and_others_on_none
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestTheHalaStandsOnItsAerialRootsAndOthersOnNone(t *testing.T) {
	if plantProfiles["pandanus-tectorius"].Roots == nil {
		t.Error("the hala shows no aerial roots, which its source names")
	}
	for _, name := range nativeKinds[1:] {
		if plantProfiles[name].Roots != nil {
			t.Errorf("%s shows roots no source named", name)
		}
	}
}
