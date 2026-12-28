package registry

import (
	"slices"
	"strings"
	"sync"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
)

// The vehicles, boats and submarines: one entry each, from manufacture's
// vehicle files and its boats made in code. An entry's poses and variants
// are asked of its constructor, by Options.

// notVehicles begin the names of the files of the vehicle folder which
// are parts of Architeuthis and porcupine walls, and no vehicle.
var notVehicles = []string{"architeuthis-", "porcupine-"}

// byVehicleClass is who says what class a vessel is built to, byVehicleFiles
// what an engine powers, and byBounds and byBoatRange how long a vehicle and a
// boat are.
const (
	byVehicleClass = "manufacture: the class in the vessel's own file"
	byVehicleFiles = "manufacture/vehicles: power-units"
	byBounds       = "manufacture: the box that holds the model, along " +
		"its length, turning parts at their whole sweep"
	byBoatRange = "manufacture/boats.yaml: the design's length"
)

// craft are the vehicles whose names begin as a part's does: each goes
// somewhere by itself, whoever it belongs to.
var craft = []string{"architeuthis-ornithopter"}

// isVehicle says whether a file of the vehicle folder is a vehicle.
func isVehicle(name string) bool {
	return slices.Contains(craft, name) || !slices.ContainsFunc(notVehicles, func(prefix string) bool {
		return strings.HasPrefix(name, prefix)
	})
}

// vehicleEntries are the entry makers of the vehicles and boats. Each
// vehicle file is read, so a broken one is refused here.
func vehicleEntries() (map[string]entryMaker, error) {
	names := slices.DeleteFunc(manufacture.VehicleModels(),
		func(name string) bool {
			return !isVehicle(name)
		})
	names = append(names, manufacture.Vessels()...)
	vessels := manufacture.Vessels()
	makers := make(map[string]entryMaker, len(names))
	for _, name := range names {
		if _, err := manufacture.KindChoices(name); err != nil {
			return nil, err
		}
		class, err := manufacture.VehicleClass(name)
		if err != nil {
			return nil, err
		}
		makers[name] = func(row nameRow) *Entry {
			entry := vehicleEntry(row, name)
			entry.class = class
			switch {
			case name == "alfa":
				entry.file = "alfa.yaml"
			case slices.Contains(vessels, name):
				entry.file = "boats.yaml"
			default:
				entry.file = manufacture.VehicleFile(name)
			}
			return entry
		}
	}
	return makers, nil
}

// vehicleEntry is the entry of one vehicle or boat: a machine that powers
// nothing, its length measured when first asked.
func vehicleEntry(row nameRow, name string) *Entry {
	entry := newEntry(row, machine(NotApplicableAnswer[[]string]()),
		func(options Options) (manufacture.Kind, error) {
			return manufacture.PosedKind(name, options.Pose, options.Variant)
		})
	entry.measure = sync.OnceValue(func() Answer[Size] {
		if least, most, boat := manufacture.BoatLength(name); boat {
			return lengthSize(least, most, byBoatRange)
		}
		return boundsLength(func() (maths.Box, error) {
			return vehicleBox(name)
		})
	})
	return entry
}

// vehicleBox is the box of a vehicle in its default pose and variant.
func vehicleBox(name string) (maths.Box, error) {
	kind, err := manufacture.KindNamed(name)
	if err != nil {
		return maths.Box{}, err
	}
	return manufacture.ExtentOf(kind, manufacture.Sow(1))
}

// boundsLength is the length of a model's box, or unknown with why the
// box could not be had.
func boundsLength(box func() (maths.Box, error)) Answer[Size] {
	bounds, err := box()
	if err != nil {
		return UnknownAnswer[Size](err.Error())
	}
	long := bounds.Max.Z - bounds.Min.Z
	return lengthSize(long, long, byBounds)
}

// lengthSize is an authored length in metres.
func lengthSize(least, most float64, by string) Answer[Size] {
	return KnownAnswer(Size{Dimension: lengthFigure, Least: least,
		Most: most}, Provenance{Basis: Authored, By: by})
}

// poweredBy is the vehicles each power unit is declared in, by the unit's
// name, the vehicles in order.
func poweredBy() (map[string][]string, error) {
	powered := map[string][]string{}
	for _, name := range manufacture.VehicleModels() {
		if !isVehicle(name) {
			continue
		}
		units, err := manufacture.DeclaredPowerUnits(name)
		if err != nil {
			return nil, err
		}
		for _, unit := range units {
			powered[unit] = append(powered[unit], name)
		}
	}
	return powered, nil
}

// givePowers tells each entry that the vehicle files name as a power unit
// what it powers. An entry that already says is left as it is.
func givePowers(entries []*Entry, powered map[string][]string) {
	for _, entry := range entries {
		vehicles, named := powered[entry.names.Short]
		if named && entry.attributes.Powers.State == Unknown {
			entry.attributes.Powers = KnownAnswer(vehicles,
				Provenance{Basis: Authored, By: byVehicleFiles})
		}
	}
}
