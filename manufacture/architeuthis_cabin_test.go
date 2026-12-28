// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// The owner's cabin, in the numbers its file is written in: metres, minus z
// forward, the hull's middle at hullX and hullY.
const (
	cabinRoom   = "architeuthis-owners-cabin"
	hullX       = 2.75
	hullY       = -1.96
	hullPlate   = 5.36
	ribFirst    = -2.53
	ribApart    = 1.56
	troughFloor = 5.0745 // the trough's inside, from the hull's middle
	troughLip   = 5.108  // and the top of its lips
	troughHalf  = .021   // from its middle to a lip
	lockerUnder = .60    // the under side of a locker's top
	lockerIn    = 4.28   // the inside of a locker's front, from hullX
	mostLamps   = 64     // past this the tracer guesses at its lamps
)

// roomProfile is a room's checked profile.
func roomProfile(t *testing.T, name string) vehicleProfile {
	t.Helper()
	row, err := KindNamed(name)
	if err != nil {
		t.Fatal(err)
	}
	profile, err := vehicleProfileOf(row)
	if err != nil {
		t.Fatal(err)
	}
	return profile
}

// partBox is the box of a part where it stands in its room.
func partBox(t *testing.T, item vehiclePart) maths.Box {
	t.Helper()
	box, err := item.localBounds()
	if err != nil {
		t.Fatalf("%s: %v", item.spec.Name, err)
	}
	return transformed(box, item.frame)
}

// roomParts are a room's parts whose names begin so.
func roomParts(profile vehicleProfile, names ...string) []vehiclePart {
	var found []vehiclePart
	for _, item := range profile.parts {
		for _, name := range names {
			if strings.HasPrefix(item.spec.Name, name) {
				found = append(found, item)
				break
			}
		}
	}
	return found
}

// plot is a piece of floor something stands on: what it is, and its least x,
// least z, most x and most z.
type plot struct {
	name string
	at   [4]float64
}

// The lounge chair and its stool, which the scene puts in the room, and how
// far the quilt hangs out past the bed's case.
var (
	chairPlot = plot{"chair", [4]float64{-.97, .93, -.13, 1.77}}
	stoolPlot = plot{"stool", [4]float64{-.35, .49, .31, 1.15}}
)

const quiltOut = .13

// stood is every piece of the cabin's floor that something stands on, between
// ankle and brow. The hull and the tubes on its ribs lean in over one's head,
// and a box round them would say they stand where they do not.
func stood(t *testing.T) []plot {
	t.Helper()
	const ankle, brow = .05, 1.80
	taken := []plot{chairPlot, stoolPlot}
	for _, item := range roomProfile(t, cabinRoom).parts {
		name := item.spec.Name
		if strings.HasPrefix(name, "hull/") ||
			strings.HasPrefix(name, "gas/") || name == "bed/quilt" ||
			name == "fore/fanlight" {
			continue
		}
		box, out := partBox(t, item), 0.0
		if box.Max.Y < ankle || box.Min.Y > brow {
			continue
		}
		if name == "bed/case" {
			out = quiltOut
		}
		taken = append(taken, plot{name, [4]float64{box.Min.X - out,
			box.Min.Z - out, box.Max.X + out, box.Max.Z + out}})
	}
	return taken
}

// inTheWay is what stops somebody so wide from standing at a place, or
// nothing.
func inTheWay(taken []plot, x, z, wide float64) string {
	for _, one := range taken {
		across := max(one.at[0]-x, x-one.at[2], 0)
		along := max(one.at[1]-z, z-one.at[3], 0)
		if math.Hypot(across, along) < wide/2 {
			return one.name
		}
	}
	return ""
}

// A floor is walked in steps this long.
const pace = .05

// cabinFloor is what of the cabin's floor there is to walk on: its least x and
// z, and its most.
var cabinFloor = [4]float64{-1.6, -2.6, 7.1, 2.6}

// walks says whether somebody so wide can get from one place on a floor to
// another.
func walks(floor [4]float64, taken []plot, from, to [2]float64, wide float64) bool {
	step := func(at [2]float64) [2]int {
		return [2]int{int(math.Round(at[0] / pace)),
			int(math.Round(at[1] / pace))}
	}
	goal, next := step(to), [][2]int{step(from)}
	seen := map[[2]int]bool{next[0]: true}
	for len(next) > 0 {
		here := next[0]
		next = next[1:]
		if here == goal {
			return true
		}
		for _, way := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			on := [2]int{here[0] + way[0], here[1] + way[1]}
			x, z := float64(on[0])*pace, float64(on[1])*pace
			if seen[on] || x < floor[0] || x > floor[2] || z < floor[1] ||
				z > floor[3] || inTheWay(taken, x, z, wide) != "" {
				continue
			}
			seen[on] = true
			next = append(next, on)
		}
	}
	return false
}

// Where one walks from and to in the cabin.
var (
	fromHallway = [2]float64{5.35, 2.2}
	walkedTo    = map[string][2]float64{
		"the door":            {5.35, -2.2},
		"the chair":           {.30, 1.60},
		"the bed's port side": {1.10, 0},
		"the bed's starboard": {4.40, 0},
	}
)

// A person's width with an elbow each side, and how wide the straight way from
// the hallway to the door is: as wide as the hallway's own opening.
const (
	personWide   = .60
	straightWide = .85
)

// TestOneCanWalkTheCabin
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: a person walks from the hallway to the door, the chair and both
//	sides of the bed, and the way to the door is straight
//	ft:id=manufacture.architeuthis_cabin.one_can_walk_the_cabin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestOneCanWalkTheCabin(t *testing.T) {
	taken := stood(t)
	for name, to := range walkedTo {
		if !walks(cabinFloor, taken, fromHallway, to, personWide) {
			t.Errorf("one cannot walk to %s", name)
		}
	}
	near := map[string]bool{}
	for z := fromHallway[1]; z >= walkedTo["the door"][1]; z -= pace {
		near[inTheWay(taken, fromHallway[0], z, straightWide)] = true
	}
	delete(near, "")
	for name := range near {
		t.Errorf("%s stands in the straight way to the door", name)
	}
}

// TestAChestAcrossTheCabinStopsOne
//
//	tests: walks, inTheWay
//	behaviour: with a chest across the room, or on the line to where the door
//	was before it was moved, the walk is refused
//	anti-test of: TestOneCanWalkTheCabin
//	ft:id=manufacture.architeuthis_cabin.a_chest_across_stops_one
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAChestAcrossTheCabinStopsOne(t *testing.T) {
	const oldDoor = 3.30
	taken := stood(t)
	if inTheWay(taken, oldDoor, 0, personWide) == "" {
		t.Error("the bed does not stand on the way to the old door")
	}
	taken = append(taken, plot{"chest", [4]float64{cabinFloor[0], -1.9,
		cabinFloor[2], -1.6}})
	if walks(cabinFloor, taken, fromHallway, walkedTo["the door"], personWide) {
		t.Error("one walks through a chest")
	}
}

// tubeAlong are places along a gas tube's middle line, from end to end.
func tubeAlong(item vehiclePart) []maths.Vec {
	const steps = 400
	var line []maths.Vec
	for i := range steps + 1 {
		x := item.spec.Size[0] * (float64(i)/steps - .5)
		line = append(line, item.frame.Out(item.spec.bent(maths.V(x, 0, 0))))
	}
	return line
}

// tubeStrays is how far a gas tube's skin comes out of the trough it lies in:
// out over the lips or in through the floor, and to either side.
func tubeStrays(item vehiclePart) (round, off float64) {
	thick := item.spec.Size[1]
	for _, at := range tubeAlong(item) {
		out := math.Hypot(at.X-hullX, at.Y-hullY)
		round = max(round, troughFloor-out+thick, out+thick-troughLip)
		rib := ribFirst + ribApart*math.Round((at.Z-ribFirst)/ribApart)
		off = max(off, math.Abs(at.Z-rib)+thick-troughHalf)
	}
	return round, off
}

// tubeEnds says what is wrong with a tube's ends: each is in a locker, under its
// top and behind its front, and in a socket.
func tubeEnds(item vehiclePart, sockets []vehiclePart) []string {
	var wrong []string
	line := tubeAlong(item)
	for _, at := range []maths.Vec{line[0], line[len(line)-1]} {
		if at.Y > lockerUnder || at.Y < 0 || math.Abs(at.X-hullX) < lockerIn {
			wrong = append(wrong, fmt.Sprintf("ends at %.2f, in no locker", at))
		}
		held := false
		for _, socket := range sockets {
			held = held || socket.frame.Origin.Sub(at).Len() < .005
		}
		if !held {
			wrong = append(wrong, fmt.Sprintf("ends at %.2f with no socket", at))
		}
	}
	return wrong
}

// TestEachTubeLiesOnItsRib
//
//	tests: vehiclePartSpec.bent, KindNamed, vehicleProfileOf
//	behaviour: every rib has one gas tube, which lies under the lips of its
//	trough from end to end, where nobody in the room sees it, and goes at each
//	end into a socket in a locker
//	ft:id=manufacture.architeuthis_cabin.each_tube_lies_on_its_rib
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEachTubeLiesOnItsRib(t *testing.T) {
	cabin := roomProfile(t, cabinRoom)
	tubes := roomParts(cabin, "gas/tube")
	ribs := roomParts(cabin, "hull/frame")
	if len(tubes) == 0 || len(tubes) != len(ribs) {
		t.Errorf("%d tubes for %d ribs", len(tubes), len(ribs))
	}
	for _, item := range tubes {
		if round, off := tubeStrays(item); round > 0 || off > 0 {
			t.Errorf("%s comes %.4f m out of its trough and %.4f to a side",
				item.spec.Name, round, off)
		}
		for _, wrong := range tubeEnds(item, roomParts(cabin, "gas/socket")) {
			t.Errorf("%s %s", item.spec.Name, wrong)
		}
	}
}

// tubeMeets are the parts a tube runs into or in front of. The hull carries it,
// the lockers take in its ends, and its own fittings hold it.
func tubeMeets(t *testing.T, item vehiclePart, all []vehiclePart) []string {
	t.Helper()
	thick := maths.V(item.spec.Size[1], item.spec.Size[1], item.spec.Size[1])
	line := tubeAlong(item)
	var met []string
	for _, other := range all {
		name := other.spec.Name
		if strings.HasPrefix(name, "hull/") || strings.HasPrefix(name, "gas/") ||
			strings.HasPrefix(name, "locker") {
			continue
		}
		box := partBox(t, other)
		for _, at := range line {
			glass := maths.NewBox(at.Sub(thick), at.Add(thick))
			if vehicleBoxesOverlap(box, glass) {
				met = append(met, name)
				break
			}
		}
	}
	return met
}

// TestTheTubesCrossNothing
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: no gas tube goes through a shelf, a wall, a picture or a lamp
//	ft:id=manufacture.architeuthis_cabin.the_tubes_cross_nothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheTubesCrossNothing(t *testing.T) {
	cabin := roomProfile(t, cabinRoom)
	for _, item := range roomParts(cabin, "gas/tube") {
		for _, name := range tubeMeets(t, item, cabin.parts) {
			t.Errorf("%s runs into %s", item.spec.Name, name)
		}
	}
}

// TestATubeMovedForwardMeetsTheBulkhead
//
//	tests: tubeMeets
//	behaviour: the first tube, moved a hand forward, is seen to run into the wall
//	anti-test of: TestTheTubesCrossNothing
//	ft:id=manufacture.architeuthis_cabin.a_tube_moved_forward
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestATubeMovedForwardMeetsTheBulkhead(t *testing.T) {
	cabin := roomProfile(t, cabinRoom)
	tube := roomParts(cabin, "gas/tube")[0]
	tube.frame.Origin.Z -= .12
	if len(tubeMeets(t, tube, cabin.parts)) == 0 {
		t.Error("a tube in the bulkhead is let through")
	}
}

// TestAStraightTubeLeavesItsRib
//
//	tests: vehiclePartSpec.bent
//	behaviour: the same tube with no bend is out of its trough and its lockers,
//	and one a centimetre aft is over the lip
//	anti-test of: TestEachTubeLiesOnItsRib
//	ft:id=manufacture.architeuthis_cabin.a_straight_tube_leaves_its_rib
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAStraightTubeLeavesItsRib(t *testing.T) {
	cabin := roomProfile(t, cabinRoom)
	tube := roomParts(cabin, "gas/tube")[0]
	tube.frame.Origin.Z += .01
	if _, off := tubeStrays(tube); off <= 0 {
		t.Error("a tube over the lip is let through")
	}
	tube.spec.Radius = 0
	round, _ := tubeStrays(tube)
	t.Logf("a straight tube is %.1f mm out of its trough", 1000*round)
	if round < .005 {
		t.Errorf("a straight tube is only %.4f m out", round)
	}
	if len(tubeEnds(tube, roomParts(cabin, "gas/socket"))) == 0 {
		t.Error("a straight tube is let end in no locker")
	}
}

// sameFloor says whether two things stand over the same floor.
func sameFloor(one, other maths.Box) bool {
	return one.Min.X < other.Max.X && other.Min.X < one.Max.X &&
		one.Min.Z < other.Max.Z && other.Min.Z < one.Max.Z
}

// TestNoRugLiesOnARug
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: the cabin's three rugs lie clear of one another, fringes and all
//	ft:id=manufacture.architeuthis_cabin.no_rug_lies_on_a_rug
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestNoRugLiesOnARug(t *testing.T) {
	rugs := roomParts(roomProfile(t, cabinRoom), "rug/")
	for i, one := range rugs {
		for _, other := range rugs[:i] {
			if sameFloor(partBox(t, one), partBox(t, other)) {
				t.Errorf("%s lies on %s", one.spec.Name, other.spec.Name)
			}
		}
	}
}

// TestARugPushedAftLiesOnAnother
//
//	tests: sameFloor
//	behaviour: a bedside rug where it used to be is seen to lie on the great one
//	anti-test of: TestNoRugLiesOnARug
//	ft:id=manufacture.architeuthis_cabin.a_rug_pushed_aft
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestARugPushedAftLiesOnAnother(t *testing.T) {
	cabin := roomProfile(t, cabinRoom)
	bedside := partBox(t, roomParts(cabin, "rug/bedside")[0])
	bedside.Max.Z += .37
	if !sameFloor(bedside, partBox(t, roomParts(cabin, "rug/great")[0])) {
		t.Error("a rug on a rug is not seen")
	}
}

// lampPointsOf counts the points a room's lamps are to the tracer.
func lampPointsOf(lamps []vehicleLamp) int {
	count := 0
	for _, lamp := range lamps {
		count += len(lamp.points())
	}
	return count
}

// TestTheCabinAndTheLibraryKeepUnderTheLamps
//
//	tests: vehicleLamp.points
//	behaviour: the two rooms drawn together have no more lamps than the tracer
//	asks one by one
//	ft:id=manufacture.architeuthis_cabin.keep_under_the_lamps
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheCabinAndTheLibraryKeepUnderTheLamps(t *testing.T) {
	cabin := lampPointsOf(roomProfile(t, cabinRoom).lamps)
	library := lampPointsOf(roomProfile(t, "architeuthis-library").lamps)
	t.Logf("%d points in the cabin and %d in the library", cabin, library)
	if cabin+library > mostLamps {
		t.Errorf("%d points of light, over %d", cabin+library, mostLamps)
	}
}

// TestAWidthOnEveryLampIsTooMany
//
//	tests: vehicleLamp.points
//	behaviour: the count sees that a lamp with a width is nine
//	anti-test of: TestTheCabinAndTheLibraryKeepUnderTheLamps
//	ft:id=manufacture.architeuthis_cabin.a_width_on_every_lamp
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAWidthOnEveryLampIsTooMany(t *testing.T) {
	lamps := append([]vehicleLamp(nil), roomProfile(t, cabinRoom).lamps...)
	for i := range lamps {
		lamps[i].Across = .1
	}
	if count := lampPointsOf(lamps); count <= mostLamps {
		t.Errorf("%d points, and it is let through", count)
	}
}

// green says whether a lamp's light is green.
func green(lamp vehicleLamp) bool {
	return lamp.Tint[1] > 1.2*max(lamp.Tint[0], lamp.Tint[2])
}

// TestNoLampInTheCabinIsGreen
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: no lamp lights the cabin green
//	ft:id=manufacture.architeuthis_cabin.no_lamp_is_green
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestNoLampInTheCabinIsGreen(t *testing.T) {
	for _, lamp := range roomProfile(t, cabinRoom).lamps {
		if green(lamp) {
			t.Errorf("%s is green: %v", lamp.Name, lamp.Tint)
		}
	}
}

// TestTheOldGreenLampIsSeen
//
//	tests: green
//	behaviour: the lamp that turned the cabin's port side green is told
//	anti-test of: TestNoLampInTheCabinIsGreen
//	ft:id=manufacture.architeuthis_cabin.the_old_green_lamp
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheOldGreenLampIsSeen(t *testing.T) {
	if !green(vehicleLamp{Tint: [3]float64{.3511, 1, .1910}}) {
		t.Error("a green lamp is not seen")
	}
}

// knobbed is how many of a room's cupboards have a knob on them, and how many
// there are.
func knobbed(t *testing.T, items []vehiclePart) (with, all int) {
	t.Helper()
	const proud = .02
	for _, item := range items {
		if item.spec.Shape != "raised-panel" {
			continue
		}
		all++
		box := partBox(t, item)
		for _, knob := range items {
			at := knob.frame.Out(maths.Vec{})
			if strings.Contains(knob.spec.Name, "knob") &&
				at.X > box.Min.X-proud && at.X < box.Max.X+proud &&
				at.Y > box.Min.Y && at.Y < box.Max.Y &&
				at.Z > box.Min.Z-proud && at.Z < box.Max.Z+proud {
				with++
				break
			}
		}
	}
	return with, all
}

// TestEveryCupboardHasAKnob
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: each panelled cupboard in the cabin can be opened
//	ft:id=manufacture.architeuthis_cabin.every_cupboard_has_a_knob
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEveryCupboardHasAKnob(t *testing.T) {
	with, all := knobbed(t, roomParts(roomProfile(t, cabinRoom), "fore/",
		"aft/", "locker"))
	t.Logf("%d cupboards, %d with a knob", all, with)
	if with != all || all == 0 {
		t.Errorf("%d of %d cupboards have a knob", with, all)
	}
}

// TestACupboardWithNoKnobIsSeen
//
//	tests: knobbed
//	behaviour: the panels alone count as cupboards one cannot open
//	anti-test of: TestEveryCupboardHasAKnob
//	ft:id=manufacture.architeuthis_cabin.a_cupboard_with_no_knob
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestACupboardWithNoKnobIsSeen(t *testing.T) {
	with, all := knobbed(t, roomParts(roomProfile(t, cabinRoom), "fore/low"))
	if with != 0 || all == 0 {
		t.Errorf("%d of %d bare panels have a knob", with, all)
	}
}

// pastPlate is how far the farthest corner of a box stands past the hull's plate.
func pastPlate(box maths.Box) float64 {
	far := math.Inf(-1)
	for _, x := range []float64{box.Min.X, box.Max.X} {
		for _, y := range []float64{box.Min.Y, box.Max.Y} {
			far = max(far, math.Hypot(x-hullX, y-hullY)-hullPlate)
		}
	}
	return far
}

// TestTheCabinsJoineryKeepsInsideTheHull
//
//	tests: KindNamed, vehicleProfileOf
//	behaviour: no panel, rail or locker comes out through the plate
//	ft:id=manufacture.architeuthis_cabin.joinery_keeps_inside
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheCabinsJoineryKeepsInsideTheHull(t *testing.T) {
	for _, item := range roomParts(roomProfile(t, cabinRoom), "fore/low",
		"fore/rail", "fore/top", "aft/low", "aft/rail", "locker") {
		if far := pastPlate(partBox(t, item)); far > 0 {
			t.Errorf("%s stands %.3f m outside the hull", item.spec.Name, far)
		}
	}
}

// TestARailThroughTheHullIsSeen
//
//	tests: pastPlate
//	behaviour: the starboard rail as it was is told to come out of the hull
//	anti-test of: TestTheCabinsJoineryKeepsInsideTheHull
//	ft:id=manufacture.architeuthis_cabin.a_rail_through_the_hull
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestARailThroughTheHullIsSeen(t *testing.T) {
	was := maths.NewBox(maths.V(3.81, 1.03, -2.695), maths.V(7.80, 1.08, -2.635))
	if pastPlate(was) <= 0 {
		t.Error("a rail out through the plate is not seen")
	}
}
