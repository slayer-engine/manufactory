// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"context"
	"github.com/slayer-engine/scrith/maths"
	"math"
	"slices"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
)

// pencilStations are akula's pressure hull, which was drawn with a
// straight line from each station to the next.
const pencilStations = `
    sections:
      - [-55.15,0.45,-0.55,0.55]
      - [-53.20,2.85,-2.65,2.95]
      - [-48.50,5.20,-4.95,5.35]
      - [-39.00,6.65,-6.45,6.75]
      - [-22.00,6.80,-6.60,6.85]
      - [4.00,6.75,-6.55,6.75]
      - [24.00,5.95,-5.80,5.85]
      - [39.50,4.10,-4.00,4.05]
      - [49.80,2.05,-2.00,2.00]
      - [54.60,0.85,-0.85,0.85]
`

// pencilHull is that hull alone, with a line of the file's and a line of
// the part's added.
func pencilHull(t *testing.T, file, part string) Kind {
	t.Helper()
	row, err := ReadVehicleProfile("pencil.yaml", []byte(`version: 1
name: pencil
paint: [0.1,0.1,0.1]
trim: [0.1,0.1,0.1]
`+file+`
parts:
  - name: hull/pressure-hull
    shape: body
    panels: {along: 2, around: 20}
`+part+pencilStations))
	if err != nil {
		t.Fatal(err)
	}
	return row
}

// found is the findings of some codes a vehicle or boat has.
func found(t *testing.T, row Kind, codes ...string) []sassess.Finding {
	t.Helper()
	report, err := AssessVehicle(context.Background(), row,
		massess.VehicleOptions{})
	if err != nil {
		t.Fatal(err)
	}
	return slices.DeleteFunc(report.Findings(), func(f sassess.Finding) bool {
		return !slices.Contains(codes, f.Code)
	})
}

// faceted is the findings of flats a vehicle or boat has.
func faceted(t *testing.T, row Kind) []sassess.Finding {
	t.Helper()
	return found(t, row, massess.CodePartFaceted)
}

// TestTheHullAsItWasBuiltIsFlagged
//
//	tests: AssessVehicle
//	behaviour: akula's hull, built as it was, shows its flats
//	ft:id=manufacture.vehicle_round.the_hull_as_it_was_is_flagged
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheHullAsItWasBuiltIsFlagged(t *testing.T) {
	found := faceted(t, pencilHull(t, "as-authored: true", ""))
	if len(found) != 1 {
		t.Fatalf("%+v", found)
	}
	t.Log(found[0].Hint)
}

// TestTheHullSmoothedOrMeantIsNot
//
//	tests: AssessVehicle
//	behaviour: the curved hull passes, and faceted silences the flat one
//	anti-test of: TestTheHullAsItWasBuiltIsFlagged
//	ft:id=manufacture.vehicle_round.the_hull_smoothed_or_meant_is_not
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheHullSmoothedOrMeantIsNot(t *testing.T) {
	for name, row := range map[string]Kind{
		"curved":  pencilHull(t, "", ""),
		"faceted": pencilHull(t, "", "    faceted: true"),
	} {
		if found := faceted(t, row); len(found) != 0 {
			t.Errorf("%s: %+v", name, found)
		}
	}
}

// easedFloor is the flat floor of a small car's cockpit alone, its corners
// eased by so much: the Hornet's, at 12.
func easedFloor(t *testing.T, eased string) Kind {
	t.Helper()
	row, err := ReadVehicleProfile("floor.yaml", []byte(`version: 1
name: floor
paint: [0.1,0.1,0.1]
trim: [0.1,0.1,0.1]
parts:
  - name: cockpit/floor
    shape: body
    ends: [flat, flat]
    cross-section: [{at: 0, top: `+eased+`, bottom: `+eased+
		`, side: `+eased+`}]
    sections:
      - [-0.050,0.372,0.451,0.463]
      - [0.12,0.425,0.451,0.463]
      - [0.30,0.458,0.451,0.463]
      - [0.60,0.480,0.451,0.463]
      - [0.80,0.448,0.451,0.463]
      - [0.995,0.410,0.451,0.463]
`))
	if err != nil {
		t.Fatal(err)
	}
	return row
}

// TestAFlatFloorIsNotRound
//
//	tests: AssessVehicle, vehiclePartSpec.square
//	behaviour: a flat floor with tight corners is not told that it has eight
//	sides and might be round
//	anti-test of: TestTheHullAsItWasBuiltIsFlagged
//	ft:id=manufacture.vehicle_round.a_flat_floor_is_not_round
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAFlatFloorIsNotRound(t *testing.T) {
	if found := faceted(t, easedFloor(t, "12")); len(found) != 0 {
		t.Errorf("%+v", found)
	}
}

// alfaCoarse are two of the Alfa's parts that are cut coarsely and are
// left as they are: the sphere is inside the sail, and the boss is small.
var alfaCoarse = []string{"rescue sphere#", "propeller boss#"}

// TestTheAlfaIsNotFlagged
//
//	tests: AssessVehicle
//	behaviour: the Alfa's hull, sail, fins and blades have no finding
//	ft:id=manufacture.vehicle_round.the_alfa_is_not_flagged
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=the-pencil-hull-is-flagged
//	added: 2026-12-22
func TestTheAlfaIsNotFlagged(t *testing.T) {
	row, err := testKind(alfaKind)
	if err != nil {
		t.Fatal(err)
	}
	for _, found := range faceted(t, row) {
		known := slices.ContainsFunc(alfaCoarse, func(name string) bool {
			return strings.HasPrefix(found.PartPath, name)
		})
		if !known {
			t.Errorf("%s: %s", found.Message, found.Hint)
			continue
		}
		t.Logf("excused %s: %+v", found.PartPath, found.Measurement)
	}
}

// TestTyresAreRound
//
//	tests: tyreProfile
//	behaviour: no vehicle's wheel is flagged
//	ft:id=manufacture.vehicle_round.tyres_are_round
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=the-pencil-hull-is-flagged
//	added: 2026-12-22
func TestTyresAreRound(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"ariel-atom-4-chassis", "fiat-s76",
		"packard-bentley-mavis", "auto-union-type-c"} {
		row, err := testKind(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, found := range faceted(t, row) {
			if strings.Contains(found.PartPath, "-wheels") {
				t.Errorf("%s: %s", name, found.Message)
			}
		}
	}
}

// steepest is the most two neighbouring quads of a sheet turn along it,
// leaving out the rings marked as edges, and the ring it is at.
func steepest(made sheet) (most float64, at float64) {
	for k := 1; k < len(made.quads); k++ {
		if made.crease[k] {
			continue
		}
		for i, quad := range made.quads[k] {
			before := made.quads[k-1][i]
			if quad.Len() == 0 || before.Len() == 0 {
				continue
			}
			turn := math.Acos(min(1, quad.Unit().Dot(before.Unit())))
			if turn*180/math.Pi > most {
				most, at = turn*180/math.Pi, made.at[k]
			}
		}
	}
	return most, at
}

// akulaBody is akula's pressure hull as a part spec, with creases.
func akulaBody(t *testing.T, crease ...int) vehiclePartSpec {
	t.Helper()
	spec, err := builtinSpec("akula")
	if err != nil {
		t.Fatal(err)
	}
	body := spec.Parts[0]
	body.Crease = crease
	return body
}

// TestASmoothHullTurnsNoMoreThanThreeDegrees
//
//	tests: bodySheet
//	behaviour: neighbouring faces of a curved hull turn under three degrees
//	ft:id=manufacture.vehicle_round.a_smooth_hull_turns_gently
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestASmoothHullTurnsNoMoreThanThreeDegrees(t *testing.T) {
	made := bodySheet(akulaBody(t))
	if most, at := steepest(made); most > 3 {
		t.Fatalf("turns %v degrees at %v", most, at)
	}
	if round := 360.0 / float64(len(made.rings[0])); round > 3 {
		t.Fatalf("%v degrees a side", round)
	}
}

// TestACreaseKeepsItsEdge
//
//	tests: bodySheet, vehiclePartSpec.checkCrease
//	behaviour: a crease marked at a station stays an edge, and ends refuse
//	anti-test of: TestASmoothHullTurnsNoMoreThanThreeDegrees
//	ft:id=manufacture.vehicle_round.a_crease_keeps_its_edge
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestACreaseKeepsItsEdge(t *testing.T) {
	spec := akulaBody(t, 2)
	made := bodySheet(spec)
	edges := 0
	for k, is := range made.crease {
		if is && made.at[k] == 2 {
			edges++
		}
	}
	if edges != 1 {
		t.Fatal("no edge at station 2")
	}
	spec.Crease = []int{0}
	if spec.checkCrease() == nil {
		t.Fatal("a crease at an end was taken")
	}
}

// TestPlateSeamsLieAlongSides
//
//	tests: bodySides, sheet.seam
//	behaviour: every plate seam of a smooth body falls on a corner
//	ft:id=manufacture.vehicle_round.plate_seams_lie_along_sides
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=an-exact-division
//	added: 2026-12-22
func TestPlateSeamsLieAlongSides(t *testing.T) {
	for around := 3; around <= 20; around++ {
		sides := bodySides(0, &vehiclePanels{Around: around})
		made := sheet{rings: [][]maths.Vec{make([]maths.Vec, sides)}}
		for p := 0; p <= around; p++ {
			if got := made.seam(p, around); got != float64(p*sides)/float64(around) {
				t.Errorf("seam %d of %d at corner %g of %d", p, around, got, sides)
			}
		}
		if sides%around != 0 || sides%4 != 0 || sides < smoothSides {
			t.Errorf("around %d: %d sides", around, sides)
		}
	}
}

// TestEveryVehicleAndBoatIsAssessed
//
//	tests: AssessVehicle
//	behaviour: each vehicle and boat is assessed; flats, buried and floating
//	parts are listed
//	ft:id=manufacture.vehicle_round.every_vehicle_is_assessed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=a-listing
//	added: 2026-12-22
func TestEveryVehicleAndBoatIsAssessed(t *testing.T) {
	t.Parallel()
	for _, name := range append(VehicleModels(), Vessels()...) {
		// The ship's rooms and subassemblies share the vehicle file format.
		// Flattening their instanced meshes for a coachwork report can take
		// over 80 GB. Their own tests cover fit, access, bounds and mesh cost.
		if strings.HasPrefix(name, "architeuthis-") {
			continue
		}
		inTheFleet(t, name, name, func(t *testing.T) {
			row, err := testKind(name)
			if err != nil {
				t.Fatal(err)
			}
			for _, one := range found(t, row, massess.CodePartFaceted,
				massess.CodePartBuried, massess.CodePartFloating) {
				t.Logf("flagged %s | %s | %v | %s | %s", name, one.PartPath,
					one.Code, one.Message, one.Hint)
			}
		})
	}
}

// TestACornerHeldByCreaseIsMeant
//
//	tests: vehiclePart.creases, assess.RoundPart
//	behaviour: a wing whose front bends at three creased sections is let
//	be, on both sides, and the same wing without its creases told is not
//	anti-test of: TestTheHullAsItWasBuiltIsFlagged
//	ft:id=manufacture.vehicle_round.a_creased_corner_is_meant
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestACornerHeldByCreaseIsMeant(t *testing.T) {
	row, err := ReadVehicleProfile("glove.yaml", []byte(`version: 1
name: glove
paint: [0.1,0.1,0.1]
trim: [0.1,0.1,0.1]
parts:
  - name: glove
    shape: foil
    at: [1,0,3]
    mirror: true
    crease: [1, 2, 3]
    sections: [[0,0,0,6,0.6],[1,0,0.9,5.1,0.5],[1.6,0,1.8,4.2,0.4],[2.1,0,2.9,3.1,0.3],[2.4,0,4.1,1.9,0.2]]
`))
	if err != nil {
		t.Fatal(err)
	}
	refs, err := roundRefs(row, drawings{})
	if err != nil {
		t.Fatal(err)
	}
	count := func() int {
		subject, err := massess.SubjectFromParts(row.name, refs)
		if err != nil {
			t.Fatal(err)
		}
		criterion, err := massess.RoundnessCriterion()
		if err != nil {
			t.Fatal(err)
		}
		found, err := criterion.Assess(t.Context(), subject)
		if err != nil {
			t.Fatal(err)
		}
		return len(found)
	}
	if n := count(); n != 0 {
		t.Errorf("%d findings against corners the recipe asks for", n)
	}
	for i := range refs {
		part := refs[i].Value.(massess.RoundPart)
		part.Creases = nil
		refs[i].Value = part
	}
	if n := count(); n != 2 {
		t.Errorf("without its creases told, %d findings, want one a side", n)
	}
}
