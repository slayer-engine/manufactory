// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import (
	"math"
	"slices"
	"testing"
)

// gridSeed is a seed for the grid tests, which no grid depends on.
const gridSeed = 5

// sanFrancisco is the San Francisco row as the data says it.
func sanFrancisco(t *testing.T) Item {
	t.Helper()
	item, err := ItemOf("terrace-san-francisco")
	if err != nil || !item.Blocked {
		t.Fatalf("the data gives no blocks: %v %+v", err, item)
	}
	return item
}

// TestAGridLaysTwoFacingRowsOnEveryBlock
//
//	tests: grid
//	behaviour: a grid lays an even number of rows, alternately turned half round from each other
//	ft:id=manufacture.grid.a_grid_lays_two_facing_rows_on_every_block
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAGridLaysTwoFacingRowsOnEveryBlock(t *testing.T) {
	item := sanFrancisco(t)
	box := Quarter{West: 0, South: 0, East: 2040, North: 760}
	laid, err := grid{}.Sites(Ground{Box: &box}, item, gridSeed, 0)
	if err != nil || len(laid.Sites) == 0 || len(laid.Sites)%2 != 0 {
		t.Fatalf("%d rows, %v: want an even, nonzero number", len(laid.Sites),
			err)
	}
	turn := item.Block.Turn
	for index, site := range laid.Sites {
		want := turn
		if index%2 == 1 {
			want = math.Mod(turn+halfTurn, fullDegrees)
		}
		if !site.Faced || math.Abs(site.Heading-want) > 1e-9 {
			t.Fatalf("row %d faces %v, want %v", index, site.Heading, want)
		}
	}
}

// TestNeighbouringQuartersLayEveryBlockOnceAndNoneTwice
//
//	tests: grid
//	behaviour: two adjoining quarters lay as many rows as their union, and share none
//	ft:id=manufacture.grid.neighbouring_quarters_lay_every_block_once_and_none_twice
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestNeighbouringQuartersLayEveryBlockOnceAndNoneTwice(t *testing.T) {
	item := sanFrancisco(t)
	whole := Quarter{West: 0, South: 0, East: 2040, North: 1100}
	west := Quarter{West: 0, South: 0, East: 2040, North: 760}
	east := Quarter{West: 0, South: 760, East: 2040, North: 1100}
	each := func(box Quarter) []Site {
		laid, err := grid{}.Sites(Ground{Box: &box}, item, gridSeed, 0)
		if err != nil {
			t.Fatal(err)
		}
		return laid.Sites
	}
	both := append(each(west), each(east)...)
	if len(both) != len(each(whole)) {
		together := len(each(whole))
		t.Errorf("two quarters lay %d rows, the two together %d", len(both),
			together)
	}
	for _, site := range each(west) {
		if slices.Contains(each(east), site) {
			t.Fatalf("a row at %+v is laid by both quarters", site)
		}
	}
}

// TestAGridTakesFewerBySeedAndIsTheSameEachTime
//
//	tests: grid
//	behaviour: a grid asked for ten rows lays the same ten each time from one seed
//	ft:id=manufacture.grid.a_grid_takes_fewer_by_seed_and_is_the_same_each_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAGridTakesFewerBySeedAndIsTheSameEachTime(t *testing.T) {
	item := sanFrancisco(t)
	box := Quarter{West: 0, South: 0, East: 2040, North: 760}
	first, _ := grid{}.Sites(Ground{Box: &box}, item, gridSeed, 10)
	again, _ := grid{}.Sites(Ground{Box: &box}, item, gridSeed, 10)
	if len(first.Sites) != 10 || !slices.Equal(first.Sites, again.Sites) {
		t.Errorf("%d rows, and the same again is %v", len(first.Sites),
			slices.Equal(first.Sites, again.Sites))
	}
}

// TestAGridRefusesWhatItCannotLay
//
//	tests: grid
//	behaviour: a grid is refused with no box, no blocks, rows too deep or a pitched item
//	ft:id=manufacture.grid.a_grid_refuses_what_it_cannot_lay
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAGridRefusesWhatItCannotLay(t *testing.T) {
	item := sanFrancisco(t)
	box := Quarter{West: 0, South: 0, East: 500, North: 500}
	crowded := item
	crowded.Block.RowDepth = item.Block.Depth
	cases := map[string]struct {
		ground Ground
		item   Item
	}{
		"no box":         {Ground{}, item},
		"no blocks":      {Ground{Box: &box}, Item{Kind: "yurt"}},
		"rows too deep":  {Ground{Box: &box}, crowded},
		"a pitched item": {Ground{Box: &box}, Item{Kind: "winnebago", Pitched: true}},
	}
	for name, each := range cases {
		if _, err := (grid{}).Sites(each.ground, each.item, gridSeed,
			0); err == nil {
			t.Errorf("%s: laid", name)
		}
	}
}

// TestEveryLotOfASanFranciscoRowHasAnEraAndNeighboursDiffer
//
//	tests: newDrawer, drawer.eraAt, Terrace
//	behaviour: fifteen San Francisco lots draw more than one era, and Portofino has none
//	ft:id=manufacture.grid.every_lot_of_a_san_francisco_row_has_an_era_and_neighbours_differ
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestEveryLotOfASanFranciscoRowHasAnEraAndNeighboursDiffer(t *testing.T) {
	drawing, err := newDrawer("san-francisco", 1000)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for bay := range 15 {
		seen[drawing.eraAt(place{Bay: bay})] = true
	}
	delete(seen, "")
	if len(seen) < 2 {
		t.Errorf("a row of fifteen lots drew %v, want more than one era", seen)
	}
	if _, err := Terrace("san-francisco", 1000); err != nil {
		t.Errorf("a row of San Francisco was not drawn: %v", err)
	}
	other, _ := newDrawer("portofino", 1000)
	if other.eraAt(place{}) != "" {
		t.Error("a culture with no eras drew one")
	}
}
