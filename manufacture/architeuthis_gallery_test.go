// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"cmp"
	"math"
	"os"
	"path"
	"slices"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/manufacture/machines/vehicles/watercraft/submarines/architeuthis"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// The engine's gallery, in metres, in the engine's own place.
const (
	galleryRoom  = "architeuthis-engine-gallery"
	gallerySole  = -1.79
	shaftHousing = 37.20 // where the screw's shaft goes into its housing
	hatchRadius  = 3.20  // of the guard's wires, about the shaft
	hatchLip     = -15.0 // where the open hatch begins, in degrees
)

// engineRoom is the row of the ship's table that has the engine in it.
func engineRoom(t *testing.T) architeuthis.Room {
	t.Helper()
	rooms, err := architeuthis.Rooms()
	if err != nil {
		t.Fatal(err)
	}
	at := slices.IndexFunc(rooms, func(room architeuthis.Room) bool {
		return room.Kind == galleryRoom
	})
	if at < 0 {
		t.Fatal("there is no gallery in the ship")
	}
	return rooms[at]
}

// machineOf is a machine of the ship's, as a room asks for it.
func machineOf(t *testing.T, machine architeuthis.Machine) Kind {
	t.Helper()
	spec, err := readEmbeddedMechanism(
		path.Join("machines", machine.File+".yaml"))
	if err != nil {
		t.Fatal(err)
	}
	view, err := mechanismSelection(spec, machine.Component)
	if err != nil {
		t.Fatal(err)
	}
	return kind{name: view.name, how: view}
}

// hullInside is the radius of the inner hull at a place along her.
func hullInside(t *testing.T) func(z float64) float64 {
	t.Helper()
	hull := roomParts(roomProfile(t, "architeuthis-inner-hull"),
		"hull/pressure-lozenge")
	if len(hull) != 1 {
		t.Fatalf("%d parts are her inner hull", len(hull))
	}
	sections := hull[0].spec.Sections
	return func(z float64) float64 {
		for i := range len(sections) - 1 {
			fore, aft := sections[i], sections[i+1]
			if z >= fore[0] && z <= aft[0] {
				return fore[1] + (aft[1]-fore[1])*(z-fore[0])/(aft[0]-fore[0])
			}
		}
		return 0
	}
}

// throughTheHull is the furthest out through the hull that a machine goes, how
// far aft it reaches, and which part it is.
func throughTheHull(t *testing.T, machine Kind, at maths.Subspace) (out,
	aft float64, which string) {
	t.Helper()
	inside := hullInside(t)
	out, aft = math.Inf(-1), math.Inf(-1)
	err := EachWaysPart(machine, at, func(ref sassess.PartRef) {
		aft = max(aft, ref.Bounds.Max.Z)
		part, _ := ref.Value.(massess.LookPart)
		for _, face := range part.Faces {
			for _, corner := range face {
				past := math.Hypot(corner.X, corner.Y) - inside(corner.Z)
				if past > out {
					out, which = past, ref.Path
				}
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	return out, aft, which
}

// TestTheEngineIsInsideTheHull
//
//	tests: architeuthis.Rooms, mechanismSelection
//	behaviour: aboard, no part of the engine goes through the inner hull, and
//	  her shaft reaches the housing of the screw's; with the lining she is
//	  shown in alone she would go through, and her shaft would stop short
//	ft:id=manufacture.architeuthis_gallery.engine_is_inside
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheEngineIsInsideTheHull(t *testing.T) {
	t.Parallel()
	room := engineRoom(t)
	if len(room.Machinery) != 1 {
		t.Fatalf("the gallery has %d machines, want the engine",
			len(room.Machinery))
	}
	engine := room.Machinery[0]
	at := maths.NewSubspace(vehicleVec(room.At), maths.Identity, 1)
	out, aft, which := throughTheHull(t, machineOf(t, engine), at)
	t.Logf("%.3f m clear of the hull at %s, and aft to %.2f", -out, which, aft)
	if out > 0 {
		t.Errorf("%s goes %.3f m through the hull", which, out)
	}
	if aft < shaftHousing {
		t.Errorf("her shaft stops at %.2f, %.2f m short", aft, shaftHousing-aft)
	}
	engine.Component = ""
	out, aft, _ = throughTheHull(t, machineOf(t, engine), at)
	if out <= 0 || aft >= shaftHousing {
		t.Error("she would have fitted lining and all, so this proves nothing")
	}
}

// hatchBar is a wire or a rail of the guard over the engine's open hatch: how
// far round the casing it is, how thick, and how high.
type hatchBar struct{ round, radius, high float64 }

// hatchBars are all of them, the lowest first.
func hatchBars(t *testing.T, raw []byte) []hatchBar {
	t.Helper()
	spec, err := readMechanism(raw)
	if err != nil {
		t.Fatal(err)
	}
	view, err := mechanismSelection(spec, "aboard/turbine/hatch-guard")
	if err != nil {
		t.Fatal(err)
	}
	var bars []hatchBar
	for _, part := range view.parts {
		if part.solid.Kind != "cylinder" {
			continue
		}
		mid, radius := part.motion.At(0).Origin, part.solid.Radius
		if math.Abs(math.Hypot(mid.X, mid.Y)-hatchRadius) > .002 {
			t.Errorf("%s is not on the casing", part.path)
		}
		bars = append(bars, hatchBar{math.Atan2(mid.Y, mid.X) * hatchRadius,
			radius, mid.Y + radius})
	}
	slices.SortFunc(bars, func(a, b hatchBar) int {
		return cmp.Compare(a.round, b.round)
	})
	return bars
}

// hatchGap is the widest gap in the guard, from the hatch's lip up, and how
// high the guard goes over the catwalk.
func hatchGap(t *testing.T, raw []byte) (widest, high float64) {
	t.Helper()
	top := hatchLip * maths.Degree * hatchRadius
	for _, bar := range hatchBars(t, raw) {
		widest = max(widest, bar.round-bar.radius-top)
		top, high = bar.round+bar.radius, max(high, bar.high-engineWalk)
	}
	return widest, high
}

// TestNoDogClimbsIntoTheTurbine
//
//	tests: readMechanism, mechanismSelection
//	behaviour: over the hatch that is open by the catwalk there is a guard as
//	  high as a small dog's ears, with no gap over 45 mm; with half its wires
//	  gone there is one
//	ft:id=manufacture.architeuthis_gallery.no_dog_in_the_turbine
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestNoDogClimbsIntoTheTurbine(t *testing.T) {
	raw, err := os.ReadFile(engineFile)
	if err != nil {
		t.Fatal(err)
	}
	if widest, high := hatchGap(t, raw); widest > engineGap ||
		high < engineFence {
		t.Errorf("the guard is %.3f m high, with a gap of %.4f m", high, widest)
	}
	fewer := strings.Replace(string(raw), "count: 14, turn-deg: 0.78",
		"count: 7, turn-deg: 1.56", 1)
	if widest, _ := hatchGap(t, []byte(fewer)); widest <= engineGap {
		t.Errorf("half the wires are gone and the widest gap is %.4f m", widest)
	}
}

// galleryFloors are the gallery's sole and the engine's catwalk, for a dog.
func galleryFloors() []massess.WaysFloor {
	return []massess.WaysFloor{
		{Name: "gallery", Level: gallerySole, Area: maths.Box{
			Min: maths.V(-4.9, -2, -8.4), Max: maths.V(4.9, -1.7, .15)}},
		{Name: "catwalk", Level: engineWalk, Area: maths.Box{
			Min: maths.V(2.98, -1.2, -.23), Max: maths.V(4.12, -1, 14.8)}},
	}
}

// byTheWay is the engine with only what a dog on either floor could touch: the
// rest of her is a long job, and is not in its way.
func byTheWay(t *testing.T) Kind {
	t.Helper()
	engine := machineOf(t, engineRoom(t).Machinery[0])
	view, _ := engine.how.(mechanismView)
	view.parts = slices.DeleteFunc(view.parts, func(part mechanismPart) bool {
		return !slices.ContainsFunc(galleryFloors(),
			func(floor massess.WaysFloor) bool {
				near := floor.Area
				near.Min.Y, near.Max.Y = near.Min.Y-.1, near.Max.Y+.6
				return meets(near, part.swept())
			})
	})
	return kind{name: view.name, how: view}
}

// pawCheck is a small dog's look at some floors: a net over each, and the steps
// it was shown.
type pawCheck struct {
	nets  []*massess.WaysNet
	steps []sassess.PartRef
}

// newPawCheck has nothing on its floors yet.
func newPawCheck(floors []massess.WaysFloor) *pawCheck {
	check := &pawCheck{}
	for _, floor := range floors {
		check.nets = append(check.nets,
			massess.NewWaysNet(floor, massess.SmallDog()))
	}
	return check
}

// lay puts a part where it is, on every floor.
func (check *pawCheck) lay(ref sassess.PartRef) {
	for _, net := range check.nets {
		net.Lay(ref)
	}
	if strings.HasPrefix(ref.Path, "step/") {
		check.steps = append(check.steps, ref)
	}
}

// said is all there is to say.
func (check *pawCheck) said() []sassess.Finding {
	said := massess.Flights(check.steps, massess.SmallDog())
	for _, net := range check.nets {
		said = append(said, net.Said()...)
	}
	return said
}

// pawScenario keeps its own floor grid. All scenarios read the same stream
// of parts, omitting only the named prefix from each negative case.
type pawScenario struct {
	*pawCheck
	without string
}

func pawScenarios(floors []massess.WaysFloor, omit ...string) []pawScenario {
	cases := []pawScenario{{pawCheck: newPawCheck(floors)}}
	for _, prefix := range omit {
		cases = append(cases, pawScenario{newPawCheck(floors), prefix})
	}
	return cases
}

func layScenarios(cases []pawScenario, ref sassess.PartRef) {
	for _, one := range cases {
		if one.without == "" || !strings.HasPrefix(ref.Path, one.without) {
			one.lay(ref)
		}
	}
}

func checkMissingParts(t *testing.T, cases []pawScenario) {
	t.Helper()
	whole := len(cases[0].said())
	for _, one := range cases[1:] {
		if len(one.said()) <= whole {
			t.Errorf("without %s nothing more was said", one.without)
		}
	}
}

// TestADogCanLiveInTheGallery
//
//	tests: VehicleNamed, EachWaysPart, assess.WaysNet.Said
//	behaviour: nothing in the gallery, on its steps or along the catwalk is
//	  somewhere a small dog could fall or put a foot through; without the
//	  rail along its after edge, or with the steps open behind, it is said
//	ft:id=manufacture.architeuthis_gallery.a_dog_can_live_there
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestADogCanLiveInTheGallery(t *testing.T) {
	t.Parallel()
	floors := galleryFloors()
	aboard := newPawCheck(floors)
	if err := EachWaysPart(byTheWay(t), maths.Local(), aboard.lay); err != nil {
		t.Fatal(err)
	}
	room, err := VehicleNamed(galleryRoom)
	if err != nil {
		t.Fatal(err)
	}
	// Only the engine carries the catwalk.
	cases := pawScenarios(floors[:1], "rail/", "step/riser")
	if err := EachWaysPart(room, maths.Local(), func(ref sassess.PartRef) {
		aboard.lay(ref)
		layScenarios(cases, ref)
	}); err != nil {
		t.Fatal(err)
	}
	for _, one := range aboard.said() {
		t.Errorf("%s: %s", one.Code, one.Message)
	}
	checkMissingParts(t, cases)
}
