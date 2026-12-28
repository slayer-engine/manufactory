// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// TestRoadEngineModulesMatchTheirLayout
//
//	tests: EngineGadgetModules, MakeWithComplexity
//	behaviour: four road engines have their count of moving modules and turbos, all inside bounds
//	ft:id=manufacture.gadget_road_engines.road_engine_modules_match_their_layout
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-29
func TestRoadEngineModulesMatchTheirLayout(t *testing.T) {
	for _, expected := range []struct {
		kind, moving  string
		count, turbos int
	}{
		{"rb26dett", "piston-", 6, 2},
		{"sr20det", "piston-", 4, 1},
		{"mazda-13b", "rotor-", 2, 2},
		{"mazda-20b", "rotor-", 3, 2},
	} {
		t.Run(expected.kind, func(t *testing.T) {
			modules, err := EngineGadgetModules(expected.kind)
			if err != nil {
				t.Fatal(err)
			}
			moving, turbos := 0, 0
			for _, module := range modules {
				if strings.HasPrefix(module.Name, expected.moving) && module.Parent != "" {
					moving++
				}
				if strings.HasPrefix(module.Name, "turbo-") {
					turbos++
				}
			}
			if moving != expected.count || turbos != expected.turbos {
				t.Fatalf("got %d moving components and %d turbos", moving, turbos)
			}
			row, err := KindNamed(expected.kind)
			if err != nil {
				t.Fatal(err)
			}
			made, err := MakeWithComplexity(row, Sow(5), "demo")
			if err != nil {
				t.Fatal(err)
			}
			for _, piece := range made.parts {
				skin := piece.skin()
				if len(skin) == 0 || geometry.Volume(skin) <= 0 {
					t.Fatal("a visible component lacks a closed positive skin")
				}
				for _, face := range skin {
					for _, point := range face {
						if !gadgetPointIn(point, made.Bounds()) {
							t.Fatalf("component point %v lies beyond %v", point, made.Bounds())
						}
					}
				}
			}
		})
	}
}

// TestMazdaDisplayRotorsFitTheParkedChambers
//
//	tests: rotaryCavity, rotaryRotor, rotaryPose
//	behaviour: parked rotors of the two and three rotor engines lie inside the housing's cavity
//	ft:id=manufacture.gadget_road_engines.mazda_display_rotors_fit_the_parked_chambers
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-29
func TestMazdaDisplayRotorsFitTheParkedChambers(t *testing.T) {
	cavity := rotaryCavity()
	rotor := rotaryRotor(rotaryChamber - .016)
	for _, count := range []int{2, 3} {
		for index := range count {
			pose := rotaryPose(index, count, 0)
			for _, point := range rotor.outside {
				if !inEngineSection(pose.Out(point).Sub(maths.V(0, rotaryAxisY, 0)), cavity) {
					t.Fatalf("rotor %d of %d crosses its housing at %v", index+1, count, point)
				}
			}
		}
	}
}

func inEngineSection(point maths.Vec, outline []maths.Vec) bool {
	inside := false
	for i, a := range outline {
		b := outline[(i+1)%len(outline)]
		if (a.Y > point.Y) != (b.Y > point.Y) &&
			point.X < a.X+(b.X-a.X)*(point.Y-a.Y)/(b.Y-a.Y) {
			inside = !inside
		}
	}
	return inside
}
