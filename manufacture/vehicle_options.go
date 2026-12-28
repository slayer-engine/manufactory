package manufacture

import (
	"fmt"
	"maps"
	"slices"
)

// A vehicle file describes one airframe or hull. Its own parts are one
// pose of one variant, named by base-pose and base-variant; each other
// pose or variant is an overlay, which replaces or adds named parts and
// replaces top-level fields. A variant is laid first, then a pose.

// vehicleOverlay is what one pose or variant changes in a vehicle file.
// A field left out is the file's own. Drop names parts it does without.
type vehicleOverlay struct {
	Paint      *[3]float64          `yaml:"paint"`
	Trim       *[3]float64          `yaml:"trim"`
	Drop       []string             `yaml:"drop"`
	PowerUnits []VehiclePowerUnit   `yaml:"power-units"`
	Bays       []vehicleBaySpec     `yaml:"bays"`
	Parts      []vehicleOverlayPart `yaml:"parts"`
	// Turns and slides are laid over the file's joint by joint, and Clip is
	// the clip that plays in it.
	vehicleStance `yaml:",inline"`
	Clip          string `yaml:"clip,omitempty"`
	// Tack is the side the wind is over, for a boat whose file has tacks.
	Tack string `yaml:"tack,omitempty"`
	// Readings are where it has the file's readings rest, by name.
	Readings map[string]float64 `yaml:"readings,omitempty"`
}

// vehicleOverlayPart is a whole part of an overlay. One with the name of
// a part of the file replaces it; a new one follows the part After names,
// or comes last.
type vehicleOverlayPart struct {
	After           string `yaml:"after"`
	vehiclePartSpec `yaml:",inline"`
}

// posed is the file with a variant and a pose laid over it. An empty
// name is the file's own.
func (spec vehicleSpec) posed(pose, variant string) (vehicleSpec, error) {
	varied, err := spec.overlaid(spec.Variants[variant])
	if err != nil {
		return vehicleSpec{}, fmt.Errorf("variant %q: %w", variant, err)
	}
	varied.gone = spec.Variants[variant].Drop
	posed, err := varied.overlaid(spec.Poses[pose])
	if err != nil {
		return vehicleSpec{}, fmt.Errorf("pose %q: %w", pose, err)
	}
	// last, so that whatever a variant or a pose put on her goes across too
	return posed.tacked()
}

// overlaid is a copy of the file with one overlay laid over it.
func (spec vehicleSpec) overlaid(over vehicleOverlay) (vehicleSpec, error) {
	if over.Paint != nil {
		spec.Paint = *over.Paint
	}
	if over.Trim != nil {
		spec.Trim = *over.Trim
	}
	if over.PowerUnits != nil {
		spec.PowerUnits = over.PowerUnits
	}
	if over.Bays != nil {
		spec.Bays = over.Bays
	}
	spec.vehicleStance = spec.over(over.vehicleStance)
	var err error
	if spec.Readings, err = laidOver(spec.Readings, over.Readings); err != nil {
		return vehicleSpec{}, err
	}
	if over.Clip != "" {
		spec.Clip = over.Clip
	}
	if over.Tack != "" {
		spec.Tack = over.Tack
	}
	spec.Parts = slices.Clone(spec.Parts)
	for _, name := range over.Drop {
		at := spec.partAt(name)
		if at < 0 && slices.Contains(spec.gone, name) {
			continue
		}
		if at < 0 {
			return vehicleSpec{}, fmt.Errorf("drop names %q, which there is not",
				name)
		}
		spec.Parts = slices.Delete(spec.Parts, at, at+1)
	}
	seen := make(map[string]bool, len(over.Parts))
	for _, part := range over.Parts {
		if seen[part.Name] {
			return vehicleSpec{}, fmt.Errorf("part %q twice", part.Name)
		}
		seen[part.Name] = true
		if err := spec.place(part); err != nil {
			return vehicleSpec{}, err
		}
	}
	return spec, nil
}

// place puts one overlay part into the file's parts.
func (spec *vehicleSpec) place(part vehicleOverlayPart) error {
	at := spec.partAt(part.Name)
	switch {
	case at >= 0 && part.After != "":
		return fmt.Errorf("part %q replaces one, so takes no after",
			part.Name)
	case at >= 0:
		spec.Parts[at] = part.vehiclePartSpec
		return nil
	case part.After == "":
		spec.Parts = append(spec.Parts, part.vehiclePartSpec)
		return nil
	}
	before := spec.partAt(part.After)
	if before < 0 {
		return fmt.Errorf("part %q follows %q, which there is not",
			part.Name, part.After)
	}
	spec.Parts = slices.Insert(spec.Parts, before+1, part.vehiclePartSpec)
	return nil
}

// partAt is where the part of a name is in the file, or below nought.
func (spec vehicleSpec) partAt(name string) int {
	return slices.IndexFunc(spec.Parts, func(part vehiclePartSpec) bool {
		return part.Name == name
	})
}

// choices are the poses and variants the file gives, the default first.
func (spec vehicleSpec) choices() Choices {
	return Choices{
		Poses:    defaultFirst(spec.BasePose, spec.Poses),
		Variants: defaultFirst(spec.BaseVariant, spec.Variants),
	}
}

// defaultFirst is the default's name and then the others', sorted. A
// file with no default has none.
func defaultFirst[Value any](base string, others map[string]Value) []string {
	if base == "" {
		return nil
	}
	return append([]string{base}, slices.Sorted(maps.Keys(others))...)
}

// checkNamed refuses overlays without a name for what they are laid
// over, a default with no overlays, and a name that is no name.
func checkNamed(what, base string, others map[string]vehicleOverlay) error {
	if (base == "") != (len(others) == 0) {
		return fmt.Errorf("base-%s and %ss are given together", what, what)
	}
	if base == "" {
		return nil
	}
	if _, twice := others[base]; twice {
		return fmt.Errorf("%s %q is both the base and an overlay", what, base)
	}
	for _, name := range defaultFirst(base, others) {
		if !vehicleName(name) {
			return fmt.Errorf("invalid %s name %q", what, name)
		}
	}
	return nil
}

// checkChoices refuses a file with a pose or variant that cannot be
// named, laid over it or built, alone or together.
func (spec vehicleSpec) checkChoices() error {
	if err := checkNamed("pose", spec.BasePose, spec.Poses); err != nil {
		return err
	}
	if err := checkNamed("variant", spec.BaseVariant,
		spec.Variants); err != nil {
		return err
	}
	poses := append([]string{""}, slices.Sorted(maps.Keys(spec.Poses))...)
	variants := append([]string{""},
		slices.Sorted(maps.Keys(spec.Variants))...)
	for _, pose := range poses {
		for _, variant := range variants {
			if err := spec.checkPosed(pose, variant); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkPosed builds one pose and variant of the file to see that it can.
func (spec vehicleSpec) checkPosed(pose, variant string) error {
	posed, err := spec.posed(pose, variant)
	if err != nil {
		return err
	}
	if _, err := posed.compile(); err != nil {
		return fmt.Errorf("pose %q, variant %q: %w", pose, variant, err)
	}
	return nil
}
