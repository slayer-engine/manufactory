// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// lampHead is a profile's head with no parts yet: what the placings
// below add their bulbs to.
const lampHead = `version: gadget-assembly/v1
name: lamp-placings
title: "Bulbs placed every way"
sources: ["https://en.wikipedia.org/wiki/Edison_screw"]
geometry-notes: "Bulbs turned, scaled and repeated, picked."
parts:
`

// lampNeckUp is a bulb hung neck up, as the study hangs them.
const lampNeckUp = "  - {id: bulb, at: [0.3, 2, 0.1], " +
	"rotate-deg: [-90, 0, 0], lamp: {kelvin: 2200, watts: 40}, " +
	lampBulb + "}\n"

// lampRow is a group turned and scaled, holding a repeat of bulbs that
// each turn a little more than the last, neck up.
const lampRow = `  - id: row
    at: [-1, 2, 0.5]
    rotate-deg: [20, 30, 0]
    scale: 2
    parts:
      - id: bulb
        at: [0, -0.2, 0]
        rotate-deg: [-90, 0, 0]
        repeat: {count: 4, step: [0.4, 0, 0.1], turn-deg: 15}
        lamp: {kelvin: 2200, watts: 40}
        ` + lampBulb + "\n"

// lampHeading is a scene's placement of an assembly turned on its heading,
// moved and scaled.
var lampHeading = maths.NewSubspace(maths.V(3, .5, -2),
	maths.Rotation(maths.YAxis, 40*maths.Degree), 1.5)

// lampPlacings are bulbs placed each way a lamp part can be: neck up, scaled,
// turned by the assembly's heading, and repeated in a turned, scaled group;
// with how much each stands larger than its own size.
var lampPlacings = []struct {
	name, parts string
	at          maths.Subspace
	stretch     float64
}{
	{"neck up", lampNeckUp, maths.NewSubspace(maths.Vec{}, maths.Identity,
		1), 1},
	{"scaled", strings.Replace(lampNeckUp, "lamp:", "scale: 1.5, lamp:", 1),
		maths.NewSubspace(maths.Vec{}, maths.Identity, 1), 1.5},
	{"heading", lampNeckUp, lampHeading, 1.5},
	{"repeated", lampRow, lampHeading, 3},
}

// glassCorners is the corners of each lamp's glass, in the order of the
// lamps, where the assembly's parts stand at rest and it stands at a place.
func glassCorners(t *testing.T, made good, at maths.Subspace) [][]maths.Vec {
	t.Helper()
	var glasses [][]maths.Vec
	for _, one := range made.native {
		if one.Material.Glow == (maths.Light{}) {
			continue
		}
		glass, ok := one.Shape.(*mesh.Mesh)
		if !ok {
			t.Fatalf("a lamp's glass is a %T", one.Shape)
		}
		rest, points := one.Motion.At(0), glass.Points()
		corners := make([]maths.Vec, 0, len(points))
		for _, corner := range points {
			corners = append(corners, at.Out(rest.Out(corner)))
		}
		glasses = append(glasses, corners)
	}
	return glasses
}

// centredIn is why a light is not at the middle of a bulb's globe of a
// radius, by the corners of its glass, or nothing. Every corner of the
// globe's round is the radius from its middle, and no corner is nearer.
func centredIn(light maths.Vec, corners []maths.Vec, radius float64) error {
	nearest, round := math.Inf(1), 0
	for _, corner := range corners {
		distance := corner.Sub(light).Len()
		nearest = min(nearest, distance)
		if math.Abs(distance-radius) <= lampTolerance*radius {
			round++
		}
	}
	if math.Abs(nearest-radius) > lampTolerance*radius ||
		round < bulbArc*bulbAround {
		return fmt.Errorf("nearest corner %v, want %v; %d corners on the "+
			"globe, want at least %d", nearest, radius, round,
			bulbArc*bulbAround)
	}
	return nil
}

// TestALampShinesFromItsGlobesMiddleHoweverPlaced places bulbs neck up,
// scaled, turned by the assembly's heading and repeated in a turned and
// scaled group, and finds every light at the middle of its own globe, as
// the corners of the glass itself say, and starting as far out as it is
// stretched. Its anti-test is a light that ignored the bulb's own turn.
//
//	tests: PlaceLights, good.Descriptions, lit.At, lit.Beyond
//	behaviour: however placed, each light sits in its glass's middle and starts just past it
//	ft:id=manufacture.gadget_mechanism_lamp_placed.a_lamp_shines_from_its_globes_middle_however_placed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-02
func TestALampShinesFromItsGlobesMiddleHoweverPlaced(t *testing.T) {
	const radius, length = .032, .14
	reach := math.Sqrt(2*radius*radius + (length-radius)*(length-radius))
	for _, placing := range lampPlacings {
		made := madeLamps(t, lampHead+placing.parts)
		lights, err := PlaceLights(made.Descriptions(), placing.at)
		glasses := glassCorners(t, made, placing.at)
		if err != nil || len(lights) == 0 || len(lights) != len(glasses) {
			t.Fatalf("%s: %d lights, %d glasses, %v", placing.name,
				len(lights), len(glasses), err)
		}
		for index, light := range lights {
			if err := centredIn(light.At(), glasses[index],
				radius*placing.stretch); err != nil {
				t.Errorf("%s, light %d: %v", placing.name, index, err)
			}
			if beyond := light.Beyond().InMetres(); math.Abs(
				beyond-reach*placing.stretch) > lampTolerance {
				t.Errorf("%s, light %d starts %v out, want %v",
					placing.name, index, beyond, reach*placing.stretch)
			}
		}
	}
	made := madeLamps(t, lampHead+lampNeckUp)
	unturned := maths.V(.3, 2, .1+radius)
	if centredIn(unturned, glassCorners(t, made, maths.NewSubspace(
		maths.Vec{}, maths.Identity, 1))[0], radius) == nil {
		t.Error("a light that ignored the bulb's turn was taken as centred")
	}
}
