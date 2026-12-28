package manufacture

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// A boat is drawn with the wind over one side of her. With it over the other she
// leans the other way, and her sails, their sheets and some of what holds up her
// mast go across. Her hull, her deck and what is written on her stay, so she is
// not turned round as in a mirror. Her file says which parts go across, and the
// file or a pose of it says which tack she is on.

// The two tacks, by the side the wind is over.
const (
	tackPort      = "port"
	tackStarboard = "starboard"
)

// tackShapes are what can be put on the other side of a boat: each is the same on
// its own two sides, or says which side it is for.
var tackShapes = []string{"sail", "wing", "beam", "body", "box", "turned"}

// vehicleTacks is which tack a file is written on, and what goes across on the
// other: parts by name, or sail for sail/main, sail/jib and the rest of them.
type vehicleTacks struct {
	Written string   `yaml:"written"`
	Across  []string `yaml:"across"`
}

// takes is whether a name of the list means a part.
func (tacks vehicleTacks) takes(name string) bool {
	return slices.ContainsFunc(tacks.Across, func(said string) bool {
		return name == said || strings.HasPrefix(name, said+"/")
	})
}

// checkTacks refuses a tack there is not, and a name that no part of the file, or
// of any pose or variant of it, has.
func (spec vehicleSpec) checkTacks() error {
	if spec.Tacks == nil {
		return nil
	}
	if !isTack(spec.Tacks.Written) {
		return fmt.Errorf("tacks: written %q: port or starboard, the side the "+
			"wind is over", spec.Tacks.Written)
	}
	names := make([]string, 0, len(spec.Parts))
	for _, part := range spec.Parts {
		names = append(names, part.Name)
	}
	for _, overs := range []map[string]vehicleOverlay{spec.Poses,
		spec.Variants} {
		for _, over := range overs {
			for _, part := range over.Parts {
				names = append(names, part.Name)
			}
		}
	}
	for _, said := range spec.Tacks.Across {
		if !slices.ContainsFunc(names, vehicleTacks{
			Across: []string{said}}.takes) {
			return fmt.Errorf("tacks: across names %q, and no part is, or "+
				"begins with, that", said)
		}
	}
	return nil
}

// isTack is whether a word is one of the two tacks.
func isTack(word string) bool {
	return word == tackPort || word == tackStarboard
}

// tacked is the file on the tack it says, once its variant and its pose are laid
// over it. One that says none is as it was written.
func (spec vehicleSpec) tacked() (vehicleSpec, error) {
	if spec.Tack == "" {
		return spec, nil
	}
	if !isTack(spec.Tack) {
		return spec, fmt.Errorf("tack %q: port or starboard, the side the wind "+
			"is over", spec.Tack)
	}
	if spec.Tacks == nil {
		return spec, fmt.Errorf("tack: write tacks at the top of the file " +
			"first, with the tack it is written on and what goes across")
	}
	if spec.Tack == spec.Tacks.Written {
		return spec, nil
	}
	if spec.Clip != "" {
		return spec, fmt.Errorf("tack: the clip %q is for the tack the file "+
			"is written on", spec.Clip)
	}
	spec.Parts = slices.Clone(spec.Parts)
	for i, part := range spec.Parts {
		// one of a pair is on both sides already
		if part.Mirror || !spec.Tacks.takes(part.Name) {
			continue
		}
		crossed, err := spec.crossed(part)
		if err != nil {
			return spec, fmt.Errorf("tack: part %q %w", part.Name, err)
		}
		spec.Parts[i] = crossed
	}
	return spec.swung()
}

// crossed is a part on the other side of her.
func (spec vehicleSpec) crossed(part vehiclePartSpec) (vehiclePartSpec, error) {
	if !slices.Contains(tackShapes, part.Shape) || part.On != nil ||
		part.Around != nil {
		return part, fmt.Errorf("cannot go across: it is no %s in a place of "+
			"its own", strings.Join(tackShapes, ", "))
	}
	if !spec.amidships(part.Mount) {
		return part, fmt.Errorf("cannot go across: its mount %q is not on her "+
			"middle line", part.Mount)
	}
	part.At = opposite(part.At)
	part.TurnDeg = turnedAcross(part.TurnDeg)
	part.Step = opposite(part.Step)
	part.Points = slices.Clone(part.Points)
	for i, point := range part.Points {
		part.Points[i] = opposite(point)
	}
	if part.Sail != nil {
		part.Sail = part.Sail.across()
	}
	if part.Wing != nil {
		wing := *part.Wing
		wing.Lee = otherLee(wing.Lee)
		part.Wing = &wing
	}
	return part, nil
}

// otherLee is the lee side on the other tack. A wing that says none lifts to
// port, and a spinnaker's is ahead on both.
func otherLee(lee string) string {
	switch lee {
	case "", tackPort:
		return tackStarboard
	case tackStarboard:
		return tackPort
	}
	return lee
}

// opposite is a place as far out on her other side.
func opposite(at [3]float64) [3]float64 {
	return [3]float64{0 - at[0], at[1], at[2]}
}

// turnedAcross is how a thing is turned, seen from the other side: as much about
// the line across her, and the other way about the others.
func turnedAcross(turn [3]float64) [3]float64 {
	return [3]float64{turn[0], 0 - turn[1], 0 - turn[2]}
}

// across is a sail set on the other side, blown out to the other lee. Its letters
// are sewn on again, so they still read right from each side.
func (sail vehicleSail) across() *vehicleSail {
	sail.Tack, sail.Clew = opposite(sail.Tack), opposite(sail.Clew)
	sail.Head = opposite(sail.Head)
	if sail.Peak != nil {
		peak := opposite(*sail.Peak)
		sail.Peak = &peak
	}
	sail.Lee = otherLee(sail.Lee)
	return &sail
}

// amidships is whether a mount, and all it hangs on, is on her middle line and
// turned neither way from it.
func (spec vehicleSpec) amidships(name string) bool {
	for range len(spec.Mounts) {
		mount, known := spec.Mounts[name]
		if !known {
			return true
		}
		if mount.Mirror || mount.At[0] != 0 || mount.TurnDeg[1] != 0 ||
			mount.TurnDeg[2] != 0 {
			return false
		}
		name = mount.On
	}
	return true
}

// swung is the file with every joint as it is on the other tack.
func (spec vehicleSpec) swung() (vehicleSpec, error) {
	made := vehicleStance{Turns: map[string]float64{},
		Slides: map[string]float64{}}
	maps.Copy(made.Turns, spec.Turns)
	maps.Copy(made.Slides, spec.Slides)
	for _, name := range slices.Sorted(maps.Keys(spec.Mounts)) {
		for _, way := range jointWays {
			if err := spec.swing(made.of(way), name, way); err != nil {
				return spec, fmt.Errorf("tack: mount %q %w", name, err)
			}
		}
	}
	spec.vehicleStance = made
	return spec, nil
}

// swing puts one joint as it is on the other tack. The two of a pair change
// places, and one on her middle line goes as far the other way.
func (spec vehicleSpec) swing(said map[string]float64, name string,
	way jointWay) error {
	reach := spec.Mounts[name].Joint.reach(way)
	if reach == nil {
		return nil
	}
	value, known := said[name]
	if !known {
		value = reach.Rest
	}
	if other, both := said[portSide+name]; both {
		said[name], said[portSide+name] = other, value
		return nil
	}
	axis := vehicleVec(reach.Axis)
	seen := way.axis(axis, true)
	switch {
	case value == 0 || seen == axis || spec.paired(name):
		return nil
	case seen != axis.Neg() || !spec.amidships(name):
		return fmt.Errorf("is not square to her middle line, so its %s on the "+
			"other tack is not known", way.does())
	}
	said[name] = 0 - value
	return nil
}

// paired is whether a mount, or one it hangs on, is on both sides of her.
func (spec vehicleSpec) paired(name string) bool {
	for range len(spec.Mounts) {
		mount, known := spec.Mounts[name]
		if !known || mount.Mirror {
			return known
		}
		name = mount.On
	}
	return false
}
