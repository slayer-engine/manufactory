// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package way_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/way"
	"github.com/slayer-engine/scrith/maths"
)

// near is how close two numbers that ought to be one are.
const near = 1e-9

// TestALineGoesThroughItsPlaces
//
//	tests: Through, Line.Speed, Line.Quickening
//	behaviour: a line passes each place on time without a jump in speed, and runs straight past its ends
//	ft:id=bioforms.way.line
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALineGoesThroughItsPlaces(t *testing.T) {
	points := [][4]float64{{0, 0, 0, 0}, {1, 2, 1, 0}, {3, 3, 0, -2}}
	line := way.Through(points)
	for _, point := range points {
		place := maths.V(point[1], point[2], point[3])
		if off := line(point[0]).Sub(place).Len(); off > near {
			t.Errorf("at %g s it is %g m off its place", point[0], off)
		}
	}
	const beside = .01 // seconds
	if jump := line.Speed(1 + beside).Sub(line.Speed(1 - beside)).
		Len(); jump > .1 {
		t.Errorf("its speed jumps by %g m/s at a place", jump)
	}
	if bend := line.Quickening(5).Len(); bend > 1e-6 {
		t.Errorf("past its end it still bends, by %g", bend)
	}
	still := way.Through(points[1:2])
	if still(0) != still(9) {
		t.Error("one place alone moves")
	}
}

// TestNumbersChangeWithoutAJump
//
//	tests: Ease, Swell, Span.During, Follower.Follow, NearTurn, Rows, Second
//	behaviour: eases, swells, spans, followers, turns and table rows each give their expected values
//	ft:id=bioforms.way.ease
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestNumbersChangeWithoutAJump(t *testing.T) {
	held := way.Span{From: 2, To: 3}
	follower := way.Follower{Value: 1}
	for range 5 * 240 {
		follower.Follow(3, way.TableStep)
	}
	last := way.Second(way.Rows(10) - 1)
	for _, each := range []struct {
		what     string
		is, asks float64
		slack    float64
	}{
		{"an ease before", way.Ease(1, 2, .5), 0, 0},
		{"an ease half way", way.Ease(1, 2, 1.5), .5, near},
		{"an ease after", way.Ease(1, 2, 7), 1, 0},
		{"a swell at its middle", way.Swell(4, 1, 4), 1, 0},
		{"a swell a reach off", way.Swell(4, 1, 5), 0, 0},
		{"a span inside", held.During(2.5, .1), 1, 0},
		{"a span outside", held.During(3.2, .1), 0, 0},
		{"a follower", follower.Value, 3, 1e-4},
		{"a turn", way.NearTurn(.1, 4*math.Pi), .1 + 4*math.Pi, near},
		{"the last row", last, 10 + way.LeadOut, way.TableStep + near},
	} {
		if math.Abs(each.is-each.asks) > each.slack {
			t.Errorf("%s is %g and not %g", each.what, each.is, each.asks)
		}
	}
}

// TestASeedWandersByItself
//
//	tests: Drift, Chance, Blinks.Shut
//	behaviour: a seed drifts the same each time, seeds differ, drift stays within one and eyes blink each stretch
//	ft:id=bioforms.way.drift
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASeedWandersByItself(t *testing.T) {
	apart := 0.
	for at := 0.; at < 20; at += .1 {
		one, other := way.Drift(1, 2, .8, at), way.Drift(2, 2, .8, at)
		if one != way.Drift(1, 2, .8, at) || math.Abs(one) > 1 {
			t.Fatalf("at %g s it drifts to %g", at, one)
		}
		apart = math.Max(apart, math.Abs(one-other))
	}
	if apart < .5 {
		t.Errorf("two seeds are never more than %g apart", apart)
	}
	how := way.Blinks{Every: 5, For: .1, Edge: .08}
	const step = .01 // seconds
	for stretch := range 6 {
		shut, looks := 0, 0
		for at := 5 * float64(stretch); at < 5*float64(stretch+1); at += step {
			looks++
			if how.Shut(3, at) > .5 {
				shut++
			}
		}
		if long := float64(shut) * step; long < .1 || long > .3 {
			t.Errorf("in stretch %d of %d looks its eyes are shut %g s",
				stretch, looks, long)
		}
	}
}

// TestAWatchKeepsTheWorst
//
//	tests: Watch.Note, Watch.Fault, Deepest, Ball.Into
//	behaviour: a watch keeps the worst moment and its span, and overlapping balls and bars report their depth
//	ft:id=bioforms.way.watch
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAWatchKeepsTheWorst(t *testing.T) {
	var kept way.Watch
	for i, amount := range []float64{9, .2, .7, .3, 9} {
		kept.Note(float64(i), amount, amount < 1)
	}
	want := way.Fault{Code: way.FaultClose, From: 1, Until: 3, Most: 2,
		Amount: .7, Said: "said", Hint: "hint"}
	if got := kept.Fault(way.FaultClose, "said", "hint"); got != want {
		t.Errorf("it says %+v and not %+v", got, want)
	}
	one := way.Ball{At: maths.V(0, 0, 0), Radius: 1}
	other := way.Ball{At: maths.V(1.5, 0, 0), Radius: 1}
	if deep := way.Deepest([]way.Ball{one}, []way.Ball{other}); math.Abs(
		deep-.5) > near {
		t.Errorf("two balls half a metre in are %g in", deep)
	}
	deep := one.Into(maths.V(-3, 1, 0), maths.V(3, 1, 0), .25)
	if math.Abs(deep-.25) > near {
		t.Errorf("a ball a quarter into a bar is %g in", deep)
	}
}

// TestNothingWrongIsNotSaid is the anti-test: a watch that saw nothing, and
// bodies that are apart.
//
//	tests: Watch.Note, Deepest, Ball.Into
//	behaviour: a watch keeps nothing when nothing is wrong, and parted balls or a ball past a bar are zero deep
//	ft:id=bioforms.way.watch.nothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestNothingWrongIsNotSaid(t *testing.T) {
	var kept way.Watch
	kept.Note(1, 5, false)
	if kept.Seen || kept.Amount != 0 {
		t.Errorf("a watch that saw nothing kept %+v", kept)
	}
	one := way.Ball{At: maths.V(0, 0, 0), Radius: 1}
	far := way.Ball{At: maths.V(9, 0, 0), Radius: 1}
	if deep := way.Deepest([]way.Ball{one}, []way.Ball{far}); deep != 0 {
		t.Errorf("two balls apart are %g in one another", deep)
	}
	if deep := far.Into(maths.V(0, 0, 0), maths.V(3, 0, 0), 1); deep > 0 {
		t.Errorf("a ball past a bar's end is %g in it", deep)
	}
	if spot := maths.V(1, 0, 0); far.Into(spot, spot, 1) > 0 {
		t.Error("a ball far from a bar with no length is in it")
	}
}
