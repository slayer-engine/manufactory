// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"gopkg.in/yaml.v3"
)

// aeroProfile reads an authorable vehicle example through the public reader.
func aeroProfile(t *testing.T, name string) Kind {
	t.Helper()
	path := filepath.Join("..", "doc", "examples", "aero", name+".yaml")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	schema, err := jsonschema.NewCompiler().Compile(filepath.Join("vehicles", "vehicle.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := schema.Validate(doc); err != nil {
		t.Fatal(err)
	}
	kind, err := ReadVehicleProfile(path, raw)
	if err != nil {
		t.Fatal(err)
	}
	return kind
}

// TestAeroProfilesStage
//
//	tests: vehiclePart.drawLoft, vehiclePart.liftingBounds, sheet.foilSkin, sheet.walls, vehiclePartSpec.lifting
//	behaviour: the five profiles stage in bounds and each lifting surface has a closed mesh
//	ft:id=manufacture.aero.profiles_stage
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestAeroProfilesStage(t *testing.T) {
	for name, count := range map[string]int{"wing": 2, "hydrofoil": 2, "lifting-body": 1, "spoiler": 3, "venturi": 3} {
		t.Run(name, func(t *testing.T) {
			kind := aeroProfile(t, name)
			extent, err := ExtentOf(kind, Sow(1))
			if err != nil {
				t.Fatal(err)
			}
			made, err := Make(kind, Sow(1))
			if err != nil {
				t.Fatal(err)
			}
			parts, err := made.Things(maths.Local())
			if err != nil || len(parts) != count {
				t.Fatalf("got %d parts, want %d, error %v", len(parts), count, err)
			}
			for i, part := range parts {
				box := transformed(part.Shape.Bounds(), part.At(0))
				if !containsVehicleBounds(extent, box) {
					t.Errorf("part %d %v exceeds %v", i, box, extent)
				}
				if name != "venturi" {
					body, ok := part.Shape.(*mesh.Mesh)
					if !ok || !body.Closed() {
						t.Errorf("part %d is not a closed mesh (%T)", i, part.Shape)
					}
				}
			}
		})
	}
}

// TestAeroTunnelOpensToTheRoad
//
//	tests: buildWarpCoons
//	behaviour: the tunnel contracts to a flat throat and opens aft, with no bottom skin
//	ft:id=manufacture.aero.tunnel
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestAeroTunnelOpensToTheRoad(t *testing.T) {
	row, err := vehicleProfileOf(aeroProfile(t, "venturi"))
	if err != nil {
		t.Fatal(err)
	}
	roof, err := buildWarpCoons(row.parts[0].spec, 1)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []float64{.16, .07, .07, .21} {
		p := roof.BasePoint(float64(i)/3, .5)
		if math.Abs(p.Y-want) > 1e-9 || math.Abs(p.Z-(float64(i)-1.5)) > 1e-9 {
			t.Errorf("station %d at %v", i, p)
		}
	}
	for i := range 29 {
		z := float64(i)/10 - 1.4
		if roof.Distance(maths.V(0, .05, z)) <= 0 {
			t.Errorf("blocked underfloor at %g", z)
		}
	}
	if roof.Distance(maths.V(0, .076, 0)) >= 0 || roof.Distance(maths.V(0, .065, 0)) <= 0 {
		t.Error("throat wall must grow upwards")
	}
}

// TestAeroQuarterChord
//
//	tests: foilFrame, vehiclePart.foilEdges, vehiclePart.liftingSheet, liftingSamples
//	behaviour: the assessed edges follow the mesh and twist leaves the quarter chord fixed on either hand
//	ft:id=manufacture.aero.quarter_chord
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestAeroQuarterChord(t *testing.T) {
	spec := vehiclePartSpec{Shape: "foil", Sections: [][]float64{{1, 0, -.25, 1, .12, .04, 12}, {2, 0, -.25, 1, .12, -.04, -12}}}
	for _, hand := range []float64{1, -1} {
		item := vehiclePart{spec: spec, hand: hand, frame: maths.Local()}
		made := item.liftingSheet(hand)
		ends := item.foilEdges()
		last := len(made.rings) - 1
		if last < 2 {
			t.Fatal("twist between straight edges needs intermediate rings")
		}
		for i, ring := range made.rings {
			nose, tail := ring[0], ring[len(ring)/2]
			pivot := nose.Add(tail.Sub(nose).Scale(.25))
			if math.Hypot(pivot.Y, pivot.Z) > 1e-12 || pivot.X*hand < 1 || pivot.X*hand > 2 {
				t.Fatalf("quarter chord displaced to %v", pivot)
			}
			if i != 0 && i != last {
				continue
			}
			edges, sign := ends.Root, 1.
			if i == last {
				edges, sign = ends.Tip, -1
			}
			if nose.Sub(edges[0]).Len() > 1e-12 || tail.Sub(edges[1]).Len() > 1e-12 || sign*nose.Y <= 0 {
				t.Errorf("wrong section edges %v for nose %v and tail %v", edges, nose, tail)
			}
		}
		item.straight = true
		if len(item.liftingSheet(hand).rings) != 2 {
			t.Error("straight loft added sections")
		}
	}
}

// TestAeroSectionRefusals
//
//	tests: vehiclePart.localBounds, vehiclePart.liftingBounds
//	behaviour: mixed rows, nonfinite dimensions, broken station order and implausible turns are rejected
//	anti-test of: TestAeroQuarterChord
//	ft:id=manufacture.aero.section_refusals
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestAeroSectionRefusals(t *testing.T) {
	for _, row := range [][]float64{
		{1, 0, 0, 1, .1}, {1, 0, 0, 1, .1, .1}, {0, 0, 0, 1, .1, .1, 0},
		{1, 0, 0, -1, .1, 0, 0}, {1, 0, 0, 1, 1.2, 0, 0}, {1, 0, 0, 1, .1, .21, 0},
		{1, 0, 0, 1, .1, 0, 91}, {1, 0, math.NaN(), 1, .1, 0, 0},
	} {
		item := vehiclePart{spec: vehiclePartSpec{Shape: "foil", Sections: [][]float64{{0, 0, 0, 1, .1, 0, 0}, row}}}
		if _, err := item.localBounds(); err == nil {
			t.Errorf("accepted %v", row)
		}
	}
}

// TestAeroCamberChangesSide
//
//	tests: vehiclePart.liftingSheet, sheet.closed, vehiclePartSpec.lifting
//	behaviour: reversing camber reflects the median line while the old rounded foil stays symmetric
//	ft:id=manufacture.aero.camber
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestAeroCamberChangesSide(t *testing.T) {
	spec := vehiclePartSpec{Shape: "foil", Sections: [][]float64{{0, 0, 0, 1, .12}, {1, 0, 0, 1, .12}}}
	classic := foilSheet(spec, 1).closed()
	lo, hi := bounds(classic.surface)
	if math.Abs(lo.Y+hi.Y) > 1e-12 || spec.lifting() {
		t.Fatal("five values changed the rounded foil")
	}
	for _, bow := range []float64{-.08, .08} {
		for i, s := range spec.Sections {
			spec.Sections[i] = append(s[:5], bow, 0)
		}
		item := vehiclePart{spec: spec, hand: 1, frame: maths.Local()}
		ring := item.liftingSheet(1).rings[0]
		for i := 1; i < len(ring)/2; i++ {
			a, b := ring[i], ring[len(ring)-i]
			want := 4 * bow * a.Z * (1 - a.Z)
			if math.Abs((a.Y+b.Y)/2-want) > 1e-12 || a.Y <= b.Y {
				t.Fatalf("at %g got %v and %v around %g", a.Z, a, b, want)
			}
		}
	}
}
