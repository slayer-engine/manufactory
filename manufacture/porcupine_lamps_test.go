// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/manufacture/lightrig"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// The small porcupines the tests make. Picked 2026-12-22.
const (
	// testRows and testCols are the flat array's cells.
	testRows, testCols = 4, 6
	// testSide is its triangles' edge, in metres: the authored one.
	testSide = 0.28
	// testLater is another time, a quarter of the pattern's loop.
	testLater = porcupineLoop / 4
	// testAround is the fewest sides the vehicle maker cuts a ring into.
	testAround = 24
)

// porcupines is the native things of a small flat array and a small
// shell, by name.
func porcupines(test *testing.T) map[string][]thing.Thing {
	test.Helper()
	array := &showcaseBuild{}
	array.porcupineArray(porcupineArraySpec{Rows: testRows, Cols: testCols,
		Side: testSide})
	spec, err := checkPorcupine(vehiclePartSpec{
		Size: [3]float64{4, 1.5, 0}, Count: 4, Crowding: 8})
	if err != nil {
		test.Fatal(err)
	}
	shell := &showcaseBuild{gadgetAssembly: gadgetAssembly{
		instrumentAssembly{fine: cut{around: testAround}}}}
	shell.porcupineShell(spec)
	if array.trouble != nil || shell.trouble != nil {
		test.Fatal(array.trouble, shell.trouble)
	}
	return map[string][]thing.Thing{"array": array.object.native,
		"shell": shell.object.native}
}

// lampMesh is one mesh of lamps and the texture that lights it.
type lampMesh struct {
	mesh  *shape.Mesh
	shine lightrig.Shine
}

// lampMeshes is the things that are lit from a rig's table.
func lampMeshes(test *testing.T, things []thing.Thing) []lampMesh {
	test.Helper()
	var found []lampMesh
	for _, each := range things {
		if shine, lit := each.Material.Shine.(lightrig.Shine); lit {
			found = append(found,
				lampMesh{each.Shape.(*shape.Mesh), shine})
		}
	}
	if len(found) != lightrig.ContactChannels {
		test.Fatalf("%d meshes of lamps, not one a kind", len(found))
	}
	return found
}

// lightAt is the light of every corner of a lamp mesh at a time.
func (lamps lampMesh) lightAt(at time.Duration) []maths.Light {
	shine := lamps.shine.Tick(at)
	lights := make([]maths.Light, len(lamps.mesh.Vertices))
	for index, vertex := range lamps.mesh.Vertices {
		lights[index] = shine.At(vertex)
	}
	return lights
}

// TestEveryCornerOfAPorcupineLampIsOnALamp
//
//	tests: showcaseBuild.porcupineArray, showcaseBuild.porcupineShell
//	behaviour: each lamp mesh lies within its rig's lamps, so none is dark
//	added: 2026-12-22
//
//	ft:id=manufacture.porcupine.every_lamp_corner_is_on_a_lamp
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEveryCornerOfAPorcupineLampIsOnALamp(test *testing.T) {
	for name, things := range porcupines(test) {
		for kind, lamps := range lampMeshes(test, things) {
			if slices.Contains(lamps.lightAt(0), maths.Light{}) {
				test.Errorf("%s kind %d has a dark corner", name, kind)
			}
		}
	}
	array := lampMeshes(test, porcupines(test)["array"])
	if got := len(array[0].mesh.Faces); got != testRows*testCols {
		test.Errorf("%d red lamps, not one a cell", got)
	}
}

// TestThePorcupinePlatesCornersAreOnNoLamp
//
//	tests: showcaseBuild.porcupineArray, showcaseBuild.porcupineShell
//	behaviour: the plate's corners take no lamp's light
//	anti-test of: TestEveryCornerOfAPorcupineLampIsOnALamp
//	added: 2026-12-22
//
//	ft:id=manufacture.porcupine.plate_corners_are_on_no_lamp
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestThePorcupinePlatesCornersAreOnNoLamp(test *testing.T) {
	for name, things := range porcupines(test) {
		plate := things[0].Shape.(*shape.Mesh)
		for _, lamps := range lampMeshes(test, things) {
			for _, vertex := range plate.Vertices {
				if lamps.shine.At(vertex) != (maths.Light{}) {
					test.Fatalf("%s plate is lit at %v", name, vertex)
				}
			}
		}
	}
}

// TestChangingTheTableLeavesThePorcupinesMeshes
//
//	tests: showcaseBuild.porcupineArray, showcaseBuild.porcupineShell, lightrig.Shine.Tick
//	behaviour: a new table moves no vertex and no face
//	added: 2026-12-22
//
//	ft:id=manufacture.porcupine.changing_the_table_leaves_the_meshes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic;preserve-retained-geometry
//	ft:objective=none
func TestChangingTheTableLeavesThePorcupinesMeshes(test *testing.T) {
	for name, things := range porcupines(test) {
		for kind, lamps := range lampMeshes(test, things) {
			vertices := slices.Clone(lamps.mesh.Vertices)
			faces := slices.Clone(lamps.mesh.Faces)
			lamps.lightAt(0)
			lamps.lightAt(testLater)
			if !slices.Equal(vertices, lamps.mesh.Vertices) ||
				!slices.Equal(faces, lamps.mesh.Faces) {
				test.Errorf("%s kind %d was rebuilt", name, kind)
			}
		}
	}
}

// TestChangingTheTableChangesThePorcupinesLight
//
//	tests: showcaseBuild.porcupineArray, showcaseBuild.porcupineShell, lightrig.Shine.Tick
//	behaviour: a later time lights some of the same corners differently
//	anti-test of: TestChangingTheTableLeavesThePorcupinesMeshes
//	added: 2026-12-22
//
//	ft:id=manufacture.porcupine.changing_the_table_changes_the_light
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestChangingTheTableChangesThePorcupinesLight(test *testing.T) {
	for name, things := range porcupines(test) {
		changed := false
		for _, lamps := range lampMeshes(test, things) {
			changed = changed || !slices.Equal(lamps.lightAt(0),
				lamps.lightAt(testLater))
		}
		if !changed {
			test.Errorf("%s looks the same a quarter loop on", name)
		}
	}
}

// phaseLevels is a small array's table from a starting phase at a time.
func phaseLevels(test *testing.T, phase float64,
	at time.Duration) []float64 {
	test.Helper()
	board, err := porcupineArraySpec{Rows: testRows, Cols: testCols,
		Side: testSide, Phase: phase}.board()
	if err != nil {
		test.Fatal(err)
	}
	return board.Levels(at)
}

// TestTheArraysPhaseStartsItsPattern
//
//	tests: porcupineArraySpec.board
//	behaviour: a quarter phase at the start is a quarter loop on
//	added: 2026-12-22
//
//	ft:id=manufacture.porcupine.phase_starts_the_pattern
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheArraysPhaseStartsItsPattern(test *testing.T) {
	if !slices.Equal(phaseLevels(test, 0.25, 0),
		phaseLevels(test, 0, testLater)) {
		test.Error("phase 0.25 is not a quarter loop on")
	}
}

// TestTheEnvironmentDoesNotStartThePattern
//
//	tests: porcupineArraySpec.board
//	behaviour: the old phase variable changes nothing
//	anti-test of: TestTheArraysPhaseStartsItsPattern
//	added: 2026-12-22
//
//	ft:id=manufacture.porcupine.environment_does_not_start_the_pattern
//	ft:role=regression
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheEnvironmentDoesNotStartThePattern(test *testing.T) {
	before := phaseLevels(test, 0, 0)
	test.Setenv("PORCUPINE_PHASE", "0.25")
	if !slices.Equal(before, phaseLevels(test, 0, 0)) {
		test.Error("the environment moved the picture")
	}
}

// oldLevel is the four-level bucket a brightness fell in before the
// table, as quantizeLevel had it on 2026-12-22.
func oldLevel(level float64) int {
	switch {
	case level < 0.08:
		return 0
	case level < 0.42:
		return 1
	case level < 0.76:
		return 2
	}
	return 3
}

// channelsOf is a light's three parts.
func channelsOf(light maths.Light) [3]float64 {
	return [3]float64{light.R, light.G, light.B}
}

// expectWithinHalfAStep fails where the curve is farther from the old
// bucket's light than half the largest step between two buckets.
func expectWithinHalfAStep(test *testing.T, curve lightrig.Curve,
	level float64, old [4]maths.Light, got maths.Light) {
	test.Helper()
	for channel, value := range channelsOf(got) {
		step := 0.0
		for next := 1; next < len(curve); next++ {
			step = max(step, math.Abs(channelsOf(old[next])[channel]-
				channelsOf(old[next-1])[channel]))
		}
		was := channelsOf(old[oldLevel(level)])[channel]
		if math.Abs(value-was) > step/2+1e-9 {
			test.Fatalf("level %v moved %v to %v", level, was, value)
		}
	}
}

// bothPorcupineLights is every authored set of lights.
func bothPorcupineLights() []porcupineLights {
	flat, shell := porcupineArrayLights(), porcupineShellLights()
	return append(flat[:], shell[:]...)
}

// TestThePorcupineCurveStaysWithinHalfAStep
//
//	tests: porcupineLights.curve
//	behaviour: no level's light is over half a step from the old bucket's
//	added: 2026-12-22
//
//	ft:id=manufacture.porcupine.curve_stays_within_half_a_step
//	ft:role=property
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestThePorcupineCurveStaysWithinHalfAStep(test *testing.T) {
	const fine = 1000
	for _, lights := range bothPorcupineLights() {
		curve := lights.curve()
		for each := range fine + 1 {
			level := float64(each) / fine
			colour, glow := curve.At(level)
			expectWithinHalfAStep(test, curve, level, lights.colour, colour)
			expectWithinHalfAStep(test, curve, level, lights.glow, glow)
		}
	}
}

// TestThePorcupineCurveKeepsTheFourLights
//
//	tests: porcupineLights.curve
//	behaviour: the four authored lights are on the curve, and the faint grid
//	anti-test of: TestThePorcupineCurveStaysWithinHalfAStep
//	added: 2026-12-22
//
//	ft:id=manufacture.porcupine.curve_keeps_the_four_lights
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestThePorcupineCurveKeepsTheFourLights(test *testing.T) {
	// 0.035 is the pattern's faint blue grid, which was off.
	levels := []float64{0.035, porcupineDimAt, porcupineMidAt, 1}
	for _, lights := range bothPorcupineLights() {
		for index, level := range levels {
			colour, glow := lights.curve().At(level)
			if colour != lights.colour[index] || glow != lights.glow[index] {
				test.Errorf("level %v is %v %v", level, colour, glow)
			}
		}
	}
}

// TestEveryQuillIsTheBackOfALight
//
//	tests: showcaseBuild.porcupineQuills
//	behaviour: every pair stands behind its own panel's white lamp, and more
//	panels make more pairs of the same skins
//	ft:id=manufacture.porcupine.a_quill_is_the_back_of_a_light
//	ft:role=correctness
//	ft:inputs=table
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEveryQuillIsTheBackOfALight(test *testing.T) {
	small := porcupineSpec{Length: 2, Radius: 1.5, Rings: 4, Around: 12, Seed: 3}
	stamped := newPorcupinePanels(small.scale())
	for _, cell := range porcupineCells(small) {
		stamped.stamp(cell.corners, cell.inward, cell.u, cell.v)
	}
	built := &showcaseBuild{}
	if err := built.porcupineQuills(small); err != nil {
		test.Fatal(err)
	}
	const shared = lightrig.ContactChannels + 1 // the lamps, and the wires
	panels := len(stamped.places)
	quills := built.object.native[:len(built.object.native)-shared]
	skins := len(quills) / panels
	if skins < 2 || skins*panels != len(quills) {
		test.Fatalf("%d skins for %d panels", len(quills), panels)
	}
	for panel := range panels {
		white := stamped.lamps[(panel+1)*lightrig.ContactChannels-1]
		off := quills[panel*skins].At(0).Origin.Sub(white.At)
		if aside := off.Sub(white.Facing.Scale(off.Dot(white.Facing))); aside.Len() > 1e-9 || off.Dot(white.Facing) > 0 {
			test.Fatalf("pair %d is %v from the back of its lamp", panel, off)
		}
	}
}

// TestQuillsOffNoHullAreRefused is the anti-test: a hull with no length.
//
//	tests: checkPorcupine
//	behaviour: a hull with no length is an error
//	ft:id=manufacture.porcupine.quills_off_no_hull
//	ft:role=correctness
//	ft:inputs=table
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestQuillsOffNoHullAreRefused(test *testing.T) {
	if _, err := checkPorcupine(vehiclePartSpec{Size: [3]float64{0, 2.6, 0}}); err == nil {
		test.Error("a hull with no length was accepted")
	}
}

// TestTheBayHasAHundredThousandPanels holds the ship's sensor bay to its count, and
// the quills outside to the bay.
//
//	tests: porcupineCells, checkPorcupine
//	behaviour: the bay's own file asks for a hundred thousand panels or more,
//	and the porcupine's file for the very same ones
//	ft:id=manufacture.porcupine.a_hundred_thousand_panels
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheBayHasAHundredThousandPanels(test *testing.T) {
	const wanted = 100_000
	specs := map[string]porcupineSpec{}
	for file, shape := range map[string]string{
		"architeuthis-sensor-bay": "porcupine-shell", "architeuthis-porcupine": "porcupine-quills"} {
		made, err := builtinSpec(file)
		if err != nil {
			test.Fatal(err)
		}
		for _, part := range made.Parts {
			if part.Shape == shape {
				if specs[shape], err = checkPorcupine(part); err != nil {
					test.Fatal(err)
				}
			}
		}
	}
	bay := specs["porcupine-shell"]
	if bay != specs["porcupine-quills"] {
		test.Errorf("the bay is %+v and its quills %+v", bay, specs["porcupine-quills"])
	}
	if panels := len(porcupineCells(bay)); panels < wanted {
		test.Errorf("%d panels, want %d", panels, wanted)
	}
}
