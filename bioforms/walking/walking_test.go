// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package walking

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/muscle"
	"github.com/slayer-engine/manufactory/bioforms/way"
	"github.com/slayer-engine/scrith/maths"
	"gopkg.in/yaml.v3"
)

// smallBeast is a plain animal on four legs, a unit high, and how it goes.
const smallBeast = `
bones:
  - {name: trunk, from: [-0.55, 0.84, 0], to: [0.10, 0.84, 0]}
  - {name: loin, parent: trunk, from: [-0.12, 0.93, 0], to: [-0.38, 0.93, 0]}
  - {name: rump, parent: loin, from: [-0.38, 0.93, 0], to: [-0.58, 0.90, 0]}
  - {name: neck-low, parent: trunk, from: [0.14, 0.95, 0], to: [0.26, 1.07, 0]}
  - {name: neck-high, parent: neck-low, from: [0.26, 1.07, 0], to: [0.33, 1.24, 0]}
  - {name: head, parent: neck-high, from: [0.33, 1.26, 0], to: [0.72, 1.22, 0]}
  - {name: ear, parent: head, paired: true, from: [0.32, 1.35, 0.08], to: [0.34, 1.60, 0.12]}
  - {name: scapula, parent: trunk, paired: true, from: [0.04, 0.94, 0.075], to: [0.23, 0.70, 0.115]}
  - {name: humerus, parent: scapula, paired: true, from: [0.23, 0.70, 0.115], to: [0.06, 0.56, 0.125]}
  - {name: forearm, parent: humerus, paired: true, from: [0.06, 0.56, 0.125], to: [0.09, 0.19, 0.125]}
  - {name: fore-pastern, parent: forearm, paired: true, from: [0.09, 0.19, 0.125], to: [0.115, 0.075, 0.125]}
  - {name: fore-foot, parent: fore-pastern, paired: true, from: [0.115, 0.075, 0.125], to: [0.20, 0.02, 0.125]}
  - {name: femur, parent: rump, paired: true, from: [-0.55, 0.80, 0.09], to: [-0.50, 0.52, 0.132]}
  - {name: tibia, parent: femur, paired: true, from: [-0.50, 0.52, 0.132], to: [-0.76, 0.26, 0.125]}
  - {name: hind-pastern, parent: tibia, paired: true, from: [-0.76, 0.26, 0.125], to: [-0.765, 0.075, 0.125]}
  - {name: hind-foot, parent: hind-pastern, paired: true, from: [-0.765, 0.075, 0.125], to: [-0.68, 0.02, 0.125]}
  - {name: tail-low, parent: rump, from: [-0.62, 0.91, 0], to: [-0.67, 1.12, 0]}
  - {name: tail-mid, parent: tail-low, from: [-0.67, 1.12, 0], to: [-0.62, 1.25, 0]}
  - {name: tail-high, parent: tail-mid, from: [-0.62, 1.25, 0], to: [-0.44, 1.32, 0]}
moves:
  size: 0.3
  gaits:
    - {name: standing, speed: 0, stride: 0.6, fore: 0.74, hind: 0.74, touch: [0, 0.22, 0.5, 0.72], lift: [0.07, 0.06], track: [0.125, 0.125], under: [0.16, -0.70]}
    - {name: trot, speed: 0.95, stride: 0.44, fore: 0.47, hind: 0.41, touch: [0, 0.53, 0.5, 1.03], bounce: 0.026, crouch: 0.026, lift: [0.15, 0.12], track: [0.078, 0.076], under: [0.12, -0.60], sway: 4, roll: 2}
    - {name: scamper, speed: 2.2, stride: 0.28, fore: 0.31, hind: 0.30, touch: [0, 0.50, 0.12, 0.62], bounce: 0.018, crouch: 0.035, lift: [0.20, 0.16], track: [0.07, 0.085], under: [0.14, -0.50], flex: 11, rock: 7}
  careful: {name: careful, stride: 0.7, fore: 0.8, hind: 0.8, touch: [0, 0.25, 0.5, 0.75], bounce: -0.004, crouch: 0.012, lift: [0.15, 0.13], track: [0.11, 0.108], under: [0.14, -0.66], sway: 3, roll: 2}
  feet:
    long: 0.95
    toes: [[0.16, 0.012], [-0.70, 0.012]]
    blade: 34
    fore-pastern: [[0, 12], [0.4, 12], [0.8, -14], [1, -46], [1.25, -98], [1.85, 6]]
    fore-foot: [[0, 8], [0.12, 0], [0.7, 0], [1, -46], [1.25, -104], [1.88, 8]]
    hind-pastern: [[0, 20], [0.35, 8], [0.7, -14], [1, -46], [1.25, -58], [1.85, 18]]
    hind-foot: [[0, 6], [0.12, 0], [0.65, 0], [1, -42], [1.25, -66], [1.9, 6]]
  postures:
    sit: {drop: 0.6, shift: 0.08, pitch: 56.8, neck-low: -44, blade: -28.8, step: [-0.29, 0.25], pasterns: [0, 88], into: 0.8, out: 0.6}
    sniff: {drop: 0.03, pitch: -17, nose: 0.05, into: 0.4, out: 0.3}
    stretch: {step: [2, 0], into: 0.4, out: 0.3}
    skid: {slides: true, drop: 0.08, shift: -0.1, into: 0.12, out: 0.2}
  ears: {rate: 5, damp: 0.16, give: 0.5, most: 38}
  tail: {rate: 2.6, damp: 0.3, give: 0.3, most: 30}
  shake: {rate: 6, turn: [40, 34, 28, 22], late: [0, 0.05, 0.14, 0.22]}
`

// beast is the plain animal, .3 m high, going as a walk is written.
func beast(t *testing.T, walk string, leader *Walk) (*Walk, error) {
	t.Helper()
	var book struct {
		Bones []muscle.Bone
		Moves Moves
	}
	if err := yaml.Unmarshal([]byte(smallBeast), &book); err != nil {
		t.Fatal(err)
	}
	for i := range book.Bones {
		book.Bones[i].Thick = [2]float64{.02, .02}
	}
	var spec Spec
	if err := yaml.Unmarshal([]byte(walk), &spec); err != nil {
		t.Fatal(err)
	}
	body := Body{Bones: book.Bones, Size: .3, Tall: 1, Raised: -.004,
		Charm: &Charm{On: neckHigh, At: [3]float64{.36, 1.01, 0},
			Out: [3]float64{.8, -.6, 0}, Ring: .04, Long: .08, Clear: 20,
			Plate: 62, Damp: .05, Bounce: .5},
		Rings: []Ring{{On: trunk, Right: true, At: maths.V(0, .8, 0), Radius: .12}}}
	return New(body, book.Moves, spec, leader)
}

// going is the plain animal on a walk that is not refused.
func going(t *testing.T, walk string, leader *Walk) *Walk {
	t.Helper()
	made, err := beast(t, walk, leader)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// Ways for the tests: round a corner and to a stop, and straight over a sill.
const (
	corner = `{seed: 3, from: {at: [0, 0, 0], speed: 0.9},
  legs: [{for: 1.5, speed: 0.95}, {for: 1.5, speed: 0.9, turn: 60}, {for: 2, speed: 0}],
  temper: {looks: 12, listens: 10, wags: 6}}`
	overSill = `{seed: 5, from: {at: [0, 0, 0], speed: 0.9},
  legs: [{for: 4, speed: 0.9}],
  sills: [{name: the sill, from: [1.8, 0, 1], to: [1.8, 0, -1], high: 0.1, deep: 0.1}]}`
)

// TestAFootThatIsDownStays: the bones themselves are asked, not the walk's own
// word for where it means its feet to be.
//
//	tests: Walk.At, Walk.leg, limb.solve
//	behaviour: at each frame of a trot, turn and stop, a planted foot's toes stay where the foot landed
//	ft:id=bioforms.walking.foot_stays_down
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAFootThatIsDownStays(t *testing.T) {
	made := going(t, corner, nil)
	down, up := 0, 0
	for at := 0.; at < 6; at += 1. / 48 {
		now, err := made.At(at)
		if err != nil {
			t.Fatal(err)
		}
		for foot, placed := range now.Feet {
			if !placed.Down() {
				up++
				continue
			}
			down++
			toes, err := made.ToesAt(Foot(foot), at)
			if err != nil {
				t.Fatal(err)
			}
			if off := toes.Sub(placed.At).Len(); off > .01*made.tall() {
				t.Fatalf("at %.2f s the %v is %.1f mm from where it landed", at,
					Foot(foot), 1000*off)
			}
		}
	}
	if down < 100 || up < 100 {
		t.Errorf("%d feet down and %d up", down, up)
	}
	faults, err := made.Faults()
	if err != nil {
		t.Fatal(err)
	}
	for _, fault := range faults {
		t.Errorf("%s: %s", fault.Code, fault.Said)
	}
}

// TestALegThatCannotReachIsSaid is the anti-test: feet asked for two heights
// ahead of the animal are not reached, and that is a fault and not a drawing.
//
//	tests: Walk.Faults
//	behaviour: a stretch the fore feet cannot reach is reported as a short leg and a slide, with time and advice
//	anti-test of: TestAFootThatIsDownStays
//	ft:id=bioforms.walking.leg_cannot_reach
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALegThatCannotReachIsSaid(t *testing.T) {
	made := going(t, `{path: [[0, 0, 0, 0]], acts: [{act: stretch, at: 1, for: 4}]}`, nil)
	faults, err := made.Faults()
	if err != nil {
		t.Fatal(err)
	}
	said := map[string]Fault{}
	for _, fault := range faults {
		said[fault.Code] = fault
	}
	for _, code := range []string{FaultReach, FaultSlide} {
		one, found := said[code]
		if !found {
			t.Fatalf("no %s among %v", code, faults)
		}
		if one.From < 1 || one.Amount <= 0 || !strings.Contains(one.Hint, "s: ") {
			t.Errorf("%s says %+v", code, one)
		}
	}
}

// TestAWalkIsReadInAnyOrder
//
//	tests: Walk.At
//	behaviour: a moment is the same asked for first or last, and the same walk made twice is one walk
//	ft:id=bioforms.walking.any_order
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAWalkIsReadInAnyOrder(t *testing.T) {
	one, other := going(t, corner, nil), going(t, corner, nil)
	for _, at := range []float64{4, 2.31, 0, 3.3} {
		if _, err := one.At(at); err != nil {
			t.Fatal(err)
		}
	}
	a, err := one.At(2.31)
	if err != nil {
		t.Fatal(err)
	}
	b, err := other.At(2.31)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Turns) != len(b.Turns) || a.Place != b.Place || a.Raised != b.Raised {
		t.Fatal("the same moment is two")
	}
	for i := range a.Turns {
		if a.Turns[i] != b.Turns[i] {
			t.Errorf("%v and %v", a.Turns[i], b.Turns[i])
		}
	}
}

// TestSettingOffAFootIsNotFlungTooFar
//
//	tests: Walk.staysAt, Walk.lifts, Walk.Faults
//	behaviour: going from a stand to a scamper within a second leaves no foot out of reach, sliding or afloat
//	ft:id=bioforms.walking.sets_off
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestSettingOffAFootIsNotFlungTooFar(t *testing.T) {
	made := going(t, `{path: [[0, 0, 0, 0], [0.9, 0, 0, 0], [1, 0, 0, 0],
  [1.3, 0.17, 0, 0], [1.65, 0.76, 0, 0], [2, 1.7, 0, 0], [3, 4.5, 0, 0]]}`, nil)
	faults, err := made.Faults()
	if err != nil {
		t.Fatal(err)
	}
	for _, fault := range faults {
		t.Errorf("%s at %.2f s: %s", fault.Code, fault.Most, fault.Said)
	}
}

// TestFeetGoOverASill
//
//	tests: Walk.clear, Walk.lift, course.meets
//	behaviour: no foot lands on a sill, and every foot that crosses it is above it all the way across
//	ft:id=bioforms.walking.over_a_sill
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestFeetGoOverASill(t *testing.T) {
	made := going(t, overSill, nil)
	if len(made.sills) != 1 {
		t.Fatalf("%d sills on the way", len(made.sills))
	}
	over := map[Foot]bool{}
	for at := 0.; at < 5; at += 1. / 240 {
		for foot := range feet {
			toes, err := made.ToesAt(foot, at)
			if err != nil {
				t.Fatal(err)
			}
			if toes.X < 1.75 || toes.X > 1.85 {
				continue
			}
			over[foot] = true
			if toes.Y < .1 {
				t.Fatalf("at %.2f s the %v is %.0f mm up over the sill", at, foot,
					1000*toes.Y)
			}
		}
	}
	if len(over) != int(feet) {
		t.Errorf("only %d feet went over", len(over))
	}
}

// TestABodyClearsASillHoweverItComesToIt
//
//	tests: Walk.lands, Walk.hop, Walk.Solids, Sill.into
//	behaviour: at eight points of a scamper stride the body clears a sill with no fault and no part inside it
//	ft:id=bioforms.walking.clears_a_sill
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABodyClearsASillHoweverItComesToIt(t *testing.T) {
	for part := range 8 {
		at := 2 + .08*float64(part)
		made := going(t, fmt.Sprintf(`{path: [[0, 0, 0, 0], [2, 5, 0, 0]],
  sills: [{name: the sill, from: [%[1]g, 0, 1], to: [%[1]g, 0, -1], high: 0.1, deep: 0.15}]}`,
			at), nil)
		faults, err := made.Faults()
		if err != nil {
			t.Fatal(err)
		}
		into, err := made.Solids()
		if err != nil {
			t.Fatal(err)
		}
		for _, fault := range append(faults, into...) {
			t.Errorf("a sill at %.2f m: %s at %.2f s: %s", at, fault.Code,
				fault.Most, fault.Said)
		}
	}
}

// TestALowBodyIsInTheSill is the anti-test: a box that lies in the way of a
// belly.
//
//	tests: Sill.into, Walk.Solids, Walk.throughSolids
//	behaviour: a sill as high as the body is reported by name with its depth, and balls clear of it are not in it
//	ft:id=bioforms.walking.into_a_sill
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALowBodyIsInTheSill(t *testing.T) {
	made := going(t, `{path: [[0, 0, 0, 0], [2, 2, 0, 0]],
  sills: [{name: the wall, from: [1, 0, 1], to: [1, 0, -1], high: 0.4, deep: 0.1}]}`, nil)
	into, err := made.Solids()
	if err != nil {
		t.Fatal(err)
	}
	if len(into) != 1 || into[0].Code != FaultThrough || into[0].Amount < .05 ||
		!strings.Contains(into[0].Said+into[0].Hint, "the wall") {
		t.Errorf("through a wall it says %+v", into)
	}
	wall := made.spec.Sills[0]
	for _, at := range []maths.Vec{maths.V(1, .5, 0), maths.V(.8, .1, 0),
		maths.V(1, .1, 1.2)} {
		if deep := wall.into(way.Ball{At: at, Radius: .05}); deep > 0 {
			t.Errorf("a ball at %v is %.2f m in the wall", at, deep)
		}
	}
}

// TestTouchesAreWhenClawsMeetTheGround
//
//	tests: Walk.Touches
//	behaviour: touches come in order as feet land, and at a trot each fore foot lands with the hind across from it
//	ft:id=bioforms.walking.touches
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTouchesAreWhenClawsMeetTheGround(t *testing.T) {
	made := going(t, corner, nil)
	touches := made.Touches()
	if len(touches) < 25 {
		t.Fatalf("only %d touches in three seconds of trot", len(touches))
	}
	across := map[Foot]Foot{LeftFore: RightHind, RightFore: LeftHind}
	for i, one := range touches {
		if i > 0 && one.At < touches[i-1].At {
			t.Errorf("touch %d comes before the last", i)
		}
		const soon = .006
		if made.foot(one.Foot, one.At-soon).Down() || !made.foot(one.Foot, one.At+soon).Down() {
			t.Errorf("the %v does not land at %.3f s", one.Foot, one.At)
		}
		if !(one.Hard > 0 && one.Hard <= 1) {
			t.Errorf("a touch as hard as %v", one.Hard)
		}
		other, fore := across[one.Foot]
		if !fore || one.At > 2.5 || one.At < .2 {
			continue
		}
		least := math.Inf(1)
		for _, two := range touches {
			if two.Foot == other {
				least = math.Min(least, math.Abs(two.At-one.At))
			}
		}
		if least > .05 {
			t.Errorf("the %v lands %.3f s from the %v", one.Foot, least, other)
		}
	}
}

// TestOneWhoFollowsIsBehindAndNotInStep
//
//	tests: course.trail, Meets
//	behaviour: a follower stays on the leader's ground, never closer than its gap, never going back or in step
//	ft:id=bioforms.walking.follows
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestOneWhoFollowsIsBehindAndNotInStep(t *testing.T) {
	first := going(t, corner, nil)
	second := going(t, `{seed: 8, after: {who: first, by: 0.2, gap: 0.5},
  temper: {step: 1.08}}`, first)
	last := math.Inf(-1)
	for at := 0.; at < 5; at += .05 {
		a, b := first.course.at(at), second.course.at(at)
		if behind := a.along - b.along; behind < .5 {
			t.Errorf("at %.2f s it is only %.2f m behind", at, behind)
		}
		if b.along < last {
			t.Errorf("at %.2f s it went back", at)
		}
		last = b.along
		if on := first.course.ground(b.along).place; on.Sub(second.course.spot(b.along).place).Len() > 1e-9 {
			t.Errorf("at %.2f s it is off the first one's ground", at)
		}
	}
	met, err := Meets("first", first, second, "second")
	if err != nil {
		t.Fatal(err)
	}
	for _, fault := range met {
		t.Errorf("%s: %s", fault.Code, fault.Said)
	}
}

// TestTwoInStepAreSaid is the anti-test: two that go alike, one in the other.
//
//	tests: Meets
//	behaviour: the same walk twice is told as two animals in step and in one another
//	anti-test of: TestOneWhoFollowsIsBehindAndNotInStep
//	ft:id=bioforms.walking.in_step
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTwoInStepAreSaid(t *testing.T) {
	met, err := Meets("one", going(t, corner, nil), going(t, corner, nil), "other")
	if err != nil {
		t.Fatal(err)
	}
	if len(met) != 2 || met[0].Code != FaultClose || met[1].Code != FaultInStep {
		t.Errorf("two in one place and in step are %+v", met)
	}
}

// TestPosturesAreTakenUp
//
//	tests: Walk.posture, Walk.nosed
//	behaviour: sitting drops the hips with no foot fault, and sniffing puts the nose at the height the book gives
//	ft:id=bioforms.walking.postures
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestPosturesAreTakenUp(t *testing.T) {
	made := going(t, `{path: [[0, 0, 0, 0]], acts: [{act: sit, at: 1, for: 4},
  {act: sniff, at: 7, for: 2}]}`, nil)
	stands, err := made.held(.5)
	if err != nil {
		t.Fatal(err)
	}
	sits, err := made.held(3)
	if err != nil {
		t.Fatal(err)
	}
	if fell := stands.raised - sits.raised; math.Abs(fell-.6) > .01 {
		t.Errorf("sitting, its hips are %.2f lower", fell)
	}
	sniffs, err := made.held(8)
	if err != nil {
		t.Fatal(err)
	}
	skull, err := sniffs.bones.On(head, true)
	if err != nil {
		t.Fatal(err)
	}
	if nose := skull.Frame.Apply(maths.V(.72, 1.22, 0)).Y; math.Abs(nose-.05) > .005 {
		t.Errorf("its nose is %.3f up", nose)
	}
	faults, err := made.Faults()
	if err != nil {
		t.Fatal(err)
	}
	for _, fault := range faults {
		t.Errorf("%s at %.2f s: %s", fault.Code, fault.Most, fault.Said)
	}
}

// TestEyesShutAsItShakesItself
//
//	tests: Walk.lids, Walk.Shakes, Walk.At
//	behaviour: eyes shut for a shake and an asked blink, blink by themselves and stay open nearly all the time
//	ft:id=bioforms.walking.eyes_shut
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEyesShutAsItShakesItself(t *testing.T) {
	made := going(t, `{path: [[0, 0, 0, 0]],
  acts: [{act: shake, at: 20, for: 1}, {act: blink, at: 23, for: 0.3}]}`, nil)
	for _, at := range []float64{20.1, 20.9, 23.1} {
		now, err := made.At(at)
		if err != nil {
			t.Fatal(err)
		}
		if now.Lids < 1 {
			t.Errorf("at %g s its eyes are only %.2f shut", at, now.Lids)
		}
	}
	want := []way.Span{{From: 20, To: 21}}
	if told := made.Shakes(); !slices.Equal(told, want) {
		t.Errorf("it tells its shakes as %v and not %v", told, want)
	}
	const step = .01 // seconds
	most, open, looks := 0., 0, 0
	for at := 0.; at < 10; at += step {
		shut := made.lids(at)
		most, looks = math.Max(most, shut), looks+1
		if shut < .5 {
			open++
		}
	}
	if most < 1 || open*10 < looks*9 {
		t.Errorf("by itself it shuts them %.2f and has them open %d of %d looks",
			most, open, looks)
	}
}

// TestEarsComeAfterTheHead
//
//	tests: Walk.follow, Spring.after
//	behaviour: ears stay still on a still head, are thrown by a shake, swing on after it and then come to rest
//	ft:id=bioforms.walking.ears_follow
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEarsComeAfterTheHead(t *testing.T) {
	made := going(t, `{path: [[0, 0, 0, 0]], acts: [{act: shake, at: 1, for: 1}]}`, nil)
	most := func(from, to float64) float64 {
		most := 0.
		for at := from; at < to; at += .01 {
			most = math.Max(most, math.Abs(made.trailingAt(at)[softRight].side))
		}
		return most
	}
	if still := most(0, .95); still > .5 {
		t.Errorf("on a still head an ear goes %.1f degrees", still)
	}
	thrown, after := most(1, 2), most(2.02, 2.15)
	if thrown < 10 || after < thrown/50 {
		t.Errorf("a shake throws an ear %.1f degrees, and it goes %.2f after",
			thrown, after)
	}
	if rests := most(3.5, 4); rests > .5 {
		t.Errorf("long after it still goes %.2f degrees", rests)
	}
}

// TestASkidGoesOnFeetThatDoNotStep
//
//	tests: Walk.slide, Walk.laid, Walk.Scrapes
//	behaviour: in a skid all four feet stay down, travel with the animal, scrape, and raise no fault
//	ft:id=bioforms.walking.skids
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASkidGoesOnFeetThatDoNotStep(t *testing.T) {
	made := going(t, `{path: [[0, 0, 0, 0], [2, 4, 0, 0]],
  acts: [{act: skid, at: 0.9, for: 0.6, turn: 20}]}`, nil)
	// a foot in the air as it begins has a stride, .28 s, to come down in
	early, err := made.At(1.18)
	if err != nil {
		t.Fatal(err)
	}
	late, err := made.At(1.3)
	if err != nil {
		t.Fatal(err)
	}
	for foot := range feet {
		if !early.Feet[foot].Down() || !late.Feet[foot].Down() {
			t.Errorf("the %v is up in a skid", foot)
		}
		if gone := late.Feet[foot].At.X - early.Feet[foot].At.X; math.Abs(gone-.24) > .02 {
			t.Errorf("the %v goes %.2f m of .24", foot, gone)
		}
	}
	nose := late.Place.Orientation.Out(maths.XAxis)
	if turned := math.Atan2(-nose.Z, nose.X) / maths.Degree; math.Abs(turned-20) > 1 {
		t.Errorf("it is turned %.1f degrees", turned)
	}
	scraped := map[Foot]bool{}
	for _, one := range made.Scrapes() {
		scraped[one.Foot] = one.Hard > .3 && one.Until > one.At
	}
	if len(scraped) != int(feet) {
		t.Errorf("only %d feet scrape", len(scraped))
	}
	faults, err := made.Faults()
	if err != nil {
		t.Fatal(err)
	}
	for _, fault := range faults {
		t.Errorf("%s at %.2f s: %s", fault.Code, fault.Most, fault.Said)
	}
}

// TestFeetThatStepDoNotScrape is the anti-test.
//
//	tests: Walk.Scrapes
//	behaviour: a trot round a corner to a stop has no scrape in it
//	anti-test of: TestASkidGoesOnFeetThatDoNotStep
//	ft:id=bioforms.walking.no_scrape
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestFeetThatStepDoNotScrape(t *testing.T) {
	if found := going(t, corner, nil).Scrapes(); len(found) > 0 {
		t.Errorf("%d scrapes, the first %+v", len(found), found[0])
	}
}

// TestAVialKnocksWhenItIsShaken
//
//	tests: Walk.hang, swinging.stopped, Walk.Knocks
//	behaviour: a vial hangs straight on a still animal and knocks in order when shaken, without leaving its ring
//	ft:id=bioforms.walking.vial_knocks
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAVialKnocksWhenItIsShaken(t *testing.T) {
	made := going(t, `{path: [[0, 0, 0, 0]], acts: [{act: shake, at: 2, for: 1}]}`, nil)
	still, err := made.At(1.9)
	if err != nil {
		t.Fatal(err)
	}
	if low := -still.Charm.Thing.Y; low < .995 {
		t.Errorf("still, the vial hangs %.3f down", low)
	}
	knocks := made.Knocks()
	if len(knocks) < 5 {
		t.Fatalf("only %d knocks in a shake", len(knocks))
	}
	for i, one := range knocks {
		if one.At < 2 || one.At > 3.5 || !(one.Hard > 0 && one.Hard <= 1) ||
			(one.On != StrikesRing && one.On != StrikesPlate) {
			t.Errorf("knock %d is %+v", i, one)
		}
		if i > 0 && one.At-knocks[i-1].At < knockApart {
			t.Errorf("knock %d comes %.3f s after the last", i, one.At-knocks[i-1].At)
		}
	}
	for _, hung := range made.hangs {
		if hung.Ring.Dot(hung.Thing) < math.Cos(21*maths.Degree) {
			t.Fatalf("the vial is through its ring: %+v", hung)
		}
	}
}

// TestACharmThatCannotHangIsRefused is the anti-test.
//
//	tests: Charm.Checked
//	behaviour: a charm with no ring, no way out of the neck or a full bounce is refused
//	anti-test of: TestAVialKnocksWhenItIsShaken
//	ft:id=bioforms.walking.charm_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestACharmThatCannotHangIsRefused(t *testing.T) {
	good := Charm{On: neckHigh, Out: [3]float64{1, 0, 0}, Ring: .04, Long: .08,
		Clear: 20, Plate: 60, Bounce: .5}
	if err := good.Checked(); err != nil {
		t.Fatal(err)
	}
	noRing, noWay, lively := good, good, good
	noRing.Ring, noWay.Out, lively.Bounce = 0, [3]float64{}, 1
	for _, one := range []Charm{noRing, noWay, lively} {
		if one.Checked() == nil {
			t.Errorf("%+v hangs", one)
		}
	}
}

// TestWalksThatCannotBeAreRefused is the anti-test of every way above.
//
//	tests: Spec.Check, New
//	behaviour: walks that are incomplete, contradictory or out of range are each refused with a named reason
//	anti-test of: TestAWalkIsReadInAnyOrder
//	ft:id=bioforms.walking.refusals
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestWalksThatCannotBeAreRefused(t *testing.T) {
	const spot = "path: [[0, 0, 0, 0]]"
	for walk, want := range map[string]string{
		"{seed: 1}":                                                          "one of them",
		"{" + spot + ", after: {who: x}}":                                    "one of them",
		"{path: [[1, 0, 0, 0], [1, 1, 0, 0]]}":                               "must come after",
		"{legs: [{for: 1}]}":                                                 "legs need a from",
		"{from: {at: [0, 0, 0]}, legs: [{for: 1, turn: 9}]}":                 "turns by walking",
		"{" + spot + ", acts: [{act: fly, at: 1}]}":                          "no act \"fly\"",
		"{" + spot + ", acts: [{act: shake, at: 1, turn: 5}]}":               "does not take",
		"{" + spot + ", sills: [{name: s, from: [0, 0, 0], to: [1, 0, 0]}]}": "sill 1",
		"{" + spot + ", clear-of: [{name: s}]}":                              "clear-of 1",
		"{" + spot + ", temper: {step: 0}}":                                  "step",
		"{" + spot + ", temper: {looks: 200}}":                               "looks",
		"{after: {who: nobody}}":                                             "nobody",
	} {
		_, err := beast(t, walk, nil)
		if !errors.Is(err, ErrWalk) || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", walk, err, want)
		}
	}
}
