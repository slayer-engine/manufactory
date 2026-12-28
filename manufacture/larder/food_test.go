// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package larder

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// bigJar is a round room ten centimetres across and eleven deep.
func bigJar() Cell {
	return RoundCell(.01, .12, func(float64) float64 { return .05 })
}

// pieceOf is a row of one kind at a size its shape makes sense at.
func pieceOf(name string) Bit {
	bit := Bit{Kind: name, Count: 2, Size: [3]float64{.03, .04, .012},
		Bend: .3, Rough: .1, Colour: [3]float64{.5, .4, .3}}
	switch name {
	case "leaf":
		bit.Lay, bit.Size, bit.Bend = "folded", [3]float64{.08, .15, .006}, .46
	case "roll":
		bit.Size, bit.Bend = [3]float64{.04, .04, .006}, 1.9
	case "tube", "ring":
		bit.Size = [3]float64{.03, .02, .003}
	}
	return bit
}

// TestEveryKindIsOneClosedSkin
//
//	tests: kinds, Skin.Wrap, Skin.Mesh
//	behaviour: every kind of piece is a closed skin that faces out and is
//	shaded round, pressed into a jar and bigger than nothing
//	ft:id=larder.food.every_kind_is_one_closed_skin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEveryKindIsOneClosedSkin(t *testing.T) {
	for _, name := range Kinds() {
		bit := pieceOf(name)
		if err := bit.Check(); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		made, err := bit.skin(bigJar(), 5).Mesh(Round)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if !made.Closed() || !made.Smooth() || !made.Posed() {
			t.Errorf("%s: closed %v, round %v, charted %v", name,
				made.Closed(), made.Smooth(), made.Posed())
		}
	}
}

// TestWhatNobodyKnowsIsRefused
//
//	tests: Bit.Check
//	behaviour: an unknown kind or lay is refused with the names there are,
//	and so are none of something and a leaf that is not folded
//	anti-test of: TestEveryKindIsOneClosedSkin
//	ft:id=larder.food.what_nobody_knows_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestWhatNobodyKnowsIsRefused(t *testing.T) {
	gravel, thrown, none, flat := pieceOf("ball"), pieceOf("ball"),
		pieceOf("ball"), pieceOf("leaf")
	gravel.Kind, thrown.Lay, none.Count, flat.Lay = "gravel", "thrown", 0, "top"
	for _, one := range []struct {
		bit  Bit
		says string
	}{{gravel, "wheel"}, {thrown, "settled"}, {none, "size"},
		{flat, "folded"}} {
		err := one.bit.Check()
		if err == nil || !strings.Contains(err.Error(), one.says) {
			t.Errorf("%+v: %v, which does not say %q", one.bit, err, one.says)
		}
	}
}

// deepest is how far the worst two of a row are into each other, as a share of
// the two together.
func deepest(all []resting) float64 {
	worst := 0.0
	for i, a := range all {
		for _, b := range all[:i] {
			apart := a.one.reach() + b.one.reach()
			worst = max(worst, 1-a.at.Sub(b.at).Len()/apart)
		}
	}
	return worst
}

// cherriesFor is thirty cherries.
func cherriesFor() Bit {
	return Bit{Kind: "ball", Count: 30, Size: [3]float64{.021, .020, .021}}
}

// TestSettledFruitRestsOnItself
//
//	tests: settled
//	behaviour: no two of thirty cherries are into each other by over an
//	eighth, all are inside, and the lowest is on the floor
//	ft:id=larder.food.settled_fruit_rests_on_itself
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestSettledFruitRestsOnItself(t *testing.T) {
	const most = .125
	cell := bigJar()
	all := settled(cell, cherriesFor(), 3)
	if into := deepest(all); into > most {
		t.Errorf("two cherries are %.2f into each other", into)
	}
	lowest := math.Inf(1)
	for _, one := range all {
		lowest = min(lowest, one.at.Y-one.one.reach())
		room, _ := cell.wall(one.at)
		if room < one.one.reach()-1e-9 || one.at.Y > cell.Level {
			t.Errorf("a cherry at %v is out of the jar", one.at)
		}
	}
	if math.Abs(lowest-cell.Floor) > .002 {
		t.Errorf("the lowest is %.4f over the floor", lowest-cell.Floor)
	}
}

// TestLooseFruitRunsThroughItself
//
//	tests: loose
//	behaviour: the same cherries hung anywhere are far into each other
//	anti-test of: TestSettledFruitRestsOnItself
//	ft:id=larder.food.loose_fruit_runs_through_itself
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestLooseFruitRunsThroughItself(t *testing.T) {
	if into := deepest(loose(bigJar(), cherriesFor(), 3)); into < .25 {
		t.Errorf("loose cherries are only %.2f into each other", into)
	}
}

// TestPressingKeepsOrder
//
//	tests: Cell.Press
//	behaviour: places along a line out through the wall all come to be
//	inside it, each still farther out than the one before
//	ft:id=larder.food.pressing_keeps_order
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=a place well inside is checked not to move, here
//	added: 2026-12-23
func TestPressingKeepsOrder(t *testing.T) {
	flat := FlatCell(0, .03, Plan{Wide: .05, Deep: .05, Corner: .02})
	for name, cell := range map[string]Cell{"round": bigJar(), "flat": flat} {
		last := -1.0
		for i := range 60 {
			at := maths.V(.03+.001*float64(i), .02, 0)
			pressed := cell.Press(at)
			if pressed.X <= last || pressed.X > .05-pressGap {
				t.Fatalf("%s: %v came to %v after %v", name, at, pressed, last)
			}
			last = pressed.X
		}
		inside := maths.V(.02, .02, .01)
		if moved := cell.Press(inside).Sub(inside).Len(); moved > 1e-12 {
			t.Errorf("%s: a place in the middle moved %v", name, moved)
		}
	}
}

// leafLong is how long a leaf is once it is folded where bend says.
func leafLong(bend float64) (long, behind float64) {
	bit := pieceOf("leaf")
	bit.Bend = bend
	one, _ := bit.one(1, 0)
	low, high := math.Inf(1), math.Inf(-1)
	for i := range 101 {
		_, along, off := one.blade(.25, float64(i)/100)
		down, deep := one.folded(along, off)
		low, high = min(low, down), max(high, down)
		behind = deep
	}
	return (high - low) / (2 * one.half.Y), behind
}

// TestALeafFoldsOver
//
//	tests: piece.folded
//	behaviour: folded near its middle a leaf is under two thirds as long,
//	and its tip is behind its foot; not folded it is all its length
//	ft:id=larder.food.a_leaf_folds_over
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=the leaf that is not folded is the other half of it
//	added: 2026-12-23
func TestALeafFoldsOver(t *testing.T) {
	long, behind := leafLong(.46)
	if long > .66 || behind < .004 {
		t.Errorf("folded it is %.2f as long, its tip %.4f behind", long, behind)
	}
	if long, _ := leafLong(0); math.Abs(long-1) > .02 {
		t.Errorf("not folded it is %.2f as long", long)
	}
}

// reddened is how much redder than green a leaf is, on its rib and on its
// blade, with so much of it stained.
func reddened(stained float64) (rib, blade float64) {
	bit := pieceOf("leaf")
	bit.Colour = [3]float64{.8, .71, .5}
	bit.Second = &[3]float64{.68, .57, .17}
	bit.Third = &[3]float64{.21, .31, .055}
	bit.Stain, bit.Stained = [3]float64{.47, .03, .007}, stained
	paint := &Paint{bit: bit, seed: 9}
	const many = 400
	for i := range many {
		piece, v := float64(i%8), .05+.30*float64(i)/many
		on, off := paint.At(maths.V(.25, v, piece)),
			paint.At(maths.V(.07, v+.45, piece))
		rib += on.R / on.G / many
		blade += off.R / off.G / many
	}
	return rib, blade
}

// TestPasteKeepsOffTheRib
//
//	tests: Paint.stained
//	behaviour: red paste is mostly on a leaf's blade, and its rib stays pale
//	ft:id=larder.food.paste_keeps_off_the_rib
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestPasteKeepsOffTheRib(t *testing.T) {
	rib, blade := reddened(.58)
	t.Logf("red over green: rib %.2f, blade %.2f", rib, blade)
	if blade < 2.5 || rib > 2.2 || blade < 1.6*rib {
		t.Errorf("red over green is %.2f on the rib and %.2f on the blade",
			rib, blade)
	}
}

// TestACleanLeafIsNotRed
//
//	tests: Paint.leaved
//	behaviour: with no paste neither rib nor blade is red
//	anti-test of: TestPasteKeepsOffTheRib
//	ft:id=larder.food.a_clean_leaf_is_not_red
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestACleanLeafIsNotRed(t *testing.T) {
	if rib, blade := reddened(0); rib > 1.35 || blade > 1.35 {
		t.Errorf("a clean leaf is %.2f and %.2f red over green", rib, blade)
	}
}

// strewnPeel is peel all through a jar, and how much of it is made when one
// can see so far in.
func strewnPeel(dark float64) int {
	peel := pieceOf("shred")
	peel.Count, peel.Size = 60, [3]float64{.003, .012, .002}
	cell := bigJar()
	cell.Dark = dark
	return len(peel.skin(cell, 3).Faces)
}

// TestPeelInTheDarkIsLeftOut
//
//	tests: Cell.hides, Bit.skin
//	behaviour: where a jar is too cloudy to see through, the peel in its
//	middle is not made, and what is near the glass is
//	ft:id=larder.food.peel_in_the_dark_is_left_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestPeelInTheDarkIsLeftOut(t *testing.T) {
	whole, dim := strewnPeel(0), strewnPeel(.015)
	if dim < whole/5 || dim > whole*4/5 {
		t.Errorf("%d faces of peel in a cloud, of %d", dim, whole)
	}
}

// TestPeelOneCanSeeIsKept
//
//	tests: Cell.hides
//	behaviour: with cloud in the very middle alone all of the peel is made
//	anti-test of: TestPeelInTheDarkIsLeftOut
//	ft:id=larder.food.peel_one_can_see_is_kept
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestPeelOneCanSeeIsKept(t *testing.T) {
	if whole, clear := strewnPeel(0), strewnPeel(.0499); clear != whole {
		t.Errorf("%d faces of peel are made of %d", clear, whole)
	}
}

// TestASeedIsCutToItsSize
//
//	tests: Bit.cut
//	behaviour: a mustard seed has fewer flats than a plum, and the outline of
//	each is within .035 mm of a round one
//	ft:id=larder.food.a_seed_is_cut_to_its_size
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=a berry, which is not smooth, keeps all of its flats, here
//	added: 2026-12-23
func TestASeedIsCutToItsSize(t *testing.T) {
	before := math.Inf(1)
	for _, wide := range []float64{.016, .0044, .0026} {
		seed := pieceOf("ball")
		seed.Size = [3]float64{wide, wide, wide}
		flats := float64(seed.cut().round)
		if miss := wide / 2 * (1 - math.Cos(math.Pi/flats)); miss > .000035 {
			t.Errorf("%.4f m across misses by %.6f", wide, miss)
		}
		if flats >= before {
			t.Errorf("%.4f m across has %.0f flats", wide, flats)
		}
		before = flats
	}
	berry := pieceOf("berry")
	berry.Size = [3]float64{.004, .004, .004}
	if berry.cut().round != kinds["berry"].round {
		t.Error("a small berry has lost its drupelets")
	}
}

// TestABiggerJarHoldsMore
//
//	tests: Bit.inProportion
//	behaviour: a room twice as deep holds twice as many loose pieces, and as
//	many laid ones
//	ft:id=larder.food.a_bigger_jar_holds_more
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=what is laid does not grow, and is checked here
//	added: 2026-12-23
func TestABiggerJarHoldsMore(t *testing.T) {
	bit := cherriesFor()
	wide := func(float64) float64 { return .05 }
	small := bit.inProportion(RoundCell(0, .05, wide))
	big := bit.inProportion(RoundCell(0, .10, wide))
	if big < 2*small-1 || big > 2*small+1 {
		t.Errorf("%d in one and %d in twice the room", small, big)
	}
	bit.Lay = "laid"
	if many := bit.inProportion(RoundCell(0, .10, wide)); many != bit.Count {
		t.Errorf("%d laid of %d", many, bit.Count)
	}
}
