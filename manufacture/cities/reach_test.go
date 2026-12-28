// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// TestADesignsReachHoldsEveryPartPlacedWhereItStands
//
//	tests: put, Design.Reach
//	behaviour: the reach of one 2 by 3 by 4 box at 10, 20, 30 runs from that corner to 12, 23, 34
//	ft:id=manufacture.reach.a_designs_reach_holds_every_part_placed_where_it_stands
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-21
func TestADesignsReachHoldsEveryPartPlacedWhereItStands(t *testing.T) {
	part := put("box", Box{2, 3, 4}, &thing.Material{Name: "box"},
		maths.V(10, 20, 30))
	design := Design{Name: "one box", Elements: []placedElement{part}}
	got, err := design.Reach("hull")
	if err != nil {
		t.Fatal(err)
	}
	want := maths.Box{Min: maths.V(10, 20, 30), Max: maths.V(12, 23, 34)}
	if got != want {
		t.Errorf("a reach of %+v, not %+v", got, want)
	}
}

// TestADesignOfNothingHasAnEmptyReachAtNought
//
//	tests: Design.Reach
//	behaviour: a design with no parts has the zero box as its reach and no error
//	ft:id=manufacture.reach.a_design_of_nothing_has_an_empty_reach_at_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-21
func TestADesignOfNothingHasAnEmptyReachAtNought(t *testing.T) {
	got, err := Design{Name: "nothing"}.Reach("hull")
	if err != nil || got != (maths.Box{}) {
		t.Errorf("a reach of %+v: %v", got, err)
	}
}

// TestEveryPartOfAPiersDesignIsInsideItsReach
//
//	tests: Pier, Design.Reach, Design.Rendered
//	behaviour: every corner of every triangle of a pier at the hull lies within the design's reach
//	ft:id=manufacture.reach.every_part_of_a_piers_design_is_inside_its_reach
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-21
func TestEveryPartOfAPiersDesignIsInsideItsReach(t *testing.T) {
	design, err := Pier(Seed(3))
	if err != nil {
		t.Fatal(err)
	}
	reach, err := design.Reach("hull")
	if err != nil {
		t.Fatal(err)
	}
	drawn, err := design.Rendered("hull")
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range drawn {
		for _, triangle := range one.Mesh.Triangles {
			for _, corner := range triangle {
				at := one.Place.Out(corner)
				if at.X < reach.Min.X || at.X > reach.Max.X ||
					at.Y < reach.Min.Y || at.Y > reach.Max.Y ||
					at.Z < reach.Min.Z || at.Z > reach.Max.Z {
					t.Fatalf("%v is outside the reach %+v", at, reach)
				}
			}
		}
	}
}
