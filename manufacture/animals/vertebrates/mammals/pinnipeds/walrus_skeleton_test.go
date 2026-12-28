// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package pinnipeds

import (
	"fmt"
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
)

// TestWalrusColumnHasItsCounts
//
//	tests: walrusSkeleton
//	behaviour: the walrus spine has 7 neck, 14 thoracic, 6 lumbar, 3 sacral and 9 tail bones
//	ft:id=manufacture.walrus_skeleton.walrus_column_has_its_counts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusColumnHasItsCounts(t *testing.T) {
	body := walrusSkeleton()
	for prefix, want := range map[string]int{
		"cervical ": 7, "thoracic ": 14,
		"lumbar ": 6, "sacral ": 3,
		"caudal ": 9,
	} {
		if got := body.tree.Count(prefix); got != want {
			t.Errorf("%s: %d vertebrae, want %d", prefix, got, want)
		}
	}

}

// TestWalrusHasARibPairToEachThoracicVertebra
//
//	tests: walrusSkeleton
//	behaviour: the walrus has 28 ribs, a pair hanging from each of its 14 thoracic bones
//	ft:id=manufacture.walrus_skeleton.walrus_has_a_rib_pair_to_each_thoracic_vertebra
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusHasARibPairToEachThoracicVertebra(t *testing.T) {
	body := walrusSkeleton()
	for number := 1; number <= 14; number++ {
		for _, side := range []string{"left", "right"} {
			at, there := body.tree.Find(fmt.Sprintf("rib %d %s", number, side))
			if !there {
				t.Fatalf("no rib %d %s", number, side)
			}
			parent := body.tree.Bone(body.tree.Bone(at).Parent()).Name()
			if parent != fmt.Sprintf("thoracic %d", number) {
				t.Fatalf("rib %d %s hangs from %s", number, side, parent)
			}
		}
	}
	if got := body.tree.Count("rib "); got != 28 {
		t.Fatalf("%d ribs", got)
	}
}

// TestWalrusFlippersAreHandsOfBones
//
//	tests: walrusSkeleton
//	behaviour: both walrus sides have their limb and foot bones, with 28 fore and 28 hind phalanges
//	ft:id=manufacture.walrus_skeleton.walrus_flippers_are_hands_of_bones
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusFlippersAreHandsOfBones(t *testing.T) {
	body := walrusSkeleton()
	for _, side := range []string{"left", "right"} {
		for _, name := range []string{"humerus", "radius", "ulna", "scapholunar",
			"pisiform", "unciform", "femur", "tibia", "fibula", "astragalus",
			"calcaneus", "cuboid"} {
			if _, there := body.tree.Find(name + " " + side); !there {
				t.Errorf("no %s %s", name, side)
			}
		}
		for _, limb := range []string{"metacarpal", "metatarsal"} {
			for ray := 1; ray <= walrusDigitCount; ray++ {
				name := fmt.Sprintf("%s %d %s", limb, ray, side)
				if _, there := body.tree.Find(name); !there {
					t.Errorf("no %s", name)
				}
			}
		}
	}
	for _, kind := range []string{"fore", "hind"} {
		if got := body.tree.Count(kind + " phalanx "); got != 2*14 {
			t.Errorf("%s: %d phalanges on both sides, want 28", kind, got)
		}
	}
}

// TestWalrusFirstDigitHasTwoPhalanges
//
//	tests: walrusSkeleton
//	behaviour: the walrus's first fore digit has no third phalanx, and its second has one
//	ft:id=manufacture.walrus_skeleton.walrus_first_digit_has_two_phalanges
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusFirstDigitHasTwoPhalanges(t *testing.T) {
	body := walrusSkeleton()
	if _, there := body.tree.Find("fore phalanx 1.3 right"); there {
		t.Fatal("the first digit has a third phalanx")
	}
	if _, there := body.tree.Find("fore phalanx 2.3 right"); !there {
		t.Fatal("the second digit has no third phalanx")
	}
}

// TestWalrusTuskIsItsLength
//
//	tests: walrusSkullFrameAt, walrusCanine.at
//	behaviour: a walrus tusk's curve is its set length to within 2%, with 80% of it exposed
//	ft:id=manufacture.walrus_skeleton.walrus_tusk_is_its_length
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusTuskIsItsLength(t *testing.T) {
	frame := walrusSkullFrameAt(maths.V(1.2, .35, 0))
	canine := walrusCanine{frame: frame, side: 1}
	length := 0.
	const steps = 1000
	for i := 0; i < steps; i++ {
		ahead, behind := float64(i+1)/steps, float64(i)/steps
		length += canine.at(ahead).Sub(canine.at(behind)).Len()
	}
	if length < walrusTuskLength*.98 || length > walrusTuskLength*1.02 {
		t.Fatalf("tusk %.3f m long, want %.3f", length, walrusTuskLength)
	}
	if walrusTuskExposed != .80 {
		t.Fatal("the sourced exposed share is eighty percent")
	}
}

// TestWalrusTusksClearTheGroundAtRest
//
//	tests: walrusCanine.at
//	behaviour: at rest both walrus tusk tips are above the floor
//	ft:id=manufacture.walrus_skeleton.walrus_tusks_clear_the_ground_at_rest
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusTusksClearTheGroundAtRest(t *testing.T) {
	for _, side := range []float64{-1, 1} {
		if tip := walrusCanineOf(side).at(1); tip.Y <= walrusFloor {
			t.Fatalf("side %v: the tusk's tip is at %.3f, in the ground", side, tip.Y)
		}
	}
}

// TestWalrusSkeletonDrawsClosed
//
//	tests: WalrusSkeleton
//	behaviour: the walrus skeleton is drawn as a single part without error
//	ft:id=manufacture.walrus_skeleton.walrus_skeleton_draws_closed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusSkeletonDrawsClosed(t *testing.T) {
	parts, err := WalrusSkeleton()
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) != 1 {
		t.Fatalf("%d parts", len(parts))
	}
}

// TestWalrusRestAnkleIsTurnedForwardWithinItsReach
//
//	tests: walrusSkeleton, walrusAnkleTurn
//	behaviour: at rest each walrus ankle is turned 1.5 radians or more, and no further than its reach
//	ft:id=manufacture.walrus_skeleton.walrus_rest_ankle_is_turned_forward_within_its_reach
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusRestAnkleIsTurnedForwardWithinItsReach(t *testing.T) {
	body := walrusSkeleton()
	frames := body.tree.Frames(skeleton.Pose{})
	for _, side := range []string{"left", "right"} {
		turn := walrusAnkleTurn(body, frames, side)
		if turn < 1.5 || turn > body.profile.AnkleForward {
			t.Fatalf("%s ankle turned %.2f rad", side, turn)
		}
	}
}

// TestWalrusSkeletonLaysOutWithoutAFault
//
//	tests: walrusSkeleton
//	behaviour: the walrus skeleton is laid out with no fault
//	ft:id=manufacture.walrus_skeleton.walrus_skeleton_lays_out_without_a_fault
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusSkeletonLaysOutWithoutAFault(t *testing.T) {
	if fault := walrusSkeleton().fault; fault != nil {
		t.Fatal(fault)
	}
}

// TestWalrusBoneOfOneNameTwiceIsAFault
//
//	tests: walrusSkeleton, walrusBones.add
//	behaviour: adding a second bone named skull faults the walrus skeleton
//	ft:id=manufacture.walrus_skeleton.walrus_bone_of_one_name_twice_is_a_fault
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusBoneOfOneNameTwiceIsAFault(t *testing.T) {
	body := walrusSkeleton()
	from, to := maths.V(0, 0, 0), maths.V(.1, 0, 0)
	body.add("skull", "", from, to, .01, skeleton.NewRod(from, to, .01, .6))
	if body.fault == nil {
		t.Fatal("a second skull was taken")
	}
}
