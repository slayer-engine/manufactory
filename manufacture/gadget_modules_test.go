// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"reflect"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestMechanicalEngineModulesCoverTheInstalledSpecimens
//
//	tests: EngineGadgetDisplay, EngineGadgetModules, MakeWithComplexity
//	behaviour: an engine's top modules hold each part once, and exploding only moves parts
//	ft:id=manufacture.gadget_modules.mechanical_engine_modules_cover_the_installed_specimens
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-29
func TestMechanicalEngineModulesCoverTheInstalledSpecimens(t *testing.T) {
	for name := range mechanicalEngineRows {
		t.Run(name, func(t *testing.T) {
			from := Sow(5)
			whole, err := EngineGadgetDisplay(name, "")
			if err != nil {
				t.Fatal(err)
			}
			stock, err := MakeWithComplexity(whole, from, "quick")
			if err != nil {
				t.Fatal(err)
			}
			modules, err := EngineGadgetModules(name)
			if err != nil {
				t.Fatal(err)
			}
			remaining := append([]part(nil), stock.parts...)
			for _, module := range modules {
				if module.Parent != "" {
					continue
				}
				kind, err := EngineGadgetDisplay(name, module.Name)
				if err != nil {
					t.Fatal(err)
				}
				view, err := MakeWithComplexity(kind, from, "quick")
				if err != nil || view.PartCount() == 0 {
					t.Fatalf("empty or invalid %q: %v", module.Name, err)
				}
				for _, piece := range view.parts {
					matched := false
					for i, installed := range remaining {
						if piece.space == installed.space && piece.of == installed.of && reflect.DeepEqual(piece.shape, installed.shape) {
							remaining = append(remaining[:i], remaining[i+1:]...)
							matched = true
							break
						}
					}
					if !matched {
						t.Fatalf("%q has a repeated or misplaced part", module.Name)
					}
				}
			}
			if len(remaining) != 0 {
				t.Fatalf("%d installed parts lack a module", len(remaining))
			}
			kind, err := EngineGadgetDisplay(name, "exploded")
			if err != nil {
				t.Fatal(err)
			}
			view, err := MakeWithComplexity(kind, from, "quick")
			if err != nil || view.PartCount() != stock.PartCount() {
				t.Fatalf("exploding the engine lost parts: %v", err)
			}
			for i, piece := range view.parts {
				installed := stock.parts[i]
				if piece.of != installed.of || piece.space.Orientation != installed.space.Orientation ||
					piece.space.Scale != installed.space.Scale || !reflect.DeepEqual(piece.shape, installed.shape) {
					t.Fatal("exploding changed geometry or orientation")
				}
			}
			if view.parts[0].space.Origin == stock.parts[0].space.Origin {
				t.Fatal("the exploded stand stayed at its installed position")
			}
		})
	}
}

// TestShvetsovRowExportsItsIndividualCylinders
//
//	tests: EngineGadgetModules, EngineGadgetDisplay, MakeWithComplexity
//	behaviour: the radial engine has nine off-axis cylinder modules a row, one of five parts
//	ft:id=manufacture.gadget_modules.shvetsov_row_exports_its_individual_cylinders
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-29
func TestShvetsovRowExportsItsIndividualCylinders(t *testing.T) {
	const name = "shvetsov-ash-73tk"
	modules, err := EngineGadgetModules(name)
	if err != nil {
		t.Fatal(err)
	}
	seats := map[string]int{}
	for _, module := range modules {
		if module.Parent != "" {
			seats[module.Parent]++
			if module.Mount.Origin.Sub(maths.V(0, .77, module.Mount.Origin.Z)).Len() < .23 {
				t.Fatalf("%s mount is on the axis of the engine", module.Name)
			}
		}
	}
	if seats["front-row"] != 9 || seats["rear-row"] != 9 {
		t.Fatalf("unexpected cylinder counts: %v", seats)
	}
	kind, err := EngineGadgetDisplay(name, "front-cylinder-1")
	if err != nil {
		t.Fatal(err)
	}
	part, err := MakeWithComplexity(kind, Sow(5), "demo")
	if err != nil || part.PartCount() != 5 {
		t.Fatalf("single cylinder population: %d, %v", part.PartCount(), err)
	}
}
