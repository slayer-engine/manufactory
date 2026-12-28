// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import "testing"

// TestSealBonesKindMakesOneClosedSolid
//
//	tests: MakeWithComplexity, good.PartCount
//	behaviour: the harbor seal bones kind makes a single part
//	ft:id=manufacture.harbor_seal_bones.seal_bones_kind_makes_one_closed_solid
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestSealBonesKindMakesOneClosedSolid(t *testing.T) {
	kind, err := referencePinnipedKind("harbor-seal-bones")
	if err != nil {
		t.Fatal(err)
	}
	made, err := MakeWithComplexity(kind, Sow(407), "quick")
	if err != nil {
		t.Fatal(err)
	}
	if made.PartCount() != 1 {
		t.Fatalf("%d parts, want the skeleton as one", made.PartCount())
	}
}

// TestSealBonesKindNeedsASeed
//
//	tests: sealKind.made
//	behaviour: seal bones from an unsown seed are refused
//	ft:id=manufacture.harbor_seal_bones.seal_bones_kind_needs_a_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestSealBonesKindNeedsASeed(t *testing.T) {
	if _, err := (sealKind{form: sealBones}).made(seed{}); err == nil {
		t.Fatal("an unsown seed made a skeleton")
	}
}
