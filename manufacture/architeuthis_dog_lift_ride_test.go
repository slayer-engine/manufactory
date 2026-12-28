// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"fmt"
	"math"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
)

// The lift as a dog's feet and its back find it, in metres.
const (
	rideCork  = .24  // x: nearer than this a foot is on the rug
	rideTop   = .020 // the rug's top over the car's nought
	rideOpen  = liftOpen
	rideInOut = .15 // x: withers past this, and its back is in the door
	rideSlack = 1e-3
)

// rideFaults is what does not agree between a dog's walk and the lift's clip
// ride: a foot that is not on the cork, or a dog in a door that is not open.
func rideFaults(t *testing.T, raw string) []string {
	t.Helper()
	spec, err := builtinSpec(liftRoom)
	if err != nil {
		t.Fatal(err)
	}
	slide := func(name string) jointPath {
		path := jointPath{base: spec.Slides[name]}
		spec.Clips["ride"].move(&path, name, jointSlides, false)
		return path
	}
	cage, treadle, gate := slide("cage"), slide("treadle"),
		slide("door/cage-after")
	book, err := ReadCanidProfiles("ride.yaml", []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	walk, err := book.CanidWay("rider")
	if err != nil {
		t.Fatal(err)
	}
	var said []string
	for at := 0.; at < walk.Ends(); at += .05 {
		now, err := walk.At(at)
		if err != nil {
			t.Fatal(err)
		}
		cork := cage.at(at) + rideTop + treadle.at(at)
		for i, foot := range now.Feet {
			if off := foot.At.Y - cork; foot.Down() && foot.At.X < rideCork &&
				math.Abs(off) > rideSlack {
				said = append(said, fmt.Sprintf("%.2f s: foot %d is %.4f m off "+
					"the cork", at, i, off))
			}
		}
		if x := now.Place.Origin.X; x > rideInOut && x < 1 &&
			gate.at(at) < rideOpen-rideSlack {
			said = append(said, fmt.Sprintf("%.2f s: it is in the door, and "+
				"the door is at %.2f", at, gate.at(at)))
		}
	}
	return said
}

// TestADogRidesInItsLift
//
//	tests: assess.RideExample, CanidProfiles.CanidWay, walking.Walk.ridden
//	behaviour: the guide's rider has its feet on the cork at every moment of the
//	lift's clip, goes through the door only while it is open, touches no post of
//	it below or above, and nothing is wrong with how it goes
//	ft:id=manufacture.architeuthis_dog_lift.a_dog_rides
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestADogRidesInItsLift(t *testing.T) {
	for _, fault := range rideFaults(t, massess.RideExample) {
		t.Error(fault)
	}
	book, err := ReadCanidProfiles("ride.yaml", []byte(massess.RideExample))
	if err != nil {
		t.Fatal(err)
	}
	walk, err := book.CanidWay("rider")
	if err != nil {
		t.Fatal(err)
	}
	faults, err := walk.Faults()
	if err != nil {
		t.Fatal(err)
	}
	solid, err := walk.Solids()
	if err != nil {
		t.Fatal(err)
	}
	for _, fault := range append(faults, solid...) {
		t.Errorf("%s at %.2f s: %s", fault.Code, fault.Most, fault.Said)
	}
}

// TestADogTurnsRoundClearOfTheBench
//
//	tests: assess.RideExample, CanidProfiles.CanidWay
//	behaviour: all through its ride the guide's rider has its legs before the
//	  bench across the back of the car, and the seat is under its breast; a
//	  bench a hand deeper would be in its way
//	ft:id=manufacture.architeuthis_dog_lift.clear_of_the_bench
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestADogTurnsRoundClearOfTheBench(t *testing.T) {
	const hand = .10
	book, err := ReadCanidProfiles("ride.yaml", []byte(massess.RideExample))
	if err != nil {
		t.Fatal(err)
	}
	walk, err := book.CanidWay("rider")
	if err != nil {
		t.Fatal(err)
	}
	least := math.Inf(1)
	for at := 0.; at < walk.Ends(); at += .05 {
		now, err := walk.At(at)
		if err != nil {
			t.Fatal(err)
		}
		for _, foot := range now.Feet {
			least = min(least, foot.At.X)
		}
	}
	front, top := math.Inf(-1), 0.
	for _, item := range roomParts(roomProfile(t, liftRoom), "bench/") {
		box := partBox(t, item)
		front, top = max(front, box.Max.X), max(top, box.Max.Y)
	}
	t.Logf("legs %.3f m clear of the bench, whose top is at %.3f", least-front,
		top-rideTop)
	if least < front || top-rideTop > massess.SmallDog().Breast {
		t.Errorf("a foot comes to x %.3f, and the bench is at %.3f and %.3f high",
			least, front, top-rideTop)
	}
	if least > front+hand {
		t.Error("a bench a hand deeper would have been clear too")
	}
}

// TestARideThatIsLateIsSeen is the anti-test.
//
//	tests: rideFaults
//	behaviour: a ride half a second late leaves its feet off the cork, and a dog
//	that goes out as the lift goes up is in a shut door
//	anti-test of: TestADogRidesInItsLift
//	ft:id=manufacture.architeuthis_dog_lift.a_late_ride_is_seen
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestARideThatIsLateIsSeen(t *testing.T) {
	for old, wrong := range map[string]string{
		"from: 16.7, to: 31.7": "from: 17.2, to: 32.2",
		"for: 26.23":           "for: 16.23"} {
		raw := strings.Replace(massess.RideExample, old, wrong, 1)
		if len(rideFaults(t, raw)) == 0 {
			t.Errorf("%s, and nothing is said", wrong)
		}
	}
}
