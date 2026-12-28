// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/machines/vehicles/watercraft/submarines/architeuthis"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
)

// portNear is how far a port outside may be from the one within: less than
// anyone looking through both would see. Picked 2026-12-23.
const portNear = .06

// shipPane is a room's pane, by its middle and radius in the ship's own place.
type shipPane struct {
	name   string
	at     maths.Vec
	radius float64
}

// roomPanes are the panes of the ship's rooms, each where its room puts it.
func roomPanes(t *testing.T) []shipPane {
	t.Helper()
	rooms, err := architeuthis.Rooms()
	if err != nil {
		t.Fatal(err)
	}
	var panes []shipPane
	for _, room := range rooms {
		kind, err := VehicleNamed(room.Kind)
		if err != nil {
			t.Fatal(err)
		}
		row, err := vehicleProfileOf(kind)
		if err != nil {
			t.Fatal(err)
		}
		for _, item := range row.parts {
			family, rest, _ := strings.Cut(item.spec.Name, "/")
			if !strings.HasPrefix(family, "port") || !strings.HasPrefix(rest, "pane") {
				continue
			}
			pane := shipPane{name: room.Kind + " " + item.spec.Name,
				at: item.frame.Out(maths.Vec{}).Add(vehicleVec(room.At))}
			for _, corner := range item.spec.Outline {
				pane.radius = max(pane.radius, corner[0])
			}
			panes = append(panes, pane)
		}
	}
	return panes
}

// platedPart is the plated hull of a vehicle.
func platedPart(t *testing.T, name string) vehiclePartSpec {
	t.Helper()
	kind, err := VehicleNamed(name)
	if err != nil {
		t.Fatal(err)
	}
	row, err := vehicleProfileOf(kind)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range row.parts {
		if item.spec.Shape == "plated-hull" {
			return item.spec
		}
	}
	t.Fatalf("%s has no plated hull", name)
	return vehiclePartSpec{}
}

// blind says which panes look at plate, and which ports have no one behind.
func blind(panes []shipPane, hull vehiclePartSpec) []string {
	var wrong []string
	used := map[string]int{}
	for _, pane := range panes {
		seen := false
		for _, port := range hull.cutPorts() {
			// both are looked through along the port's axis, square to the plate
			if far, _ := port.off(pane.at); far < portNear && math.Abs(port.Radius-pane.radius) < .012 {
				seen = true
				used[port.Name]++
			}
		}
		if !seen {
			wrong = append(wrong, fmt.Sprintf("%s, %.3f m, at %.2f looks at plate", pane.name, pane.radius, pane.at))
		}
	}
	for _, port := range hull.Ports {
		if used[port.Name] != 1 {
			wrong = append(wrong, fmt.Sprintf("port %s has %d panes behind it", port.Name, used[port.Name]))
		}
	}
	return wrong
}

// TestEveryPortWithinIsAPortWithout
//
//	tests: architeuthis.Rooms, vehiclePartSpec.cutPorts
//	behaviour: each pane in a room of the ship's has one port through each of
//	  her hulls, of its own size and in its own place, and no port is spare
//	added: 2026-12-23
//
//	ft:id=manufacture.vehicle.every_port_within_is_a_port_without
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEveryPortWithinIsAPortWithout(t *testing.T) {
	panes := roomPanes(t)
	if len(panes) == 0 {
		t.Fatal("the ship's rooms have no panes")
	}
	for _, name := range []string{"architeuthis-outer-hull", "architeuthis-inner-hull"} {
		for _, wrong := range blind(panes, platedPart(t, name)) {
			t.Errorf("%s: %s", name, wrong)
		}
	}
}

// TestAPortMovedIsNoticed
//
//	tests: architeuthis.Rooms, vehiclePartSpec.cutPorts
//	behaviour: a hull whose port is a hand's breadth along is found out twice,
//	  as a pane that looks at plate and a port with no one behind it
//	anti-test of: TestEveryPortWithinIsAPortWithout
//	added: 2026-12-23
//
//	ft:id=manufacture.vehicle.a_port_moved_is_noticed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPortMovedIsNoticed(t *testing.T) {
	hull := platedPart(t, "architeuthis-outer-hull")
	hull.Ports = append([]vehiclePort(nil), hull.Ports...)
	hull.Ports[0].At[0] += .10
	if wrong := blind(roomPanes(t), hull); len(wrong) != 2 {
		t.Errorf("a port moved a hand's breadth gives %q", wrong)
	}
}

// platedTube is a plain plated tube, eight metres long, with the ports given.
func platedTube(ports ...vehiclePort) vehiclePartSpec {
	return vehiclePartSpec{Name: "hull", Shape: "plated-hull", Ports: ports,
		Sections: [][]float64{{-4, 3, -3, 3}, {4, 3, -3, 3}},
		Worn:     &vehicleWornSpec{Wear: 1, Seed: 5}}
}

// throughPort is how many faces of the tube's plate a line down the port's
// axis would meet, on the port's own side.
func throughPort(t *testing.T, spec vehiclePartSpec, port cutPort) int {
	t.Helper()
	b := &showcaseBuild{}
	b.platedHull(showcaseMetal, spec)
	if b.trouble != nil {
		t.Fatal(b.trouble)
	}
	var points []maths.Vec
	var faces [][3]int
	switch plate := b.object.native[0].Shape.(type) {
	case *shape.Mesh:
		points, faces = plate.Vertices, plate.Faces
	case *mesh.Mesh:
		points, faces = plate.Points(), plate.Faces()
	}
	met := 0
	for _, face := range faces {
		inside := true
		for k := range 3 {
			a, c := points[face[k]].Sub(port.at), points[face[(k+1)%3]].Sub(port.at)
			if a.Dot(port.out) < -1 || a.Cross(c).Dot(port.out) <= 0 {
				inside = false
			}
		}
		if inside {
			met++
		}
	}
	return met
}

// TestAPortGoesThroughThePlate
//
//	tests: showcaseBuild.platedHull, pierced, trued
//	behaviour: nothing of the plate crosses the axis of a port cut in it
//	added: 2026-12-23
//
//	ft:id=manufacture.vehicle.a_port_goes_through_the_plate
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPortGoesThroughThePlate(t *testing.T) {
	spec := platedTube(vehiclePort{Name: "one", At: [2]float64{.33, 37}, Radius: .26})
	if met := throughPort(t, spec, spec.cutPorts()[0]); met != 0 {
		t.Errorf("%d faces of plate are across the port", met)
	}
}

// TestPlateWithNoPortIsWhole
//
//	tests: showcaseBuild.platedHull, pierced
//	behaviour: the same place on a hull with no port in it is plated over
//	anti-test of: TestAPortGoesThroughThePlate
//	added: 2026-12-23
//
//	ft:id=manufacture.vehicle.plate_with_no_port_is_whole
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestPlateWithNoPortIsWhole(t *testing.T) {
	cut := platedTube(vehiclePort{Name: "one", At: [2]float64{.33, 37}, Radius: .26})
	if met := throughPort(t, platedTube(), cut.cutPorts()[0]); met == 0 {
		t.Error("a hull with no port in it is open where one would be")
	}
}

// TestAPortThatCannotBeCutIsRefused
//
//	tests: vehiclePartSpec.checkPorts
//	behaviour: ports that overlap, run off the end, share a name, are too big
//	  or are put in another shape are refused
//	anti-test of: TestAPortGoesThroughThePlate
//	added: 2026-12-23
//
//	ft:id=manufacture.vehicle.a_port_that_cannot_be_cut_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPortThatCannotBeCutIsRefused(t *testing.T) {
	at := func(name string, z, angle, radius float64) vehiclePort {
		return vehiclePort{Name: name, At: [2]float64{z, angle}, Radius: radius}
	}
	if err := platedTube(at("a", -1, 10, .3), at("b", 1, 10, .3)).checkPorts(); err != nil {
		t.Errorf("two good ports are refused: %v", err)
	}
	for why, ports := range map[string][]vehiclePort{
		"overlapping": {at("a", 0, 10, .3), at("b", .5, 10, .3)},
		"off the end": {at("a", 3.9, 10, .3)},
		"one name":    {at("a", -1, 10, .3), at("a", 1, 10, .3)},
		"too big":     {at("a", 0, 10, .9)},
	} {
		if platedTube(ports...).checkPorts() == nil {
			t.Errorf("ports %s were let through", why)
		}
	}
	tub := platedTube(at("a", 0, 10, .3))
	tub.Shape = "body"
	if err := tub.checkPorts(); !errors.Is(err, errPorts) {
		t.Errorf("a port in a plain body gives %v", err)
	}
}

// glassyTube is the plain tube with a port in it, glazed over the top if asked.
func glassyTube(glazed bool) vehiclePartSpec {
	spec := platedTube(vehiclePort{Name: "one", At: [2]float64{-2.5, -10}, Radius: .26})
	if glazed {
		spec.Glazed = &vehicleGlazed{From: -1, To: 2, Sill: 30, Thick: .05, Bars: []float64{90}}
	}
	return spec
}

// clearAndNot counts a hull's pieces that let light by, and its pieces of clear
// glass that do not: those that are painted over or do not say so. The hull is
// built as a vehicle file's is.
func clearAndNot(t *testing.T, spec vehiclePartSpec) (clear, not int) {
	t.Helper()
	row := vehicleProfile{parts: []vehiclePart{{spec: spec, frame: maths.Local(),
		hand: 1, finish: showcaseRubber}}}
	made, err := row.made(Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	glass := vehicleFinishes(maths.Light{}, maths.Light{})[showcaseClearGlass]
	pieces, err := made.things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	for _, piece := range pieces {
		if piece.Material.Name != glass.Name {
			continue
		}
		if piece.Attrs.Clear && piece.Material.Through == glass.Through {
			clear++
		} else {
			not++
		}
	}
	return clear, not
}

// TestAHullsPanesLetLightBy
//
//	tests: vehiclePart.apart, showcaseBuild.glazing, showcaseBuild.portFittings
//	behaviour: the pane of a port and the glass over a hull say that light goes
//	  through them, though the part they are in is iron
//	added: 2026-12-23
//
//	ft:id=manufacture.vehicle.a_hulls_panes_let_light_by
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHullsPanesLetLightBy(t *testing.T) {
	painted := glassyTube(true)
	painted.Worn, painted.Colour = nil, &[3]float64{.1, .1, .2}
	plain := glassyTube(true)
	plain.Worn = nil
	for how, spec := range map[string]vehiclePartSpec{
		"worn": glassyTube(true), "painted": painted, "plain": plain,
	} {
		if clear, not := clearAndNot(t, spec); clear != 2 || not != 0 {
			t.Errorf("%s: %d panes let light by and %d do not, want 2 and none", how, clear, not)
		}
	}
}

// TestIronLetsNoLightBy
//
//	tests: vehiclePart.apart
//	behaviour: with no glass over it a hull has one clear piece, its port's pane,
//	  and none of its plate or its bars is clear
//	anti-test of: TestAHullsPanesLetLightBy
//	added: 2026-12-23
//
//	ft:id=manufacture.vehicle.iron_lets_no_light_by
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestIronLetsNoLightBy(t *testing.T) {
	if clear, not := clearAndNot(t, glassyTube(false)); clear != 1 || not != 0 {
		t.Errorf("%d pieces let light by and %d panes do not, want 1 and none", clear, not)
	}
}

// TestNoPlateIsLeftUnderTheGlass
//
//	tests: vehicleGlazed.opened, vehicleGlazed.drawn
//	behaviour: straight up through the glass there is no plate, and there is on
//	  the same hull with no glass in it
//	added: 2026-12-23
//
//	ft:id=manufacture.vehicle.no_plate_is_left_under_the_glass
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNoPlateIsLeftUnderTheGlass(t *testing.T) {
	up := platedTube(vehiclePort{Name: "up", At: [2]float64{.4, 81}, Radius: .1}).cutPorts()[0]
	if met := throughPort(t, glassyTube(true), up); met != 0 {
		t.Errorf("%d faces of plate are under the glass", met)
	}
	if met := throughPort(t, glassyTube(false), up); met == 0 {
		t.Error("a hull with no glass in it is open overhead")
	}
}

// TestAGlazingThatDoesNotFitIsRefused
//
//	tests: vehiclePartSpec.checkGlazed
//	behaviour: glass past the end of the hull, a bar below the sill, a port in the
//	  glass and glass in a plain body are refused
//	anti-test of: TestNoPlateIsLeftUnderTheGlass
//	added: 2026-12-23
//
//	ft:id=manufacture.vehicle.a_glazing_that_does_not_fit_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAGlazingThatDoesNotFitIsRefused(t *testing.T) {
	if err := glassyTube(true).checkGlazed(); err != nil {
		t.Errorf("good glazing is refused: %v", err)
	}
	for why, spoil := range map[string]func(*vehiclePartSpec){
		"past the end":    func(spec *vehiclePartSpec) { spec.Glazed.To = 9 },
		"a bar below":     func(spec *vehiclePartSpec) { spec.Glazed.Bars = []float64{10} },
		"a port in glass": func(spec *vehiclePartSpec) { spec.Ports[0].At = [2]float64{0, 60} },
		"a plain body":    func(spec *vehiclePartSpec) { spec.Shape = "body" },
	} {
		spec := glassyTube(true)
		spoil(&spec)
		if spec.checkGlazed() == nil {
			t.Errorf("glazing with %s was let through", why)
		}
	}
}
