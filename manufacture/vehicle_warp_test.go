// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies/scrooge"
	"github.com/slayer-engine/scrith/scene/shape/warp"
	"gopkg.in/yaml.v3"
)

// TestWarpVehicleProfileStagesAndPassesScroogeAndSchema
//
//	tests: ReadVehicleProfile, ExtentOf, VehicleWarpAssembly, VehicleMount, buildWarpSolid
//	behaviour: the BNR32 quarter meets its schema, stages in bounds, passes scrooge and seats its lamp
//	ft:id=manufacture.vehicle_warp.warp_vehicle_profile_stages_and_passes_scrooge_and_schema
//	ft:role=correctness
//	ft:inputs=seeded-rng;fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-12
func TestWarpVehicleProfileStagesAndPassesScroogeAndSchema(t *testing.T) {
	recipePath := filepath.Join("..", "doc", "examples", "bnr32-rear-quarter.yaml")
	raw, err := os.ReadFile(recipePath)
	if err != nil {
		t.Fatalf("read %s: %v", recipePath, err)
	}

	// 1. Validate against live JSON schema.
	schemaPath := filepath.Join("vehicles", "vehicle.schema.json")
	compiler := jsonschema.NewCompiler()
	schema, err := compiler.Compile(schemaPath)
	if err != nil {
		t.Fatalf("compile schema: %v", err)
	}
	var doc any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("yaml unmarshal: %v", err)
	}
	if err := schema.Validate(doc); err != nil {
		t.Fatalf("bnr32-rear-quarter.yaml violates vehicle.schema.json: %v", err)
	}

	// 2. Read and stage through normal Manufactory path.
	kind, err := ReadVehicleProfile(recipePath, raw)
	if err != nil {
		t.Fatalf("ReadVehicleProfile: %v", err)
	}
	extent, err := ExtentOf(kind, Sow(1))
	if err != nil {
		t.Fatalf("ExtentOf: %v", err)
	}
	made, err := Make(kind, Sow(1))
	if err != nil {
		t.Fatalf("Make: %v", err)
	}
	things, err := made.Things(maths.Local())
	if err != nil || len(things) == 0 {
		t.Fatalf("Things: count=%d err=%v", len(things), err)
	}
	for i, th := range things {
		b := transformed(th.Shape.Bounds(), th.At(0))
		if !containsVehicleBounds(extent, b) {
			t.Errorf("part %d bounds %+v outside vehicle extent %+v", i, b, extent)
		}
	}

	// 3. Build Scrooge LOD assembly and verify scrooge.Frugal at near and far footprints.
	asm, err := VehicleWarpAssembly(kind)
	if err != nil {
		t.Fatalf("VehicleWarpAssembly: %v", err)
	}
	for _, fp := range []scrooge.Footprint{
		{From: maths.V(2.5, 1.0, 3.8), Width: 0.001, Spread: 0.001},
		{From: maths.V(20, 5, 40), Width: 0.05, Spread: 0.05},
	} {
		if err := scrooge.Frugal(asm, fp, 1e-9); err != nil {
			t.Fatalf("VehicleWarpAssembly failed scrooge.Frugal at %+v: %v", fp, err)
		}
	}

	// 4. Verify right tail-lamp assembly socket openness via built-in warp.ProbeSeat.
	lampMount, err := VehicleMount(kind, "rear-right-lamp")
	if err != nil {
		t.Fatalf("VehicleMount rear-right-lamp: %v", err)
	}
	profile, _ := vehicleProfileOf(kind)
	var bezelSolid warp.Solid
	for _, p := range profile.parts {
		if p.spec.Name == "lamps/right/outer-bezel" {
			bezelSolid, err = buildWarpSolid(p.spec, p.hand)
			if err != nil {
				t.Fatal(err)
			}
			break
		}
	}
	if bezelSolid == nil {
		t.Fatal("missing lamps/right/outer-bezel")
	}
	seatFrame, err := warp.NewMateFrame("outer-lamp", maths.V(0.118, 0, 0.024),
		maths.ZAxis, maths.Up, 0.001)
	if err != nil {
		t.Fatal(err)
	}
	if report := warp.ProbeSeat(bezelSolid, seatFrame, 0.067, 0.045); !report.OK() {
		t.Fatalf("outer tail-lamp bezel failed ProbeSeat (mount %v): %+v", lampMount.Origin, report)
	}
}

// TestWarpVehicleCoversSlotArraysDirectionsAndSweepOptions
//
//	tests: ReadVehicleProfile, Make, VehicleWarpAssembly, AssessVehicleWarp
//	behaviour: recipes using slots, open sweeps, rakes, unions and cuts build and give an assessment
//	ft:id=manufacture.vehicle_warp.warp_vehicle_covers_slot_arrays_directions_and_sweep_options
//	ft:role=correctness
//	ft:inputs=seeded-rng;fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-12
func TestWarpVehicleCoversSlotArraysDirectionsAndSweepOptions(t *testing.T) {
	// Exercises 288-GTO-style slot-arrays (mirrored angled gills), outward/centered
	// Coons directions, open-ended warp-sweep, twisted raked warp-profile, and
	// default-dish warp-wheel.
	const recipe = `
version: 1
name: warp-options-study
paint: [0.45, 0.03, 0.03]
trim: [0.04, 0.04, 0.04]
parts:
  - name: gill-panel
    shape: warp-coons
    finish: lacquer
    mirror: true
    coons:
      thickness: 0.016
      direction: outward
      south: [{at: [0.8, 0.5, 1.4], tangent: [0, 0, 0.5]}, {at: [0.8, 0.5, 1.9], tangent: [0, 0, 0.5]}]
      north: [{at: [0.8, 0.2, 1.4], tangent: [0, 0, 0.5]}, {at: [0.8, 0.2, 1.9], tangent: [0, 0, 0.5]}]
      west: [{at: [0.8, 0.5, 1.4], tangent: [0, -0.3, 0]}, {at: [0.8, 0.2, 1.4], tangent: [0, -0.3, 0]}]
      east: [{at: [0.8, 0.5, 1.9], tangent: [0, -0.3, 0]}, {at: [0.8, 0.2, 1.9], tangent: [0, -0.3, 0]}]
      slot-arrays:
        - {start-u0: 0.25, start-v0: 0.2, start-u1: 0.30, start-v1: 0.8, step-u: 0.14, count: 3, width: 0.035, depth: 0.025, feature: gill}
  - name: centered-deck
    shape: warp-coons
    finish: body
    coons:
      thickness: 0.02
      direction: centered
      south: [{at: [-0.4, 0.7, 1.8], tangent: [0.8, 0, 0]}, {at: [0.4, 0.7, 1.8], tangent: [0.8, 0, 0]}]
      north: [{at: [-0.4, 0.7, 1.4], tangent: [0.8, 0, 0]}, {at: [0.4, 0.7, 1.4], tangent: [0.8, 0, 0]}]
      west: [{at: [-0.4, 0.7, 1.8], tangent: [0, 0, -0.4]}, {at: [-0.4, 0.7, 1.4], tangent: [0, 0, -0.4]}]
      east: [{at: [0.4, 0.7, 1.8], tangent: [0, 0, -0.4]}, {at: [0.4, 0.7, 1.4], tangent: [0, 0, -0.4]}]
  - name: open-pipe
    shape: warp-sweep
    finish: chrome
    knots: [{at: [0, 0.2, 1.0], tangent: [0, 0, 0.5]}, {at: [0, 0.2, 1.5], tangent: [0, 0, 0.5]}]
    radius: 0.04
    inner-start-radius: 0.032
    open-ends: true
  - name: raked-blade
    shape: warp-profile
    finish: body
    knots: [{at: [-0.4, 0.9, 1.8], tangent: [0.8, 0, 0]}, {at: [0.4, 0.9, 1.8], tangent: [0.8, 0, 0]}]
    start-profile: [0.06, 0.02, 0.01]
    twist-deg: 8
    start-rake: [-1, 0, 0.2]
    end-rake: [1, 0, 0.2]
  - name: default-dish-wheel
    shape: warp-wheel
    finish: metal
    at: [0.75, 0.33, 1.3]
    size: [0.33, 0.25, 0]
    count: 5
    rate-hz: 0
`
	kind, err := ReadVehicleProfile("warp-options-study.yaml", []byte(recipe))
	if err != nil {
		t.Fatalf("ReadVehicleProfile: %v", err)
	}
	made, err := Make(kind, Sow(1))
	if err != nil {
		t.Fatalf("Make: %v", err)
	}
	things, err := made.Things(maths.Local())
	if err != nil || len(things) == 0 {
		t.Fatalf("Things: %d, %v", len(things), err)
	}
	if _, err := VehicleWarpAssembly(kind); err != nil {
		t.Fatalf("VehicleWarpAssembly: %v", err)
	}

	// Verify combine (smooth-union + mirror) and AssessVehicleWarp pipeline.
	const combinedRecipe = `
version: 1
name: blended-skin-study
paint: [0.18, 0.20, 0.22]
trim: [0.04, 0.04, 0.04]
parts:
  - name: blended-body
    shape: warp-profile
    finish: lacquer
    knots: [{at: [0, 0.6, 0.8], tangent: [0, 0, 1.2]}, {at: [0, 0.6, 2.0], tangent: [0, 0, 1.2]}]
    start-profile: [0.65, 0.20, 0.08]
    end-profile: [0.62, 0.18, 0.08]
    combine:
      - op: smooth-union
        shape: warp-profile
        mirror: true
        smooth-radius: 0.03
        knots: [{at: [0.58, 0.56, 1.1], tangent: [0, 0, 0.6]}, {at: [0.60, 0.56, 1.7], tangent: [0, 0, 0.6]}]
        start-profile: [0.14, 0.14, 0.06]
        end-profile: [0.14, 0.14, 0.06]
    subtract:
      - shape: warp-tube
        mirror: true
        start: [0.50, 0.34, 1.35]
        end: [0.85, 0.34, 1.35]
        start-radius: 0.34
        end-radius: 0.34
        smooth-radius: 0.015
`
	combKind, err := ReadVehicleProfile("blended-skin.yaml", []byte(combinedRecipe))
	if err != nil {
		t.Fatalf("ReadVehicleProfile(blended-skin): %v", err)
	}
	rep, err := AssessVehicleWarp(context.Background(), combKind, massess.VehicleOptions{
		MinBendRadiusM: 0.005,
	})
	if err != nil {
		t.Fatalf("AssessVehicleWarp: %v", err)
	}
	if rep.Family() != "vehicle-coachwork" || rep.Subject() != "blended-skin-study" {
		t.Fatalf("unexpected report header: %q / %q", rep.Family(), rep.Subject())
	}
}

// TestWarpVehicleRefusesInvalidWarpSpecsAndWheelOvershoot
//
//	tests: ReadVehicleProfile
//	behaviour: a too-deep wheel dish, unmatched panel corners or a too-steep rake are refused
//	ft:id=manufacture.vehicle_warp.warp_vehicle_refuses_invalid_warp_specs_and_wheel_overshoot
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-12
func TestWarpVehicleRefusesInvalidWarpSpecsAndWheelOvershoot(t *testing.T) {
	badSpecs := []struct {
		name string
		yaml string
	}{
		{
			name: "dish exceeds wheel width limit",
			yaml: `
version: 1
name: bad-wheel
paint: [0.1, 0.1, 0.1]
trim: [0.05, 0.05, 0.05]
parts:
  - name: wheel
    shape: warp-wheel
    finish: gunmetal
    size: [0.32, 0.22, 0.15]
    count: 5
`,
		},
		{
			name: "coons mismatched corners refused",
			yaml: `
version: 1
name: bad-coons
paint: [0.1, 0.1, 0.1]
trim: [0.05, 0.05, 0.05]
parts:
  - name: panel
    shape: warp-coons
    finish: body
    coons:
      thickness: 0.02
      south: [{at: [0, 0, 0], tangent: [1, 0, 0]}, {at: [1, 0, 0], tangent: [1, 0, 0]}]
      north: [{at: [0, 0.5, 1], tangent: [1, 0, 0]}, {at: [1, 0, 1], tangent: [1, 0, 0]}]
      west: [{at: [0, 0, 0], tangent: [0, 0, 1]}, {at: [0, 0, 1], tangent: [0, 0, 1]}]
      east: [{at: [1, 0, 0], tangent: [0, 0, 1]}, {at: [1, 0, 1], tangent: [0, 0, 1]}]
`,
		},
		{
			name: "steep raked profile refused",
			yaml: `
version: 1
name: bad-rake
paint: [0.1, 0.1, 0.1]
trim: [0.05, 0.05, 0.05]
parts:
  - name: blade
    shape: warp-profile
    finish: body
    knots: [{at: [0, 0, 0], tangent: [0, 0, 1]}, {at: [0, 0, 1], tangent: [0, 0, 1]}]
    start-profile: [0.1, 0.05, 0.01]
    start-rake: [1, 0, 0]
`,
		},
	}
	for _, tc := range badSpecs {
		if _, err := ReadVehicleProfile(tc.name+".yaml", []byte(tc.yaml)); err == nil {
			t.Errorf("%s: invalid warp vehicle profile was accepted", tc.name)
		}
	}
}

// TestVehicleAssemblyPromptsMatchSchema
//
//	tests: regexp.Regexp.FindAllStringSubmatch
//	behaviour: every warp shape named in the assembly prompts is in the vehicle schema
//	ft:id=manufacture.vehicle_warp.vehicle_assembly_prompts_match_schema
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-12
func TestVehicleAssemblyPromptsMatchSchema(t *testing.T) {
	promptPath := filepath.Join("..", "doc", "vehicle-assembly-prompts.md")
	promptRaw, err := os.ReadFile(promptPath)
	if err != nil {
		t.Fatalf("read %s: %v", promptPath, err)
	}
	schemaRaw, err := os.ReadFile(filepath.Join("vehicles", "vehicle.schema.json"))
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}
	schemaText := string(schemaRaw)
	shapeRe := regexp.MustCompile("`(warp-[a-z-]+)`")
	matches := shapeRe.FindAllStringSubmatch(string(promptRaw), -1)
	if len(matches) == 0 {
		t.Fatalf("%s cites no warp-* YAML shapes", promptPath)
	}
	for _, m := range matches {
		if !strings.Contains(schemaText, `"`+m[1]+`"`) {
			t.Errorf("%s cites shape %q not declared in vehicle.schema.json", promptPath, m[1])
		}
	}
}
