// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
)

// Building the fleet is most of what a test of it takes. So a check of every
// vehicle as it is built goes in TestEveryVehicleAsBuilt, which builds each one
// once, and not in a loop of its own.

// fleetRoom is how many vehicles are built at once, and fleetHeavy how many of those
// may have a budget of their own: such a one can take gigabytes.
var (
	fleetRoom  = make(chan struct{}, 6)
	fleetHeavy = make(chan struct{}, 3)
)

// inTheFleet runs a test of one vehicle beside the others, when there is room.
func inTheFleet(t *testing.T, label, name string, check func(t *testing.T)) {
	t.Helper()
	t.Run(label, func(t *testing.T) {
		t.Parallel()
		if _, heavy := assemblyFaceLimits[name]; heavy {
			fleetHeavy <- struct{}{}
			defer func() { <-fleetHeavy }()
		}
		fleetRoom <- struct{}{}
		defer func() { <-fleetRoom }()
		check(t)
	})
}

// TestEveryVehicleAsBuilt
//
//	tests: vehicleProfile.madeAt, ExtentOf, Make, good.Things
//	behaviour: each vehicle stays in its bounds at three times and in its triangle budget, and a settled one is as it was
//	ft:id=manufacture.vehicle_fleet.every_vehicle_as_built
//	ft:role=correctness
//	ft:inputs=seeded-rng:5;fixture:txt
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-27
//
// The seed makes no difference to a vehicle: all 108 were the same at 1 and at 5.
func TestEveryVehicleAsBuilt(t *testing.T) {
	t.Parallel()
	for _, name := range VehicleModels() {
		inTheFleet(t, name, name, func(t *testing.T) {
			row, err := KindNamed(name)
			if err != nil {
				t.Fatal(err)
			}
			made, err := Make(row, Sow(5))
			if err != nil {
				t.Fatal(err)
			}
			notTooHeavy(t, name, made)
			inItsBounds(t, row, made)
			asItWas(t, name, row, made)
		})
	}
}

// inItsBounds holds each part of a made vehicle to the vehicle's declared bounds,
// at rest and as it moves.
func inItsBounds(t *testing.T, row Kind, made good) {
	t.Helper()
	extent, err := ExtentOf(row, Sow(5))
	if err != nil {
		t.Fatal(err)
	}
	parts, err := made.Things(maths.Local())
	if err != nil || len(parts) == 0 {
		t.Fatalf("native parts: %d, error: %v", len(parts), err)
	}
	for _, at := range []time.Duration{0, 173 * time.Millisecond, -337 * time.Millisecond} {
		for i, part := range parts {
			bounds := transformed(part.Shape.Bounds(), part.At(at))
			if !containsVehicleBounds(extent, bounds) {
				t.Errorf("part %d at %v: bounds %+v leave %+v", i, at, bounds, extent)
			}
		}
	}
}
