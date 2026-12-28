// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// overlaidFile is a small vehicle with a pose and a variant.
const overlaidFile = `version: 1
name: bench
base-pose: flat
base-variant: one
poses:
  raised:
    parts:
      - {name: lid, shape: box, size: [1,1,1], at: [0,2,0]}
variants:
  two:
    paint: [0.5,0.5,0.5]
    trim: [0.4,0.4,0.4]
    parts:
      - {name: knob, after: base, shape: box, size: [0.1,0.1,0.1]}
      - {name: foot, shape: box, size: [0.1,0.1,0.1]}
parts:
  - {name: base, shape: box, size: [1,1,1]}
  - {name: lid, shape: box, size: [1,1,1], at: [0,1,0]}
`

// partNames are a vehicle file's part names, in order.
func partNames(spec vehicleSpec) []string {
	var names []string
	for _, part := range spec.Parts {
		names = append(names, part.Name)
	}
	return names
}

// TestAnOverlayReplacesAndAddsPartsByName
//
//	tests: vehicleSpec.posed
//	behaviour: a pose and a variant replace and add parts and fields
//	ft:id=manufacture.vehicle_options.an_overlay_replaces_and_adds_parts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnOverlayReplacesAndAddsPartsByName(t *testing.T) {
	spec, err := readVehicleSpec("bench.yaml", []byte(overlaidFile))
	if err != nil {
		t.Fatal(err)
	}
	both, err := spec.posed("raised", "two")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"base", "knob", "lid", "foot"}
	if !slices.Equal(partNames(both), want) || both.Parts[2].At[1] != 2 ||
		both.Paint != [3]float64{.5, .5, .5} ||
		both.Trim != [3]float64{.4, .4, .4} {
		t.Fatalf("posed %v %+v", partNames(both), both)
	}
	own, err := spec.posed("", "")
	if err != nil || !slices.Equal(partNames(own),
		[]string{"base", "lid"}) || own.Parts[1].At[1] != 1 {
		t.Fatalf("the file's own was changed: %v %v", partNames(own), err)
	}
	if _, err := ReadVehicleProfile("bench.yaml",
		[]byte(overlaidFile)); err != nil {
		t.Fatal(err)
	}
}

// TestAWrongOverlayIsRefusedByName
//
//	tests: ReadVehicleProfile
//	behaviour: a wrong pose or variant of a file is refused by name
//	anti-test of: TestAnOverlayReplacesAndAddsPartsByName
//	ft:id=manufacture.vehicle_options.a_wrong_overlay_is_refused_by_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAWrongOverlayIsRefusedByName(t *testing.T) {
	for _, bad := range []struct{ from, to, problem string }{
		{"    paint:", "    wings:", "wings"},
		{"after: base", "after: absent", "absent"},
		{"{name: lid, shape", "{name: lid, after: base, shape",
			"takes no after"},
		{"name: foot", "name: knob", "twice"},
		{"base-pose: flat\n", "", "given together"},
		{"base-variant: one", "base-variant: two", "both the base"},
		{"base-pose: flat", "base-pose: Flat", "invalid pose name"},
		{"size: [0.1,0.1,0.1]}", "size: [0,0.1,0.1]}", "variant \"two\""},
	} {
		raw := strings.Replace(overlaidFile, bad.from, bad.to, 1)
		_, err := ReadVehicleProfile("bench.yaml", []byte(raw))
		if err == nil || !strings.Contains(err.Error(), bad.problem) {
			t.Errorf("%q for %q: %v", bad.to, bad.from, err)
		}
	}
}

// TestAPoseMayDropWhatItsVariantDropped
//
//	tests: vehicleSpec.overlaid
//	behaviour: a pose and a variant that do without the same part are laid
//	one over the other, and a drop of a part the file never had is refused
//	ft:id=manufacture.vehicle_options.a_pose_may_drop_what_its_variant_did
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAPoseMayDropWhatItsVariantDropped(t *testing.T) {
	const text = `version: 1
name: bench
base-pose: flat
base-variant: one
poses: {bare: {drop: [lid]}}
variants: {two: {drop: [lid]}}
parts:
  - {name: base, shape: box, size: [1,1,1]}
  - {name: lid, shape: box, size: [1,1,1], at: [0,1,0]}
`
	spec, err := readVehicleSpec("bench.yaml", []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	both, err := spec.posed("bare", "two")
	if err != nil || !slices.Equal(partNames(both), []string{"base"}) {
		t.Errorf("posed %v: %v", partNames(both), err)
	}
	wrong := strings.Replace(text, "bare: {drop: [lid]}",
		"bare: {drop: [knob]}", 1)
	if spec, err = readVehicleSpec("bench.yaml", []byte(wrong)); err != nil {
		t.Fatal(err)
	}
	if _, err = spec.posed("bare", "two"); err == nil ||
		!strings.Contains(err.Error(), "knob") {
		t.Errorf("a part there never was is dropped: %v", err)
	}
}

// TestEveryPoseAndVariantIsBuiltInsideItsBounds
//
//	tests: PosedKind
//	behaviour: every choice of every vehicle builds within its extent
//	ft:id=manufacture.vehicle_options.every_choice_builds_inside_its_bounds
//	ft:role=correctness
//	ft:inputs=seeded-rng:1
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestEveryPoseAndVariantIsBuiltInsideItsBounds(t *testing.T) {
	t.Parallel()
	for _, name := range append(VehicleModels(), Vessels()...) {
		choices, err := KindChoices(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, pose := range append([]string{""}, choices.Poses...) {
			for _, variant := range append([]string{""},
				choices.Variants...) {
				if pose != "" || variant != "" {
					inTheFleet(t, name+" "+pose+" "+variant, name, func(t *testing.T) {
						builtInside(t, name, pose, variant)
					})
				}
			}
		}
	}
}

// builtInside makes one choice and holds it to its extent.
func builtInside(t *testing.T, name, pose, variant string) {
	t.Helper()
	row, err := PosedKind(name, pose, variant)
	if err != nil {
		t.Fatalf("%s %q %q: %v", name, pose, variant, err)
	}
	extent, err := ExtentOf(row, Sow(1))
	if err != nil {
		t.Fatalf("%s %q %q: %v", name, pose, variant, err)
	}
	made, err := Make(row, Sow(1))
	if err != nil {
		t.Fatalf("%s %q %q: %v", name, pose, variant, err)
	}
	if !containsVehicleBounds(extent, made.Bounds()) {
		t.Errorf("%s %q %q: %v leaves %v", name, pose, variant,
			made.Bounds(), extent)
	}
	if _, err := made.Things(maths.Local()); err != nil {
		t.Errorf("%s %q %q: %v", name, pose, variant, err)
	}
}

// TestTheDefaultsAreTheKindOfTheName
//
//	tests: PosedKind
//	behaviour: the default pose and variant are no option at all
//	ft:id=manufacture.vehicle_options.the_defaults_are_the_kind_of_the_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheDefaultsAreTheKindOfTheName(t *testing.T) {
	for _, row := range []posedName{{"b-1", "spread", "b"},
		{"f-14", "spread", ""}, {boatSampan, boatUnderWay, ""},
		{alfaKind, "", "bare"}, {"f-15", "", ""}} {
		named, err := KindNamed(row.name)
		if err != nil {
			t.Fatal(err)
		}
		posed, err := PosedKind(row.name, row.pose, row.variant)
		if err != nil || !reflect.DeepEqual(named, posed) {
			t.Errorf("%+v is not %s: %v", row, row.name, err)
		}
	}
	swept, err := PosedKind("f-14", "swept", "")
	named, _ := KindNamed("f-14")
	if err != nil || reflect.DeepEqual(swept, named) {
		t.Errorf("a swept F-14 is the spread one: %v", err)
	}
}

// TestAnUnknownPoseOrVariantIsRefusedByName
//
//	tests: PosedKind, KindChoices, DeclaredPowerUnits
//	behaviour: what a kind does not take is refused and said
//	anti-test of: TestTheDefaultsAreTheKindOfTheName
//	ft:id=manufacture.vehicle_options.an_unknown_choice_is_refused_by_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnUnknownPoseOrVariantIsRefusedByName(t *testing.T) {
	for _, row := range []posedName{{"b-1", "folded", ""},
		{"b-1", "", "z"}, {"f-15", "swept", ""}, {boatFerry, "sunk", ""},
		{boatFerry, "", "painted"}, {alfaKind, "", "gold"},
		{alfaKind, "swept", ""}} {
		_, err := PosedKind(row.name, row.pose, row.variant)
		asked := row.pose + row.variant
		if err == nil || !strings.Contains(err.Error(), row.name) ||
			!strings.Contains(err.Error(), asked) {
			t.Errorf("%+v: %v", row, err)
		}
	}
	for _, name := range []string{"pebble", "b-1b"} {
		if _, err := PosedKind(name, "", ""); err == nil {
			t.Errorf("%s was posed", name)
		}
	}
	if _, err := DeclaredPowerUnits("pebble"); err == nil {
		t.Error("a pebble declares power units")
	}
}

// TestAFoldedNameIsNoKind
//
//	tests: KindNames, KindNamed
//	behaviour: a folded name is not a kind, and its kind still is
//	ft:id=manufacture.vehicle_options.a_folded_name_is_no_kind
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-22
func TestAFoldedNameIsNoKind(t *testing.T) {
	for label, now := range foldedLabels {
		if _, err := KindNamed(label); err == nil ||
			slices.Contains(KindNames(), label) {
			t.Errorf("%s is still a kind", label)
		}
		if _, err := KindNamed(now.name); err != nil {
			t.Errorf("%s: %v", now.name, err)
		}
	}
}

// TestPowerUnitsAreEveryVariants
//
//	tests: DeclaredPowerUnits
//	behaviour: a file declares its own power units and its variants'
//	ft:id=manufacture.vehicle_options.power_units_are_every_variants
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestPowerUnitsAreEveryVariants(t *testing.T) {
	units, err := DeclaredPowerUnits("b-1")
	want := []string{"f110-power-unit", "f119-power-unit"}
	if err != nil || !slices.Equal(units, want) {
		t.Fatalf("b-1 declares %v, %v", units, err)
	}
	none, err := DeclaredPowerUnits("porcupine-cell")
	if err != nil || len(none) != 0 {
		t.Fatalf("a porcupine cell declares %v, %v", none, err)
	}
}

// TestABoatsLengthIsItsDesigns
//
//	tests: BoatLength
//	behaviour: a boat has its design's length and another kind none
//	ft:id=manufacture.vehicle_options.a_boats_length_is_its_designs
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestABoatsLengthIsItsDesigns(t *testing.T) {
	for _, design := range boatDesigns {
		least, most, boat := BoatLength(design)
		if !boat || !(least > 0 && most >= least) {
			t.Errorf("%s: %v to %v, boat %v", design, least, most, boat)
		}
	}
	if least, most, boat := BoatLength(alfaKind); boat || least+most != 0 {
		t.Errorf("the alfa is a boat of %v to %v", least, most)
	}
}
