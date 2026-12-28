// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"slices"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/manufacture/machines/vehicles/watercraft/submarines/architeuthis"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// aboard is a vehicle's parts as solids, where they are in the ship.
func aboard(t *testing.T, name string, at [3]float64) massess.Placed {
	t.Helper()
	kind, err := VehicleNamed(name)
	if err != nil {
		t.Fatal(err)
	}
	made, err := placedSolids(kind,
		maths.NewSubspace(vehicleVec(at), maths.Identity, 1))
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// boundsOf is the box round some parts.
func boundsOf(parts []sassess.PartRef) maths.Box {
	box := parts[0].Bounds
	for _, one := range parts {
		box = maths.NewBox(
			maths.V(min(box.Min.X, one.Bounds.Min.X),
				min(box.Min.Y, one.Bounds.Min.Y), min(box.Min.Z, one.Bounds.Min.Z)),
			maths.V(max(box.Max.X, one.Bounds.Max.X),
				max(box.Max.Y, one.Bounds.Max.Y), max(box.Max.Z, one.Bounds.Max.Z)))
	}
	return box
}

// TestFourCarsStandInTheGarage
//
//	tests: architeuthis.Cars, assess.StowedInto, VehicleNamed
//	behaviour: the four cars stand on their wheels on the tracks, and go into
//	  nothing there, not the straps that hold them nor the trays; the high two
//	  go up through the open roof and the low two out through the stern door;
//	  and between them there is room to stand and open a door. A car a hand to
//	  one side is found in a column
//	ft:id=manufacture.architeuthis_garage.four_cars_stand_in_the_garage
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestFourCarsStandInTheGarage(t *testing.T) {
	t.Parallel()
	const aisle = .85 // room to stand and open a door, metres; picked
	cars, err := architeuthis.Cars()
	if err != nil {
		t.Fatal(err)
	}
	if len(cars) != 4 {
		t.Fatalf("%d cars, want four", len(cars))
	}
	_, item := outsidePart(t, "garage/house")
	house := *item.spec.House
	garage := aboard(t, "architeuthis-garage", [3]float64{0, 5.55, 17.75})
	boxes := make([]maths.Box, len(cars))
	for i, car := range cars {
		made := aboard(t, car.Kind, car.At)
		boxes[i] = boundsOf(made.Parts)
		if off := math.Abs(boxes[i].Min.Y - car.At[1]); off > .005 {
			t.Errorf("%s is %.3f m off its track", car.Kind, off)
		}
		found, err := massess.StowedInto(made, garage)
		if err != nil {
			t.Fatal(err)
		}
		for _, one := range found {
			t.Errorf("%s", one.Message)
		}
		if car.High {
			if roof := *house.Roof; boxes[i].Min.X < -roof[2] ||
				boxes[i].Max.X > roof[2] || boxes[i].Min.Z < roof[0] ||
				boxes[i].Max.Z > roof[1] {
				t.Errorf("%s does not go up through the roof: %+v", car.Kind, boxes[i])
			}
		} else if door := *house.Aft.Door; boxes[i].Min.X < -door[0] ||
			boxes[i].Max.X > door[0] || boxes[i].Min.Y < door[1] ||
			boxes[i].Max.Y > door[2] {
			t.Errorf("%s does not go out by the stern door: %+v", car.Kind, boxes[i])
		}
	}
	for i := 0; i < len(cars); i += 2 {
		if room := boxes[i+1].Min.X - boxes[i].Max.X; room < aisle {
			t.Errorf("%.2f m between %s and %s", room, cars[i].Kind, cars[i+1].Kind)
		}
	}
	if !strings.HasPrefix(cars[3].Kind, "shelby-daytona") || !cars[3].High {
		t.Errorf("the car for rainy days is not where it was: %+v", cars[3])
	}

	aside := cars[1].At
	aside[0] += .2
	found, err := massess.StowedInto(aboard(t, cars[1].Kind, aside), garage)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(found, func(one sassess.Finding) bool {
		return strings.Contains(one.Message, "stacker/")
	}) {
		t.Errorf("a car in a column was not found: %+v", found)
	}
}
