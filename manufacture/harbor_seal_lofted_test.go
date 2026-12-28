// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import "testing"

// TestSealLoftedKindNeedsASeed
//
//	tests: sealKind.made
//	behaviour: a lofted seal from an unsown seed is refused
//	ft:id=manufacture.harbor_seal_lofted.seal_lofted_kind_needs_a_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestSealLoftedKindNeedsASeed(t *testing.T) {
	if _, err := (sealKind{form: sealLoft}).made(seed{}); err == nil {
		t.Fatal("an unsown seed made a seal")
	}
}

// TestFormerMonkSwimmingKindIsAbsent
//
//	tests: KindNamed
//	behaviour: there is no kind named hawaiian-monk-seal-swimming
//	ft:id=manufacture.harbor_seal_lofted.former_monk_swimming_kind_is_absent
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-24
func TestFormerMonkSwimmingKindIsAbsent(t *testing.T) {
	if _, err := KindNamed("hawaiian-monk-seal-swimming"); err == nil {
		t.Fatal("a monk seal kind nobody made was found")
	}
}
