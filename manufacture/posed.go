package manufacture

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
)

// One vehicle or boat is one name. How it stands is its pose, and which
// of its kind it is, its variant; KindNamed gives the default of each,
// and PosedKind any other.

// Choices are the poses and variants a vehicle or boat takes, the
// default of each first. One that takes none has none.
type Choices struct{ Poses, Variants []string }

// KindChoices says what poses and variants a vehicle or boat takes. It
// refuses any other name.
func KindChoices(name string) (Choices, error) {
	switch {
	case name == alfaKind:
		return alfaChoices(), alfaError
	case slices.Contains(boatDesigns, name):
		return Choices{Poses: []string{boatUnderWay, boatAtAnchor}}, nil
	}
	spec, err := builtinSpec(name)
	if err != nil {
		return Choices{}, err
	}
	return spec.choices(), nil
}

// alfaChoices are the Alfa's variants: the finishes of its file, the one
// the file names being the default.
func alfaChoices() Choices {
	finishes := []string{alfaRead.Finish}
	for _, finish := range slices.Sorted(maps.Keys(alfaRead.Finishes)) {
		if finish != alfaRead.Finish {
			finishes = append(finishes, finish)
		}
	}
	return Choices{Variants: finishes}
}

// chosen is the name of a pose or variant asked of a kind, empty for its
// default, or a refusal that names what was asked and what there is.
func chosen(model, what, want string, choices []string) (string, error) {
	at := slices.Index(choices, want)
	switch {
	case want == "" || at == 0:
		return "", nil
	case at > 0:
		return want, nil
	}
	takes := strings.Join(choices, ", ")
	if takes == "" {
		takes = "none"
	}
	return "", fmt.Errorf("manufacture: %s has no %s %q; it takes %s",
		model, what, want, takes)
}

// PosedKind is a vehicle or boat in a pose and as a variant. An empty
// name, or the default's, is the kind KindNamed gives.
func PosedKind(name, pose, variant string) (Kind, error) {
	choices, err := KindChoices(name)
	if err != nil {
		return Kind{}, err
	}
	pose, err = chosen(name, "pose", pose, choices.Poses)
	if err != nil {
		return Kind{}, err
	}
	variant, err = chosen(name, "variant", variant, choices.Variants)
	if err != nil {
		return Kind{}, err
	}
	return Kind{name: name, how: posedMaker(name, pose, variant)}, nil
}

// posedMaker is the maker of a checked pose and variant.
func posedMaker(name, pose, variant string) maker {
	switch {
	case name == alfaKind:
		return alfaBoat{finish: variant}
	case slices.Contains(boatDesigns, name):
		return boatRow{design: name, anchored: pose == boatAtAnchor}
	case pose == "" && variant == "":
		return vehicleRows()[name]
	}
	made, _ := posedVehicles.LoadOrStore([3]string{name, pose, variant},
		&builtinVehicle{name: name, pose: pose, variant: variant})
	return made.(*builtinVehicle)
}

// posedVehicles keeps each posed vehicle, so its profile is read once.
var posedVehicles sync.Map

// VehicleModels are the names of the vehicle files, sorted.
func VehicleModels() []string {
	return slices.Sorted(maps.Keys(vehicleRows()))
}

// Vessels are the names of the boats and submarines made in code.
func Vessels() []string {
	return append([]string{alfaKind}, boatDesigns...)
}

// VehicleClass is the racing class a vessel's file says she is built to, as j,
// or nothing where it says none and for what is made in code.
func VehicleClass(name string) (string, error) {
	if VehicleFile(name) == "" {
		return "", nil
	}
	spec, err := builtinSpec(name)
	return spec.Class, err
}

// DeclaredPowerUnits are the power units a vehicle file names, its own
// and every variant's, read without building the vehicle.
func DeclaredPowerUnits(name string) ([]string, error) {
	spec, err := builtinSpec(name)
	if err != nil {
		return nil, err
	}
	units := slices.Clone(spec.PowerUnits)
	for _, variant := range slices.Sorted(maps.Keys(spec.Variants)) {
		units = append(units, spec.Variants[variant].PowerUnits...)
	}
	kinds := make([]string, 0, len(units))
	for _, unit := range units {
		kinds = append(kinds, unit.Kind)
	}
	slices.Sort(kinds)
	return slices.Compact(kinds), nil
}
