// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package groom_test

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/groom"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// wide is the side of the made-up box below, in metres.
const wide = 12.0

// box is a closed box round nought, wide each way, wound outward.
func box() groom.Skin {
	h := wide / 2
	var skin groom.Skin
	for axis := range 3 {
		for _, side := range []float64{-1, 1} {
			var n, u [3]float64
			n[axis], u[(axis+1)%3] = side, 1
			out, across := maths.V(n[0], n[1], n[2]), maths.V(u[0], u[1], u[2])
			up := out.Cross(across)
			first := len(skin.Points)
			for _, c := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
				skin.Points = append(skin.Points,
					out.Add(across.Scale(c[0])).Add(up.Scale(c[1])).Scale(h))
			}
			skin.Faces = append(skin.Faces, [3]int{first, first + 1, first + 2},
				[3]int{first, first + 2, first + 3})
		}
	}
	return skin
}

func coat(grow string) groom.Coat {
	return groom.Coat{Grow: grow, Per: 40, Least: .1, Most: .3, Patch: 2, Cover: .25, Seed: 5}
}

func rooted(test *testing.T, one groom.Coat) []groom.Root {
	test.Helper()
	roots, err := one.Roots(box(), maths.YAxis, maths.V(0, 0, -1))
	if err != nil {
		test.Fatal(err)
	}
	if len(roots) < 50 {
		test.Fatalf("only %d grew", len(roots))
	}
	return roots
}

// reached is how many half-metre squares of the box a coat grows in.
func reached(test *testing.T, one groom.Coat) int {
	test.Helper()
	seen := map[[3]int]bool{}
	for _, root := range rooted(test, one) {
		seen[[3]int{int(math.Floor(2 * root.At.X)), int(math.Floor(2 * root.At.Y)), int(math.Floor(2 * root.At.Z))}] = true
	}
	return len(seen)
}

// TestRootsStandOnTheSkin
//
//	tests: Coat.Roots
//	behaviour: every root is on the box, faces out of it and is of a size asked for
//	ft:id=manufacture.groom.roots_stand_on_the_skin
//	ft:role=correctness
//	ft:inputs=seeded-rng:5
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestRootsStandOnTheSkin(test *testing.T) {
	for _, root := range rooted(test, coat(groom.Barnacle)) {
		far := max(math.Abs(root.At.X), math.Abs(root.At.Y), math.Abs(root.At.Z))
		if math.Abs(far-wide/2) > 1e-9 || root.Out.Dot(root.At) <= 0 {
			test.Fatalf("a root at %v faces %v", root.At, root.Out)
		}
		if root.Size < .1 || root.Size > .3 {
			test.Fatalf("a root is %.3f across", root.Size)
		}
	}
}

// TestABoxInsideOutIsGrownOnInside
//
//	tests: Coat.Roots
//	behaviour: a box wound inward has every root facing in, so the winding decides
//	anti-test of: TestRootsStandOnTheSkin
//	ft:id=manufacture.groom.a_box_inside_out_is_grown_on_inside
//	ft:role=correctness
//	ft:inputs=seeded-rng:5
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestABoxInsideOutIsGrownOnInside(test *testing.T) {
	skin := box()
	for i, f := range skin.Faces {
		skin.Faces[i] = [3]int{f[0], f[2], f[1]}
	}
	roots, err := coat(groom.Barnacle).Roots(skin, maths.YAxis, maths.ZAxis)
	if err != nil || len(roots) == 0 {
		test.Fatal(len(roots), err)
	}
	for _, root := range roots {
		if root.Out.Dot(root.At) >= 0 {
			test.Fatalf("a root at %v faces out, %v", root.At, root.Out)
		}
	}
}

// closest is the least distance between two roots, over their radii together.
func closest(roots []groom.Root) float64 {
	least := math.Inf(1)
	for i, a := range roots {
		for _, b := range roots[:i] {
			least = min(least, 2*a.At.Sub(b.At).Len()/(a.Size+b.Size))
		}
	}
	return least
}

// TestGrowthLeavesRoom
//
//	tests: Coat.Roots
//	behaviour: no two roots stand nearer than .74 of their radii together
//	ft:id=manufacture.groom.growth_leaves_room
//	ft:role=property
//	ft:inputs=seeded-rng:5
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestGrowthLeavesRoom(test *testing.T) {
	if near := closest(rooted(test, coat(groom.Barnacle))); near < .7399 {
		test.Fatalf("two stand at %.3f of their radii", near)
	}
}

// TestAColonyIsCrowdedAllTheSame
//
//	tests: Coat.Roots
//	behaviour: many tried for in a colony stand nearly as close as they may
//	anti-test of: TestGrowthLeavesRoom
//	ft:id=manufacture.groom.a_colony_is_crowded_all_the_same
//	ft:role=property
//	ft:inputs=seeded-rng:5
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAColonyIsCrowdedAllTheSame(test *testing.T) {
	one := coat(groom.Barnacle)
	one.Per = 300
	if near := closest(rooted(test, one)); near > .76 {
		test.Fatalf("the closest two are %.3f of their radii apart", near)
	}
}

// TestColoniesLeaveBareSkin
//
//	tests: Coat.Roots
//	behaviour: a quarter covered, growth reaches under half the squares it does unconfined
//	ft:id=manufacture.groom.colonies_leave_bare_skin
//	ft:role=correctness
//	ft:inputs=seeded-rng:5
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestColoniesLeaveBareSkin(test *testing.T) {
	spread := coat(groom.Barnacle)
	spread.Cover = 1
	if some, all := reached(test, coat(groom.Barnacle)), reached(test, spread); 2*some > all {
		test.Fatalf("a colony reaches %d squares, and growth anywhere %d", some, all)
	}
}

// TestAWholeCoverLeavesNone
//
//	tests: Coat.Roots
//	behaviour: a cover of one reaches nine tenths of the box's squares
//	anti-test of: TestColoniesLeaveBareSkin
//	ft:id=manufacture.groom.a_whole_cover_leaves_none
//	ft:role=correctness
//	ft:inputs=seeded-rng:5
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAWholeCoverLeavesNone(test *testing.T) {
	spread := coat(groom.Barnacle)
	spread.Cover = 1
	if all, squares := reached(test, spread), int(6*4*wide*wide); 10*all < 9*squares {
		test.Fatalf("%d of %d squares have growth", all, squares)
	}
}

// facing is how many roots face more than half toward a way.
func facing(roots []groom.Root, way maths.Vec) int {
	count := 0
	for _, root := range roots {
		if root.Out.Dot(way) > .5 {
			count++
		}
	}
	return count
}

// TestGrowthKeepsToItsSide
//
//	tests: Coat.Roots
//	behaviour: a coat wholly under grows none on top, and one wholly fore none astern
//	ft:id=manufacture.groom.growth_keeps_to_its_side
//	ft:role=correctness
//	ft:inputs=seeded-rng:5
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestGrowthKeepsToItsSide(test *testing.T) {
	under, fore := coat(groom.Barnacle), coat(groom.Barnacle)
	under.Cover, under.Under = 1, 1
	fore.Cover, fore.Fore = 1, 1
	if top, stern := facing(rooted(test, under), maths.YAxis), facing(rooted(test, fore), maths.ZAxis); top+stern != 0 {
		test.Fatalf("%d grew on top and %d astern", top, stern)
	}
}

// TestGrowthWithNoSideIsOnAll
//
//	tests: Coat.Roots
//	behaviour: a coat kept to no side grows on the top and the stern alike
//	anti-test of: TestGrowthKeepsToItsSide
//	ft:id=manufacture.groom.growth_with_no_side_is_on_all
//	ft:role=correctness
//	ft:inputs=seeded-rng:5
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestGrowthWithNoSideIsOnAll(test *testing.T) {
	one := coat(groom.Barnacle)
	one.Cover = 1
	roots := rooted(test, one)
	if top, stern := facing(roots, maths.YAxis), facing(roots, maths.ZAxis); 10*top < len(roots) || 10*stern < len(roots) {
		test.Fatalf("of %d, %d grew on top and %d astern", len(roots), top, stern)
	}
}

// TestACoatGrowsTheSameEachTime
//
//	tests: Coat.Roots
//	behaviour: one coat asked for twice has the same roots
//	ft:id=manufacture.groom.a_coat_grows_the_same_each_time
//	ft:role=regression
//	ft:inputs=seeded-rng:5
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestACoatGrowsTheSameEachTime(test *testing.T) {
	if !slices.Equal(rooted(test, coat(groom.Mussel)), rooted(test, coat(groom.Mussel))) {
		test.Fatal("one coat grew two ways")
	}
}

// TestAnotherSeedGrowsElsewhere
//
//	tests: Coat.Roots
//	behaviour: the coat with another seed has other roots
//	anti-test of: TestACoatGrowsTheSameEachTime
//	ft:id=manufacture.groom.another_seed_grows_elsewhere
//	ft:role=regression
//	ft:inputs=seeded-rng:6
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnotherSeedGrowsElsewhere(test *testing.T) {
	other := coat(groom.Mussel)
	other.Seed++
	if slices.Equal(rooted(test, coat(groom.Mussel)), rooted(test, other)) {
		test.Fatal("two seeds grew one way")
	}
}

// strays is how many of the points grown lie past some sizes from every root.
func strays(made *groom.Bodies, roots []groom.Root, sizes float64) int {
	count := 0
	for _, body := range made {
		for _, p := range body.Points {
			near := math.Inf(1)
			for _, root := range roots {
				near = min(near, p.Sub(root.At).Len()/root.Size)
			}
			if near > sizes {
				count++
			}
		}
	}
	return count
}

// TestEveryGrowthIsSound
//
//	tests: Coat.Grown, Growths
//	behaviour: each growth makes meshes that are taken, within 1.1 of its size of a root
//	ft:id=manufacture.groom.every_growth_is_sound
//	ft:role=correctness
//	ft:inputs=seeded-rng:5
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestEveryGrowthIsSound(test *testing.T) {
	for _, grow := range groom.Growths() {
		one := coat(grow)
		roots := rooted(test, one)[:40]
		made, meshes := one.Grown(roots, maths.ZAxis), 0
		for tissue, body := range made {
			if len(body.Faces) == 0 {
				continue
			}
			meshes++
			if _, err := shape.NewSurfaceMesh(body.Points, body.Faces, body.Normals); err != nil {
				test.Errorf("%s, tissue %d: %v", grow, tissue, err)
			}
		}
		if out := strays(made, roots, 1.1); meshes == 0 || out != 0 {
			test.Errorf("%s: %d meshes, %d points astray", grow, meshes, out)
		}
	}
}

// TestGrowthIsNotJustItsRoot
//
//	tests: Coat.Grown, Growths
//	behaviour: each growth has points past a third of its size from every root
//	anti-test of: TestEveryGrowthIsSound
//	ft:id=manufacture.groom.growth_is_not_just_its_root
//	ft:role=correctness
//	ft:inputs=seeded-rng:5
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestGrowthIsNotJustItsRoot(test *testing.T) {
	for _, grow := range groom.Growths() {
		roots := rooted(test, coat(grow))[:40]
		if strays(coat(grow).Grown(roots, maths.ZAxis), roots, .33) == 0 {
			test.Errorf("%s has no size", grow)
		}
	}
}

// walls is how many faces a barnacle of a size and draw has in a tissue.
func walls(size, draw float64, tissue groom.Tissue) int {
	root := groom.Root{Out: maths.YAxis, Size: size, Draw: draw}
	return len(coat(groom.Barnacle).Grown([]groom.Root{root}, maths.ZAxis)[tissue].Faces)
}

// TestSmallGrowthKeepsItsDetail
//
//	tests: Coat.Grown
//	behaviour: a barnacle two centimetres across has as many faces as one of forty
//	ft:id=manufacture.groom.small_growth_keeps_its_detail
//	ft:role=regression
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestSmallGrowthKeepsItsDetail(test *testing.T) {
	if small, large := walls(.02, .5, groom.Shell), walls(.4, .5, groom.Shell); small != large || small == 0 {
		test.Fatalf("%d faces small, %d large", small, large)
	}
}

// TestADeadBarnacleIsEmpty
//
//	tests: Coat.Grown
//	behaviour: a low draw is a shell with no flesh, and a high one has both
//	anti-test of: TestSmallGrowthKeepsItsDetail
//	ft:id=manufacture.groom.a_dead_barnacle_is_empty
//	ft:role=regression
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestADeadBarnacleIsEmpty(test *testing.T) {
	if walls(.2, .05, groom.Shell) == 0 || walls(.2, .05, groom.Flesh) != 0 || walls(.2, .5, groom.Flesh) == 0 {
		test.Fatal("the dead one is not an empty shell, or the live one is")
	}
}

// TestACoatThatCannotGrowIsRefused
//
//	tests: Coat.Validate, Coat.Roots
//	behaviour: an unknown growth, and each number out of its range, is ErrCoat
//	ft:id=manufacture.groom.a_coat_that_cannot_grow_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestACoatThatCannotGrowIsRefused(test *testing.T) {
	for name, spoil := range map[string]func(*groom.Coat){
		"unknown":  func(c *groom.Coat) { c.Grow = "moss" },
		"none":     func(c *groom.Coat) { c.Per = 0 },
		"no size":  func(c *groom.Coat) { c.Least = 0 },
		"backward": func(c *groom.Coat) { c.Most = c.Least / 2 },
		"no patch": func(c *groom.Coat) { c.Patch = 0 },
		"unreal":   func(c *groom.Coat) { c.Cover = math.NaN() },
		"over":     func(c *groom.Coat) { c.Under = 1.5 },
	} {
		one := coat(groom.Weed)
		spoil(&one)
		if _, err := one.Roots(box(), maths.YAxis, maths.ZAxis); !errors.Is(err, groom.ErrCoat) {
			test.Errorf("%s: %v", name, err)
		}
	}
}

// TestACoatAtItsLimitsIsTaken
//
//	tests: Coat.Validate, Coat.Roots
//	behaviour: one size, a cover of nought and four hundred to the metre are taken
//	anti-test of: TestACoatThatCannotGrowIsRefused
//	ft:id=manufacture.groom.a_coat_at_its_limits_is_taken
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestACoatAtItsLimitsIsTaken(test *testing.T) {
	for name, bend := range map[string]func(*groom.Coat){
		"one size": func(c *groom.Coat) { c.Most = c.Least },
		"bare":     func(c *groom.Coat) { c.Cover = 0 },
		"thick":    func(c *groom.Coat) { c.Per = 400 },
	} {
		one := coat(groom.Weed)
		bend(&one)
		roots, err := one.Roots(box(), maths.YAxis, maths.ZAxis)
		if err != nil || (len(roots) == 0) != (name == "bare") {
			test.Errorf("%s: %d roots, %v", name, len(roots), err)
		}
	}
}
