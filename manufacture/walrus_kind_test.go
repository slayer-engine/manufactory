// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"
)

// TestWalrusSetKindRefusesUnknownName
//
//	tests: referencePinnipedKind
//	behaviour: unknown pinniped name returns an error instead of a kind
//	anti-test of: TestWalrusSetKindMatchesDirectStudy
//	added: 2026-12-20
//
//	ft:id=manufacture.walrus_kind.walrus_set_kind_refuses_unknown_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestWalrusSetKindRefusesUnknownName(t *testing.T) {
	if _, err := referencePinnipedKind("walrus-does-not-exist"); err == nil {
		t.Fatal("expected error for unknown pinniped kind name")
	}
}
