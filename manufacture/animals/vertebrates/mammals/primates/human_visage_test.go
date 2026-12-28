// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package primates

import (
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/hair"
	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/bioforms/visage"
	"github.com/slayer-engine/scrith/maths"
)

// headed is an adult with living eyes who wears a visage.
func headed(t *testing.T, who visage.Person) *Human {
	t.Helper()
	human, err := NewHuman(AdultMaleHuman().
		WithLivingEyes(LivingEyes{Wet: 1}).WithVisage(who))
	if err != nil {
		t.Fatal(err)
	}
	return human
}

// doing is where an adult's skin is with the face doing something.
func doing(t *testing.T, human *Human, face visage.Expression) []maths.Vec {
	t.Helper()
	pose, err := WithFace(skeleton.Pose{}, face)
	if err != nil {
		t.Fatal(err)
	}
	posed, err := human.Pose(pose)
	if err != nil {
		t.Fatal(err)
	}
	return posed.points
}

// openEdges counts the edges of a skin above a height that have no face on
// their other side.
func openEdges(human *Human, above float64) int {
	seen := map[[2]int]int{}
	for _, face := range human.faces {
		for corner := range face {
			seen[[2]int{face[corner], face[(corner+1)%3]}]++
		}
	}
	open := 0
	for ends := range seen {
		if seen[[2]int{ends[1], ends[0]}] == 0 &&
			human.points[ends[0]].Y > above {
			open++
		}
	}
	return open
}

// TestAVisageIsJoinedToItsBody
//
//	tests: HumanSpec.WithVisage, humanMesh.zip
//	behaviour: from the shoulders up the skin has a face on both sides of
//	  every edge, across the seam in the neck too, whoever's head it is
//	ft:id=manufacture.primates.visage.a_visage_is_joined_to_its_body
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAVisageIsJoinedToItsBody(t *testing.T) {
	const shoulders = 1.36 // metres up
	for _, who := range []visage.Person{{}, {Man: 1,
		Numbers: map[string]float64{"neck-round": 140, "head-length": 215}}} {
		human := headed(t, who)
		if open := openEdges(human, shoulders); open != 0 {
			t.Errorf("man %g: %d edges are open", who.Man, open)
		}
	}
}

// TestTheChartHasItsPlacesOnAVisage
//
//	tests: visagePlaces.known, humanAnatomy.onChart
//	behaviour: the tip of the nose, the chin, the brow and the ear of a visage
//	  lie in the paint chart where the reference has them
//	ft:id=manufacture.primates.visage.the_chart_has_its_places_on_a_visage
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheChartHasItsPlacesOnAVisage(t *testing.T) {
	human := headed(t, visage.Person{Man: .5})
	marks := human.worn.head.Landmarks()
	near := func(name string) maths.Vec {
		at, best := fromVisage(marks[name]), 0
		for i := range human.points {
			if human.points[i].Sub(at).Len() < human.points[best].Sub(at).Len() {
				best = i
			}
		}
		return human.chart[best].Sub(maths.V(0, eyeHeight, 0)).Scale(1 / millimetre)
	}
	const slack = 3.5 // millimetres
	for name, wanted := range map[string][2]float64{"nose-tip": {0, -24.5},
		"chin-front": {0, -66}, "left-brow-peak": {34, 21.3},
		"right-brow-peak": {-34, 21.3}, "left-cheekbone": {47.5, -13}} {
		got := near(name)
		if far := math.Hypot(got.X-wanted[0], got.Y-wanted[1]); far > slack {
			t.Errorf("%s lies at %.1f, %.1f and not at %v", name, got.X, got.Y,
				wanted)
		}
	}
}

// TestAFaceIsMovedAndNeverMadeAgain
//
//	tests: WithFace, Human.moveFace
//	behaviour: a smile moves the mouth's corners and leaves the body and the
//	  crown where they were, and a face that stops is the face at rest
//	ft:id=manufacture.primates.visage.a_face_is_moved_and_never_made_again
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAFaceIsMovedAndNeverMadeAgain(t *testing.T) {
	human := headed(t, visage.Person{})
	rest := doing(t, human, visage.Expression{})
	smile := doing(t, human, visage.Expression{
		Actions: map[string]float64{"smile": 1}})
	if len(smile) != len(rest) {
		t.Fatalf("%d points smile, and %d are at rest", len(smile), len(rest))
	}
	most, where := 0.0, maths.Vec{}
	for i, at := range rest {
		far := smile[i].Sub(at).Len()
		if far > most {
			most, where = far, at
		}
		if (at.Y < headBase || at.Y > 1.70) && far > 1e-9 {
			t.Fatalf("a smile moves %v by %g m", at, far)
		}
	}
	if most < .006 || most > .030 {
		t.Errorf("the smile goes %.4f m, at %v", most, where)
	}
	still := doing(t, human, visage.Expression{
		Actions: map[string]float64{"smile": 0}})
	for i, at := range rest {
		if still[i] != at {
			t.Fatalf("point %d has not come back", i)
		}
	}
}

// lidGaps are how far the back of each lid's edge stands off its eye, in
// millimetres, round both openings, with both eyes as LookAt aims them.
func lidGaps(t *testing.T, human *Human, at maths.Vec) []float64 {
	t.Helper()
	aimed, err := human.LookAt(skeleton.Pose{}, at)
	if err != nil {
		t.Fatal(err)
	}
	pose, err := human.Pose(aimed)
	if err != nil {
		t.Fatal(err)
	}
	head, _ := pose.Frame("head")
	var gaps []float64
	for side, rings := range human.lidRings {
		gaze := facing(pose.bones, humanSides[side].name(eyeBone))
		for _, index := range rings.inner {
			off := pose.points[index].Sub(pose.eyeCentre(side))
			off = maths.V(off.Dot(head.Direction(maths.XAxis)),
				off.Dot(head.Direction(maths.YAxis))/globeHeight,
				off.Dot(head.Direction(maths.ZAxis)))
			globe := radialGlobe(max(0, off.Unit().Dot(gaze)))
			gaps = append(gaps, (off.Len()-globe)/millimetre)
		}
	}
	return gaps
}

// farthestApart is the most that two lists of as many numbers differ by.
func farthestApart(some, others []float64) float64 {
	most := 0.0
	for i, one := range some {
		most = max(most, math.Abs(one-others[i]))
	}
	return most
}

// lidSlack is how much closer or looser a lid may lie on an eye that stands
// elsewhere than on one at its usual place, in millimetres.
const lidSlack = .35

// TestLidsLieOnTheEyesWhereverTheyStand
//
//	tests: orbitsOf, Human.LookAt, Human.moveLids
//	behaviour: eyes set wide, close, deep, far forward, or one unlike the
//	  other stand where the visage says, and the lids lie on them as on the
//	  usual ones, ahead and looking at a thing that is near
//	ft:id=manufacture.primates.visage.lids_lie_on_the_eyes_wherever_they_stand
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestLidsLieOnTheEyesWhereverTheyStand(t *testing.T) {
	ahead, near := maths.V(0, 1.586, 30), maths.V(.04, 1.62, .50)
	usual := headed(t, visage.Person{})
	// the corners go as far as the pupils: one that is further from its eye
	// lies further back, as it should
	for name, who := range map[string]visage.Person{
		"wide and deep": {Numbers: map[string]float64{"pupils": eyesApart + 5,
			"inner-corners": 36.8, "outer-corners": 93, "eye-depth": -3}},
		"close and forward": {Numbers: map[string]float64{
			"pupils": eyesApart - 6, "inner-corners": 25.8,
			"outer-corners": 82, "eye-depth": 3}},
		"unlike": {Left: map[string]float64{"eye-depth": -1}},
	} {
		human := headed(t, who)
		for side, eye := range human.worn.head.Eyes() {
			if far := human.eyeRest(side).Sub(human.spec.point(
				fromVisage(eye.Middle))).Len(); far > 1e-9 {
				t.Errorf("%s: eye %d is %g m from its own lids", name, side, far)
			}
		}
		for _, at := range [...]maths.Vec{ahead, near} {
			if far := farthestApart(lidGaps(t, human, at),
				lidGaps(t, usual, at)); far > lidSlack {
				t.Errorf("%s, looking at %v: a lid lies %.2f mm otherwise",
					name, at, far)
			}
		}
	}
}

// TestAnEyeLeftBehindIsFound
//
//	tests: lidGaps
//	behaviour: eyes that stay at the usual place, under lids that have moved,
//	  are found out
//	anti-test of: TestLidsLieOnTheEyesWhereverTheyStand
//	ft:id=manufacture.primates.visage.an_eye_left_behind_is_found
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAnEyeLeftBehindIsFound(t *testing.T) {
	ahead := maths.V(0, 1.586, 30)
	usual := lidGaps(t, headed(t, visage.Person{}), ahead)
	for name, value := range map[string]float64{"pupils": 66, "eye-depth": -2} {
		human := headed(t, visage.Person{Numbers: map[string]float64{name: value}})
		human.orbits = orbitsOf(nil)
		if far := farthestApart(lidGaps(t, human, ahead), usual); far < 2*lidSlack {
			t.Errorf("%s %g: a lid lies only %.2f mm otherwise", name, value, far)
		}
	}
}

// TestAHeadNobodyCanWearIsRefused
//
//	tests: HumanSpec.WithVisage, WithFace
//	behaviour: a visage without living eyes, one with a number nobody has, and
//	  a face that does what no face does are all refused, and an adult without
//	  a visage has no face to move
//	anti-test of: TestAVisageIsJoinedToItsBody
//	ft:id=manufacture.primates.visage.a_head_nobody_can_wear_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAHeadNobodyCanWearIsRefused(t *testing.T) {
	if err := AdultMaleHuman().WithVisage(visage.Person{}).Validate(); err == nil {
		t.Error("a visage was taken without living eyes")
	}
	open := AdultMaleHuman().WithLivingEyes(LivingEyes{})
	for name, value := range map[string]float64{"pupils": 20, "horns": 1,
		"nose-length": 300} {
		who := visage.Person{Numbers: map[string]float64{name: value}}
		if err := open.WithVisage(who).Validate(); err == nil {
			t.Errorf("a visage was taken with %s %g", name, value)
		}
	}
	for _, face := range []visage.Expression{{Look: [2]float64{5, 0}},
		{Actions: map[string]float64{"sneer": 1}},
		{Left: map[string]float64{"smile": 3}}} {
		if _, err := WithFace(skeleton.Pose{}, face); err == nil {
			t.Errorf("%+v was done", face)
		}
	}
	pose, err := WithFace(skeleton.Pose{}, visage.Expression{
		Actions: map[string]float64{"smile": 1}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := awake(t).Pose(pose); err == nil {
		t.Error("an adult without a visage smiled")
	}
}

// TestABeardHangsFromItsOwnChin
//
//	tests: Beard.strand
//	behaviour: on a visage, whose chin faces ahead, the chin's hairs lie down
//	  over it, and on the reference, whose chin slopes away, they stand off it
//	ft:id=manufacture.primates.visage.a_beard_hangs_from_its_own_chin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABeardHangsFromItsOwnChin(t *testing.T) {
	// a root on the front of the chin, where the chart's own skin slopes away
	site := hair.Site{Chart: maths.V(.004, eyeHeight-.066, .09),
		ChartNormal: maths.V(0, -.7, .7), Normal: maths.V(0, 0, 1)}
	locks := hair.Clumps{Seed: 1, Spacing: beardLockSpacing}
	beard := Beard{Length: .06, Radius: .00006}
	if lift := beard.strand(site, locks).RootLift; lift < 1 {
		t.Errorf("under the reference's chin a hair stands only %.2f off", lift)
	}
	beard.chinned = true
	if lift := beard.strand(site, locks).RootLift; lift > .6 {
		t.Errorf("on a visage's chin a hair stands %.2f off", lift)
	}
}
