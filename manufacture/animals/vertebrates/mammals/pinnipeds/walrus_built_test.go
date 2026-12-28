// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package pinnipeds

import (
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
)

// builtWalrus is the default book's walrus at rest in a representation.
func builtWalrus(t *testing.T, representation string) *Walrus {
	t.Helper()
	profile, found := Default().Get("walrus")
	if !found {
		t.Fatal("the default book has no walrus")
	}
	walrus, err := NewWalrus(profile, "", representation)
	if err != nil {
		t.Fatal(err)
	}
	return walrus
}

// TestBuiltBoxHoldsEveryPart checks that the same number of things come
// out as from Build and that the box holds each part's box where it stands.
//
//	tests: Walrus.Built, Walrus.Build
//	behaviour: a built walrus has as many parts as Build gives, all inside its bounding box
//	ft:id=manufacture.walrus_built.built_box_holds_every_part
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-30
func TestBuiltBoxHoldsEveryPart(t *testing.T) {
	walrus := builtWalrus(t, "skin")
	made, err := walrus.Built()
	if err != nil {
		t.Fatal(err)
	}
	parts, err := walrus.Build()
	if err != nil {
		t.Fatal(err)
	}
	if len(made.Parts) != len(parts) || len(parts) == 0 {
		t.Fatalf("%d parts built, %d from Build", len(made.Parts), len(parts))
	}
	for index, part := range made.Parts {
		held := geometry.Transformed(part.Shape.Bounds(), part.At(0))
		if geometry.Enclosing(made.Bounds, held) != made.Bounds {
			t.Fatalf("part %d lies outside the box", index)
		}
	}
}

// TestBuiltServesEveryRepresentation is the anti-test of the empty case:
// the skeleton and the volumes make parts, so neither is refused as empty.
//
//	tests: Walrus.Built
//	behaviour: the walrus as bones and as volumes is each built with at least one part
//	ft:id=manufacture.walrus_built.built_serves_every_representation
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-30
func TestBuiltServesEveryRepresentation(t *testing.T) {
	for _, representation := range []string{"bones", "volumes"} {
		made, err := builtWalrus(t, representation).Built()
		if err != nil || len(made.Parts) == 0 {
			t.Errorf("%s: %d parts, %v", representation, len(made.Parts), err)
		}
	}
}
