// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package pinnipeds

import (
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
)

func sealRigOnBonesForTest(t *testing.T) *SealRig {
	t.Helper()
	rig, err := NewSealRigOnBones()
	if err != nil {
		t.Fatal(err)
	}
	return rig
}

// TestEveryMassSitsOnABoneOnEachOfItsSides
//
//	tests: newSealBody
//	behaviour: each of the seal's masses is placed once, or twice if it is mirrored
//	ft:id=manufacture.harbor_seal_bound.every_mass_sits_on_a_bone_on_each_of_its_sides
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestEveryMassSitsOnABoneOnEachOfItsSides(t *testing.T) {
	body, err := newSealBody(sealBonesForTest(t))
	if err != nil {
		t.Fatal(err)
	}
	want := 0
	for _, mass := range sealMasses {
		want++
		if mass.mirrored {
			want++
		}
	}
	if len(body.centres) != want || len(body.halves) != want {
		t.Fatalf("%d masses placed, want %d", len(body.centres), want)
	}
}

// TestAMassOnABoneThatIsNotHereIsRefused
//
//	tests: newSealBody
//	behaviour: a seal body on a skeleton with no bones is refused
//	ft:id=manufacture.harbor_seal_bound.a_mass_on_a_bone_that_is_not_here_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAMassOnABoneThatIsNotHereIsRefused(t *testing.T) {
	bones := &sealBones{bones: skeleton.New()}
	if _, err := newSealBody(bones); err == nil {
		t.Fatal("masses were placed on a skeleton of no bones")
	}
}

// TestARayLeavesAUnitBallAtOne
//
//	tests: sealExit
//	behaviour: a ray from the centre of a unit ball leaves it at distance 1
//	ft:id=manufacture.harbor_seal_bound.a_ray_leaves_a_unit_ball_at_one
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestARayLeavesAUnitBallAtOne(t *testing.T) {
	out, through := sealExit(maths.Vec{}, maths.V(1, 0, 0), maths.Vec{},
		maths.V(1, 1, 1))
	if !through || math.Abs(out-1) > 1e-12 {
		t.Fatalf("left at %v, through %v", out, through)
	}
}

// TestARayPastABallMissesIt
//
//	tests: sealExit
//	behaviour: a ray passing three radii off a ball, or leading away from it, does not go through
//	ft:id=manufacture.harbor_seal_bound.a_ray_past_a_ball_misses_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestARayPastABallMissesIt(t *testing.T) {
	_, through := sealExit(maths.Vec{}, maths.V(1, 0, 0), maths.V(0, 3, 0),
		maths.V(1, 1, 1))
	if through {
		t.Fatal("a ray passing three radii away went through")
	}
	_, through = sealExit(maths.V(5, 0, 0), maths.V(1, 0, 0), maths.Vec{},
		maths.V(1, 1, 1))
	if through {
		t.Fatal("a ray leaving away from a ball behind it went through")
	}
}

// TestBlubberIsThickOnTheTrunkAndGoneAtTheNose
//
//	tests: sealBlubber
//	behaviour: seal blubber is full on the trunk, thinner on the head and nothing at the nose tip
//	ft:id=manufacture.harbor_seal_bound.blubber_is_thick_on_the_trunk_and_gone_at_the_nose
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestBlubberIsThickOnTheTrunkAndGoneAtTheNose(t *testing.T) {
	if math.Abs(sealBlubber(0)-sealTrunkBlubber) > 1e-9 {
		t.Fatalf("trunk blubber %v", sealBlubber(0))
	}
	if sealBlubber(.7) >= sealTrunkBlubber || sealBlubber(sealNoseTip) > 1e-9 {
		t.Fatal("the head's blubber is not thinner, or the nose not bare")
	}
}

// TestARigOnBonesRestsWhereItWasBuilt
//
//	tests: SealRig.posed
//	behaviour: a seal rig on bones, unposed, leaves every vertex where it was built
//	ft:id=manufacture.harbor_seal_bound.a_rig_on_bones_rests_where_it_was_built
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestARigOnBonesRestsWhereItWasBuilt(t *testing.T) {
	rig := sealRigOnBonesForTest(t)
	points := rig.posed(SealRigPose{})
	for index, point := range points {
		if point.Sub(rig.rest[index]).Len() > 1e-9 {
			t.Fatalf("vertex %d moved at rest by %v", index,
				point.Sub(rig.rest[index]).Len())
		}
	}
}

// TestEveryRigPoseStaysWithinTheBonesJoints
//
//	tests: sealBound.turns
//	behaviour: the rig's two extreme poses turn no bone joint past its range
//	ft:id=manufacture.harbor_seal_bound.every_rig_pose_stays_within_the_bones_joints
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestEveryRigPoseStaysWithinTheBonesJoints(t *testing.T) {
	rig := sealRigOnBonesForTest(t)
	for _, sign := range [...]float64{-1, 1} {
		pose := SealRigPose{Yaw: sign * math.Pi / 2, Pitch: sign * .65,
			HeadPitch: sign * .92, Fore: [2]float64{sign * 1.15, -sign * 1.15},
			Hind: [2]float64{sign * .8, -sign * .8}}
		if _, err := rig.bound.turns(pose, rig.flexStart); err != nil {
			t.Fatalf("the rig's bound pose %v broke a joint: %v", pose, err)
		}
	}
}

// TestTheMuzzleRisesWithTheNod
//
//	tests: SealRig.HeadPoint
//	behaviour: a positive head pitch raises the muzzle and a negative one lowers it
//	ft:id=manufacture.harbor_seal_bound.the_muzzle_rises_with_the_nod
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestTheMuzzleRisesWithTheNod(t *testing.T) {
	rig := sealRigOnBonesForTest(t)
	muzzle := maths.V(.80, .05, 0)
	up := rig.HeadPoint(SealRigPose{HeadPitch: .5}, muzzle)
	down := rig.HeadPoint(SealRigPose{HeadPitch: -.5}, muzzle)
	if !(up.Y > muzzle.Y && down.Y < muzzle.Y) {
		t.Fatalf("a nod up left the muzzle at %v and down at %v", up, down)
	}
}

// TestAHindFlipperFeathersAndTheForeStaysPut
//
//	tests: SealRig.posed
//	behaviour: turning a hind flipper moves its tip at least 1 cm and leaves the nose still
//	ft:id=manufacture.harbor_seal_bound.a_hind_flipper_feathers_and_the_fore_stays_put
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAHindFlipperFeathersAndTheForeStaysPut(t *testing.T) {
	rig := sealRigOnBonesForTest(t)
	still := rig.posed(SealRigPose{})
	feathered := rig.posed(SealRigPose{Hind: [2]float64{.8, 0}})
	tip := rig.limbs[2].pole
	if feathered[tip].Sub(still[tip]).Len() < .01 {
		t.Fatal("feathering the hind flipper left its tip in place")
	}
	nose := len(rig.rest) - 1
	for index, vertex := range rig.vertices {
		if vertex.point.X > rig.vertices[nose].point.X {
			nose = index
		}
	}
	if feathered[nose].Sub(still[nose]).Len() > 1e-9 {
		t.Fatal("feathering a hind flipper moved the nose")
	}
}

// TestABadRigPoseOnBonesGivesNoNumbers
//
//	tests: SealRig.HeadPoint, SealRig.Skin
//	behaviour: a head pitch of 5 gives a NaN head point and no skin
//	ft:id=manufacture.harbor_seal_bound.a_bad_rig_pose_on_bones_gives_no_numbers
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestABadRigPoseOnBonesGivesNoNumbers(t *testing.T) {
	rig := sealRigOnBonesForTest(t)
	point := rig.HeadPoint(SealRigPose{HeadPitch: 5}, maths.V(.8, .05, 0))
	if !math.IsNaN(point.X) {
		t.Fatalf("a nod past the neck's joints gave %v", point)
	}
	if _, err := rig.Skin(SealRigPose{HeadPitch: 5}); err == nil {
		t.Fatal("a nod past the rig's bound made a skin")
	}
}

// TestTheWhiskerRowsHoldTheArraysCountInItsGrid
//
//	tests: SealRig.whiskers
//	behaviour: the whisker rows each fit the columns and add up to the seal's mystacial count
//	ft:id=manufacture.harbor_seal_bound.the_whisker_rows_hold_the_arrays_count_in_its_grid
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestTheWhiskerRowsHoldTheArraysCountInItsGrid(t *testing.T) {
	total := 0
	for row, count := range sealWhiskersInRow {
		if count < 1 || count > sealWhiskerColumns {
			t.Fatalf("row %d holds %d strands in %d columns", row, count,
				sealWhiskerColumns)
		}
		total += count
	}
	if total != sealMystacials {
		t.Fatalf("the rows hold %d strands, want %d", total, sealMystacials)
	}
}

// TestAMarkIsASpotARingOrABlotchByItsShare
//
//	tests: sealMarkKind
//	behaviour: a coat mark's share picks ring at 0, blotch just past the ring share and spot at 0.9
//	ft:id=manufacture.harbor_seal_bound.a_mark_is_a_spot_a_ring_or_a_blotch_by_its_share
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAMarkIsASpotARingOrABlotchByItsShare(t *testing.T) {
	cases := map[float64]int{0: sealMarkRing,
		sealRingShare + sealBlotchShare/2: sealMarkBlotch, .9: sealMarkSpot}
	for share, want := range cases {
		if got := sealMarkKind(share); got != want {
			t.Fatalf("share %v gave kind %d, want %d", share, got, want)
		}
	}
}

// TestTheCoatHasMarksOnTheBackAndBlendsThemFromFar
//
//	tests: sealMarks
//	behaviour: the seal's back is marked in places up close and is an even shade from far
//	ft:id=manufacture.harbor_seal_bound.the_coat_has_marks_on_the_back_and_blends_them_from_far
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestTheCoatHasMarksOnTheBackAndBlendsThemFromFar(t *testing.T) {
	const seed = 407
	marked := 0
	for step := range 400 {
		point := maths.V(-.6+.003*float64(step), .2, .05)
		if mark, _ := sealMarks(seed, point, 0); mark > .5 {
			marked++
		}
	}
	if marked == 0 || marked == 400 {
		t.Fatalf("%d of 400 points along the back are marked", marked)
	}
	mark, lift := sealMarks(seed, maths.V(0, .2, 0), 1)
	if math.Abs(mark-sealBackMarked*sealMeanCover) > 1e-9 || lift != 0 {
		t.Fatalf("from far the back is %v dark and %v lifted", mark, lift)
	}
}

// TestTheCoatsMarksRepeatForASeed
//
//	tests: sealMarks
//	behaviour: one seed gives the same coat mark at the same point twice
//	ft:id=manufacture.harbor_seal_bound.the_coats_marks_repeat_for_a_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestTheCoatsMarksRepeatForASeed(t *testing.T) {
	point := maths.V(.1, .15, .07)
	first, _ := sealMarks(9, point, 0)
	again, _ := sealMarks(9, point, 0)
	if first != again {
		t.Fatal("the same seed and point gave two marks")
	}
}
