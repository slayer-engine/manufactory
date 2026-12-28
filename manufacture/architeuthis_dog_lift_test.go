// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
)

// The dogs' lift, in metres. A skull is .060 across, and a gap that is under
// three quarters of that keeps it out. The place is what the bow keeps for it.
const (
	liftRoom   = "architeuthis-dog-lift"
	liftGap    = .045
	liftWide   = .35
	liftHigh   = .50
	liftTravel = 3.75
	liftBack   = -.605
	liftFront  = .37
	liftPlate  = .751
	liftSide   = .364
	liftSpeed  = .26  // m/s on the whole. Picked: faster, and a dog braces
	liftOpen   = .177 // how far a leaf goes
	liftEars   = .56  // how high its walls are closed, over a dog's ears
)

// liftDoors are the leaves of its doors, by their mounts.
var liftDoors = []string{"door/cage-after", "door/cage-fore",
	"door/low-after", "door/low-fore", "door/high-after", "door/high-fore"}

// liftWall is a wall of the lift that a dog could try: what the names of its
// parts begin with, where it stands across itself, where it begins and ends
// along itself, and how high its floor is. alongX says which way it runs.
type liftWall struct {
	name             string
	alongX           bool
	across, from, to float64
	floor            float64
	parts            []string
}

// liftWalls are all its walls, with every door shut.
func liftWalls() []liftWall {
	car, shaft := []string{"car/"}, []string{"shaft/"}
	engine := []string{"case/"}
	return []liftWall{
		{"car, after", true, .336, -.42, .30, .02, car},
		{"car, fore", true, -.336, -.42, .30, .02, car},
		{"car, sea", false, -.424, -.33, .33, .02, car},
		{"car, door", false, .313, -.33, .33, .03,
			[]string{"car/", "door-cage/"}},
		{"lower landing", false, .350, -.355, .355, .03,
			[]string{"landing/", "door-low/"}},
		{"upper landing", false, .350, -.355, .355, liftTravel + .03,
			[]string{"landing/", "door-high/"}},
		{"shaft, after", true, .356, -.46, .34, 0, shaft},
		{"shaft, fore", true, -.356, -.46, .34, 0, shaft},
		{"shaft, sea", false, -.467, -.35, .08, 0, shaft},
		{"engine, sea", false, -.602, .09, .355, 0, engine},
		{"engine, after", true, .361, -.60, -.47, 0, engine},
		{"engine, fore", true, .0855, -.60, -.47, .025, engine},
	}
}

// shut is where a wall is open and where it is not, in small squares, row by
// row from its floor.
func (wall liftWall) shut(t *testing.T, lift vehicleProfile,
	square float64) [][]bool {
	t.Helper()
	const thick = .014 // how far to either side of its middle it reaches
	long := int((wall.to - wall.from) / square)
	rows := make([][]bool, int(liftEars/square))
	for i := range rows {
		rows[i] = make([]bool, long)
	}
	for _, item := range roomParts(lift, wall.parts...) {
		box := partBox(t, item)
		from, to, near, far := box.Min.Z, box.Max.Z, box.Min.X, box.Max.X
		if wall.alongX {
			from, to, near, far = near, far, from, to
		}
		if near > wall.across+thick || far < wall.across-thick {
			continue
		}
		for i := range rows {
			y := wall.floor + (float64(i)+.5)*square
			for k := range rows[i] {
				x := wall.from + (float64(k)+.5)*square
				rows[i][k] = rows[i][k] || y > box.Min.Y && y < box.Max.Y &&
					x > from && x < to
			}
		}
	}
	return rows
}

// widest is the side of the largest square hole in a wall.
func (wall liftWall) widest(t *testing.T, lift vehicleProfile) float64 {
	t.Helper()
	const square = .005
	rows := wall.shut(t, lift, square)
	most, before := 0, make([]int, len(rows[0])+1)
	for _, row := range rows {
		now := make([]int, len(before))
		for k, closed := range row {
			if !closed {
				now[k+1] = 1 + min(now[k], before[k], before[k+1])
				most = max(most, now[k+1])
			}
		}
		before = now
	}
	return float64(most) * square
}

// posedLift is the lift in one of its poses.
func posedLift(t *testing.T, pose string) vehicleProfile {
	t.Helper()
	row, err := PosedKind(liftRoom, pose, "")
	if err != nil {
		t.Fatal(err)
	}
	lift, err := vehicleProfileOf(row)
	if err != nil {
		t.Fatal(err)
	}
	return lift
}

// liftBars are the thin uprights in the car, the doors, the landings and the
// foot of the shaft that are no corner of anything and no edge of a doorway.
func liftBars(t *testing.T, lift vehicleProfile) (bars []string) {
	t.Helper()
	const tall, thin = .15, .019
	corners := []string{"car/corner", "car/jamb", "shaft/corner", "case/corner",
		"landing/bead", "landing-high/post"}
	for _, item := range roomParts(lift, "cage/", "car/", "ceiling/", "door-",
		"landing", "shaft/", "case/", "tube/") {
		size := partBox(t, item)
		wide, high, deep := size.Max.X-size.Min.X, size.Max.Y-size.Min.Y,
			size.Max.Z-size.Min.Z
		if high > tall && wide < thin && deep < thin &&
			!slices.ContainsFunc(corners, func(name string) bool {
				return strings.HasPrefix(item.spec.Name, name)
			}) {
			bars = append(bars, item.spec.Name)
		}
	}
	return bars
}

// liftFaults are what is wrong with how a clip moves the lift: the weight not
// going with the car, a door open where there is no floor, or a car in a hurry.
func liftFaults(spec vehicleSpec, clip vehicleClip) []string {
	var faults []string
	was, before := map[string]float64{}, 0.0
	for i, key := range clip.Keys {
		now := spec.vehicleStance.over(key.vehicleStance).Slides
		at := key.At.after()
		say := func(what string) {
			faults = append(faults, fmt.Sprintf("%g s: %s", at, what))
		}
		if now["cage"] != now["bone"] {
			say("the weight is not where the rope has it")
		}
		for _, door := range liftDoors {
			if now[door] > 0 && (strings.HasPrefix(door, "door/low") &&
				now["cage"] != 0 || strings.HasPrefix(door, "door/high") &&
				now["cage"] != liftTravel) {
				say(door + " is open and the car is not there")
			}
			if i > 0 && was["cage"] != now["cage"] && was[door]+now[door] > 0 {
				say(door + " is open as it goes")
			}
		}
		if far := math.Abs(now["cage"] - was["cage"]); i > 0 &&
			far > liftSpeed*(at-before) {
			say("too fast")
		}
		was, before = now, at
	}
	return faults
}

// TestADogCannotFallOutOfItsLift
//
//	tests: PosedKind, vehicleProfileOf
//	behaviour: with its doors shut no hole in the car, either landing, the foot of
//	  the shaft or the engine's case is over three quarters of a small dog's skull
//	ft:id=manufacture.architeuthis_dog_lift.no_gap_for_a_head
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestADogCannotFallOutOfItsLift(t *testing.T) {
	lift := posedLift(t, "shut")
	for _, wall := range liftWalls() {
		if gap := wall.widest(t, lift); gap > liftGap {
			t.Errorf("%s: a hole of %.3f m", wall.name, gap)
		}
	}
}

// TestAMissingPaneIsSeen is the anti-test.
//
//	tests: liftWall.widest
//	behaviour: with the glass and its frames gone, every wall is said to be open
//	anti-test of: TestADogCannotFallOutOfItsLift
//	ft:id=manufacture.architeuthis_dog_lift.a_missing_pane_is_seen
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAMissingPaneIsSeen(t *testing.T) {
	lift := posedLift(t, "shut")
	lift.parts = slices.DeleteFunc(slices.Clone(lift.parts),
		func(item vehiclePart) bool {
			return strings.Contains(item.spec.Name, "/glass") ||
				strings.Contains(item.spec.Name, "/frame")
		})
	for _, wall := range liftWalls() {
		if gap := wall.widest(t, lift); gap <= liftGap {
			t.Errorf("%s: no glass, and the widest hole is %.3f m", wall.name,
				gap)
		}
	}
}

// TestThereAreNoBarsInTheDogsLift
//
//	tests: PosedKind, vehicleProfileOf
//	behaviour: no thin upright stands in the car, the doors, the landings or the
//	  foot of the shaft but at a corner or a doorway's edge: behind bars two dogs
//	  are in a cage. A corner post stood in the middle of a side is said
//	ft:id=manufacture.architeuthis_dog_lift.there_are_no_bars
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestThereAreNoBarsInTheDogsLift(t *testing.T) {
	lift := posedLift(t, "shut")
	if bars := liftBars(t, lift); len(bars) > 0 {
		t.Errorf("it has bars: %v", bars)
	}
	bar := roomParts(lift, "car/corner")[0]
	bar.spec.Name = "car/bar"
	lift.parts = append(slices.Clone(lift.parts), bar)
	if len(liftBars(t, lift)) != 1 {
		t.Error("a bar was not seen")
	}
}

// seenThrough is the share of what is behind a row of panes that reaches an eye
// straight before them, each pane of the finish named: what neither of its two
// faces mirrors or gives back as paint does.
func seenThrough(finishes ...string) float64 {
	looks, share := vehicleFinishes(maths.Light{}, maths.Light{}), 1.0
	for _, name := range finishes {
		glass := looks[vehicleMaterials[name]]
		mirrored := (glass.Index - 1) / (glass.Index + 1)
		face := glass.Through * (1 - glass.Gloss*mirrored*mirrored)
		share *= face * face
	}
	return share
}

// TestTheDogsAreSeenThroughTheirDoors
//
//	tests: vehicleFinishes, PosedKind
//	behaviour: the two pairs of shut doors take under a tenth of what is behind
//	  them, and no pane of the lift gives back light as paint does, which would lie
//	  like a mist over a black coat; two panes of clear-glass take more
//	ft:id=manufacture.architeuthis_dog_lift.the_dogs_are_seen
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheDogsAreSeenThroughTheirDoors(t *testing.T) {
	const least = .90
	lift := posedLift(t, "shut")
	looks := vehicleFinishes(maths.Light{}, maths.Light{})
	for _, item := range lift.parts {
		if item.glazed() && looks[item.finish].Through < 1 {
			t.Errorf("%s gives back light as paint does", item.spec.Name)
		}
	}
	doors := []string{roomParts(lift, "door-low/glass")[0].spec.Finish,
		roomParts(lift, "door-cage/glass")[0].spec.Finish}
	if share := seenThrough(doors...); share < least {
		t.Errorf("only %.3f comes through %v", share, doors)
	}
	if share := seenThrough("clear-glass", "clear-glass"); share >= least {
		t.Errorf("clear-glass lets %.3f through, so this proves nothing", share)
	}
}

// wayInto is how wide and how high the way into the lift is at a floor: between
// whatever is nearest to its middle at either side, and under what is over it.
func wayInto(t *testing.T, lift vehicleProfile, floor float64) (wide,
	high float64) {
	t.Helper()
	const near, far, low = .300, .372, .025
	wide, high = 1, 1
	for _, item := range lift.parts {
		box := partBox(t, item)
		if box.Max.X < near || box.Min.X > far || box.Max.Y < floor+low ||
			box.Min.Y > floor+1 {
			continue
		}
		if box.Min.Z < 0 && box.Max.Z > 0 {
			high = min(high, box.Min.Y-floor-rideTop)
			continue
		}
		if box.Min.Y < floor+liftHigh {
			wide = min(wide, 2*max(box.Min.Z, -box.Max.Z))
		}
	}
	return wide, high
}

// TestTheDogsLiftKeepsToItsPlace
//
//	tests: PosedKind, vehicleProfileOf
//	behaviour: up or down, nothing of it is outside the place the bow keeps for
//	  it, and the way in is as wide and as high as was promised; shut, there is
//	  no way in
//	ft:id=manufacture.architeuthis_dog_lift.keeps_to_its_place
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheDogsLiftKeepsToItsPlace(t *testing.T) {
	for pose, floor := range map[string]float64{"down": 0, "up": liftTravel} {
		lift := posedLift(t, pose)
		for _, item := range lift.parts {
			box, front := partBox(t, item), liftFront
			if strings.HasPrefix(item.spec.Name, "landing/") {
				front = liftPlate
			}
			if box.Min.X < liftBack || box.Max.X > front ||
				box.Min.Z < -liftSide-1e-9 || box.Max.Z > liftSide+1e-9 {
				t.Errorf("%s: %s is at %v", pose, item.spec.Name, box)
			}
		}
		if wide, high := wayInto(t, lift, floor); wide < liftWide ||
			high < liftHigh {
			t.Errorf("%s: the way in is %.3f by %.3f m", pose, wide, high)
		}
	}
	if wide, _ := wayInto(t, posedLift(t, "shut"), 0); wide > .02 {
		t.Errorf("shut, there is still a way in of %.3f m", wide)
	}
}

// TestTheDogsLiftGoesAsALiftShould
//
//	tests: builtinSpec
//	behaviour: in every clip the weight goes with the car, no door is open but
//	  where the car is level and still, and it is never in a hurry
//	ft:id=manufacture.architeuthis_dog_lift.goes_as_it_should
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheDogsLiftGoesAsALiftShould(t *testing.T) {
	spec, err := builtinSpec(liftRoom)
	if err != nil {
		t.Fatal(err)
	}
	if len(spec.Clips) == 0 {
		t.Fatal("it does not go")
	}
	for _, name := range slices.Sorted(maps.Keys(spec.Clips)) {
		for _, fault := range liftFaults(spec, spec.Clips[name]) {
			t.Errorf("%s: %s", name, fault)
		}
	}
}

// TestALiftWithAnOpenDoorIsRefused is the anti-test.
//
//	tests: liftFaults
//	behaviour: a clip that leaves with one leaf of the lower door open, and one
//	  that leaves its weight behind, are each said
//	anti-test of: TestTheDogsLiftGoesAsALiftShould
//	ft:id=manufacture.architeuthis_dog_lift.an_open_door_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestALiftWithAnOpenDoorIsRefused(t *testing.T) {
	spec, err := builtinSpec(liftRoom)
	if err != nil {
		t.Fatal(err)
	}
	for joint, value := range map[string]float64{"door/low-after": liftOpen,
		"bone": 0} {
		clip := spec.Clips["up"]
		clip.Keys = slices.Clone(clip.Keys)
		for i := range clip.Keys {
			clip.Keys[i].Slides = maps.Clone(clip.Keys[i].Slides)
			clip.Keys[i].Slides[joint] = value
		}
		if len(liftFaults(spec, clip)) == 0 {
			t.Errorf("%s stays at %g, and nothing is said", joint, value)
		}
	}
}

// TestNothingInTheDogsLiftGoesThroughAnything
//
//	tests: AssessVehicle, PosedKind
//	behaviour: as it goes up, goes down, and takes a ride, no part is carried through
//	  another, and none of it floats. The rope is let off: it goes with what is
//	  clamped to it, and a recipe can only draw it standing still
//	ft:id=manufacture.architeuthis_dog_lift.nothing_goes_through
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=TestAWingThatBeatsInItsShutCaseIsFound is the check's own
//	added: 2026-12-24
func TestNothingInTheDogsLiftGoesThroughAnything(t *testing.T) {
	t.Parallel()
	for _, pose := range []string{"going-up", "going-down", "ride"} {
		row, err := PosedKind(liftRoom, pose, "")
		if err != nil {
			t.Fatal(err)
		}
		for _, one := range found(t, row, massess.CodeSweptThrough,
			massess.CodePartFloating) {
			if strings.Contains(one.Message, "carries rope/loop#") {
				continue
			}
			t.Errorf("%s: %s: %s", pose, one.Code, one.Message)
		}
	}
}
