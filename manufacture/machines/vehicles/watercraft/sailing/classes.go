// Package sailing draws a sailboat's hull from the numbers a sailor knows: how
// long, how wide, how deep, how heavy, and how her ends and her bilge are. No
// curve, station or point is asked for. Everything it is told by the author is
// in Boat; what a class of boat has for the rest is in classes.yaml.
package sailing

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

// classesFile is the classes as they are written.
//
//go:embed classes.yaml
var classesFile []byte

// The numbers a boat may be given, as a file names them.
const (
	Length       = "length"
	Waterline    = "waterline"
	Beam         = "beam"
	Draft        = "draft"
	Displacement = "displacement"
	Freeboard    = "freeboard"
	Sheer        = "sheer"
	BowOverhang  = "bow-overhang"
	Bilge        = "bilge"
	Heel         = "heel"
)

// What a number's usual may be a share of.
const (
	ofOverhangs = "overhangs"
	ofWeight    = "waterline-cubed"
)

// Number is one number a boat may be given: what it is when it is left out, how
// far it may go, and what it means.
type Number struct {
	Usual float64 `yaml:"usual"`
	Least float64 `yaml:"least"`
	Most  float64 `yaml:"most"`
	Unit  string  `yaml:"unit"`
	// Of says what the usual is a share of, where it is not a plain number.
	Of   string `yaml:"of,omitempty"`
	Says string `yaml:"says"`
	From string `yaml:"from"`
}

// End is a sort of bow or stern: how long an overhang it may have, in shares of
// the length, and how it is finished.
type End struct {
	Least float64 `yaml:"least"`
	Most  float64 `yaml:"most"`
	// Round is how suddenly a bow turns up to the stem, and Nose how high and
	// how long the rounding of its tip is.
	Round float64    `yaml:"round,omitempty"`
	Nose  [2]float64 `yaml:"nose,omitempty"`
	// Wide, Deep and Rake are a transom's.
	Wide float64 `yaml:"wide,omitempty"`
	Deep float64 `yaml:"deep,omitempty"`
	Rake float64 `yaml:"rake,omitempty"`
}

// Class is a class of boat: its numbers, its ends, and the shape of a hull in it
// that nobody is asked about.
type Class struct {
	Says string `yaml:"says"`
	From string `yaml:"from"`
	// Path is where a boat of the class belongs in the registry's tree.
	Path    string            `yaml:"path"`
	Keel    string            `yaml:"keel"`
	Rig     string            `yaml:"rig"`
	Numbers map[string]Number `yaml:"numbers"`
	Rigs    map[string]Rig    `yaml:"rigs"`
	Bows    map[string]End    `yaml:"bows"`
	Sterns  map[string]End    `yaml:"sterns"`
	Shape   Shape             `yaml:"shape"`
	// Places are where things stand on her deck: a share of her length from
	// the bow, and a share of the way out to the deck's edge there.
	Places map[string][2]float64 `yaml:"places"`
}

// Rig is a sort of rig a class may carry, and the numbers it may be given.
type Rig struct {
	Says    string            `yaml:"says"`
	Numbers map[string]Number `yaml:"numbers"`
}

// Rigged finds a sort of rig, the class's own where none is said, and the numbers
// of it that were said or are usual.
func (class Class) Rigged(kind string, said map[string]*float64) (string,
	map[string]float64, error) {
	if kind == "" {
		kind = class.Rig
	}
	rig, known := class.Rigs[kind]
	if !known {
		return "", nil, fmt.Errorf("rig %q: one of %s", kind, words(class.Rigs))
	}
	numbers := map[string]float64{}
	var refused []error
	for name, value := range said {
		if _, takes := rig.Numbers[name]; value != nil && !takes {
			refused = append(refused, fmt.Errorf("a %s has no %s; it takes %s",
				kind, name, words(rig.Numbers)))
		}
	}
	for _, name := range slices.Sorted(maps.Keys(rig.Numbers)) {
		number := rig.Numbers[name]
		numbers[name] = number.Usual
		if said[name] != nil {
			numbers[name] = *said[name]
			refused = append(refused, number.Allows(name, *said[name]))
		}
	}
	return kind, numbers, errors.Join(refused...)
}

// Allows refuses a value out of a number's range, with the nearest that would
// do.
func (number Number) Allows(name string, value float64) error {
	if value >= number.Least && value <= number.Most {
		return nil
	}
	return fmt.Errorf("%s: %s is out of range, which is %g to %g %s; the "+
		"nearest that would do is %g", name, figure(value), number.Least,
		number.Most, number.Unit,
		min(max(value, number.Least), number.Most))
}

// Shape is what a class's hulls have in common. The file says what each is.
type Shape struct {
	Lowest     [2]float64 `yaml:"lowest"`
	Widest     float64    `yaml:"widest"`
	BowFull    float64    `yaml:"bow-full"`
	Stem       float64    `yaml:"stem"`
	Tumblehome float64    `yaml:"tumblehome"`
	Depth      [2]float64 `yaml:"depth"`
	Slack      [2]float64 `yaml:"slack"`
	Hard       [2]float64 `yaml:"hard"`
	Forward    [2]float64 `yaml:"forward"`
	Aft        [2]float64 `yaml:"aft"`
	Keel       KeelShape  `yaml:"keel"`
}

// KeelShape is a long keel's: shares of the waterline, the beam and its own
// depth.
type KeelShape struct {
	From       float64 `yaml:"from"`
	Full       float64 `yaml:"full"`
	Heel       float64 `yaml:"heel"`
	Head       float64 `yaml:"head"`
	Drag       float64 `yaml:"drag"`
	Thick      float64 `yaml:"thick"`
	Foot       float64 `yaml:"foot"`
	Post       float64 `yaml:"post"`
	Fillet     float64 `yaml:"fillet"`
	FilletMost float64 `yaml:"fillet-most"`
	// Rudder is how wide the blade is, square to the post: foot, middle, head.
	Rudder [3]float64 `yaml:"rudder"`
}

// Classes are the classes of boat, by name.
func Classes() (map[string]Class, error) { return readOnce() }

// readOnce reads the embedded file the first time it is asked for.
var readOnce = sync.OnceValues(func() (map[string]Class, error) {
	return readClasses(classesFile)
})

// readClasses reads a file of classes, refusing a word it does not know and a
// number whose usual is not in its own range.
func readClasses(raw []byte) (map[string]Class, error) {
	reader := yaml.NewDecoder(bytes.NewReader(raw))
	reader.KnownFields(true)
	var file struct {
		Classes map[string]Class `yaml:"classes"`
	}
	if err := reader.Decode(&file); err != nil {
		return nil, fmt.Errorf("sailing: classes.yaml: %w", err)
	}
	for name, class := range file.Classes {
		for what, number := range class.Numbers {
			outside := number.Usual < number.Least || number.Usual > number.Most
			if number.Least >= number.Most || number.Of == "" && outside {
				return nil, fmt.Errorf("sailing: class %q: the usual %s, %g, "+
					"is not in %g to %g", name, what, number.Usual,
					number.Least, number.Most)
			}
		}
	}
	return file.Classes, nil
}

// ErrClass is the refusal of a class there is not.
var ErrClass = errors.New("no such class of boat")

// ClassNamed is one class, or a refusal that names them all.
func ClassNamed(name string) (Class, error) {
	classes, err := Classes()
	if err != nil {
		return Class{}, err
	}
	class, known := classes[name]
	if !known {
		return Class{}, fmt.Errorf("%w: %q; write class: and one of %s",
			ErrClass, name, words(classes))
	}
	return class, nil
}

// words are the names in a map, in order, for a refusal.
func words[Value any](named map[string]Value) string {
	return strings.Join(slices.Sorted(maps.Keys(named)), ", ")
}
