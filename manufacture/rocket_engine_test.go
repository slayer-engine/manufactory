// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"context"
	"math"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
)

const (
	f1Exit     = 3.76 // remembered: the F-1's exit diameter, as stacks.yaml gives it
	nozzleNear = 1e-6 // picked: a radius sampled at a vertex, to rounding
)

// Every nozzle of a craft is a thing of its own that says where its
// exhaust leaves: its exit plane, its axis and its radius are its bounds.
// The Saturn V's five F-1s are read so, their exits on the ground and one
// of them on the axis. The anti-test: the core tank has no nozzle.
//
//	tests: makeOf, good.Things
//	behaviour: a Saturn V has five F-1-wide nozzles ending at the ground, one on its axis; a bare tank has none
//	ft:id=manufacture.rocket_engine.each_nozzle_is_a_named_thing_that_can_be_read
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestEachNozzleIsANamedThingThatCanBeRead(t *testing.T) {
	nozzles := func(kind string) []maths.Box {
		things, err := mustMake(t, kind, 5).Things(maths.Local())
		if err != nil {
			t.Fatal(err)
		}
		var found []maths.Box
		for _, each := range things {
			if strings.HasPrefix(each.Material.Name, nozzlePrefix) {
				found = append(found, each.Shape.Bounds())
			}
		}
		return found
	}
	found := nozzles("saturn-v")
	if len(found) != 5 {
		t.Fatalf("the Saturn V has %d nozzles, want 5", len(found))
	}
	central := 0
	for _, box := range found {
		if math.Abs(box.Min.Y) > nozzleNear {
			t.Errorf("a nozzle's exit is at %v, want the ground", box.Min.Y)
		}
		if across := box.Max.X - box.Min.X; math.Abs(across-f1Exit) > nozzleNear {
			t.Errorf("a nozzle is %v across, want %v", across, f1Exit)
		}
		if math.Abs(box.Max.X+box.Min.X) < nozzleNear && math.Abs(box.Max.Z+box.Min.Z) < nozzleNear {
			central++
		}
	}
	if central != 1 {
		t.Errorf("%d nozzles stand on the axis, want the one", central)
	}
	if bare := nozzles(slsCoreTankKind); len(bare) != 0 {
		t.Errorf("the bare tank has %d nozzles", len(bare))
	}
}

// A bell is widest at its lip, at exactly the exit radius, and narrows all
// the way to its throat. The anti-test: it is nowhere a straight cone,
// whose middle would stand at the mean of its ends.
//
//	tests: bellRadius, bellProfile
//	behaviour: a bell narrows steadily from lip to throat, bulges past a cone midway and never passes the lip
//	ft:id=manufacture.rocket_engine.a_bell_flares_from_its_throat_to_its_lip
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestABellFlaresFromItsThroatToItsLip(t *testing.T) {
	const exit, throat, length = 2.0, 0.5, 3.0 // picked
	before := math.Inf(1)
	for step := range bellSteps + 1 {
		radius := bellRadius(exit, throat, length, length*float64(step)/bellSteps)
		if !(radius < before) || radius > exit || radius < throat {
			t.Fatalf("step %d is %v wide after %v", step, radius, before)
		}
		before = radius
	}
	if middle := bellRadius(exit, throat, length, length/2); !(middle > (exit+throat)/2+0.1) {
		t.Errorf("the middle is %v wide: a cone, not a bell", middle)
	}
	for _, point := range bellProfile(exit, throat, length, 0.05) {
		if point[0] > exit {
			t.Errorf("a point of the wall stands %v out, past the lip", point[0])
		}
	}
}

// A fitting that cannot be drawn is refused when the file is read, naming
// what is wrong. The anti-test: the file as it stands is read.
//
//	tests: readStacks
//	behaviour: a stack file with a bad fitting, engine, count, throat or opening is refused, naming the culprit
//	ft:id=manufacture.launcher_fittings.a_fitting_that_cannot_be_drawn_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAFittingThatCannotBeDrawnIsRefused(t *testing.T) {
	whole := string(stacksRaw)
	if _, err := readStacks(stacksRaw); err != nil {
		t.Fatal(err)
	}
	for name, each := range map[string]struct{ was, is, names string }{
		"a fitting nobody knows": {"fit: fins", "fit: sails", "sails"},
		"an engine nobody built": {"engine: f-1", "engine: f-9", "f-9"},
		"a size below nought":    {"fit: fins, count: 4", "fit: fins, count: -4", "fins"},
		"a throat past the exit": {"throat: 0.92", "throat: 9.2", "f-1"},
		"a section all open":     {"open: 3.4", "open: 300", "S-IC"},
	} {
		if !strings.Contains(whole, each.was) {
			t.Fatalf("%s: the file has no %q to change", name, each.was)
		}
		_, err := readStacks([]byte(strings.Replace(whole, each.was, each.is, 1)))
		if err == nil || !strings.Contains(err.Error(), each.names) {
			t.Errorf("%s: read as %v, want a refusal naming %q", name, err, each.names)
		}
	}
}

// The guide's rocket is one a small model may copy, so it must be sound.
// The anti-test: hung a metre lower, its engines leave the stage and are
// told.
//
//	tests: assess.RocketExample, readStacks, AssessKind
//	behaviour: the guide's rocket builds and draws no note
//	ft:id=manufacture.rocket_engine.the_guides_rocket_has_nothing_to_answer_for
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheGuidesRocketHasNothingToAnswerFor(t *testing.T) {
	told := func(text string) []string {
		rows, err := readStacks([]byte(text))
		if err != nil {
			t.Fatal(err)
		}
		report, err := AssessKind(context.Background(),
			Kind{name: "example", how: stack{rows[0]}})
		if err != nil {
			t.Fatal(err)
		}
		var said []string
		for _, one := range report.Findings() {
			said = append(said, one.Message)
		}
		return said
	}
	if said := told(massess.RocketExample); len(said) != 0 {
		t.Errorf("%q", said)
	}
	if said := told(strings.Replace(massess.RocketExample, "open: 1.2 ",
		"open: 3.4 ", 1)); len(said) == 0 {
		t.Error("engines adrift under their stage drew no note")
	}
}
