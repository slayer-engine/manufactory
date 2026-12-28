// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess

import (
	"fmt"
	"math"
	"testing"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// block is a box as twelve triangles, with a name.
func block(name string, low, high maths.Vec) sassess.PartRef {
	at := func(n int) maths.Vec {
		p := low
		if n&1 != 0 {
			p.X = high.X
		}
		if n&2 != 0 {
			p.Y = high.Y
		}
		if n&4 != 0 {
			p.Z = high.Z
		}
		return p
	}
	var faces [][3]maths.Vec
	for _, q := range [][4]int{{0, 1, 3, 2}, {4, 5, 7, 6}, {0, 1, 5, 4},
		{2, 3, 7, 6}, {0, 2, 6, 4}, {1, 3, 7, 5}} {
		faces = append(faces, [3]maths.Vec{at(q[0]), at(q[1]), at(q[2])},
			[3]maths.Vec{at(q[0]), at(q[2]), at(q[3])})
	}
	return sassess.PartRef{Path: name, Bounds: maths.NewBox(low, high),
		Value: LookPart{Faces: faces}}
}

// balcony is a floor two metres square, walled on three sides, over another
// two metres down, with bars along its open edge, a pitch apart and so high.
// With no pitch it has no bars.
func balcony(pitch, high float64) ([]sassess.PartRef, WaysFloor) {
	const thick = .012
	parts := []sassess.PartRef{
		block("sole", maths.V(0, -.05, 0), maths.V(2, 0, 2)),
		block("under", maths.V(0, -2.05, 0), maths.V(3, -2, 2)),
		block("wall-port", maths.V(-.1, -2, -.1), maths.V(0, 1, 2.1)),
		block("wall-fore", maths.V(-.1, -2, -.1), maths.V(3, 1, 0)),
		block("wall-aft", maths.V(-.1, -2, 2), maths.V(3, 1, 2.1)),
	}
	for z := pitch; pitch > 0 && z < 2; z += pitch {
		parts = append(parts, block(fmt.Sprintf("rail/bar#%d", len(parts)),
			maths.V(1.95, 0, z-thick/2), maths.V(1.95+thick, high, z+thick/2)))
	}
	return parts, WaysFloor{Name: "balcony",
		Area: maths.NewBox(maths.V(0, 0, 0), maths.V(3, 0, 2))}
}

// grating is a floor of bars both ways with square holes of a width.
func grating(hole float64) ([]sassess.PartRef, WaysFloor) {
	const thick, side = .008, 1.2
	parts := []sassess.PartRef{
		block("under", maths.V(0, -.45, 0), maths.V(side, -.4, side)),
		block("sole", maths.V(0, -.05, 0), maths.V(side, 0, .7))}
	for at := 0.0; at < side; at += hole + thick {
		parts = append(parts,
			block("grate/along", maths.V(0, -.02, .7+at/2),
				maths.V(side, 0, .7+at/2+thick)),
			block("grate/across", maths.V(at, -.02, .7),
				maths.V(at+thick, 0, side)))
	}
	return parts, WaysFloor{Name: "grating",
		Area: maths.NewBox(maths.V(0, 0, 0), maths.V(side, 0, side))}
}

// steps is a flight of six treads.
func steps(rise, going, thick float64) []sassess.PartRef {
	var parts []sassess.PartRef
	for i := range 6 {
		up, on := rise*float64(i+1), going*float64(i)
		parts = append(parts, block(fmt.Sprintf("stair/tread-%d#%d", i, i),
			maths.V(0, up-thick, on), maths.V(.8, up, on+going)))
	}
	return parts
}

// TestARailWithWideBalustersIsAWayThrough
//
//	tests: AnimalWays, ground.look
//	behaviour: bars .30 apart along a drop of two metres are one finding,
//	which says the gap and the drop, and an edge with no bars is another
//	ft:id=assess.ways.wide_balusters
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestARailWithWideBalustersIsAWayThrough(t *testing.T) {
	parts, floor := balcony(.30, 1)
	found := AnimalWays(parts, floor, SmallDog())
	if len(found) != 1 || found[0].Code != CodeWayThrough {
		t.Fatalf("found %+v", found)
	}
	if gap := found[0].Measurement.Measured; math.Abs(gap-.288) > .012 {
		t.Errorf("a gap of .288 is measured as %.3f", gap)
	}
	t.Log(found[0].Message)
	parts, floor = balcony(0, 1)
	found = AnimalWays(parts, floor, SmallDog())
	if len(found) != 1 || found[0].Code != CodeWayThrough {
		t.Fatalf("with no rail, found %+v", found)
	}
	t.Log(found[0].Message)
}

// TestCloseBarsKeepADogIn is the anti-test.
//
//	tests: AnimalWays, ground.look
//	behaviour: bars .054 apart, .5 high, have nothing said of them; .1 high
//	they are looked over
//	anti-test of: TestARailWithWideBalustersIsAWayThrough
//	ft:id=assess.ways.close_bars
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestCloseBarsKeepADogIn(t *testing.T) {
	parts, floor := balcony(.054, .5)
	for _, one := range AnimalWays(parts, floor, SmallDog()) {
		t.Errorf("close bars: %s", one.Message)
	}
	parts, floor = balcony(.054, .1)
	if len(AnimalWays(parts, floor, SmallDog())) != 1 {
		t.Error("a rail as high as its elbow keeps it in")
	}
}

// TestAGratingThatTakesAPaw
//
//	tests: AnimalWays, ground.holes
//	behaviour: holes .048 across are said, with the width, and holes .024
//	across are not
//	ft:id=assess.ways.grating
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=the finer grating is its negative case
//	added: 2026-12-24
func TestAGratingThatTakesAPaw(t *testing.T) {
	parts, floor := grating(.096) // along, it is half of that less a bar
	found := AnimalWays(parts, floor, SmallDog())
	if len(found) != 1 || found[0].Code != CodePawHole {
		t.Fatalf("found %+v", found)
	}
	t.Log(found[0].Message)
	parts, floor = grating(.024)
	for _, one := range AnimalWays(parts, floor, SmallDog()) {
		t.Errorf("a fine grating: %s", one.Message)
	}
}

// TestAStairForPeopleIsTooHigh
//
//	tests: Flights
//	behaviour: a flight with a rise of .22 and no risers is too high and open
//	behind, each with its number
//	ft:id=assess.ways.a_stair_too_high
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAStairForPeopleIsTooHigh(t *testing.T) {
	found := Flights(steps(.22, .25, .04), SmallDog())
	if len(found) != 2 || found[0].Code != CodeStepTooHigh ||
		found[1].Code != CodeOpenBehind {
		t.Fatalf("found %+v", found)
	}
	for i, want := range []float64{.22, .18} {
		if got := found[i].Measurement.Measured; math.Abs(got-want) > 1e-9 {
			t.Errorf("%s: %.3f, want %.3f", found[i].Code, got, want)
		}
	}
}

// TestLowStepsAndShelvesAreLeftAlone is the anti-test.
//
//	tests: Flights
//	behaviour: steps of .08 with closed fronts have nothing said of them, nor
//	have shelves, which climb and do not go on
//	anti-test of: TestAStairForPeopleIsTooHigh
//	ft:id=assess.ways.low_steps_and_shelves
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestLowStepsAndShelvesAreLeftAlone(t *testing.T) {
	for name, parts := range map[string][]sassess.PartRef{
		"low steps": steps(.08, .30, .08), "shelves": steps(.30, 0, .02)} {
		for _, one := range Flights(parts, SmallDog()) {
			t.Errorf("%s: %s", name, one.Message)
		}
	}
}
