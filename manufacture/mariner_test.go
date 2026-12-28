// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/scrith/mesh"
)

// TestMariner10RegisteredDetailedAndBounded
//
//	tests: kindNamed, makeOf
//	behaviour: mariner-10 has 600 parts, 6000 faces and a 6.8 m span, with every part corner inside its bounds
//	ft:id=manufacture.mariner.mariner10_registered_detailed_and_bounded
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-18
func TestMariner10RegisteredDetailedAndBounded(t *testing.T) {
	row, err := kindNamed("mariner-10")
	if err != nil {
		t.Fatal(err)
	}
	made, err := makeOf(row, sow(1))
	if err != nil {
		t.Fatal(err)
	}
	if made.PartCount() < 600 {
		t.Fatalf("only %d components", made.PartCount())
	}
	faces := 0
	for _, p := range made.parts {
		faces += len(p.skin())
	}
	for _, group := range made.groups {
		for _, member := range group.Members() {
			faces += member.Mesh.(*mesh.Mesh).FaceCount()
		}
	}
	t.Logf("%d components, %d faces", made.PartCount(), faces)
	if faces < 6000 {
		t.Fatalf("only %d faces", faces)
	}
	bounds := made.Bounds()
	if bounds.Max.X-bounds.Min.X != 6.8 {
		t.Fatalf("solar span: %v", bounds)
	}
	for _, p := range made.parts {
		for _, f := range p.skin() {
			for _, point := range f {
				q := point
				if q.X < bounds.Min.X || q.X > bounds.Max.X || q.Y < bounds.Min.Y || q.Y > bounds.Max.Y || q.Z < bounds.Min.Z || q.Z > bounds.Max.Z {
					t.Fatalf("point outside bounds: %v", q)
				}
			}
		}
	}
}
