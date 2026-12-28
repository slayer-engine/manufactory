// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package citrus

import (
	"bytes"
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// lemon is the book's lemon.
func lemon(t *testing.T) Profile {
	t.Helper()
	book, err := Read(BookName, Embedded())
	if err != nil {
		t.Fatal(err)
	}
	row, found := book.Get("citrus-limon")
	if !found {
		t.Fatalf("no lemon among %v", book.Kinds())
	}
	return row
}

// grown is a tree of a row and a seed.
func grown(t *testing.T, row Profile, seed uint64) *tree {
	t.Helper()
	made, err := grow(row, seed)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// TestTheBookLoads
//
//	tests: Read, Profile.Check
//	behaviour: the book in the package reads and holds a lemon
//	ft:id=manufacture.plants.citrus.grow.the_book_loads
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheBookLoads(t *testing.T) {
	if row := lemon(t); row.Species != "Citrus limon" {
		t.Errorf("the lemon is a %q", row.Species)
	}
}

// TestARowNoTreeCouldGrowFromIsRefused
//
//	tests: Read, Profile.Check
//	behaviour: a trunk of no height is refused by name
//	anti-test of: TestTheBookLoads
//	ft:id=manufacture.plants.citrus.grow.a_bad_row_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestARowNoTreeCouldGrowFromIsRefused(t *testing.T) {
	bad := bytes.Replace(Embedded(), []byte("clear: 0.40"),
		[]byte("clear: 0.00"), 1)
	if _, err := Read(BookName, bad); !errors.Is(err, ErrProfile) {
		t.Errorf("a tree with no trunk reads: %v", err)
	}
}

// likeness is how far apart two trees' leaves are, on the whole.
func likeness(one, other *tree) float64 {
	if len(one.leaves) != len(other.leaves) {
		return math.Inf(1)
	}
	far := 0.0
	for i := range one.leaves {
		far += one.leaves[i].base.Sub(other.leaves[i].base).Len()
	}
	return far
}

// TestASeedGrowsTheSameTree
//
//	tests: grow
//	behaviour: a row and a seed grow the same tree twice
//	ft:id=manufacture.plants.citrus.grow.a_seed_grows_the_same_tree
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASeedGrowsTheSameTree(t *testing.T) {
	one, again := grown(t, lemon(t), 3), grown(t, lemon(t), 3)
	if far := likeness(one, again); far != 0 {
		t.Errorf("the same tree twice is %g m apart", far)
	}
	t.Logf("%d shoots, %d leaves, %d thorns, %d fruit, %d flowers",
		len(one.shoots), len(one.leaves), len(one.thorns), len(one.fruits),
		len(one.flowers))
}

// TestAnotherSeedGrowsAnotherTree
//
//	tests: grow
//	behaviour: lemon trees from seeds 3 and 4 differ in how many leaves they have or where the leaves sit
//	anti-test of: TestASeedGrowsTheSameTree
//	ft:id=manufacture.plants.citrus.grow.another_seed_grows_another_tree
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAnotherSeedGrowsAnotherTree(t *testing.T) {
	one, other := grown(t, lemon(t), 3), grown(t, lemon(t), 4)
	if far := likeness(one, other); far == 0 {
		t.Error("two seeds grow one tree")
	}
}

// nearHeight is how far, in metres, a tree may stand from its row's height.
const nearHeight = .16

// TestATreeStandsAsHighAsItsRowSays
//
//	tests: Bounds, Profile.Height
//	behaviour: a lemon is about as high as its row says, over several seeds
//	ft:id=manufacture.plants.citrus.grow.a_tree_stands_as_high
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestATreeStandsAsHighAsItsRowSays(t *testing.T) {
	row := lemon(t)
	for seed := range uint64(6) {
		high := topLeaf(grown(t, row, seed))
		box, err := Bounds(row, seed)
		if err != nil {
			t.Fatal(err)
		}
		if high > box.Max.Y {
			t.Errorf("seed %d has a leaf at %g above the box top %g", seed, high, box.Max.Y)
		}
		t.Logf("seed %d: %.2f m, its row says %.2f", seed, high, row.Height())
		if math.Abs(high-row.Height()) > nearHeight {
			t.Errorf("seed %d stands %.2f m, not %.2f", seed, high,
				row.Height())
		}
	}
}

// TestATreeClippedLowerIsLower
//
//	tests: grow, Profile.out
//	behaviour: a head clipped to half its height makes a lower tree
//	anti-test of: TestATreeStandsAsHighAsItsRowSays
//	ft:id=manufacture.plants.citrus.grow.clipped_lower_is_lower
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestATreeClippedLowerIsLower(t *testing.T) {
	row := lemon(t)
	tall := topLeaf(grown(t, row, 3))
	row.Head.Tall /= 2
	if low := topLeaf(grown(t, row, 3)); low > tall-.2 {
		t.Errorf("clipped to half, it is %.2f m and was %.2f", low, tall)
	}
}

// topLeaf is how high the highest leaf's tip is, or its foot.
func topLeaf(made *tree) float64 {
	high := 0.0
	for _, one := range made.leaves {
		high = max(high, one.base.Y, one.base.Y+one.along.Y*one.long)
	}
	return high
}

// TestEveryAgeOfFruitIsOnTheTree
//
//	tests: tree.bear, tree.bloom
//	behaviour: ripe, turning and green fruit, flowers and buds stand together
//	ft:id=manufacture.plants.citrus.grow.every_age_of_fruit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEveryAgeOfFruitIsOnTheTree(t *testing.T) {
	made := grown(t, lemon(t), 3)
	ripe, turning, green, open, buds := 0, 0, 0, 0, 0
	for _, one := range made.fruits {
		switch {
		case one.ripe > .85:
			ripe++
		case one.ripe > .2:
			turning++
		default:
			green++
		}
	}
	for _, one := range made.flowers {
		if one.open > budShut {
			open++
		} else {
			buds++
		}
	}
	t.Logf("%d ripe, %d turning, %d green; %d open, %d in bud", ripe,
		turning, green, open, buds)
	if min(ripe, turning, green, open, buds) == 0 ||
		len(made.fruits) < made.row.fruits()*3/4 {
		t.Errorf("%d fruit of %d, and an age is missing", len(made.fruits),
			made.row.fruits())
	}
}

// TestATreeAskedForNoneBearsNone
//
//	tests: tree.bear, tree.bloom
//	behaviour: a row with no fruit and no flower grows neither
//	anti-test of: TestEveryAgeOfFruitIsOnTheTree
//	ft:id=manufacture.plants.citrus.grow.none_bears_none
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestATreeAskedForNoneBearsNone(t *testing.T) {
	row := lemon(t)
	row.Fruit.Ripe, row.Fruit.Turning = 0, 0
	row.Fruit.Green, row.Fruit.Fruitlets = 0, 0
	row.Flower.Open, row.Flower.Buds = 0, 0
	made := grown(t, row, 3)
	if len(made.fruits)+len(made.flowers) > 0 {
		t.Errorf("%d fruit and %d flowers", len(made.fruits),
			len(made.flowers))
	}
}

// TestNoTwoFruitAreAlikeOrTouch
//
//	tests: tree.fresh, tree.roomFor
//	behaviour: no two lemons are of one size, and none is inside another
//	ft:id=manufacture.plants.citrus.grow.no_two_fruit_are_alike
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestNoTwoFruitAreAlikeOrTouch(t *testing.T) {
	hung := grown(t, lemon(t), 3).fruits
	for i, one := range hung {
		for _, other := range hung[:i] {
			if one.long == other.long && one.wide == other.wide {
				t.Errorf("two fruit are both %g m long", one.long)
			}
			apart := one.middle().Sub(other.middle()).Len()
			if apart < (one.long+other.long)/2 {
				t.Errorf("two fruit are %.3f m apart", apart)
			}
		}
	}
}

// TestAFruitWhereOneHangsHasNoRoom
//
//	tests: tree.roomFor
//	behaviour: a fruit put where another hangs is refused
//	anti-test of: TestNoTwoFruitAreAlikeOrTouch
//	ft:id=manufacture.plants.citrus.grow.a_fruit_where_one_hangs
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAFruitWhereOneHangsHasNoRoom(t *testing.T) {
	made := grown(t, lemon(t), 3)
	if made.roomFor(made.fruits[0], -1) {
		t.Error("there is room for a fruit inside a fruit")
	}
}

// drooped is how far a twig's tip comes down under a load, in metres.
func drooped(load float64) float64 {
	path := evenly(maths.V(0, 1, 0), maths.V(.12, 1.04, 0), 10)
	one := shoot{path: path, load: load}
	before, _ := one.tip()
	one.sag()
	after, _ := one.tip()
	return before.Y - after.Y
}

// TestAHeavyFruitBendsItsTwig
//
//	tests: shoot.sag
//	behaviour: a big lemon brings a twig's tip down, and a small one less
//	ft:id=manufacture.plants.citrus.grow.a_heavy_fruit_bends_its_twig
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAHeavyFruitBendsItsTwig(t *testing.T) {
	big, small := drooped(1), drooped(.1)
	t.Logf("a big lemon: %.1f mm; a fruitlet: %.1f mm", 1000*big, 1000*small)
	if big < .02 || small >= big || small <= 0 {
		t.Errorf("big %.4f m, small %.4f m", big, small)
	}
}

// TestATwigWithNoFruitKeepsItsPlace
//
//	tests: shoot.sag
//	behaviour: with no load a twig does not move
//	anti-test of: TestAHeavyFruitBendsItsTwig
//	ft:id=manufacture.plants.citrus.grow.a_twig_with_no_fruit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestATwigWithNoFruitKeepsItsPlace(t *testing.T) {
	if moved := drooped(0); math.Abs(moved) > 1e-12 {
		t.Errorf("it came down %g m", moved)
	}
}
