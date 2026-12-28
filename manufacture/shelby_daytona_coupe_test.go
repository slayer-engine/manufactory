// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
)

// daytonaParts are the parts of the Shelby Daytona coupe as built, the
// starboard one of each pair, by name.
func daytonaParts(t *testing.T) map[string]vehiclePart {
	t.Helper()
	row, err := VehicleNamed("shelby-daytona-coupe")
	if err != nil {
		t.Fatal(err)
	}
	made, err := vehicleProfileOf(row)
	if err != nil {
		t.Fatal(err)
	}
	parts := map[string]vehiclePart{}
	for _, item := range made.parts {
		if _, kept := parts[item.spec.Name]; !kept || item.hand > 0 {
			parts[item.spec.Name] = item
		}
	}
	return parts
}

// TestTheDaytonaCoupeHasItsPublishedSize
//
//	tests: VehicleNamed, vehicleProfileOf, railSheet
//	behaviour: the body is 4.150 by 1.720 by 1.180 metres, and the wheels
//	stand 2.286 apart on tracks of 1.354 and 1.341, to a centimetre
//	ft:id=manufacture.shelby_daytona_coupe.published_size
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheDaytonaCoupeHasItsPublishedSize(t *testing.T) {
	const near = .01
	parts := daytonaParts(t)
	shell := railBounds(railSheet(parts["body/shell"].spec.Rails))
	front, rear := parts["wheel/front"], parts["wheel/rear"]
	for name, one := range map[string][2]float64{
		"length":      {shell.Max.Z - shell.Min.Z, 4.150},
		"width":       {shell.Max.X - shell.Min.X, 1.720},
		"height":      {shell.Max.Y, 1.180},
		"wheelbase":   {rear.frame.Origin.Z - front.frame.Origin.Z, 2.286},
		"front track": {2 * front.frame.Origin.X, 1.354},
		"rear track":  {2 * rear.frame.Origin.X, 1.341},
		"front tyre":  {front.frame.Origin.Y - front.spec.Size[0], 0},
		"rear tyre":   {rear.frame.Origin.Y - rear.spec.Size[0], 0},
	} {
		if math.Abs(one[0]-one[1]) > near {
			t.Errorf("%s is %.3f, published %.3f", name, one[0], one[1])
		}
	}
}

// TestTheDaytonaCoupeIsNotTheRoadster
//
//	tests: VehicleNamed, vehicleProfileOf, railSheet
//	behaviour: what sets it apart is there: a nose under half as tall as the
//	chopped tail is; a roof that only falls from its peak until the lip
//	turns up; pipes outside the sill, that end ahead of the rear tyre
//	anti-test of: TestTheDaytonaCoupeHasItsPublishedSize
//	ft:id=manufacture.shelby_daytona_coupe.what_sets_it_apart
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheDaytonaCoupeIsNotTheRoadster(t *testing.T) {
	const tail, lip = .45, .02 // metres: the least the chop and lip are tall
	parts := daytonaParts(t)
	rings := railSheet(parts["body/shell"].spec.Rails).rings
	tall := func(ring []maths.Vec) float64 {
		return ring[railQuarter].Y - ring[3*railQuarter].Y
	}
	nose, chop := tall(rings[0]), tall(rings[len(rings)-1])
	if chop < tail || nose > chop/2 {
		t.Errorf("nose %.2f tall and tail %.2f: want a low nose and a chop",
			nose, chop)
	}
	peak := 0
	for i, ring := range rings {
		if ring[railQuarter].Y > rings[peak][railQuarter].Y {
			peak = i
		}
	}
	low := peak
	for low+1 < len(rings) &&
		rings[low+1][railQuarter].Y < rings[low][railQuarter].Y {
		low++
	}
	from, end := rings[low][railQuarter], rings[len(rings)-1][railQuarter]
	if end.Z-from.Z > .2 || end.Y-from.Y < lip {
		t.Errorf("the roof falls to z %.2f and the lip stands %.3f over it",
			from.Z, end.Y-from.Y)
	}
	knots := parts["exhaust/pipe"].spec.Knots
	last := knots[len(knots)-1].At
	wheel := parts["wheel/rear"]
	if ahead := wheel.frame.Origin.Z - wheel.spec.Size[0]; last[2] > ahead {
		t.Errorf("the pipe ends at z %.2f, in a tyre that starts at %.2f",
			last[2], ahead)
	}
	if last[0] < .8 {
		t.Errorf("the pipe ends %.2f out, under the sill", last[0])
	}
}

// TestTheDaytonaCoupeHasNothingLoose
//
//	tests: AssessVehicle, VehicleNamed
//	behaviour: no part is buried in another or stands on nothing
//	ft:id=manufacture.shelby_daytona_coupe.nothing_loose
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheDaytonaCoupeHasNothingLoose(t *testing.T) {
	t.Parallel()
	row, err := VehicleNamed("shelby-daytona-coupe")
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range found(t, row, massess.CodePartBuried,
		massess.CodePartFloating) {
		t.Error(one.Message)
	}
}

// TestTheDaytonaCoupeIsNotCalledFaceted
//
//	tests: assess.RoundnessCriterion
//	behaviour: lamp covers and wells, a few millimetres thick, are not called flats for the sake of their edges
//	ft:id=manufacture.shelby_daytona_coupe.not_called_faceted
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheDaytonaCoupeIsNotCalledFaceted(t *testing.T) {
	t.Parallel()
	row, err := VehicleNamed("shelby-daytona-coupe")
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range faceted(t, row) {
		// the shell's own are the lips of its openings, 5 cm deep and shaded
		// flat: true, and the skin cutter's to mend
		if strings.HasPrefix(one.PartPath, "lamp/") {
			t.Error(one.Message)
		}
	}
}
