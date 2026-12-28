// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"slices"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/manufacture/machines/vehicles/watercraft/submarines/architeuthis"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// shutIn are the rooms that some findings say nobody can walk to, in the order
// they are in the ship's table; anything else that is said is a fault.
func shutIn(t *testing.T, found []sassess.Finding) []string {
	t.Helper()
	var shut []string
	for _, one := range found {
		if one.Code == massess.CodeRoomShutIn {
			shut = append(shut, one.PartPath)
			continue
		}
		t.Errorf("%s: %s", one.Code, one.Message)
	}
	return shut
}

// nearDoors are the parts of the ship's rooms that are by a doorway, as solids,
// each where it is in her. The rest are not made: a library is a long job.
func nearDoors(t *testing.T, ways []massess.Way) []massess.Placed {
	t.Helper()
	rooms, err := architeuthis.Rooms()
	if err != nil {
		t.Fatal(err)
	}
	var placed []massess.Placed
	for _, room := range rooms {
		kind, err := VehicleNamed(room.Kind)
		if err != nil {
			t.Fatal(err)
		}
		row, err := vehicleProfileOf(kind)
		if err != nil {
			t.Fatal(err)
		}
		at := maths.NewSubspace(vehicleVec(room.At), maths.Identity, 1)
		one := massess.Placed{Name: room.Kind}
		for _, item := range row.parts {
			local, err := item.localBounds()
			if err != nil {
				t.Fatal(err)
			}
			box := transformed(transformed(item.handed(local), item.frame), at)
			if !slices.ContainsFunc(ways, func(way massess.Way) bool {
				return way.Top == nil && meets(way.Opening(), box)
			}) {
				continue
			}
			value, err := row.solidPart(item, nil)
			if err != nil {
				t.Fatal(err)
			}
			one.Parts = appendSolid(one.Parts, item.spec.Name, movedSolid(value, at))
		}
		placed = append(placed, one)
	}
	return placed
}

// meets is whether two boxes have any place in common.
func meets(a, b maths.Box) bool {
	return a.Min.X <= b.Max.X && b.Min.X <= a.Max.X && a.Min.Y <= b.Max.Y &&
		b.Min.Y <= a.Max.Y && a.Min.Z <= b.Max.Z && b.Min.Z <= a.Max.Z
}

// TestEveryDoorAboardLeadsSomewhere
//
//	tests: architeuthis.Ways
//	behaviour: every door and stair of the ship's leads from one of her
//	  spaces to another with nothing standing in it, and every room can be
//	  reached; without the ways of the upper passage the rooms off it cannot,
//	  and with the wall the captain's door once had behind it put back, that
//	  door is named
//	added: 2026-12-24
//
//	ft:id=manufacture.vehicle.every_door_aboard_leads_somewhere
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEveryDoorAboardLeadsSomewhere(t *testing.T) {
	t.Parallel()
	spaces, ways, err := architeuthis.Ways()
	if err != nil {
		t.Fatal(err)
	}
	rooms := nearDoors(t, ways)
	found, err := massess.WaysThrough(spaces, ways, rooms)
	if err != nil {
		t.Fatal(err)
	}
	if shut := shutIn(t, found); len(shut) > 0 {
		t.Errorf("nobody can walk to %q", shut)
	}

	// with no way aft from the library, the four rooms of the upper deck
	found, err = massess.WaysThrough(spaces, slices.DeleteFunc(
		slices.Clone(ways), func(way massess.Way) bool {
			return slices.Contains(way.Between[:], "upper passage") &&
				!slices.Contains(way.Between[:], "cabin")
		}), nil)
	if err != nil {
		t.Fatal(err)
	}
	if shut := shutIn(t, found); !slices.Contains(shut, "cabin") ||
		!slices.Contains(shut, "wireless room") {
		t.Errorf("with the passage shut at both ends, shut in are %q", shut)
	}

	wall, err := ReadVehicleProfile("wall.yaml", []byte("version: 1\n"+
		"name: wall\npaint: [0.1,0.1,0.1]\ntrim: [0.1,0.1,0.1]\nparts:\n"+
		"  - {name: by-the-door, shape: box, finish: varnish, "+
		"at: [2.13,1.15,2.85], size: [0.05,2.30,1.3]}\n"))
	if err != nil {
		t.Fatal(err)
	}
	put, err := placedSolids(wall,
		maths.NewSubspace(maths.V(-2.80, -1.79, -23.60), maths.Identity, 1))
	if err != nil {
		t.Fatal(err)
	}
	found, err = massess.WaysThrough(spaces, ways, []massess.Placed{put})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(found, func(one sassess.Finding) bool {
		return one.Code == massess.CodeWayWalled
	}) {
		t.Errorf("a wall behind the captain's door was not named: %+v", found)
	}
}
