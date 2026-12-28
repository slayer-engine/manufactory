// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	yaml "gopkg.in/yaml.v3"
)

// TestRotaryStudyRejectsAShaftThatStopsInsideTheStack
//
//	tests: BuildRotaryStudy, readMechanism, RotaryStudyBounds
//	behaviour: a 16 rotor stack whose shared shaft is cut short is refused
//	ft:id=manufacture.rotary_study.rotary_study_rejects_a_shaft_that_stops_inside_the_stack
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-02
func TestRotaryStudyRejectsAShaftThatStopsInsideTheStack(t *testing.T) {
	raw, err := BuildRotaryStudy(16)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := readMechanism(raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range spec.Parts {
		if part.ID == "shared-shaft" {
			part.Solid.Length *= .7
		}
	}
	shortened, err := yaml.Marshal(spec)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RotaryStudyBounds(shortened, 16); err == nil {
		t.Fatal("a correctly counted but disconnected stack passed the shaft check")
	}
}

// TestGadgetMechanismRotarySectionClosesBothExposedEnds
//
//	tests: mechanismSolid.validate, mechanismSolid.rotaryHousing
//	behaviour: a rotary housing swept 220 degrees is closed and leaves its +X side open
//	ft:id=manufacture.rotary_study.gadget_mechanism_rotary_section_closes_both_exposed_ends
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-02
func TestGadgetMechanismRotarySectionClosesBothExposedEnds(t *testing.T) {
	solid := mechanismSolid{Kind: "rotary-housing", Finish: "copper", Radius: .106,
		Eccentric: .015, Wall: .016, Length: .065, SweepDeg: 220}
	if err := solid.validate(); err != nil {
		t.Fatal(err)
	}
	edges := map[[2]maths.Vec]int{}
	for _, face := range solid.rotaryHousing(cut{}) {
		for i, from := range face {
			to := face[(i+1)%len(face)]
			edges[[2]maths.Vec{from, to}]++
			if from.X > .05 && from.Y > -.04 && from.Y < .04 {
				t.Fatalf("section obstructed its local +X opening at %v", from)
			}
		}
	}
	for edge, count := range edges {
		if count != 1 || edges[[2]maths.Vec{edge[1], edge[0]}] != 1 {
			t.Fatalf("section edge %v does not have two opposite faces", edge)
		}
	}
}
