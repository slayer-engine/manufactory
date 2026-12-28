// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package registry

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
)

// The lengths, in metres, an Ohio is at least and an F-14 lies between.
const (
	ohioLeast = 100
	f14Least  = 15
	f14Most   = 25
)

// TestEveryVehicleFileHasAnEntry
//
//	tests: vehicleEntries
//	behaviour: every vehicle file and every boat is a machine by name
//	ft:id=registry.vehicles.every_vehicle_file_has_an_entry
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestEveryVehicleFileHasAnEntry(t *testing.T) {
	found := defaultRegistry(t)
	for _, name := range append(manufacture.VehicleModels(),
		manufacture.Vessels()...) {
		entry, known := found.Named(name)
		if !isVehicle(name) {
			if known {
				t.Errorf("%s is no vehicle and has an entry", name)
			}
			continue
		}
		if !known || !strings.HasPrefix(entry.Kind(), "machines/") ||
			!strings.HasSuffix(entry.Kind(), "/"+name) {
			t.Errorf("%s has no entry of its own under machines", name)
		}
	}
	for _, name := range []string{"b-1b", "b-1r", "f-14-swept",
		"alfa-hero", "sampan-at-anchor", "ferry-at-anchor",
		"fishing-boat-at-anchor"} {
		if _, known := found.Named(name); known {
			t.Errorf("%s still has an entry", name)
		}
	}
}

// TestAVehicleFileWithNoRowIsRefused
//
//	tests: entriesOf
//	behaviour: a vehicle no row names is refused
//	anti-test of: TestEveryVehicleFileHasAnEntry
//	ft:id=registry.vehicles.a_vehicle_file_with_no_row_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAVehicleFileWithNoRowIsRefused(t *testing.T) {
	makers, err := profileMakers()
	if err != nil {
		t.Fatal(err)
	}
	rows := slices.DeleteFunc(slices.Clone(nameRows),
		func(row nameRow) bool { return row.Short == "b-1" })
	_, err = entriesOf(rows, builtThings(), makers)
	if err == nil || !strings.Contains(err.Error(), "b-1") {
		t.Fatalf("a b-1 with no row: %v", err)
	}
}

// buildEntry builds an entry with options, which must succeed.
func buildEntry(t *testing.T, found *Registry, name string,
	options Options) manufacture.Kind {
	t.Helper()
	entry, known := found.Named(name)
	if !known {
		t.Fatalf("%s is not named", name)
	}
	kind, err := entry.New(options)
	if err != nil {
		t.Fatalf("%s %+v: %v", name, options, err)
	}
	return kind
}

// TestAVehiclesDefaultEqualsNoOption
//
//	tests: vehicleEntry
//	behaviour: the default pose and variant build what no option does
//	ft:id=registry.vehicles.a_vehicles_default_equals_no_option
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAVehiclesDefaultEqualsNoOption(t *testing.T) {
	found := defaultRegistry(t)
	for name, options := range map[string]Options{
		"b-1":    {Pose: "spread", Variant: "b"},
		"f-14":   {Pose: "spread"},
		"sampan": {Pose: "under-way"},
		"alfa":   {Variant: "bare"},
	} {
		if !reflect.DeepEqual(buildEntry(t, found, name, options),
			buildEntry(t, found, name, Options{})) {
			t.Errorf("%s %+v is not the default", name, options)
		}
	}
}

// TestAnUnknownChoiceOfAVehicleIsRefusedByName
//
//	tests: vehicleEntry
//	behaviour: a pose or variant there is not is refused by name
//	anti-test of: TestAVehiclesDefaultEqualsNoOption
//	ft:id=registry.vehicles.an_unknown_choice_is_refused_by_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnUnknownChoiceOfAVehicleIsRefusedByName(t *testing.T) {
	found := defaultRegistry(t)
	entry, _ := found.Named("b-1")
	for _, options := range []Options{{Pose: "folded"}, {Variant: "q"}} {
		_, err := entry.New(options)
		if asked := options.Pose + options.Variant; err == nil ||
			!strings.Contains(err.Error(), asked) {
			t.Errorf("%+v: %v", options, err)
		}
	}
	swept := buildEntry(t, found, "b-1", Options{Pose: "swept",
		Variant: "r"})
	if reflect.DeepEqual(swept, buildEntry(t, found, "b-1", Options{})) {
		t.Error("a swept b-1r is the default b-1")
	}
}

// TestAVehiclesLengthIsAuthored
//
//	tests: vehicleEntry
//	behaviour: a vehicle's length is its bounds', a boat's its design's
//	ft:id=registry.vehicles.a_vehicles_length_is_authored
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAVehiclesLengthIsAuthored(t *testing.T) {
	found := defaultRegistry(t)
	ohio, _ := found.Named("ohio")
	if size, known := ohio.Size().Get(); !known || size.Least < ohioLeast ||
		ohio.Size().From.Basis != Authored {
		t.Errorf("ohio size = %+v", ohio.Size())
	}
	tomcat, _ := found.Named("f-14")
	if size, _ := tomcat.Size().Get(); size.Least < f14Least ||
		size.Most > f14Most {
		t.Errorf("f-14 size = %+v", tomcat.Size())
	}
	sampan, _ := found.Named("sampan")
	least, most, _ := manufacture.BoatLength("sampan")
	if size, _ := sampan.Size().Get(); size.Least != least ||
		size.Most != most {
		t.Errorf("sampan size = %+v", sampan.Size())
	}
}

// TestALengthWithNoBoxIsUnknown
//
//	tests: boundsLength, vehicleBox
//	behaviour: a box that cannot be had leaves the length unknown, why
//	anti-test of: TestAVehiclesLengthIsAuthored
//	ft:id=registry.vehicles.a_length_with_no_box_is_unknown
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestALengthWithNoBoxIsUnknown(t *testing.T) {
	got := boundsLength(func() (maths.Box, error) {
		return maths.Box{}, errors.New("no box")
	})
	if got.State != Unknown || got.Reason != "no box" {
		t.Errorf("size = %+v", got)
	}
	if _, err := vehicleBox("no-such-vehicle"); err == nil {
		t.Error("a vehicle there is not has a box")
	}
}

// TestAnEngineSaysWhichVehiclesItPowers
//
//	tests: poweredBy, givePowers
//	behaviour: a power unit's entry names the vehicles that declare it
//	ft:id=registry.vehicles.an_engine_says_which_vehicles_it_powers
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnEngineSaysWhichVehiclesItPowers(t *testing.T) {
	found := defaultRegistry(t)
	unit, _ := found.Named("f119-power-unit")
	vehicles, known := unit.Powers().Get()
	if want := []string{"b-1", "f-22"}; !known ||
		!slices.Equal(vehicles, want) {
		t.Fatalf("f119-power-unit powers %v, want %v", vehicles, want)
	}
	j58, _ := found.Named("j58")
	givePowers([]*Entry{j58}, map[string][]string{"j58": {"b-1"}})
	if got, _ := j58.Powers().Get(); !slices.Equal(got,
		[]string{shortA12}) {
		t.Errorf("what the J58 says of itself was replaced: %v", got)
	}
}
