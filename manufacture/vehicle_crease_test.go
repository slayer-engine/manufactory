// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"slices"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
)

// autoCreases are the sections of a lofted part that are kept as edges
// without the author marking them.
func autoCreases(spec vehiclePartSpec) []int {
	columns := map[string][]int{"body": {1, 2, 3}, "foil": {1, 2},
		"tub": {1, 2, 3, 4, 5}, "duct-loft": {1, 2, 3, 4}}[spec.Shape]
	at := make([]float64, len(spec.Sections))
	for i, row := range spec.Sections {
		at[i] = row[0]
	}
	var sharp []int
	add := func(values []float64) {
		for i, is := range geometry.Breaks(at, values) {
			if is && !slices.Contains(sharp, i) {
				sharp = append(sharp, i)
			}
		}
	}
	for _, column := range columns {
		values := make([]float64, len(at))
		for i, row := range spec.Sections {
			values[i] = row[column]
		}
		add(values)
	}
	if spec.Shape == "foil" {
		trail := make([]float64, len(at))
		for i, row := range spec.Sections {
			trail[i] = row[2] + row[3]
		}
		add(trail)
	}
	slices.Sort(sharp)
	return sharp
}

// lofts are a vehicle's curved parts in every pose and variant, by name.
func lofts(t *testing.T, name string) map[string]vehiclePartSpec {
	t.Helper()
	spec, err := builtinSpec(name)
	if err != nil {
		t.Fatal(err)
	}
	parts := slices.Clone(spec.Parts)
	for _, overlays := range []map[string]vehicleOverlay{
		spec.Poses, spec.Variants} {
		for which, over := range overlays {
			for _, part := range over.Parts {
				part.Name += " (" + which + ")"
				parts = append(parts, part.vehiclePartSpec)
			}
		}
	}
	made := map[string]vehiclePartSpec{}
	for _, part := range parts {
		curved := !spec.AsAuthored && !part.Faceted
		if curved && len(part.Sections) > 2 {
			made[part.Name] = part
		}
	}
	return made
}

// TestAutomaticCreasesAreListed
//
//	tests: geometry.Breaks
//	behaviour: every section kept as an edge without a mark is listed
//	ft:id=manufacture.vehicle_crease.automatic_creases_are_listed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=a-listing
//	added: 2026-12-22
func TestAutomaticCreasesAreListed(t *testing.T) {
	for _, name := range VehicleModels() {
		parts := lofts(t, name)
		var names []string
		for part := range parts {
			names = append(names, part)
		}
		slices.Sort(names)
		for _, part := range names {
			spec := parts[part]
			for _, i := range autoCreases(spec) {
				t.Logf("crease %s | %s | section %d at %v", name, part, i,
					spec.Sections[i][0])
			}
		}
	}
}
