package wear_test

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"

	"github.com/slayer-engine/manufactory/manufacture/clothing/eyewear"
	"github.com/slayer-engine/manufactory/manufacture/clothing/wear"
)

// half is the front or the arms of a pair on a table at nought: how low its
// lowest place is, how far aside it goes each way, and how far back and ahead.
type half struct{ low, left, right, back, ahead float64 }

// standing measures the front, and then the arms, of the things whose names
// begin with a pair's.
func standing(test *testing.T, things []thing.Thing, name string) [2]half {
	test.Helper()
	var all []maths.Vec
	for _, one := range things {
		if !strings.HasPrefix(one.Material.Name, name+" ") {
			continue
		}
		points := one.Shape.(*mesh.Mesh).Points()
		if one.Motion != nil { // one of many
			place := one.Motion.At(0)
			for k, at := range points {
				points[k] = place.Origin.Add(place.Orientation.Out(at).Scale(place.Scale))
			}
		}
		all = append(all, points...)
	}
	if len(all) == 0 {
		test.Fatalf("%s is not there", name)
	}
	low, high := math.Inf(1), math.Inf(-1)
	for _, at := range all {
		low, high = min(low, at.Z), max(high, at.Z)
	}
	none := half{math.Inf(1), math.Inf(1), math.Inf(-1), low, high}
	made := [2]half{none, none}
	for _, at := range all {
		one := &made[0]
		if at.Z < (low+high)/2 {
			one = &made[1]
		}
		one.low, one.left, one.right = min(one.low, at.Y), min(one.left, at.X), max(one.right, at.X)
	}
	return made
}

// TestGlassesLaidOutRestOnTheTable
//
//	tests: LaidOut
//	behaviour: every pair touches the table with its front and with its arms' ends, and none touches the next
//	added: 2026-12-24
func TestGlassesLaidOutRestOnTheTable(test *testing.T) {
	const touching, inRow = 1e-5, 4
	names, err := eyewear.Names()
	if err != nil {
		test.Fatal(err)
	}
	_, things, err := wear.LaidOut(names, "heart-chain")
	if err != nil {
		test.Fatal(err)
	}
	var past [2]float64
	rowBefore, row := math.Inf(-1), math.Inf(-1)
	for number, name := range names {
		if number%inRow == 0 {
			past = [2]float64{math.Inf(-1), math.Inf(-1)}
			rowBefore, row = row, math.Inf(-1)
		}
		on := standing(test, things, name)
		if on[0].back <= rowBefore {
			test.Errorf("%s is %.1f mm into the row behind it", name, 1000*(rowBefore-on[0].back))
		}
		row = max(row, on[0].ahead)
		for k, on := range on {
			if on.low < -1e-6 || on.low > touching {
				test.Errorf("half %d of %s is %.1f mm up", k, name, 1000*on.low)
			}
			if on.left <= past[k] {
				test.Errorf("half %d of %s is %.1f mm into the pair before it", k, name, 1000*(past[k]-on.left))
			}
			past[k] = on.right
		}
	}
}

// TestGlassesAsTheyAreWornDoNotRest
//
//	tests: LaidOut
//	behaviour: the same pair held as a face holds it, and let down, touches a table at one end only
//	anti-test of: TestGlassesLaidOutRestOnTheTable
//	added: 2026-12-24
func TestGlassesAsTheyAreWornDoNotRest(test *testing.T) {
	const name = "tortoise-round"
	pairs, _, err := wear.LaidOut([]string{name}, "")
	if err != nil {
		test.Fatal(err)
	}
	things, err := pairs[0].Things(func(at maths.Vec) maths.Vec { return at })
	if err != nil {
		test.Fatal(err)
	}
	on := standing(test, things, name)
	if off := math.Abs(on[0].low - on[1].low); off < .004 {
		test.Errorf("it is only %.1f mm off level as it is worn", 1000*off)
	}
}
