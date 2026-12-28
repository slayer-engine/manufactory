// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies"
)

// shoreKinds are the kinds a shore's set asks for that say how big they
// are from their recipes.
var shoreKinds = []string{"street", "human-scale-2m", "avicennia-marina",
	"aegiceras-corniculatum", "bruguiera-gymnorhiza", "kandelia-obovata",
	"sonneratia-apetala", "pier", "tower", "bridge", "condominium",
	"sampan", "sampan-at-anchor", "ferry", "ferry-at-anchor",
	"fishing-boat", "fishing-boat-at-anchor", VillageKind, "village-house",
	SuperblockKind, LashedStreetKind}

// TestJetDisplaysHaveTheirMadeBounds checks the declared greedy path for
// each registered display, including its refusal of an unsown seed.
//
//	tests: extentOf, makeOf
//	behaviour: five jet displays have a non-empty extent holding what is made, none for an unsown seed
//	ft:id=manufacture.extent.jet_displays_have_their_made_bounds
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-30
func TestJetDisplaysHaveTheirMadeBounds(t *testing.T) {
	for _, name := range []string{"f110", "f119", "f135", "xa102", "yj93"} {
		t.Run(name, func(t *testing.T) {
			row, err := kindNamed(name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := extentOf(row, seed{}); !errors.Is(err, errGood) {
				t.Fatalf("unsown seed: %v", err)
			}
			box, err := extentOf(row, sow(1))
			if err != nil {
				t.Fatal(err)
			}
			made, err := makeOf(row, sow(1))
			if err != nil {
				t.Fatal(err)
			}
			if !holds(box, made.Bounds()) || box.Min == box.Max {
				t.Fatalf("extent %+v does not hold the display %+v", box, made.Bounds())
			}
		})
	}
}

// holds is whether a box has all of another inside it, to a hair.
func holds(outer, inner maths.Box) bool {
	const hair = 1e-9
	return outer.Min.X <= inner.Min.X+hair && outer.Min.Y <= inner.Min.Y+hair &&
		outer.Min.Z <= inner.Min.Z+hair && outer.Max.X >= inner.Max.X-hair &&
		outer.Max.Y >= inner.Max.Y-hair && outer.Max.Z >= inner.Max.Z-hair
}

// TestAnExtentRejectsSmallerBox
//
//	tests: holds
//	behaviour: holds returns false when generated bounds exceed the declared extent
//	anti-test of: TestAnExtentHoldsEverythingTheKindMakes
//	added: 2026-12-20
//
//	ft:id=manufacture.extent.an_extent_rejects_smaller_box
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnExtentRejectsSmallerBox(t *testing.T) {
	outer := maths.NewBox(maths.V(-1, 0, -1), maths.V(1, 2, 1))
	bigger := maths.NewBox(maths.V(-1, 0, -1), maths.V(1, 2.5, 1))
	if holds(outer, bigger) {
		t.Fatalf("extent %+v must not hold %+v", outer, bigger)
	}
}

// TestAnExtentIsTheSameForTheSameSeed
//
//	tests: extentOf, sow
//	behaviour: each shore kind gives the same extent twice for seed 7
//	ft:id=manufacture.extent.an_extent_is_the_same_for_the_same_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-21
func TestAnExtentIsTheSameForTheSameSeed(t *testing.T) {
	for _, name := range shoreKinds {
		row, err := testKind(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		first, err := extentOf(row, sow(7))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		again, err := extentOf(row, sow(7))
		if err != nil || first != again {
			t.Errorf("%s: %+v then %+v (%v)", name, first, again, err)
		}
	}
}

// TestAKindWhoseSeedWasNeverSownHasNoExtentAndIsNotSeen
//
//	tests: kindNamed, extentOf, seenOf
//	behaviour: a street with an unsown seed gives no extent and no sight
//	ft:id=manufacture.extent.a_kind_whose_seed_was_never_sown_has_no_extent_and_is_not_seen
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-21
func TestAKindWhoseSeedWasNeverSownHasNoExtentAndIsNotSeen(t *testing.T) {
	row, err := kindNamed("street")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := extentOf(row, seed{}); err == nil {
		t.Error("an extent was given for a seed never sown")
	}
	if _, err := seenOf(row, seed{}, maths.Local(), lookingDown()); err == nil {
		t.Error("a sight was given for a seed never sown")
	}
}

// lookingDown is an eye at the origin looking along minus z, a quarter turn
// wide, on a film of a thousand by five hundred.
func lookingDown() strategies.Eye {
	return strategies.Eye{Place: maths.Subspace{Origin: maths.Vec{},
		Orientation: maths.LookAtUp(maths.Vec{}, maths.V(0, 0, -1), maths.Up)},
		Wide: math.Pi / 2, Across: 1000, Down: 500}
}

// TestAStreetAheadIsSeenAndOneBehindIsNot
//
//	tests: kindNamed, seenOf
//	behaviour: a street 60 ahead is visible with some pixels, and one 200 behind is not
//	ft:id=manufacture.extent.a_street_ahead_is_seen_and_one_behind_is_not
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-21
func TestAStreetAheadIsSeenAndOneBehindIsNot(t *testing.T) {
	row, err := kindNamed("street")
	if err != nil {
		t.Fatal(err)
	}
	ahead := maths.Subspace{Origin: maths.V(0, 0, -60),
		Orientation: maths.Identity, Scale: 1}
	behind := maths.Subspace{Origin: maths.V(0, 0, 200),
		Orientation: maths.Identity, Scale: 1}
	got, err := seenOf(row, sow(1), ahead, lookingDown())
	if err != nil || !got.Visible || !(got.Pixels > 0) {
		t.Errorf("a street ahead is %+v (%v)", got, err)
	}
	got, err = seenOf(row, sow(1), behind, lookingDown())
	if err != nil || got.Visible {
		t.Errorf("a street behind is %+v (%v)", got, err)
	}
}

// TestANearerThingSpansMorePixelsThanAFarOne
//
//	tests: kindNamed, seenOf
//	behaviour: a two metre figure spans more pixels at 5 m than at 50 m
//	ft:id=manufacture.extent.a_nearer_thing_spans_more_pixels_than_a_far_one
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-21
func TestANearerThingSpansMorePixelsThanAFarOne(t *testing.T) {
	row, err := kindNamed("human-scale-2m")
	if err != nil {
		t.Fatal(err)
	}
	near, far := maths.V(0, 0, -5), maths.V(0, 0, -50)
	one, err := seenOf(row, sow(1), maths.Subspace{Origin: near,
		Orientation: maths.Identity, Scale: 1}, lookingDown())
	if err != nil {
		t.Fatal(err)
	}
	other, err := seenOf(row, sow(1), maths.Subspace{Origin: far,
		Orientation: maths.Identity, Scale: 1}, lookingDown())
	if err != nil || !(one.Pixels > other.Pixels) {
		t.Errorf("near %v pixels, far %v (%v)", one.Pixels, other.Pixels, err)
	}
}

// TestAnEyeThatSeesNothingIsRefusedByEveryKindsSeen
//
//	tests: kindNamed, seenOf
//	behaviour: a blind eye is refused when asked to see a street, pier or stone
//	ft:id=manufacture.extent.an_eye_that_sees_nothing_is_refused_by_every_kinds_seen
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-21
func TestAnEyeThatSeesNothingIsRefusedByEveryKindsSeen(t *testing.T) {
	blind := strategies.Eye{}
	for _, name := range []string{"street", "pier", "stone"} {
		if row, err := kindNamed(name); err == nil {
			if _, err := seenOf(row, sow(1), maths.Local(), blind); err == nil {
				t.Errorf("%s was seen by an eye that sees nothing", name)
			}
		}
	}
}

// TestAGreedyExtentIsTheBoundsOfWhatIsMade
//
//	tests: greedyExtent, makeOf
//	behaviour: a pebble's greedy extent equals the bounds of the pebble made from that seed
//	ft:id=manufacture.extent.a_greedy_extent_is_the_bounds_of_what_is_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-21
func TestAGreedyExtentIsTheBoundsOfWhatIsMade(t *testing.T) {
	row, err := kindNamed("pebble")
	if err != nil {
		t.Fatal(err)
	}
	box, err := greedyExtent(row.how, sow(3))
	if err != nil {
		t.Fatal(err)
	}
	made, err := makeOf(row, sow(3))
	if err != nil || box != made.Bounds() {
		t.Errorf("greedy %+v, made %+v (%v)", box, made.Bounds(), err)
	}
}

// Every non-maker object checks the eye before asking for its own extent.
//
//	tests: object.seen, Laser.seen
//	behaviour: six object types refuse a blind eye, and a zero laser still gives its own error
//	ft:id=manufacture.extent.object_sight_keeps_eye_and_extent_refusals
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-24
func TestObjectSightKeepsEyeAndExtentRefusals(t *testing.T) {
	for _, value := range []object{Ecosystem{}, Atmosphere{}, Sea{}, Plume{}, Text{}, Laser{}} {
		if _, err := value.seen(sow(1), maths.Local(), strategies.Eye{}); !errors.Is(err, strategies.ErrEye) {
			t.Errorf("%T did not refuse the eye first: %v", value, err)
		}
	}
	if _, err := (Laser{}).seen(sow(1), maths.Local(), lookingDown()); !errors.Is(err, errLaser) {
		t.Errorf("valid eye lost the laser extent refusal: %v", err)
	}
}
