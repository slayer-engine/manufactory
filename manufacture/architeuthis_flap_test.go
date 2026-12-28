// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// The way through a door for a dog, in metres: how wide and high it is, how
// deep a door it goes through, and the highest sill a short leg steps over.
const (
	flapWide  = .238
	flapHigh  = .40
	flapDeep  = .20
	flapSill  = .021
	flapSwing = "flap/" // the pieces that move out of the dog's way
)

// swings says whether a piece of a flap moves when a dog pushes it.
func swings(name string) bool {
	return name == flapSwing+"leaf" || strings.HasPrefix(name, flapSwing+"felt")
}

// flapWay is the room a dog goes through, on both sides of the flap that hangs
// in a door which faces along z.
func flapWay(t *testing.T, room vehicleProfile) maths.Box {
	t.Helper()
	leaves := roomParts(room, flapSwing+"leaf")
	if len(leaves) != 1 {
		t.Fatalf("%d flaps in the door, want one", len(leaves))
	}
	box := partBox(t, leaves[0])
	mid := box.Min.Add(box.Max).Scale(.5)
	return maths.NewBox(maths.V(mid.X-flapWide/2, flapSill, mid.Z-flapDeep/2),
		maths.V(mid.X+flapWide/2, flapSill+flapHigh, mid.Z+flapDeep/2))
}

// inTheFlap are the parts that stay put and are in a dog's way.
func inTheFlap(t *testing.T, room vehicleProfile, way maths.Box) []string {
	t.Helper()
	var met []string
	for _, item := range room.parts {
		name := item.spec.Name
		if swings(name) || strings.HasPrefix(name, "hull/") ||
			strings.HasPrefix(name, "gas/") {
			continue
		}
		if vehicleBoxesOverlap(way, partBox(t, item)) {
			met = append(met, name)
		}
	}
	return met
}

// TestADogGoesThroughTheOwnersDoor
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: behind the flap in the owner's door there is a clear hole, low
//	enough to step into, with no bulkhead, panel or rug in it
//	ft:id=manufacture.architeuthis_flap.a_dog_goes_through
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestADogGoesThroughTheOwnersDoor(t *testing.T) {
	cabin := roomProfile(t, cabinRoom)
	for _, name := range inTheFlap(t, cabin, flapWay(t, cabin)) {
		t.Errorf("%s is in the way of the flap", name)
	}
}

// TestADogBesideTheFlapIsStopped
//
//	tests: inTheFlap
//	behaviour: a hand to one side the door itself is in the way
//	anti-test of: TestADogGoesThroughTheOwnersDoor
//	ft:id=manufacture.architeuthis_flap.beside_the_flap
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestADogBesideTheFlapIsStopped(t *testing.T) {
	cabin := roomProfile(t, cabinRoom)
	way := flapWay(t, cabin)
	way.Min.X += .10
	way.Max.X += .10
	if len(inTheFlap(t, cabin, way)) == 0 {
		t.Error("a dog goes through the door's own wood")
	}
}
