// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// testWall is a bulkhead under a round of five metres.
func testWall() vehiclePartSpec {
	return vehiclePartSpec{Name: "wall", Shape: "bulkhead",
		Size:  [3]float64{9.2, 1.15, .05},
		Under: &vehicleUnder{Middle: [2]float64{0, -3.575}, Radius: 5.295}}
}

// roundOf is how far a corner of a wall is from the middle of its round.
func roundOf(spec vehiclePartSpec, at maths.Vec) float64 {
	return math.Hypot(at.X-spec.Under.Middle[0], at.Y-spec.Under.Middle[1])
}

// TestABulkheadIsCutToTheRound
//
//	tests: vehiclePartSpec.bulkhead, vehiclePartSpec.checkBulkhead
//	behaviour: no corner is outside the round, its edge follows it, and it is a
//	closed solid inside its box
//	ft:id=manufacture.vehicle_bulkhead.cut_to_the_round
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABulkheadIsCutToTheRound(t *testing.T) {
	spec := testWall()
	box, err := spec.checkBulkhead()
	if err != nil {
		t.Fatal(err)
	}
	made, edge := spec.bulkhead(), 0
	for _, one := range made.surface {
		for _, at := range one {
			out := roundOf(spec, at)
			if out > spec.Under.Radius+1e-9 || at.X < box.Min.X-1e-9 ||
				at.X > box.Max.X+1e-9 {
				t.Fatalf("a corner at %v is outside", at)
			}
			if math.Abs(out-spec.Under.Radius) < 1e-9 {
				edge++
			}
		}
	}
	if held := geometry.Volume(made.surface); edge < bulkheadCuts/8 ||
		held <= 0 {
		t.Errorf("%d corners on the round, %.3f held", edge, held)
	}
}

// TestAStripStandsOutsideTheRound
//
//	tests: roundOf
//	behaviour: a wall of one strip has a corner outside the round it is under
//	anti-test of: TestABulkheadIsCutToTheRound
//	ft:id=manufacture.vehicle_bulkhead.a_strip_stands_outside
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAStripStandsOutsideTheRound(t *testing.T) {
	spec := testWall()
	corner := maths.V(spec.Size[0]/2, spec.Size[1]/2, 0)
	if roundOf(spec, corner) <= spec.Under.Radius {
		t.Error("a square corner is inside the round")
	}
	spec.Under = nil
	if _, err := spec.checkBulkhead(); err == nil {
		t.Error("a bulkhead with no round is let through")
	}
}

// testSoil is a tub's worth of soil.
func testSoil() vehiclePartSpec {
	return vehiclePartSpec{Name: "soil", Shape: "soil",
		Size: [3]float64{.3385, .10, 0}, Seed: 41}
}

// TestSoilIsCrumbsAboutItsNought
//
//	tests: vehiclePartSpec.soil, soilAt
//	behaviour: soil is uneven, its mean is at its place, and it faces up inside
//	its box
//	ft:id=manufacture.vehicle_bulkhead.soil_is_crumbs
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestSoilIsCrumbsAboutItsNought(t *testing.T) {
	spec := testSoil()
	box, err := spec.checkSoil()
	if err != nil {
		t.Fatal(err)
	}
	b := &showcaseBuild{}
	if err := spec.soil(b); err != nil {
		t.Fatal(err)
	}
	made := b.object.native[0].Shape.(*mesh.Mesh).Bounds()
	if made.Max.Y > box.Max.Y || made.Min.Y < box.Min.Y-1e-9 {
		t.Errorf("it runs %v to %v, outside %v to %v", made.Min, made.Max,
			box.Min, box.Max)
	}
	mean, square, count := 0.0, 0.0, 0.0
	for x := -.2; x < .2; x += .0031 {
		for z := -.2; z < .2; z += .0031 {
			high := soilAt(spec.Seed, x, z)
			mean, square, count = mean+high, square+high*high, count+1
		}
	}
	mean /= count
	rough := math.Sqrt(square/count - mean*mean)
	t.Logf("mean %.2f mm, rough by %.2f mm", 1000*mean, 1000*rough)
	if math.Abs(mean) > .0025 || rough < .0008 {
		t.Errorf("mean %.4f m, rough by %.4f", mean, rough)
	}
}

// TestAFieldIsNotPottingSoil
//
//	tests: vehiclePartSpec.checkSoil
//	behaviour: a bed too wide to be cut into crumbs is refused
//	anti-test of: TestSoilIsCrumbsAboutItsNought
//	ft:id=manufacture.vehicle_bulkhead.a_field_is_not_potting_soil
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAFieldIsNotPottingSoil(t *testing.T) {
	field := testSoil()
	field.Size[0] = 3
	if _, err := field.checkSoil(); err == nil {
		t.Error("three metres of crumbs is let through")
	}
}

// stockBox is the box of a lemon tree a room asks for by a seed.
func stockBox(t *testing.T, number uint64) maths.Box {
	t.Helper()
	item := vehiclePart{spec: vehiclePartSpec{Name: "tree", Shape: "stock",
		Stock: "citrus-limon", Seed: number}}
	box, err := item.localBounds()
	if err != nil {
		t.Fatal(err)
	}
	return box
}

// TestAStockPartHasItsOwnSeed
//
//	tests: vehiclePartSpec.sown
//	behaviour: two seeds in a room's file are two trees
//	ft:id=manufacture.vehicle_bulkhead.a_stock_part_has_its_own_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAStockPartHasItsOwnSeed(t *testing.T) {
	if stockBox(t, 3) == stockBox(t, 4) {
		t.Error("seeds 3 and 4 are one tree")
	}
}

// TestAStockPartWithNoSeedIsTheFirst
//
//	tests: vehiclePartSpec.sown
//	behaviour: a part that says no seed is what it always was, seed one
//	anti-test of: TestAStockPartHasItsOwnSeed
//	ft:id=manufacture.vehicle_bulkhead.no_seed_is_the_first
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAStockPartWithNoSeedIsTheFirst(t *testing.T) {
	if stockBox(t, 0) != stockBox(t, 1) {
		t.Error("no seed is not seed one")
	}
}

// The tree in the library and what is over it.
const (
	treeX, treeZ = .30, -.05
	treeRoom     = .20 // metres of air a hot lamp wants over the leaves
)

// TestTheLemonTreeStandsUnderItsLamp
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: the tree is on its soil, under the reflector and clear of it,
//	and no bare bulb hangs over it
//	ft:id=manufacture.vehicle_bulkhead.the_tree_stands_under_its_lamp
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheLemonTreeStandsUnderItsLamp(t *testing.T) {
	library := roomProfile(t, "architeuthis-library")
	tree := roomParts(library, "tree/lemon")
	soil := roomParts(library, "tree/soil")
	if len(tree) != 1 || len(soil) != 1 ||
		tree[0].spec.At != soil[0].spec.At {
		t.Fatalf("%d trees on %d beds of soil", len(tree), len(soil))
	}
	top := partBox(t, tree[0]).Max.Y
	under := partBox(t, roomParts(library, "halide/reflector")[0]).Min.Y
	t.Logf("the box round the tree ends at %.2f m; the lamp begins at %.2f",
		top, under)
	if top > under-treeRoom {
		t.Errorf("the tree reaches %.2f m, and the lamp is at %.2f", top, under)
	}
	if bulbs := bulbsOver(t, library.parts); bulbs > 0 {
		t.Errorf("%d bare bulbs over the tree", bulbs)
	}
}

// bulbsOver counts lit bulbs within a tree's width of the lemon tree.
func bulbsOver(t *testing.T, parts []vehiclePart) int {
	t.Helper()
	count := 0
	for _, item := range parts {
		at := partBox(t, item)
		x, z := (at.Min.X+at.Max.X)/2, (at.Min.Z+at.Max.Z)/2
		if item.spec.Finish == "lamp" && at.Min.Y > 1 &&
			math.Hypot(x-treeX, z-treeZ) < .6 {
			count++
		}
	}
	return count
}

// TestABareBulbOverTheTreeIsSeen
//
//	tests: bulbsOver
//	behaviour: one of the globes that hung there is counted
//	anti-test of: TestTheLemonTreeStandsUnderItsLamp
//	ft:id=manufacture.vehicle_bulkhead.a_bare_bulb_is_seen
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABareBulbOverTheTreeIsSeen(t *testing.T) {
	globe := vehiclePart{spec: vehiclePartSpec{Name: "hoop/globe",
		Shape: "turned", Finish: "lamp",
		Outline: [][2]float64{{0, 0}, {.03, .02}, {0, .04}}},
		frame: maths.NewSubspace(maths.V(.638, 2.365, -.05), maths.Identity, 1)}
	if bulbsOver(t, []vehiclePart{globe}) != 1 {
		t.Error("a bare bulb is not seen")
	}
}
