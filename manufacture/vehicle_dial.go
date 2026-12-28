package manufacture

import (
	"fmt"
	"regexp"

	"github.com/slayer-engine/manufactory/cluster"
	reading "github.com/slayer-engine/manufactory/cluster/signal"
	"github.com/slayer-engine/scrith/maths"
)

// A dial is one round gauge with a word on it, a printed scale and a hand, made
// by package cluster as a cockpit's are. It faces z, x to its right and y up,
// and its origin is the back of its face, so that its case goes behind a board.

// vehicleDial is what a dial says.
type vehicleDial struct {
	// Word is the line on its face.
	Word string `yaml:"word"`
	// Least and Most are the ends of its scale, Reads what it says, or the
	// reading it goes by, Major how far one figure is from the next, and Minor
	// the ticks between.
	Least float64   `yaml:"least"`
	Most  float64   `yaml:"most"`
	Reads dialReads `yaml:"reads"`
	Major float64   `yaml:"major"`
	Minor int       `yaml:"minor"`
	// Calm and Red are arcs of the scale: where all is well, and where it is not.
	Calm [2]float64 `yaml:"calm"`
	Red  [2]float64 `yaml:"red"`
	// Shines is how brightly its marks are lit from behind.
	Shines float64 `yaml:"shines"`
	// Bare leaves its hand off, for one hung on a joint, which a clip can move.
	// Such a hand turns about minus z from -135 at least to 135 at most.
	Bare bool `yaml:"bare"`
}

// The sweep of every dial, degrees from twelve o'clock, and the most its marks
// may shine. Picked by eye.
const (
	dialStart     = -135.0
	dialSweep     = 270.0
	dialMostShine = 5.0
	dialLeast     = .012 // the smallest a dial can be and still be lettered, metres
	dialMost      = .60
	dialWordAt    = .25 // under the hub, a share of the radius
)

// dialColours are a lantern's: a dark face and warm marks.
var dialColours = cluster.Scheme{Name: "lantern", Roles: map[string]string{
	cluster.RoleFace: "#120d08", cluster.RoleInk: "#ffcf86",
	cluster.RoleNeedle: "#ff7a2a", cluster.RoleBezel: "#8c6a2c",
	cluster.RoleNormal: "#3fae6a", cluster.RoleDanger: "#e2361c",
}}

// dialWord is what may be lettered on a dial.
var dialWord = regexp.MustCompile(`^[A-Z][A-Z ]{0,15}$`)

// checkDial refuses a dial that could not be read.
func (spec vehiclePartSpec) checkDial() (maths.Box, error) {
	d := spec.Dial
	if d == nil || !(spec.Radius >= dialLeast && spec.Radius <= dialMost) {
		return maths.Box{}, fmt.Errorf("a dial wants its dial, and a radius from %g to %g",
			dialLeast, dialMost)
	}
	if !dialWord.MatchString(d.Word) {
		return maths.Box{}, fmt.Errorf("a dial's word is up to 16 capitals and spaces, not %q",
			d.Word)
	}
	if !(d.Most > d.Least) || d.Reads.value < d.Least ||
		d.Reads.value > d.Most || !(d.Major > 0) ||
		(d.Most-d.Least)/d.Major > 24 || d.Minor < 1 || d.Minor > 10 ||
		!(d.Shines >= 0 && d.Shines <= dialMostShine) {
		return maths.Box{}, fmt.Errorf("dial %q wants most over least, reads between them, "+
			"up to 24 majors of 1 to 10 minors, and shines from 0 to %g", d.Word, dialMostShine)
	}
	_, box, err := spec.dialMade(nil)
	return box, err
}

// dialMade is the dial as an instrument, whose hand goes by a level, or stays
// where it reads if it has none.
func (spec vehiclePartSpec) dialMade(level *vehicleLevel) (Kind, maths.Box,
	error) {
	d := *spec.Dial
	row := dialRow{radius: spec.Radius * 1000, least: d.Least, most: d.Most,
		start: dialStart, sweep: dialSweep, major: d.Major, minor: d.Minor,
		words: d.Word, value: d.Reads.value, normal: d.Calm, danger: d.Red}
	made := row.gauge("lantern")
	made.Scheme = dialColours
	made.Lighting = cluster.Lighting{Level: d.Shines}
	// the word goes above the first and last figures, which a long one would
	// run into where a cockpit's stands
	made.Faces[0].Words[0].At.Y = -dialWordAt * row.radius
	if d.Bare {
		made.Needles = nil
	}
	var value reading.Signal = reading.Const(d.Reads.value)
	if level != nil {
		value = level
	}
	bound := cluster.Bound{Signals: map[string]reading.Signal{"value": value}}
	return InstrumentKind(made, bound)
}

// dial draws the instrument.
func (spec vehiclePartSpec) dial(b *showcaseBuild, level *vehicleLevel) error {
	kind, _, err := spec.dialMade(level)
	if err != nil {
		return err
	}
	made, err := MakeWithComplexity(kind, Sow(1), "quick")
	if err != nil {
		return err
	}
	pieces, err := made.things(maths.Local())
	if err != nil {
		return err
	}
	b.object.native = append(b.object.native, pieces...)
	return nil
}
