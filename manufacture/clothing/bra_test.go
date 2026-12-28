// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package clothing_test

import (
	"errors"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/clothing"
	"github.com/slayer-engine/scrith/maths"
)

// lowest is how far down the lowest of a bra's cloth is.
func lowest(test *testing.T, bra clothing.Bra) float64 {
	test.Helper()
	pieces, err := bra.Dropped()
	if err != nil {
		test.Fatal(err)
	}
	low := 1.0
	for _, one := range pieces {
		room, ok := one.Shape.(interface{ Bounds() maths.Box })
		if !ok {
			test.Fatal("cloth with no bounds")
		}
		low = min(low, room.Bounds().Min.Y)
	}
	return low
}

// TestABraHangsOverATablesEdge
//
//	tests: Bra.Dropped
//	behaviour: on a small round table a strap hangs a hand's length down
//	ft:id=manufacture.clothing.a_bra_hangs_over_a_tables_edge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestABraHangsOverATablesEdge(test *testing.T) {
	bra := clothing.DefaultBra()
	bra.Table = .234
	if low := lowest(test, bra); low > -.12 || low < -.30 {
		test.Fatalf("the lowest cloth is at %.3f", low)
	}
}

// TestABraOnTheFloorStaysOnIt
//
//	tests: Bra.Dropped
//	behaviour: with no edge to hang from, no cloth is under the floor
//	anti-test of: TestABraHangsOverATablesEdge
//	ft:id=manufacture.clothing.a_bra_on_the_floor_stays_on_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestABraOnTheFloorStaysOnIt(test *testing.T) {
	if low := lowest(test, clothing.DefaultBra()); low < -.0005 {
		test.Fatalf("the lowest cloth is at %.4f", low)
	}
}

// TestATableTooSmallIsRefused
//
//	tests: Bra.Dropped
//	behaviour: a table with no room for it is an error
//	ft:id=manufacture.clothing.a_table_too_small_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestATableTooSmallIsRefused(test *testing.T) {
	bra := clothing.DefaultBra()
	bra.Table = .1
	if _, err := bra.Dropped(); !errors.Is(err, clothing.ErrBra) {
		test.Fatalf("a small table: %v", err)
	}
}
