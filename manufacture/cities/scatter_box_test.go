// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import "testing"

// TestAScatterOverARectangleStaysInsideItAndIsTheSameEachTime
//
//	tests: scatter.Sites, Quarter.holds
//	behaviour: 40 sites lie inside the rectangle, repeat for one seed and change with another
//	ft:id=manufacture.scatter_box.a_scatter_over_a_rectangle_stays_inside_it_and_is_the_same_each_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAScatterOverARectangleStaysInsideItAndIsTheSameEachTime(t *testing.T) {
	t.Parallel()
	box := Quarter{West: 100, South: 200, East: 160, North: 330}
	ground := Ground{Box: &box}
	first, err := scatter{}.Sites(ground, Item{Kind: "boat"}, Seed(9), 40)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := scatter{}.Sites(ground, Item{Kind: "boat"}, Seed(9), 40)
	other, _ := scatter{}.Sites(ground, Item{Kind: "boat"}, Seed(10), 40)
	same, differs := true, false
	for index, site := range first.Sites {
		if !box.holds(site.East, site.North) {
			t.Errorf("site %d, %v east %v north, is outside %+v", index,
				site.East, site.North, box)
		}
		same = same && site == again.Sites[index]
		differs = differs || site != other.Sites[index]
	}
	if len(first.Sites) != 40 || !same || !differs {
		t.Errorf("40 sites: got %d, same seed the same: %v, another seed "+
			"another: %v", len(first.Sites), same, differs)
	}
}

// TestAScatterOverAWedgeIsAsItWasBeforeRectanglesWereOffered
//
//	tests: scatter.Sites, Ground.contains
//	behaviour: all 25 sites scattered over a wedge lie inside the wedge
//	ft:id=manufacture.scatter_box.a_scatter_over_a_wedge_is_as_it_was_before_rectangles_were_offered
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAScatterOverAWedgeIsAsItWasBeforeRectanglesWereOffered(t *testing.T) {
	t.Parallel()
	ground := Ground{East: 10, North: 20, From: 0, To: 0, Near: 5, Far: 50}
	laid, err := scatter{}.Sites(ground, Item{Kind: "boat"}, Seed(3), 25)
	if err != nil {
		t.Fatal(err)
	}
	for index, site := range laid.Sites {
		if !ground.contains(site.East, site.North) {
			t.Errorf("site %d, %v east %v north, is outside the wedge", index,
				site.East, site.North)
		}
	}
}

// TestAScatterWithNothingToLayIsRefused
//
//	tests: scatter.Sites
//	behaviour: a scatter asked for no sites is an error
//	ft:id=manufacture.scatter_box.a_scatter_with_nothing_to_lay_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAScatterWithNothingToLayIsRefused(t *testing.T) {
	t.Parallel()
	box := Quarter{West: 0, South: 0, East: 10, North: 10}
	if _, err := (scatter{}).Sites(Ground{Box: &box}, Item{Kind: "boat"},
		Seed(1), 0); err == nil {
		t.Error("a scatter of none was laid")
	}
}
