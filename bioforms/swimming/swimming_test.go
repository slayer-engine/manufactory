// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package swimming_test

import (
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/bioforms/swimming"
	"github.com/slayer-engine/scrith/maths"
)

// The plain body these tests swim: two metres of twelve bones and a skull.
const (
	bodyLong  = 2.0
	bodySnout = .9
	bodyBones = 12
	bodyStep  = .125 // metres of a bone
	boneFlex  = .16  // radians a joint gives
)

// plainBody is that body and its bones.
func plainBody(test *testing.T) (*skeleton.Skeleton, swimming.Body) {
	test.Helper()
	bones := skeleton.New()
	add := func(name, parent string, from, to float64) {
		if err := bones.Add(name, parent, maths.V(from, 0, 0),
			maths.V(to, 0, 0), .05, .05); err != nil {
			test.Fatal(err)
		}
	}
	add("skull", "", .5, .8)
	body := swimming.Body{Length: bodyLong, Snout: bodySnout,
		Blowhole: maths.V(.6, .2, 0), Hinge: -.95,
		Back: []swimming.Joint{{Bone: "skull", X: .5}}}
	parent := "skull"
	for i := range bodyBones {
		name, from := fmt.Sprintf("back-%d", i), .5-float64(i)*bodyStep
		add(name, parent, from, from-bodyStep)
		body.Back = append(body.Back, swimming.Joint{Bone: name, X: from,
			Flex: boneFlex, Bend: boneFlex})
		parent = name
	}
	for x := -.8; x <= .8; x += .2 {
		body.Rings = append(body.Rings, swimming.Ring{At: maths.V(x, 0, 0),
			Radius: .2})
	}
	return bones, body
}

// swum is a swim of the plain body.
func swum(test *testing.T, spec swimming.Spec) *swimming.Swim {
	test.Helper()
	bones, body := plainBody(test)
	made, err := swimming.New(bones, body, spec)
	if err != nil {
		test.Fatal(err)
	}
	return made
}

// straight is a way along x at a speed for ten seconds, two metres down.
func straight(speed float64) swimming.Spec {
	return swimming.Spec{Path: [][4]float64{{0, 0, -2, 0},
		{10, 10 * speed, -2, 0}}}
}

// codes is the codes of faults, in order.
func codes(faults []swimming.Fault) []string {
	var named []string
	for _, fault := range faults {
		named = append(named, fault.Code)
	}
	return named
}

// has is whether one of the faults has a code, and that every fault says
// what is wrong and what to do.
func has(test *testing.T, faults []swimming.Fault, code string) bool {
	test.Helper()
	found := false
	for _, fault := range faults {
		if fault.Said == "" || fault.Hint == "" || fault.Until < fault.From {
			test.Errorf("a fault that helps nobody: %+v", fault)
		}
		found = found || fault.Code == code
	}
	return found
}

// TestTheBeatFollowsTheSpeed
//
//	tests: Swim.At, Swim.Faults
//	behaviour: twice the speed is about twice the beats, in the measured range
//	ft:id=bioforms.swimming.the_beat_follows_the_speed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheBeatFollowsTheSpeed(test *testing.T) {
	slow, quick := swum(test, straight(3)), swum(test, straight(6))
	ratio := quick.At(5).Rate / slow.At(5).Rate
	if ratio < 1.6 || ratio > 2.1 {
		test.Errorf("twice the speed beats %.2f times as often", ratio)
	}
	if found := append(slow.Faults(), quick.Faults()...); len(found) > 0 {
		test.Errorf("a plain swim is found wrong: %v", codes(found))
	}
}

// TestABeatThatDoesNotFitIsSaid
//
//	tests: Swim.Faults
//	behaviour: a tail made to beat twice too often, or half as often, is said
//	ft:id=bioforms.swimming.a_beat_that_does_not_fit_is_said
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABeatThatDoesNotFitIsSaid(test *testing.T) {
	for _, beat := range []float64{.5, 2} {
		spec := straight(4)
		spec.Temper.Beat = &beat
		if !has(test, swum(test, spec).Faults(), swimming.FaultBeat) {
			test.Errorf("%g times the beats is not said", beat)
		}
	}
}

// leaping is a swim that leaves the water once, at two seconds.
func leaping() swimming.Spec {
	spec := swimming.Spec{Path: [][4]float64{{0, -10, -1.3, 0},
		{4, 14, -1.3, 0}}}
	spec.Acts = []swimming.Act{{Act: swimming.ActLeap, At: 2, Height: 1.2}}
	return spec
}

// TestALeapFallsAsAnythingFalls
//
//	tests: Swim.At, Swim.Faults
//	behaviour: a leap reaches its height and falls by gravity, and is not
//	found wrong
//	ft:id=bioforms.swimming.a_leap_falls_as_anything_falls
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALeapFallsAsAnythingFalls(test *testing.T) {
	made := swum(test, leaping())
	top, when := math.Inf(-1), 0.
	for at := 0.; at < 4; at += .01 {
		if high := made.At(at).Middle.Y; high > top {
			top, when = high, at
		}
	}
	if math.Abs(top-1.2) > .05 {
		test.Errorf("asked for 1.2 m, it rose %.2f", top)
	}
	const apart = .1
	falls := (made.At(when+apart).Middle.Y - 2*made.At(when).Middle.Y +
		made.At(when-apart).Middle.Y) / (apart * apart)
	if math.Abs(falls+swimming.Gravity) > .5 {
		test.Errorf("at its top it falls at %.2f m/s2", falls)
	}
	if found := made.Faults(); len(found) > 0 {
		test.Errorf("a true leap is found wrong: %v", codes(found))
	}
}

// TestAWayThroughTheAirIsSaid
//
//	tests: Swim.Faults
//	behaviour: a path drawn above the water by hand does not fall, and is said
//	ft:id=bioforms.swimming.a_way_through_the_air_is_said
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAWayThroughTheAirIsSaid(test *testing.T) {
	spec := swimming.Spec{Path: [][4]float64{{0, 0, -1, 0}, {1.5, 5, 1.5, 0},
		{3, 10, 1.5, 0}, {4.5, 15, -1, 0}}}
	if !has(test, swum(test, spec).Faults(), swimming.FaultFall) {
		test.Error("hanging in the air is not said")
	}
}

// TestABackGivesOnlyWhatItsJointsGive
//
//	tests: Swim.At, Swim.Faults
//	behaviour: no joint turns past what it gives however tight the turn, and
//	only the tight turn is said
//	ft:id=bioforms.swimming.a_back_gives_only_what_its_joints_give
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABackGivesOnlyWhatItsJointsGive(test *testing.T) {
	for _, turn := range []struct {
		degrees float64
		tight   bool
	}{{25, false}, {400, true}} {
		spec := swimming.Spec{From: &swimming.Start{Speed: 2.5,
			At: [3]float64{0, -3, 0}}, Legs: []swimming.Leg{
			{For: 1, Speed: 2.5, Depth: 3},
			{For: 2, Speed: 2.5, Depth: 3, Turn: turn.degrees}}}
		made := swum(test, spec)
		if said := has(test, made.Faults(), swimming.FaultBend); said != turn.tight {
			test.Errorf("a turn of %g degrees a second: said is %v",
				turn.degrees, said)
		}
		bones, body := plainBody(test)
		for at := 0.; at < 3; at += .1 {
			frames := bones.Frames(made.At(at).Pose)
			for i := 1; i < len(body.Back); i++ {
				one := frames[i-1].Direction(maths.XAxis)
				next := frames[i].Direction(maths.XAxis)
				bent := math.Acos(math.Min(one.Dot(next), 1))
				if bent > boneFlex*math.Sqrt2+1e-6 {
					test.Fatalf("joint %d bends %.3f, and gives %.3f", i, bent,
						boneFlex)
				}
			}
		}
	}
}

// TestARideHardlyBeats
//
//	tests: Swim.At
//	behaviour: pushed by a wave an animal all but stops beating, and swims
//	again after
//	ft:id=bioforms.swimming.a_ride_hardly_beats
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestARideHardlyBeats(test *testing.T) {
	spec := straight(8)
	spec.Acts = []swimming.Act{{Act: swimming.ActRide, At: 2, For: 4}}
	made := swum(test, spec)
	if work := made.At(4).Work; work > .15 {
		test.Errorf("riding, its tail works %.2f of a swim", work)
	}
	for _, at := range []float64{.5, 8.5} {
		if work := made.At(at).Work; work < .85 {
			test.Errorf("swimming at %g s, its tail works %.2f", at, work)
		}
	}
}

// TestARollGoesOverAndComesBack
//
//	tests: Swim.At
//	behaviour: half a roll lies belly up in its middle and is upright after
//	ft:id=bioforms.swimming.a_roll_goes_over_and_comes_back
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestARollGoesOverAndComesBack(test *testing.T) {
	spec := straight(3)
	spec.Acts = []swimming.Act{{Act: swimming.ActRoll, At: 3, For: 3, Turn: 180}}
	made := swum(test, spec)
	bones, _ := plainBody(test)
	up := func(at float64) float64 {
		middle, _ := bones.Find("back-4")
		return bones.Frames(made.At(at).Pose)[middle].Direction(maths.YAxis).Y
	}
	if over := up(4.5); over > -.9 {
		test.Errorf("in the middle of its roll its back points %.2f up", over)
	}
	for _, at := range []float64{2, 7} {
		if stands := up(at); stands < .9 {
			test.Errorf("at %g s its back points %.2f up", at, stands)
		}
	}
}

// TestEyesBlinkAndLook
//
//	tests: Swim.At
//	behaviour: an eye shuts when asked and by itself now and then, is open
//	most of the time, and narrows for a look and no longer
//	ft:id=bioforms.swimming.eyes_blink_and_look
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEyesBlinkAndLook(test *testing.T) {
	shutFor := func(spec swimming.Spec) (shares map[string]float64) {
		made, shares := swum(test, spec), map[string]float64{}
		for at := 0.; at < 10; at += .01 {
			switch lids := made.At(at).Lids; {
			case lids > .95:
				shares["shut"] += .001
			case lids > .4 && at > 4 && at < 5:
				shares["narrow"] += .001
			case lids == 0:
				shares["open"] += .001
			}
		}
		return shares
	}
	plain := shutFor(straight(3))
	if plain["shut"] == 0 || plain["shut"] > .05 || plain["open"] < .9 {
		test.Errorf("left alone, its eyes are %v", plain)
	}
	spec := straight(3)
	spec.Acts = []swimming.Act{{Act: swimming.ActBlink, At: 2, For: .5},
		{Act: swimming.ActLook, At: 4, For: 1, Turn: 20, Narrow: .5}}
	asked := shutFor(spec)
	if asked["shut"] < plain["shut"]+.045 || asked["narrow"] < .08 {
		test.Errorf("asked to blink and to look, its eyes are %v", asked)
	}
}

// TestASwimIsTheSameHoweverItIsAsked
//
//	tests: Swim.At
//	behaviour: a moment does not depend on what was asked before it, and
//	another seed is another swim
//	ft:id=bioforms.swimming.a_swim_is_the_same_however_it_is_asked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASwimIsTheSameHoweverItIsAsked(test *testing.T) {
	spec := straight(3)
	spec.Temper = swimming.Temper{Wander: .2, Looks: 30, Coasts: .4}
	one, two := swum(test, spec), swum(test, spec)
	for _, at := range []float64{7, 1, 4} {
		one.At(at)
	}
	if one.At(3).Middle != two.At(3).Middle || one.At(3).Rate != two.At(3).Rate {
		test.Error("a moment depends on what was asked before it")
	}
	spec.Seed = 9
	if swum(test, spec).At(3).Middle == two.At(3).Middle {
		test.Error("two seeds drift alike")
	}
}

// TestTwoInOnePlaceAreSaid
//
//	tests: Meets, Swim.Solids
//	behaviour: ways that cross are said with when, ways apart are not, and a
//	named solid is kept clear of
//	ft:id=bioforms.swimming.two_in_one_place_are_said
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTwoInOnePlaceAreSaid(test *testing.T) {
	one := swum(test, straight(3))
	across := swimming.Spec{Path: [][4]float64{{0, 15, -2, -15}, {10, 15, -2, 15}}}
	fault, meets := swimming.Meets("one", one, swum(test, across), "other")
	if !meets || math.Abs(fault.Most-5) > .5 || fault.Hint == "" {
		test.Errorf("ways that cross at five seconds: %v %+v", meets, fault)
	}
	under := straight(3)
	for i := range under.Path {
		under.Path[i][2] -= 1
	}
	if fault, meets := swimming.Meets("one", one, swum(test, under),
		"other"); meets {
		test.Errorf("a metre apart, and said to meet: %+v", fault)
	}
	near := straight(3)
	near.ClearOf = []swimming.Solid{
		{Name: "a pole", From: [3]float64{12, 1, 0}, To: [3]float64{12, -9, 0},
			Radius: .1},
		{Name: "a hull", From: [3]float64{0, 0, 9}, To: [3]float64{30, 0, 9},
			Radius: 1}}
	found := swum(test, near).Solids()
	if len(found) != 1 || !has(test, found, swimming.FaultThrough) {
		test.Errorf("one pole is in its way: %v", codes(found))
	}
}

// TestASwimThatCannotBeIsRefused
//
//	tests: Spec.Check
//	behaviour: each slip of an author's hand is refused, and the plain swim is
//	not
//	ft:id=bioforms.swimming.a_swim_that_cannot_be_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASwimThatCannotBeIsRefused(test *testing.T) {
	if err := straight(3).Check(); err != nil {
		test.Fatal(err)
	}
	tooMuch := 9.
	for name, slip := range map[string]func(*swimming.Spec){
		"no way": func(spec *swimming.Spec) { spec.Path = nil },
		"two ways": func(spec *swimming.Spec) {
			spec.Legs = []swimming.Leg{{For: 1}}
		},
		"out of order": func(spec *swimming.Spec) { spec.Path[1][0] = 0 },
		"not a number": func(spec *swimming.Spec) { spec.Path[1][2] = math.NaN() },
		"water too fast": func(spec *swimming.Spec) {
			spec.Water[0] = 900
		},
		"unknown act": func(spec *swimming.Spec) {
			spec.Acts = []swimming.Act{{Act: "waltz"}}
		},
		"a stray number": func(spec *swimming.Spec) {
			spec.Acts = []swimming.Act{{Act: swimming.ActLeap, Depth: 2}}
		},
		"too much beat": func(spec *swimming.Spec) { spec.Temper.Beat = &tooMuch },
		"a nameless solid": func(spec *swimming.Spec) {
			spec.ClearOf = []swimming.Solid{{Radius: 1}}
		},
	} {
		spec := straight(3)
		slip(&spec)
		if err := spec.Check(); !errors.Is(err, swimming.ErrSwim) {
			test.Errorf("%s is not refused: %v", name, err)
		}
	}
}
