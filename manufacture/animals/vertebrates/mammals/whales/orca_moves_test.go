// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package whales

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// performed is the orca's skin and bones a moment into a move, in the
// move's own space.
func performed(t *testing.T, m Move, seconds float64) (skin, bones []thing.Thing) {
	t.Helper()
	profile, _ := Default().Get("orca")
	skin, bones, err := profile.Perform(m, orcaSeconds(seconds), maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	return skin, bones
}

// heights is the lowest and highest a body's points reach.
func heights(t *testing.T, body []thing.Thing) (low, high float64) {
	t.Helper()
	box := boxOf(t, body)
	return box.Min.Y, box.Max.Y
}

// boxOf is the box every point of a body's meshes fills, where each stands.
func boxOf(t *testing.T, body []thing.Thing) maths.Box {
	t.Helper()
	box := maths.Box{Min: maths.V(math.Inf(1), math.Inf(1), math.Inf(1)), Max: maths.V(math.Inf(-1), math.Inf(-1), math.Inf(-1))}
	for _, part := range body {
		drawn, ok := part.Shape.(*mesh.Mesh)
		if !ok {
			continue
		}
		for _, p := range drawn.Points() {
			q := part.At(0).Out(p)
			box.Min = maths.V(min(box.Min.X, q.X), min(box.Min.Y, q.Y), min(box.Min.Z, q.Z))
			box.Max = maths.V(max(box.Max.X, q.X), max(box.Max.Y, q.Y), max(box.Max.Z, q.Z))
		}
	}
	if math.IsInf(box.Min.Y, 1) {
		t.Fatal("the body has no mesh")
	}
	return box
}

// TestABreachClearsTheWater checks that at the top of its flight the
// whole skin is above the surface, and that as its middle crosses the
// surface at launch, much of it is still below.
//
//	tests: orcaFlight
//	behaviour: the breaching orca is wholly out at the top, and over 1 m still under at launch
//	ft:id=manufacture.orca_moves.a_breach_clears_the_water
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-08
func TestABreachClearsTheWater(t *testing.T) {
	skin, _ := performed(t, MoveBreach, orcaRunUp+orcaFlight()/2)
	if low, _ := heights(t, skin); low <= 0 {
		t.Errorf("at the top of the breach the skin reaches %.2f m, below the surface", low)
	}
	skin, _ = performed(t, MoveBreach, orcaRunUp)
	if low, _ := heights(t, skin); low > -1 {
		t.Errorf("at launch the skin reaches only %.2f m down, want its tail well under", low)
	}
}

// TestASpyHopHoldsItsHeadOutAndTailDown checks the hold: the head clear
// of the water and the flukes deep beneath it.
//
//	tests: Profile.Perform
//	behaviour: the spy-hop lifts the orca's head over 0.8 m clear with its tail below 2.5 m down
//	ft:id=manufacture.orca_moves.a_spy_hop_holds_its_head_out_and_tail_down
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-08
func TestASpyHopHoldsItsHeadOutAndTailDown(t *testing.T) {
	skin, _ := performed(t, MoveSpyHop, 4)
	low, high := heights(t, skin)
	if high < .8 {
		t.Errorf("the spy-hop's head rises %.2f m, want over 0.8 m clear", high)
	}
	if low > -2.5 {
		t.Errorf("the spy-hop's tail reaches %.2f m, want below 2.5 m down", low)
	}
}

// TestATailWalkStandsMostlyOutAndWalksBackward checks the walk: most of
// the body's height clear, the flukes in the water, and the body gone
// more than three metres the way its back faces.
//
//	tests: orcaTailWalkAct
//	behaviour: the tail-walk stands three fifths out with flukes under, and goes over 3 m backward
//	ft:id=manufacture.orca_moves.a_tail_walk_stands_mostly_out_and_walks_backward
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-08
func TestATailWalkStandsMostlyOutAndWalksBackward(t *testing.T) {
	skin, _ := performed(t, MoveTailWalk, 3.25)
	low, high := heights(t, skin)
	if low >= 0 || high/(high-low) < .6 {
		t.Errorf("the tail-walk stands from %.2f to %.2f m, want three fifths or more clear and the flukes under", low, high)
	}
	if gone := orcaTailWalkAct(1.5).middle.X - orcaTailWalkAct(5).middle.X; gone < 3 {
		t.Errorf("the tail-walk went %.2f m backward, want over 3 m", gone)
	}
}

// TestEveryMoveIsSmooth checks each move a 96th of a second at a time:
// the middle never faster than 15 m/s, no turn faster than 4 radians a
// second, the stroke and flippers never jumping.
//
//	tests: Moves
//	behaviour: no orca move changes place, angle, beat or spread faster than its limit
//	ft:id=manufacture.orca_moves.every_move_is_smooth
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-08
func TestEveryMoveIsSmooth(t *testing.T) {
	const step = 1. / 96
	for _, m := range Moves() {
		move := orcaMoves[m]
		before := move.at(0)
		for s := step; s <= move.length.Seconds(); s += step {
			now := move.at(s)
			fast := map[string]float64{
				"middle": now.middle.Sub(before.middle).Len() / step / 15,
				"pitch":  math.Abs(now.pitch-before.pitch) / step / 4,
				"roll":   math.Abs(now.roll-before.roll) / step / 4,
				"yaw":    math.Abs(now.yaw-before.yaw) / step / 4,
				"beat":   math.Abs(now.beat-before.beat) / step / .5,
				"spread": math.Abs(now.spread-before.spread) / step / 3,
			}
			for what, share := range fast {
				if share > 1 {
					t.Fatalf("%s at %.3f s: the %s jumps, %.1f times the most it may", m, s, what, share)
				}
			}
			before = now
		}
	}
}

// TestMovesBeginAndEndAsTheyShould checks that the spy-hop and tail-walk
// begin cruising, and that every move ends level, under water.
//
//	tests: orcaCruising, Moves
//	behaviour: spy-hop and tail-walk begin cruising, and every move ends level under water
//	ft:id=manufacture.orca_moves.moves_begin_and_end_as_they_should
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-08
func TestMovesBeginAndEndAsTheyShould(t *testing.T) {
	for _, m := range []Move{MoveSpyHop, MoveTailWalk} {
		if first := orcaMoves[m].at(0); first.middle != orcaCruising(0) || first.pitch != 0 {
			t.Errorf("%s begins at %v pitched %.3f, not cruising", m, first.middle, first.pitch)
		}
	}
	for _, m := range Moves() {
		last := orcaMoves[m].at(orcaMoves[m].length.Seconds())
		if math.Abs(last.pitch)+math.Abs(last.roll)+math.Abs(last.yaw) > 1e-9 || last.middle.Y >= 0 {
			t.Errorf("%s ends at %v pitched %.3f rolled %.3f yawed %.3f, not level under water", m, last.middle, last.pitch, last.roll, last.yaw)
		}
	}
}

// TestPerformPosesSkinAndBonesAlike checks that mid-breach, high and
// rolling, the skeleton lies inside the box of the skin over it.
//
//	tests: orcaFlight
//	behaviour: mid-breach the posed bones stay within the posed skin's box
//	ft:id=manufacture.orca_moves.perform_poses_skin_and_bones_alike
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-08
func TestPerformPosesSkinAndBonesAlike(t *testing.T) {
	skin, bones := performed(t, MoveBreach, orcaRunUp+orcaFlight()*.7)
	outer, inner := boxOf(t, skin), boxOf(t, bones)
	const slack = .02
	if inner.Min.X < outer.Min.X-slack || inner.Min.Y < outer.Min.Y-slack || inner.Min.Z < outer.Min.Z-slack ||
		inner.Max.X > outer.Max.X+slack || inner.Max.Y > outer.Max.Y+slack || inner.Max.Z > outer.Max.Z+slack {
		t.Errorf("the bones fill %v, outside the skin's %v", inner, outer)
	}
}

// Anti-test: a move the orca does not know is refused.
//
//	tests: Book.Get, Default, Profile.Perform, Move.Length
//	behaviour: a moonwalk is refused and has no length
//	ft:id=manufacture.orca_moves.perform_refuses_a_move_it_does_not_know
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-08
func TestPerformRefusesAMoveItDoesNotKnow(t *testing.T) {
	profile, _ := Default().Get("orca")
	if _, _, err := profile.Perform("moonwalk", time.Second, maths.Local()); !errors.Is(err, errOrcaMove) {
		t.Errorf("an unknown move gave %v, want errOrcaMove", err)
	}
	if _, ok := Move("moonwalk").Length(); ok {
		t.Error("an unknown move has a length")
	}
}
