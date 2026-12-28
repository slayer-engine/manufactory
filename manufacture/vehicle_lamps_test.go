// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"strings"
	"testing"
)

// wideLamp is a shaded lamp hung pointing down. Picked 2026-12-23.
func wideLamp(across float64) vehicleLamp {
	return vehicleLamp{Name: "shaded", At: [3]float64{0.2, 1.5, -2.4},
		Aim: [3]float64{0, -1, 0}, Arc: 120, Soft: 30, Kelvin: 2700,
		Strength: 7, Across: across}
}

// TestAWideLampIsSpreadOverItsWidth
//
//	tests: vehicleLamp.points, vehicleProfile.lampsLit
//	behaviour: a lamp's points lie on its disc, reach its rim, and share
//	  its strength between them
//	added: 2026-12-23
//
//	ft:id=manufacture.lamps.a_wide_lamp_is_spread_over_its_width
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWideLampIsSpreadOverItsWidth(test *testing.T) {
	const across = 0.4
	lamp := wideLamp(across)
	furthest := 0.0
	for _, at := range lamp.points() {
		from := at.Sub(vehicleVec(lamp.At))
		if math.Abs(from.Y) > 1e-12 {
			test.Errorf("a point is %g m off the lamp's own plane", from.Y)
		}
		furthest = max(furthest, from.Len())
	}
	if furthest > across/2 || furthest < across/2*0.9 {
		test.Errorf("the points reach %g m, want the rim at %g", furthest,
			across/2)
	}
	made, err := vehicleProfile{lamps: []vehicleLamp{lamp}}.lampsLit(good{})
	if err != nil {
		test.Fatal(err)
	}
	total, names := 0.0, map[string]bool{}
	for _, one := range made.lights {
		total += one.made.luminance
		names[one.name] = true
	}
	if math.Abs(total-lamp.Strength) > 1e-9 {
		test.Errorf("the points shine %g together, want %g", total,
			lamp.Strength)
	}
	if len(names) != lampPoints {
		test.Errorf("%d names for %d points", len(names), lampPoints)
	}
}

// TestALampWithNoWidthIsOnePoint
//
//	tests: vehicleLamp.points, vehicleLamp.light
//	behaviour: a lamp that says no width stays where it was, whole, and a
//	  width less than nothing is refused
//	anti-test of: TestAWideLampIsSpreadOverItsWidth
//	added: 2026-12-23
//
//	ft:id=manufacture.lamps.no_width_is_one_point
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALampWithNoWidthIsOnePoint(test *testing.T) {
	lamp := wideLamp(0)
	points := lamp.points()
	if len(points) != 1 || points[0] != vehicleVec(lamp.At) {
		test.Errorf("a lamp of no width shines from %v", points)
	}
	for _, across := range []float64{-0.1, math.NaN(), math.Inf(1)} {
		if _, err := wideLamp(across).light(); err == nil {
			test.Errorf("a lamp %g m across was taken", across)
		}
	}
}

// TestNoRoomHasMoreLampsThanAreWorkedOut: up to 64 lamps every one is worked
// out at every point. Past that a point guesses at a few of them, which shows as
// bright specks in patches with straight edges. A room is seen with the one
// beside it, so it may have no more than fifty of its own.
//
//	tests: builtinSpec, vehicleLamp.points
//	behaviour: no room of the ship has over fifty lamp points of its own
//	added: 2026-12-23
func TestNoRoomHasMoreLampsThanAreWorkedOut(t *testing.T) {
	rooms := 0
	for name := range vehicleRows() {
		if !strings.HasPrefix(name, "architeuthis-") {
			continue
		}
		spec, err := builtinSpec(name)
		if err != nil {
			t.Fatal(err)
		}
		if count := lampsIn(spec.Lamps); count > 50 {
			t.Errorf("%s has %d lamps, counting each point of a wide one", name, count)
		} else if count > 0 {
			rooms++
		}
	}
	if rooms < 10 {
		t.Errorf("only %d rooms with lamps were looked at", rooms)
	}
}

// TestAWideLampCountsForAllItsPoints is the anti-test: eight wide lamps are
// too many beside thirty more, though they are eight lines in a file.
//
//	tests: vehicleLamp.points
//	behaviour: a wide lamp counts as each of its points, so eight wide ones come to 72
//	added: 2026-12-23
func TestAWideLampCountsForAllItsPoints(t *testing.T) {
	if count := lampsIn(make([]vehicleLamp, 8)); count != 8 {
		t.Errorf("eight lamps count as %d", count)
	}
	wide := make([]vehicleLamp, 8)
	for i := range wide {
		wide[i].Across = 1.2
	}
	if count := lampsIn(wide); count != 72 {
		t.Errorf("eight wide lamps count as %d", count)
	}
}

func lampsIn(lamps []vehicleLamp) int {
	count := 0
	for _, lamp := range lamps {
		count += len(lamp.points())
	}
	return count
}
