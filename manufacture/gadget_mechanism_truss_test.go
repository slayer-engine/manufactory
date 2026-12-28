// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"context"
	"math"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
)

// recipeMast is the truss the tests here begin from.
func recipeMast() mechanismSolid {
	return mechanismSolid{Kind: solidTruss, Finish: "steel", Length: 3,
		Radius: .12, Wire: .008, Sides: 3, Bays: 15, Crossed: true}
}

// TestARecipesTrussFillsItsBox
//
//	tests: mechanismSolid.truss, mechanismPart.swept
//	behaviour: a truss is as long and as wide as it is asked to be, and closed
//	ft:id=manufacture.gadget_mechanism_truss.a_recipes_truss_fills_its_box
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestARecipesTrussFillsItsBox(t *testing.T) {
	solid := recipeMast()
	if err := solid.validate(); err != nil {
		t.Fatal(err)
	}
	box := mechanismPart{solid: solid}.swept()
	var far, high float64
	for _, one := range solid.skin(cut{around: 12}) {
		for _, p := range one {
			far, high = max(far, math.Abs(p.Z)), max(high, p.Y)
			if p.Z > box.Max.Z+1e-9 || math.Hypot(p.X, p.Y) >
				box.Max.X+1e-9 {
				t.Fatalf("%v is outside %v", p, box)
			}
		}
	}
	if far < solid.Length/2 || high < solid.Radius {
		t.Errorf("it reaches %g along and %g up", far, high)
	}
}

// TestATrussIsRefusedWhatItCannotBe
//
//	tests: mechanismSolid.trussRefusal
//	behaviour: too few sides, no bays, a longeron too thick, and a bay on another solid are each refused
//	anti-test of: TestARecipesTrussFillsItsBox
//	ft:id=manufacture.gadget_mechanism_truss.a_truss_is_refused_what_it_cannot_be
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestATrussIsRefusedWhatItCannotBe(t *testing.T) {
	two, bare, thick := recipeMast(), recipeMast(), recipeMast()
	two.Sides, bare.Bays, thick.Wire = 2, 0, .05
	rod := mechanismSolid{Kind: "cylinder", Finish: "steel", Radius: 1,
		Length: 1, Bays: 3}
	for name, solid := range map[string]mechanismSolid{"two sides": two,
		"no bays": bare, "a thick longeron": thick, "a rod with bays": rod} {
		if solid.validate() == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

// TestThePropulsionExamplesHaveNothingToAnswerFor
//
//	tests: AssessKind, ReadGadgetAssemblyWithLibraries
//	behaviour: what each guide teaches builds and draws no note
//	ft:id=manufacture.gadget_mechanism_truss.the_examples_have_nothing_to_answer_for
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestThePropulsionExamplesHaveNothingToAnswerFor(t *testing.T) {
	for name, text := range map[string]string{
		"truss": massess.TrussExample, "turbo": massess.TurboExample,
		"turbine":  massess.TurbineExample,
		"manifold": massess.ManifoldExample} {
		row, err := guideFour(t, text, "")
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		report, err := AssessKind(context.Background(), row)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		for _, one := range report.Findings() {
			t.Errorf("%s: %s", name, one.Message)
		}
	}
}

// TestAMastWithNoHeadOrCanisterIsAdrift
//
//	tests: AssessKind
//	behaviour: a truss's example with its ends moved off is told
//	anti-test of: TestThePropulsionExamplesHaveNothingToAnswerFor
//	ft:id=manufacture.gadget_mechanism_truss.a_mast_with_no_head_is_adrift
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAMastWithNoHeadOrCanisterIsAdrift(t *testing.T) {
	text := strings.Replace(massess.TrussExample, "at: [0, 0, 3.07]",
		"at: [0, 0, 4.07]", 1)
	row, err := guideFour(t, text, "")
	if err != nil {
		t.Fatal(err)
	}
	report, err := AssessKind(context.Background(), row)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Findings()) == 0 {
		t.Error("a head a metre off its mast drew no note")
	}
}
