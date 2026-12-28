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

// The upper passage and the gangway aft of it, in metres.
const (
	upperPassage = "architeuthis-upper-passage"
	gangwayRoom  = "architeuthis-engine-gangway"
	tallMan      = 1.93 // whom she has to let through upright
	shoulders    = .56  // how wide a way he walks in
	gangwayDeck  = 2.94 // over the shaft
	gangwayUnder = 2.84 // the lowest of what carries the deck
)

// headroom is the lowest thing over a strip of a passage down its middle, from
// so far aft to so far, and what it is.
func headroom(t *testing.T, room string, wide, from, to float64) (float64,
	string) {
	t.Helper()
	least, which := math.Inf(1), ""
	for _, item := range roomProfile(t, room).parts {
		box := partBox(t, item)
		if box.Max.X <= -wide/2 || box.Min.X >= wide/2 || box.Max.Z <= from ||
			box.Min.Z >= to || box.Max.Y < .05 { // a runner is walked on
			continue
		}
		if box.Min.Y < least {
			least, which = box.Min.Y, item.spec.Name
		}
	}
	return least, which
}

// TestATallManWalksTheUpperPassageUpright
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: down the middle of the passage, as wide as shoulders, nothing is
//	  lower than a man of 1.93 m from the library's arch to the step at the
//	  after door, and in a strip as wide as the passage the brackets are
//	ft:id=manufacture.architeuthis_upper_passage.a_tall_man_walks_upright
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestATallManWalksTheUpperPassageUpright(t *testing.T) {
	const fore, aft = -7.2, 6.85
	high, which := headroom(t, upperPassage, shoulders, fore, aft)
	t.Logf("%.2f m under %s", high, which)
	if high < tallMan {
		t.Errorf("%s is %.2f m over the sole", which, high)
	}
	if high, _ := headroom(t, upperPassage, 1.1, fore, aft); high >= tallMan {
		t.Error("nothing on the walls was seen, so this proves nothing")
	}
}

// underGangway is the lowest that what carries the gangway goes, at a place
// along the engine: the strings of its steps, and then the walk's channels.
func underGangway(z float64) float64 {
	const foot, head, rise = .305, 1.58, .10889 / .160
	if z >= head {
		return gangwayUnder
	}
	return 1.99 + rise*(z-foot)
}

// intoTheGangway is how far the engine comes up into the gangway, at the worst,
// where the gangway hangs so far under its own place; under nought she is clear.
func intoTheGangway(faces []maths.Vec, low float64) float64 {
	worst := math.Inf(-1)
	for _, p := range faces {
		if p.X > 1.12 && p.X < 1.94 && p.Z > .305 && p.Z < 12.395 {
			worst = max(worst, p.Y-underGangway(p.Z)+low)
		}
	}
	return worst
}

// TestTheGangwayTouchesTheEngineNowhere
//
//	tests: EachWaysPart, vehicleProfileOf
//	behaviour: nothing of the engine under the gangway comes up to what carries
//	  it, and a gangway a hand lower would lie on her; what is over it leaves a
//	  tall man his hat, and the sensor bay's foot as it was, through the hull,
//	  would not
//	ft:id=manufacture.architeuthis_upper_passage.gangway_touches_nothing
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheGangwayTouchesTheEngineNowhere(t *testing.T) {
	t.Parallel()
	var points []maths.Vec
	err := EachWaysPart(machineOf(t, engineRoom(t).Machinery[0]),
		maths.Local(), func(ref sassess.PartRef) {
			part, _ := ref.Value.(massess.LookPart)
			for _, face := range part.Faces {
				if face[0].Y < 3.2 { // her lamps hang outboard of it
					points = append(points, face[:]...)
				}
			}
		})
	if err != nil {
		t.Fatal(err)
	}
	into := intoTheGangway(points, 0)
	t.Logf("she is %.3f m under it", -into)
	if into >= 0 {
		t.Errorf("the engine comes %.3f m up into the gangway", into)
	}
	if intoTheGangway(points, .10) < 0 {
		t.Error("a gangway a hand lower was said to clear her")
	}
	foot := partBox(t, roomParts(roomProfile(t, "architeuthis-inner-hull"),
		"porcupine/pylon-saddle")[0]).Min.Y
	if foot-gangwayDeck < tallMan {
		t.Errorf("the sensor bay's foot is %.2f m over the deck",
			foot-gangwayDeck)
	}
	const was = 4.575
	if was-gangwayDeck >= tallMan {
		t.Error("it would have cleared him as it was, so this proves nothing")
	}
}

// upperFloors are the floors from the library's arch aft to the garage's stair,
// for a dog, in the ship's own metres.
func upperFloors() []massess.WaysFloor {
	area := func(x0, x1, z0, z1 float64) maths.Box {
		return maths.NewBox(maths.V(x0, 0, z0), maths.V(x1, 1, z1))
	}
	return []massess.WaysFloor{
		{Name: "landing", Level: 1.96, Area: area(-.90, 2.10, 1.49, 2.30)},
		{Name: "gangway", Level: gangwayDeck, Area: area(.95, 2.10, 3.38, 14.40)},
		// forward of this it is the library's sole
		{Name: "upper passage", Level: 1.96, Area: area(-1.2, 1.5, -13.36, 1.38)},
	}
}

// layRooms draws each room once for all the specified floor checks.
func layRooms(t *testing.T, aboard, gangway []pawScenario) {
	t.Helper()
	rooms, err := architeuthis.Rooms()
	if err != nil {
		t.Fatal(err)
	}

	for _, room := range rooms {
		if room.Kind != upperPassage && room.Kind != gangwayRoom {
			continue
		}
		row, err := VehicleNamed(room.Kind)
		if err != nil {
			t.Fatal(err)
		}
		at := maths.NewSubspace(vehicleVec(room.At), maths.Identity, 1)
		if err := EachWaysPart(row, at, func(ref sassess.PartRef) {
			// a runner is flat, and a great many knots
			if !strings.HasPrefix(ref.Path, "runner/") {
				layScenarios(aboard, ref)
				if room.Kind == gangwayRoom {
					layScenarios(gangway, ref)
				}
			}
		}); err != nil {
			t.Fatal(err)
		}
	}
}

// TestADogCanWalkAftOverTheEngine
//
//	tests: architeuthis.Rooms, VehicleNamed, assess.WaysNet.Said
//	behaviour: from the library's arch to the gate at the garage's stair there is
//	  nowhere a small dog could fall or put a foot through, and its steps are
//	  dogs' steps; without the walk's wires, the gate, or the backs of the
//	  steps, more is said
//	ft:id=manufacture.architeuthis_upper_passage.a_dog_can_walk_aft
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestADogCanWalkAftOverTheEngine(t *testing.T) {
	t.Parallel()
	floors := upperFloors()
	aboard := pawScenarios(floors)
	// The gangway alone, at the landing and the last of the walk.
	some := slices.Clone(floors[:2])
	some[1].Area.Min.Z = 12.6
	cases := pawScenarios(some, "walk/wire", "gate/", "step/riser")
	layRooms(t, aboard, cases)
	for _, one := range aboard[0].said() {
		t.Errorf("%s: %s", one.Code, one.Message)
	}
	checkMissingParts(t, cases)
}

// besideTheArch is how far apart the library's boards and the passage's are
// under the arch between them, for a sill that is so much shorter each way.
func besideTheArch(t *testing.T, short float64) float64 {
	t.Helper()
	rooms, err := architeuthis.Rooms()
	if err != nil {
		t.Fatal(err)
	}
	nought := map[string]float64{}
	for _, room := range rooms {
		nought[room.Kind] = room.At[2]
	}
	own := func(room, name string) maths.Box {
		return partBox(t, roomParts(roomProfile(t, room), name)[0])
	}
	sill := own(upperPassage, "sole/sill-fore")
	return max(
		sill.Min.Z+short+nought[upperPassage]-
			own(libraryRoom, "sole/boards-port").Max.Z-nought[libraryRoom],
		own(upperPassage, "sole/plank").Min.Z-sill.Max.Z+short)
}

// TestThereIsAFloorUnderTheArch
//
//	tests: architeuthis.Rooms, vehicleProfileOf
//	behaviour: the sill under the arch reaches the library's boards on one side
//	  and the passage's on the other, and a hand shorter it would not
//	ft:id=manufacture.architeuthis_upper_passage.a_floor_under_the_arch
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestThereIsAFloorUnderTheArch(t *testing.T) {
	if gap := besideTheArch(t, 0); gap > 0 {
		t.Errorf("there is a gap of %.3f m by the sill", gap)
	}
	if besideTheArch(t, .10) <= 0 {
		t.Error("a sill a hand short was said to reach")
	}
}

// TestTwoDogsPassInTheUpperPassage
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: at a dog's height the passage is clear for two of them side by
//	  side with a hand between, all its length; and not for six
//	ft:id=manufacture.architeuthis_upper_passage.two_dogs_pass
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTwoDogsPassInTheUpperPassage(t *testing.T) {
	dog := massess.SmallDog()
	clear := func(dogs float64) bool {
		wide := dogs*dog.Breast + (dogs+1)*.10
		return !slices.ContainsFunc(roomProfile(t, upperPassage).parts,
			func(item vehiclePart) bool {
				box := partBox(t, item)
				return box.Max.Y > .05 && box.Min.Y < dog.Ears &&
					box.Min.X < wide/2 && box.Max.X > -wide/2 &&
					box.Max.Z > -7.2 && box.Min.Z < 6.85
			})
	}
	if !clear(2) {
		t.Error("two dogs cannot pass each other")
	}
	if clear(6) {
		t.Error("six abreast were let through, so this proves nothing")
	}
}
