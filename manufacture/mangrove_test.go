// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import "testing"

var mangroveKinds = []string{"kandelia-obovata", "aegiceras-corniculatum", "avicennia-marina", "bruguiera-gymnorhiza", "sonneratia-apetala"}

// TestMangroveKindsAreGrownFromTheirProfilesAtEveryDetail
//
//	tests: Complexities, MakeWithComplexity
//	behaviour: each mangrove kind is made with an extent at every detail
//	ft:id=manufacture.mangrove.mangrove_kinds_are_grown_from_their_profiles_at_every_detail
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestMangroveKindsAreGrownFromTheirProfilesAtEveryDetail(t *testing.T) {
	for _, name := range mangroveKinds {
		row, err := testKind(name)
		if err != nil {
			t.Fatalf("%s is not a kind: %v", name, err)
		}
		for _, detail := range Complexities() {
			made, err := MakeWithComplexity(row, Sow(7), detail)
			if err != nil {
				t.Fatalf("%s at %s: %v", name, detail, err)
			}
			if made.extent == nil {
				t.Fatalf("%s at %s has no extent", name, detail)
			}
		}
	}
}

// TestMangroveEveryDetailShowsTheSameRoots
//
//	tests: Complexities, plantBark
//	behaviour: the mangrove plan for one seed has the same count of woody parts at every detail
//	ft:id=manufacture.mangrove.mangrove_every_detail_shows_the_same_roots
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestMangroveEveryDetailShowsTheSameRoots(t *testing.T) {
	plan, err := plantProfiles["sonneratia-apetala"].Plan(sow(9))
	if err != nil {
		t.Fatal(err)
	}
	counts := map[int]bool{}
	for _, detail := range Complexities() {
		bark, err := plantBark(plan, detail)
		if err != nil {
			t.Fatal(err)
		}
		counts[len(bark)] = true
	}
	if len(counts) != 1 {
		t.Fatalf("details differ in how many woody parts they carry: %v", counts)
	}
}
