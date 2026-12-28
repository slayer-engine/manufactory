// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// Seed 22 has one lit pane and five dark panes in the authored house recipe.
//
//	tests: homeRow, home.made, good.Things
//	behaviour: a seeded home has one lit pane of 12 faces and five dark panes of 60
//	ft:id=manufacture.assembly_single_pane_contracts.home_keeps_a_single_pane_material_alongside_its_other_windows
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestHomeKeepsASinglePaneMaterialAlongsideItsOtherWindows(t *testing.T) {
	row := homeRow()
	made, err := row.made(Sow(22))
	if err != nil {
		t.Fatal(err)
	}
	things, err := made.Things(maths.Subspace{})
	if err != nil {
		t.Fatal(err)
	}
	faces := map[string]int{}
	for _, one := range things {
		solid, ok := one.Shape.(*mesh.Mesh)
		if !ok {
			t.Fatalf("unexpected house surface %T", one.Shape)
		}
		faces[one.Material.Name] += solid.FaceCount()
	}
	// Each pane is a closed six-sided box, two triangles per side.
	if faces[litGlass.Name] != 12 || faces[darkGlass.Name] != 60 {
		t.Fatalf("lit and dark pane faces: %v", faces)
	}
}
