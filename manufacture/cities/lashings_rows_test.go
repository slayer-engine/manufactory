// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// The plain street, from the culture: 12 m wide, 96 m long, six storeys of
// a 4.4 m ground and 3.2 m above it.
const (
	plainWidth  = 12.0
	plainLength = 96.0
	plainHeight = 4.4 + 5*3.2
)

// rowsOf is the plain rows of an ask and seed, or the test's end.
func rowsOf(t *testing.T, ask RowsAsk, seed Seed) *PlainRows {
	t.Helper()
	rows, err := NewPlainRows(ask, seed)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

// TestPlainRowsFaceEachOtherAcrossTheCulturesStreet
//
//	tests: NewPlainRows
//	behaviour: plain rows stand at their set height either side of a street of the set width
//	ft:id=manufacture.lashings_rows.plain_rows_face_each_other_across_the_cultures_street
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestPlainRowsFaceEachOtherAcrossTheCulturesStreet(t *testing.T) {
	rows := rowsOf(t, RowsAsk{}, loneSeed)
	west, east := math.Inf(-1), math.Inf(1)
	for _, volume := range rows.Volumes {
		if volume.High[crossingX] <= 0 {
			west = math.Max(west, volume.High[crossingX])
		} else {
			east = math.Min(east, volume.Low[crossingX])
		}
		if math.Abs(volume.High[heightAxis]-plainHeight) > closeEnough {
			t.Errorf("a block is %v m high, not %v", volume.High[heightAxis],
				plainHeight)
		}
	}
	if math.Abs(east-west-plainWidth) > closeEnough {
		t.Errorf("the street is %v m wide, not %v", east-west, plainWidth)
	}
}

// TestEachRowCoversTheLengthOfTheStreetWithoutAGap
//
//	tests: NewPlainRows
//	behaviour: each plain row's blocks run end to end along the whole street
//	ft:id=manufacture.lashings_rows.each_row_covers_the_length_of_the_street_without_a_gap
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestEachRowCoversTheLengthOfTheStreetWithoutAGap(t *testing.T) {
	rows := rowsOf(t, RowsAsk{}, loneSeed)
	for _, side := range []func(Volume) bool{
		func(volume Volume) bool { return volume.High[crossingX] <= 0 },
		func(volume Volume) bool { return volume.Low[crossingX] >= 0 }} {
		end := -plainLength / 2
		for _, volume := range rows.Volumes {
			if !side(volume) {
				continue
			}
			if math.Abs(volume.Low[crossingZ]-end) > closeEnough {
				t.Errorf("a block starts at %v, the last ended at %v",
					volume.Low[crossingZ], end)
			}
			end = volume.High[crossingZ]
		}
		if math.Abs(end-plainLength/2) > closeEnough {
			t.Errorf("a row ends at %v, not %v", end, plainLength/2)
		}
	}
}

// TestPlainRowsTakeTheWidthAndLengthTheyAreAsked
//
//	tests: NewPlainRows
//	behaviour: asked for 20 wide and 50 long, plain rows leave that street
//	ft:id=manufacture.lashings_rows.plain_rows_take_the_width_and_length_they_are_asked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestPlainRowsTakeTheWidthAndLengthTheyAreAsked(t *testing.T) {
	rows := rowsOf(t, RowsAsk{Width: 20, Length: 50}, loneSeed)
	low, high := math.Inf(1), math.Inf(-1)
	gap := math.Inf(1)
	for _, volume := range rows.Volumes {
		low, high = math.Min(low, volume.Low[crossingZ]),
			math.Max(high, volume.High[crossingZ])
		gap = math.Min(gap, math.Abs(volume.Low[crossingX]))
		gap = math.Min(gap, math.Abs(volume.High[crossingX]))
	}
	if math.Abs(high-low-50) > closeEnough || math.Abs(gap-10) > closeEnough {
		t.Errorf("a street 50 m long and 20 wide came out %v long and %v "+
			"to its walls", high-low, 2*gap)
	}
}

// TestPlainRowsAreTheSameForTheSameSeed
//
//	tests: PlainRows.Design
//	behaviour: one seed gives as many blocks and design parts twice
//	ft:id=manufacture.lashings_rows.plain_rows_are_the_same_for_the_same_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestPlainRowsAreTheSameForTheSameSeed(t *testing.T) {
	one, other := rowsOf(t, RowsAsk{}, loneSeed), rowsOf(t, RowsAsk{}, loneSeed)
	if len(one.Volumes) != len(other.Volumes) || len(one.Design().Elements) !=
		len(other.Design().Elements) {
		t.Errorf("one seed drew %d blocks, then %d", len(one.Volumes),
			len(other.Volumes))
	}
}

// TestPlainRowsHaveLitAndDarkPanes
//
//	tests: PlainRows.Design
//	behaviour: plain rows have both glowing and dark window panes
//	ft:id=manufacture.lashings_rows.plain_rows_have_lit_and_dark_panes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestPlainRowsHaveLitAndDarkPanes(t *testing.T) {
	rows := rowsOf(t, RowsAsk{}, loneSeed)
	lit, dark := 0, 0
	for _, pane := range solidsNamed(rows.Design(), "pane") {
		if pane.Material.Glow != (maths.Light{}) {
			lit++
		} else {
			dark++
		}
	}
	if lit == 0 || dark == 0 {
		t.Errorf("%d panes lit and %d dark", lit, dark)
	}
}

// Anti: a width or a length below nought is refused.
//
//	tests: NewPlainRows
//	behaviour: a negative street width or length is refused
//	ft:id=manufacture.lashings_rows.plain_rows_refuse_a_negative_street
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestPlainRowsRefuseANegativeStreet(t *testing.T) {
	for _, ask := range []RowsAsk{{Width: -1}, {Length: -1}} {
		if _, err := NewPlainRows(ask, loneSeed); err == nil {
			t.Errorf("the street %v was taken", ask)
		}
	}
}

// TestADefaultDensityIsFromNoughtToOne
//
//	tests: DefaultDensity
//	behaviour: the default lashing density lies from 0 to 1
//	ft:id=manufacture.lashings_rows.a_default_density_is_from_nought_to_one
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestADefaultDensityIsFromNoughtToOne(t *testing.T) {
	density, err := DefaultDensity()
	if err != nil {
		t.Fatal(err)
	}
	if !(density >= 0 && density <= 1) {
		t.Errorf("the default density is %v", density)
	}
}
