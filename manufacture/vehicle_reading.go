package manufacture

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/texture"
)

// A reading is a number with a name that changes through time: a height, a
// breath. A clip's keys and beats move it as they move a joint. A lamp and
// an ember follow one, which is how many times as bright they are, and a
// dial reads one, which its hand shows. A film of all this is staged once.

// readingLimit is the furthest from nought a reading may be. Picked: as far
// as any part may be placed.
const readingLimit = 10000

// vehicleReading is what a reading may be, and where it rests unasked.
type vehicleReading struct {
	Least float64 `yaml:"least"`
	Most  float64 `yaml:"most"`
	Rest  float64 `yaml:"rest,omitempty"`
}

// check refuses a reading that is no range, or that does not rest in it.
func (reading vehicleReading) check() error {
	values := []float64{reading.Least, reading.Most, reading.Rest}
	if !vehicleValues(values, readingLimit) || reading.Least >= reading.Most {
		return fmt.Errorf("least is under most, and both within %d",
			readingLimit)
	}
	if !reading.holds(reading.Rest) {
		return fmt.Errorf("its rest, %g, is outside its range, %g to %g: "+
			"give it a rest inside", reading.Rest, reading.Least,
			reading.Most)
	}
	return nil
}

// holds is whether a value is in the range.
func (reading vehicleReading) holds(value float64) bool {
	return value >= reading.Least && value <= reading.Most
}

// vehicleLevel is a reading through time, as a clip moves it. A gauge can
// be bound to one: it is a signal.
type vehicleLevel struct {
	name string
	path jointPath
}

// At is what the reading is at a time.
func (level *vehicleLevel) At(at time.Duration) float64 {
	return level.path.at(at.Seconds())
}

// laidOver is the file's readings, each that a pose sets resting there.
func laidOver(readings map[string]vehicleReading,
	rests map[string]float64) (map[string]vehicleReading, error) {
	if len(rests) == 0 {
		return readings, nil
	}
	made := maps.Clone(readings)
	for _, name := range slices.Sorted(maps.Keys(rests)) {
		reading, known := readings[name]
		if !known {
			return nil, noReading(readings, name)
		}
		reading.Rest = rests[name]
		made[name] = reading
	}
	return made, nil
}

// noReading refuses the name of a reading there is not, with those there
// are.
func noReading(readings map[string]vehicleReading, name string) error {
	if len(readings) == 0 {
		return fmt.Errorf("there is no reading %q: the file has no readings",
			name)
	}
	return fmt.Errorf("there is no reading %q: the readings are %s", name,
		strings.Join(slices.Sorted(maps.Keys(readings)), ", "))
}

// checkReadings refuses a reading with no range, no name, or a joint's name,
// since a clip's beats name both.
func (rig vehicleRig) checkReadings() error {
	for _, name := range slices.Sorted(maps.Keys(rig.readings)) {
		if !vehicleName(name) {
			return fmt.Errorf("invalid reading name %q", name)
		}
		if rig.joint(name) != nil {
			return fmt.Errorf("reading %q has the name of a joint: give it "+
				"another", name)
		}
		if err := rig.readings[name].check(); err != nil {
			return fmt.Errorf("reading %q: %w", name, err)
		}
	}
	return nil
}

// checkRead refuses a reading there is not, and a value outside its range.
func (rig vehicleRig) checkRead(name string, value float64) error {
	reading, known := rig.readings[name]
	if !known {
		return noReading(rig.readings, name)
	}
	if !reading.holds(value) {
		return fmt.Errorf("reading %q: %g is outside its range, %g to %g",
			name, value, reading.Least, reading.Most)
	}
	return nil
}

// checkReads refuses values for readings there are not, or out of range.
func (rig vehicleRig) checkReads(values map[string]float64) error {
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if err := rig.checkRead(name, values[name]); err != nil {
			return err
		}
	}
	return nil
}

// checkBeatReads refuses a beat that moves a reading as a joint is moved, or
// a joint as a reading is, and one that takes a reading out of its range.
func (clip vehicleClip) checkBeatReads(rig vehicleRig, name string) error {
	beat := clip.Beats[name]
	_, known := rig.readings[name]
	switch {
	case !known:
		return fmt.Errorf("reads and shakes are for a reading: %w",
			noReading(rig.readings, name))
	case beat.Sweep != nil || beat.Twist != nil || beat.Slide != nil:
		return errors.New("a reading takes reads or shakes, and not a " +
			"sweep, a twist or a slide")
	case (beat.Reads != nil) == (beat.Shakes != 0):
		return errors.New("a reading's beat needs one of reads, from the " +
			"less to the more, and shakes, how far to either side")
	case beat.Shakes < 0:
		return errors.New("shakes is over nought")
	case beat.Reads != nil && beat.Reads[0] >= beat.Reads[1]:
		return errors.New("reads goes from the less to the more: [0.2, 1]")
	}
	rig.clip = &clip
	least, most := rig.level(name).path.span()
	if err := rig.checkRead(name, least); err != nil {
		return err
	}
	return rig.checkRead(name, most)
}

// reading is whether the beat is one that only a reading takes.
func (beat vehicleBeat) reading() bool {
	return beat.Reads != nil || beat.Shakes != 0
}

// levels are all the rig's readings, as its clip moves them.
func (rig vehicleRig) levels() map[string]*vehicleLevel {
	made := make(map[string]*vehicleLevel, len(rig.readings))
	for name := range rig.readings {
		made[name] = rig.level(name)
	}
	return made
}

// level is a reading the rig has, as its clip moves it.
func (rig vehicleRig) level(name string) *vehicleLevel {
	path := jointPath{base: rig.readings[name].Rest}
	if rig.clip != nil {
		rig.clip.move(&path, name, jointReads, false)
	}
	return &vehicleLevel{name: name, path: path}
}

// followed is the reading a lamp or an ember follows, or nil where it names
// none. One that goes under nought is refused: light is not taken away.
func (row *vehicleProfile) followed(name string) (*vehicleLevel, error) {
	if name == "" {
		return nil, nil
	}
	reading, known := row.readings[name]
	if !known {
		return nil, noReading(row.readings, name)
	}
	if reading.Least < 0 {
		return nil, fmt.Errorf("it follows %q, which goes down to %g, and "+
			"no light is under nought", name, reading.Least)
	}
	return row.levels[name], nil
}

// read gives a part the reading its ember follows, or its dial reads. A dial
// that cannot show all of what its reading may be is refused.
func (item *vehiclePart) read(row *vehicleProfile) error {
	if ember := item.spec.Ember; ember != nil {
		level, err := row.followed(ember.Follows)
		item.level = level
		return err
	}
	if item.spec.Dial == nil || item.spec.Dial.Reads.name == "" {
		return nil
	}
	dial := *item.spec.Dial
	if dial.Bare {
		return fmt.Errorf("dial %q is bare, and has no hand to show %q: "+
			"take out bare, or give reads a number", dial.Word,
			dial.Reads.name)
	}
	reading, known := row.readings[dial.Reads.name]
	if !known {
		return noReading(row.readings, dial.Reads.name)
	}
	if reading.Least < dial.Least || reading.Most > dial.Most {
		return fmt.Errorf("dial %q shows %g to %g, and %q may be from %g to "+
			"%g", dial.Word, dial.Least, dial.Most, dial.Reads.name,
			reading.Least, reading.Most)
	}
	item.level = row.levels[dial.Reads.name]
	dial.Reads.value = item.level.At(0)
	item.spec.Dial = &dial
	return nil
}

// dialReads is what a dial says: a number, or the name of a reading, whose
// value at nought it then has beside it.
type dialReads struct {
	value float64
	name  string
}

// UnmarshalYAML reads a number, or a reading's name.
func (reads *dialReads) UnmarshalYAML(node *yaml.Node) error {
	if node.Decode(&reads.value) == nil {
		return nil
	}
	if err := node.Decode(&reads.name); err != nil ||
		!vehicleName(reads.name) {
		return errors.New("a dial reads a number, or the name of a reading")
	}
	return nil
}

// emberBreath is an ember whose light follows a reading.
type emberBreath struct {
	emberSkinLight
	level *vehicleLevel
}

// At is the light a place gives at time nought.
func (breath emberBreath) At(point maths.Vec) maths.Light {
	return breath.Tick(0).At(point)
}

// Tick is the ember as bright as the reading has it at a time.
func (breath emberBreath) Tick(elapsed time.Duration) texture.Texture {
	return emberTimes{breath.emberSkinLight, breath.level.At(elapsed)}
}

// emberTimes is an ember so many times as bright.
type emberTimes struct {
	emberSkinLight
	times float64
}

// At is the light a place on the ember gives.
func (skin emberTimes) At(point maths.Vec) maths.Light {
	return skin.emberSkinLight.At(point).Scale(skin.times)
}
