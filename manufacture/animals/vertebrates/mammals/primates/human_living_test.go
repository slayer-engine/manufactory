// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package primates

import (
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
)

// awake is an adult with living eyes, at their reference.
func awake(t *testing.T) *Human {
	t.Helper()
	human, err := NewHuman(AdultMaleHuman().WithLivingEyes(LivingEyes{Wet: 1}))
	if err != nil {
		t.Fatal(err)
	}
	return human
}

// upperLid is how high the middle of the left upper lid stands in a pose.
func upperLid(t *testing.T, human *Human, pose skeleton.Pose) float64 {
	t.Helper()
	posed, err := human.Pose(pose)
	if err != nil {
		t.Fatal(err)
	}
	high := math.Inf(-1)
	for _, index := range human.lidRings[0].inner {
		high = max(high, posed.points[index].Y)
	}
	return high
}

// TestTheUpperLidGoesUpWithTheGaze
//
//	tests: Human.LookAt, Human.moveLids, HumanSpec.WithLivingEyes, eyeOrbit.livingLids
//	behaviour: an adult who looks up lifts the upper lid with the eye
//	ft:id=manufacture.primates.living.the_upper_lid_goes_up_with_the_gaze
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheUpperLidGoesUpWithTheGaze(t *testing.T) {
	human := awake(t)
	up, err := human.LookAt(skeleton.Pose{}, maths.V(0, 6, 8))
	if err != nil {
		t.Fatal(err)
	}
	const least = .0015 // metres; a lid lifts two or three millimetres
	if lift := upperLid(t, human, up) - upperLid(t, human, skeleton.Pose{}); lift < least {
		t.Fatalf("the lid lifts %.5f m", lift)
	}
}

// TestAShutLidComesDown
//
//	tests: Human.moveLids
//	behaviour: turning the eyelids shuts the upper lid
//	anti-test of: TestTheUpperLidGoesUpWithTheGaze
//	ft:id=manufacture.primates.living.a_shut_lid_comes_down
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAShutLidComesDown(t *testing.T) {
	human := awake(t)
	shut := skeleton.Pose{}.With(lidsBone, skeleton.NewTurn(maths.XAxis, .30))
	if drop := upperLid(t, human, skeleton.Pose{}) - upperLid(t, human, shut); drop < .002 {
		t.Fatalf("the lid comes down %.5f m", drop)
	}
}

// TestTheEyesDrawTogetherOnANearThing
//
//	tests: Human.LookAt
//	behaviour: the ways the two eyes face meet at the point looked at
//	ft:id=manufacture.primates.living.the_eyes_draw_together_on_a_near_thing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheEyesDrawTogetherOnANearThing(t *testing.T) {
	human := awake(t)
	at := maths.V(.05, 1.62, .60)
	aimed, err := human.LookAt(skeleton.Pose{}, at)
	if err != nil {
		t.Fatal(err)
	}
	pose, err := human.Pose(aimed)
	if err != nil {
		t.Fatal(err)
	}
	for i, side := range humanSides {
		way := facing(pose.bones, side.name(eyeBone))
		to := at.Sub(pose.eyeCentre(i)).Unit()
		if way.Dot(to) < 1-1e-9 {
			t.Errorf("the %s eye faces %v, wants %v", side.prefix, way, to)
		}
	}
}

// TestAPlainAdultHasNoLivingFace
//
//	tests: HumanSpec.WithLivingEyes, Human.LookAt
//	behaviour: an adult who does not ask has no face bones and cannot be aimed
//	anti-test of: TestTheEyesDrawTogetherOnANearThing
//	ft:id=manufacture.primates.living.a_plain_adult_has_no_living_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAPlainAdultHasNoLivingFace(t *testing.T) {
	human, err := NewHuman(AdultMaleHuman())
	if err != nil {
		t.Fatal(err)
	}
	if _, found := human.RestSkeleton().Find(lidsBone); found {
		t.Error("a plain adult has eyelids to turn")
	}
	if _, err := human.LookAt(skeleton.Pose{}, maths.V(0, 1.6, 3)); err == nil {
		t.Error("a plain adult was aimed")
	}
}

// TestTheLidRestsOnTheEye
//
//	tests: lidShape.inner, eyeOrbit.livingLids
//	behaviour: the lid's inner edge is within half a millimetre of the globe,
//	  between the corners
//	ft:id=manufacture.primates.living.the_lid_rests_on_the_eye
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheLidRestsOnTheEye(t *testing.T) {
	shape := newLidShape(LivingEyes{Lid: lidReference})
	centre := humanSides[0].orbit().centre
	for degrees := 45; degrees <= 135; degrees += 5 {
		for _, turn := range [2]float64{0, math.Pi} {
			from := shape.inner(float64(degrees)*math.Pi/180 + turn).Sub(centre)
			front := globeFront(math.Hypot(from.X, from.Y/globeHeight), radialGlobe)
			if gap := from.Z - front; gap < 0 || gap > .0005 {
				t.Errorf("at %d degrees the lid is %.5f m off the eye", degrees, gap)
			}
		}
	}
}
