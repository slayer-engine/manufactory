package cereals

import (
	"math"
	"testing"
	"time"

	"github.com/janearc/slayer/maths"
)

// the numbers the plant tests are made with
const (
	// plantSeed is the test plants' seed. Picked.
	plantSeed = 3
	// shortGrowth is a seedling's share of its growing. Picked: a week or
	// so after it is up.
	shortGrowth = 0.1
	// seedlingTall is the most a seedling that short stands, metres.
	// Picked: a hand's height.
	seedlingTall = 0.3
	// halfway is the middle of a leaf, as a share of its length; level is
	// a leaf running straight out, radians. Defined.
	halfway = 0.5
	level   = math.Pi / 2
	// angleTolerance is how near two angles must be to be one, radians.
	angleTolerance = 1e-9 // picked: a rounding
)

// A grown plant's leaves are broad straps that arch over: every leaf's
// tip runs below level, the outer half of every leaf below the ear hangs
// below level, the ear leaf is as wide as the profile says, and each leaf
// twists about its midrib by its tip as far as its roll, some of them by
// more than half the profile's.
func TestLeavesArchOverAndTwist(t *testing.T) {
	making := grownAt(t, carriedMaize(t).On(time.July, 30), Demo)
	stalk, leaves := making.stalkOf(0), making.profile.Leaves
	twisted := false
	for node := range stalk.shown {
		shape := making.leafOf(0, node, stalk)
		if shape.angleAt(whole) <= level || (node < making.profile.Ears.Node &&
			shape.angleAt(halfway) <= level) {
			t.Errorf("leaf %d runs %v at its middle and %v at its tip", node,
				shape.angleAt(halfway), shape.angleAt(whole))
		}
		if node == making.profile.Ears.Node && shape.width != leaves.Width {
			t.Errorf("the ear leaf is %v wide, want %v", shape.width,
				leaves.Width)
		}
		way := bearing(shape.out, shape.angleAt(whole))
		flat := shape.out.Cross(maths.YAxis).Unit()
		turned := math.Acos(min(shape.sideAt(way, whole).Dot(flat), whole))
		if math.Abs(turned-math.Abs(shape.roll)) > angleTolerance {
			t.Errorf("leaf %d turns %v by its tip, its roll %v", node, turned,
				shape.roll)
		}
		twisted = twisted || math.Abs(shape.roll) > leaves.Roll*maths.Degree*half
	}
	if !twisted {
		t.Error("no leaf twists by half the profile's roll")
	}
}

// carriedMaize is the carried book's maize, or the test stops.
func carriedMaize(t *testing.T) Profile {
	t.Helper()
	book, err := Read(BookName, Embedded())
	if err != nil {
		t.Fatal(err)
	}
	profile, found := book.Get("zea-mays")
	if !found {
		t.Fatal("the carried book has no maize")
	}
	return profile
}

// grownAt is a maker of the carried maize at a growth and a level.
func grownAt(t *testing.T, growth Growth, level int) maker {
	t.Helper()
	return maker{profile: carriedMaize(t), growth: growth,
		detail: details[level], seed: plantSeed}
}

// meanHeight is how high a skin's points stand on average.
func meanHeight(skin [][3]maths.Vec) float64 {
	total, count := 0.0, 0
	for _, face := range skin {
		for _, point := range face {
			total, count = total+point.Y, count+1
		}
	}
	return total / float64(count)
}

// faces is how many faces a plant has in all.
func faces(made plant) int {
	count := 0
	for _, skin := range made.skins {
		count += len(skin)
	}
	return count
}

// A green ear stands up from its node and a ripe one hangs below it.
func TestRipeEarsHangAndGreenEarsStand(t *testing.T) {
	profile := carriedMaize(t)
	for name, growth := range map[string]Growth{
		"tasselled": profile.On(time.July, 30),
		"ripe":      profile.On(time.September, 23)} {
		making := grownAt(t, growth, Demo)
		made := making.plant(0)
		node := profile.nodeAt(profile.Ears.Node, making.stalkOf(0))
		husk := made.skins[making.dried(SlotHusk, SlotDryHusk)]
		if len(husk) == 0 {
			t.Fatalf("%s: no husk", name)
		}
		hangs := meanHeight(husk) < node
		if hangs != (growth.Stage == Ripe) {
			t.Errorf("%s: the husk's middle is %v m up, the ear's node %v",
				name, meanHeight(husk), node)
		}
	}
}

// A seedling shows a few leaves and stands a hand high, and has no
// tassel and no ear.
func TestASeedlingIsSmall(t *testing.T) {
	making := grownAt(t, Growth{Stage: Seedling, Grown: shortGrowth}, Demo)
	stalk := making.stalkOf(0)
	leaves := making.profile.Leaves
	if stalk.shown < leaves.Seedling || stalk.shown >= leaves.Count/2 ||
		stalk.tall > seedlingTall {
		t.Errorf("a seedling shows %d leaves and stands %v m", stalk.shown,
			stalk.tall)
	}
	made := making.plant(0)
	for _, slot := range []int{SlotTassel, SlotHusk, SlotSilk} {
		if len(made.skins[slot]) != 0 {
			t.Errorf("a seedling has a %s", SlotNames[slot])
		}
	}
}

// Stubble is a short stalk and its leaves, all of the stubble's colour,
// standing no higher than its stalk and a leaf.
func TestStubbleIsShort(t *testing.T) {
	profile := carriedMaize(t)
	made := grownAt(t, profile.On(time.December, 10), Demo).plant(0)
	tallest := profile.Stubble.Height*(1+profile.Spread) +
		profile.Stubble.LeafLength
	for slot, skin := range made.skins {
		if slot != SlotStubble && len(skin) != 0 {
			t.Errorf("stubble has a %s", SlotNames[slot])
		}
		for _, face := range skin {
			for _, point := range face {
				if point.Y > tallest {
					t.Fatalf("stubble stands %v m, past %v", point.Y, tallest)
				}
			}
		}
	}
}

// A finer level draws more faces of the same plant, and every level's
// stalk stands on its foot under the ground.
func TestFinerLevelsDrawMore(t *testing.T) {
	growth := carriedMaize(t).On(time.July, 30)
	before := 0
	for level := Hull; level >= Demo; level-- {
		made := grownAt(t, growth, level).plant(0)
		if count := faces(made); count <= before {
			t.Errorf("%s draws %d faces, %d at the coarser level",
				LevelNames[level], count, before)
		} else {
			before = count
		}
		for _, foot := range made.feet {
			if foot.Y != -sink {
				t.Errorf("%s: a foot at %v", LevelNames[level], foot)
			}
		}
	}
}
