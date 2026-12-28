// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package walking

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
)

// unfaulted says every fault of a walk, and of the solids on its way.
func unfaulted(t *testing.T, what string, made *Walk) {
	t.Helper()
	faults, err := made.Faults()
	if err != nil {
		t.Fatal(err)
	}
	into, err := made.Solids()
	if err != nil {
		t.Fatal(err)
	}
	for _, fault := range append(faults, into...) {
		t.Errorf("%s: %s from %.2f to %.2f s, most at %.2f: %s", what,
			fault.Code, fault.From, fault.Until, fault.Most, fault.Said)
	}
}

// carefulWay is a slow way straight along x, three metres of it, careful all
// the way, with something on it. Its speed is the one the walks guide gives.
func carefulWay(on string) string {
	return fmt.Sprintf(`{seed: 5, from: {at: [0, 0, 0], speed: 0.12},
  legs: [{for: 25, speed: 0.12}], acts: [{act: careful, at: 0, for: 25}],
  %s}`, on)
}

// TestARideCarriesItAndNothingElse
//
//	tests: Walk.ridden, Walk.carry, Spec.checkFloors
//	behaviour: with a ride in it a walk has the same joints at every moment, its
//	place and its feet higher by as much as the ride, and nothing wrong with it
//	ft:id=bioforms.walking.a_ride_carries_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestARideCarriesItAndNothingElse(t *testing.T) {
	still := going(t, corner, nil)
	rides := going(t, strings.Replace(corner, "{seed",
		"{rides: [{from: 3.5, to: 4.5, by: 3.75}], seed", 1), nil)
	for at, want := range map[float64]float64{0: 0, 2.3: 0, 3.5: 0, 4: 1.875,
		4.5: 3.75, 5: 3.75} {
		a, err := still.At(at)
		if err != nil {
			t.Fatal(err)
		}
		b, err := rides.At(at)
		if err != nil {
			t.Fatal(err)
		}
		for i := range a.Turns {
			if a.Turns[i] != b.Turns[i] {
				t.Fatalf("at %g s: %v and %v", at, a.Turns[i], b.Turns[i])
			}
		}
		if up := b.Place.Origin.Y - a.Place.Origin.Y; math.Abs(up-want) > 1e-9 {
			t.Errorf("at %g s it is %.3f m up, want %.3f", at, up, want)
		}
		for foot := range feet {
			if up := b.Feet[foot].At.Y - a.Feet[foot].At.Y; math.Abs(up-want) >
				1e-9 {
				t.Errorf("at %g s the %v is %.3f m up", at, foot, up)
			}
		}
	}
	unfaulted(t, "riding", rides)
}

// TestFloorsThatCannotBeAreRefused is the anti-test.
//
//	tests: Spec.checkFloors, Walk.climbs, New
//	behaviour: a ride to nowhere, one that ends before it begins, two at once, a
//	step with no height, and one as high as its elbow are refused
//	anti-test of: TestARideCarriesItAndNothingElse
//	ft:id=bioforms.walking.floors_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestFloorsThatCannotBeAreRefused(t *testing.T) {
	for _, on := range []string{
		"rides: [{from: 1, to: 2}]",
		"rides: [{from: 2, to: 1, by: 1}]",
		"rides: [{from: 1, to: 3, by: 1}, {from: 2, to: 4, by: 1}]",
		"steps: [{name: flat, from: [1, 0, 1], to: [1, 0, -1]}]",
		"steps: [{name: high, from: [1, 0, 1], to: [1, 0, -1], high: 0.15}]",
	} {
		if _, err := beast(t, carefulWay(on), nil); !errors.Is(err, ErrWalk) {
			t.Errorf("%s: %v", on, err)
		}
	}
}

// TestFeetGoUpAStepAndDownIt
//
//	tests: Walk.climbs, Walk.floor, Walk.carried, Walk.edged, Walk.overEdge
//	behaviour: careful, over a step .10 high and down again, .19 or 1.1 further
//	on, come to at any of six parts of its stride: nothing is wrong, no more than
//	one foot is up at once, and each that is down is on the floor that is there
//	ft:id=bioforms.walking.up_a_step
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestFeetGoUpAStepAndDownIt(t *testing.T) {
	const high = .10
	for part := range 6 {
		up := .9 + .02*float64(part)
		down := up + []float64{.19, 1.1}[part%2] // a coaming, and a dais
		made := going(t, carefulWay(fmt.Sprintf(`steps: [
    {name: up, from: [%[1]g, 0, 1], to: [%[1]g, 0, -1], toward: 0, high: %[3]g},
    {name: down, from: [%[2]g, 0, 1], to: [%[2]g, 0, -1], toward: 180, high: %[3]g}]`,
			up, down, high)), nil)
		unfaulted(t, fmt.Sprintf("a step at %.3f m", up), made)
		if most := made.Aloft(1, 23); most != 1 {
			t.Errorf("a step at %.3f m: %d feet are up at once", up, most)
		}
		for _, touch := range made.Touches() {
			want := 0.
			if touch.Place.X > up && touch.Place.X < down {
				want = high
			}
			if math.Abs(touch.Place.Y-want) > 1e-9 {
				t.Errorf("a foot comes down at %.3f m, %.3f up", touch.Place.X,
					touch.Place.Y)
			}
		}
	}
}

// TestATrotIsNotOneFootAtATime is the anti-test: the same ground at a trot.
//
//	tests: Walk.Aloft, Walk.waits
//	behaviour: at a trot two feet are in the air at once, and a walk that is
//	careful for a while is as it was again when it leaves off
//	anti-test of: TestFeetGoUpAStepAndDownIt
//	ft:id=bioforms.walking.a_trot_is_not_careful
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestATrotIsNotOneFootAtATime(t *testing.T) {
	made := going(t, `{seed: 5, from: {at: [0, 0, 0], speed: 0.25},
  legs: [{for: 5, speed: 0.25}, {for: 5, speed: 0.95}],
  acts: [{act: careful, at: 1, for: 3}]}`, nil)
	if careful := made.Aloft(1.6, 3.4); careful != 1 {
		t.Errorf("careful, %d feet are up at once", careful)
	}
	if trots := made.Aloft(7, 10); trots < 2 {
		t.Errorf("at a trot, %d feet are up at once", trots)
	}
	unfaulted(t, "careful and then a trot", made)
}

// TestASlopeIsStoodOn
//
//	tests: Walk.floor, Walk.climbs
//	behaviour: on a plate that slopes up .02 in .4 m, a foot that comes down is
//	as high as the plate is there
//	ft:id=bioforms.walking.a_slope
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=the flat floor before and after it is its negative case
//	added: 2026-12-24
func TestASlopeIsStoodOn(t *testing.T) {
	made := going(t, carefulWay(`steps: [{name: plate, from: [1.5, 0, 1],
    to: [1.5, 0, -1], toward: 0, high: 0.02, over: 0.4}]`), nil)
	unfaulted(t, "a slope", made)
	on := 0
	for _, touch := range made.Touches() {
		want := .02 * min(max((touch.Place.X-1.5)/.4, 0), 1)
		if want > 0 && want < .02 {
			on++
		}
		if math.Abs(touch.Place.Y-want) > 1e-3 {
			t.Errorf("a foot at %.3f m is %.4f up, want %.4f", touch.Place.X,
				touch.Place.Y, want)
		}
	}
	if on == 0 {
		t.Error("no foot came down on the slope")
	}
}
