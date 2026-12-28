// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import (
	"math"
	"testing"
)

// TestEveryBalconyKeepsAClearStretchAndSomeHaveAChair
//
//	tests: NewTower, Tower.Design
//	behaviour: some balcony has a chair, and no hedge along x runs into the clear stretch
//	ft:id=manufacture.towerplant.every_balcony_keeps_a_clear_stretch_and_some_have_a_chair
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestEveryBalconyKeepsAClearStretchAndSomeHaveAChair(t *testing.T) {
	pins := plainPins(skinConcrete)
	pins.Planted = &yes
	tower := towerOf(t, 5, 0, pins)
	drawn := drawnTower(t, tower, "quick", 0)
	clear := towerNumber(t, "planted-clear")
	if len(named(drawn, "chair seat")) == 0 {
		t.Errorf("no balcony has a chair")
	}
	for _, name := range []string{"hedge"} {
		for _, one := range named(drawn, name) {
			low, high := math.Inf(1), math.Inf(-1)
			for _, face := range one.Mesh.Triangles {
				for _, corner := range face {
					at := one.Place.Out(corner)
					low, high = math.Min(low, at.X), math.Max(high, at.X)
				}
			}
			if low < clear-1e-6 && high > -clear+1e-6 &&
				math.Abs(one.Place.Orientation.X.X) > 0.99 {
				t.Fatalf("a %s runs from %v to %v across the clear stretch",
					name, low, high)
			}
		}
	}
}

// A balcony with no room under it hangs no plant from its edge, so every
// planted tower draws, and every hanging plant has a length. Found in the
// city by the bay on 2026-11-23, where a star tower's balcony at its foot
// drew a hanging plant 0 m long and the whole set was refused.
//
//	tests: NewTower, Tower.Design, Design.Rendered
//	behaviour: every hanging plant drawn over 60 seeds has a length above 0
//	ft:id=manufacture.towerplant.every_hanging_plant_has_room_to_hang
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-23
func TestEveryHangingPlantHasRoomToHang(t *testing.T) {
	const seeds = 60
	for seed := Seed(1); seed <= seeds; seed++ {
		pins := Pins{Plan: planStar, Skin: skinStainless, Shafts: 1,
			Planted: &yes}
		tower, err := NewTower(seed, Irregularity{Value: 0.28}, pins)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		design, err := tower.Design("quick", 0)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		drawn, err := design.Rendered("quick")
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		for _, plant := range named(drawn, "hanging plant") {
			low, high := boundsOf([]Rendered{plant})
			if !(high.Y-low.Y > 0) {
				t.Fatalf("seed %d: a hanging plant %v m long", seed,
					high.Y-low.Y)
			}
		}
	}
}

// TestATowerThatIsNotPlantedHasNoChairs
//
//	tests: NewTower, Tower.Design
//	behaviour: a concrete tower with no planting has no chair seats
//	ft:id=manufacture.towerplant.a_tower_that_is_not_planted_has_no_chairs
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestATowerThatIsNotPlantedHasNoChairs(t *testing.T) {
	tower := towerOf(t, 5, 0, plainPins(skinConcrete))
	drawn := drawnTower(t, tower, "quick",
		0)
	if found := len(named(drawn, "chair seat")); found != 0 {
		t.Errorf("%d chairs on a tower with no balconies", found)
	}
}
