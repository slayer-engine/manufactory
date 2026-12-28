// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import "testing"

// TestTheSealOnItsBonesHasItsOwnKinds
//
//	tests: pinnipeds.Loft.Build
//	behaviour: the hauled and swimming harbor seals are lofted forms whose poses build
//	ft:id=manufacture.harbor_seal_bound.the_seal_on_its_bones_has_its_own_kinds
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestTheSealOnItsBonesHasItsOwnKinds(t *testing.T) {
	for _, name := range []string{"harbor-seal-hauled",
		"harbor-seal-swimming"} {
		kind, err := referencePinnipedKind(name)
		if err != nil {
			t.Fatal(err)
		}
		row, found := kind.how.(sealKind)
		if !found || row.form != sealLoft {
			t.Fatalf("%s is not the seal built on its bones", name)
		}
		if _, err := row.loft.Build(407); err != nil {
			t.Fatalf("%s's pose: %v", name, err)
		}
	}
}

// TestTheBaySealIsNotTheSealOnItsBones
//
//	tests: table
//	behaviour: bay-seal is still the bay's own form, and no bay-seal-swimming is listed
//	ft:id=manufacture.harbor_seal_bound.the_bay_seal_is_not_the_seal_on_its_bones
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestTheBaySealIsNotTheSealOnItsBones(t *testing.T) {
	bay, err := referencePinnipedKind("bay-seal")
	if err != nil {
		t.Fatal(err)
	}
	if row, ok := bay.how.(sealKind); !ok || row.form != sealBay {
		t.Fatal("bay-seal is no longer the bay scene's own seal")
	}
	if _, found := table()["bay-seal-swimming"]; found {
		t.Fatal("the seal on its bones still has a bay seal's name")
	}
}
