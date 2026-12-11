package lantern

import (
	"fmt"
	"math/big"
	"time"

	"github.com/slayer-engine/ninjafilm/emit"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A beamed lantern is a Lantern with two beams from its star's poles,
// and a Design is one with the channels music moves it by. Both are only
// values: this package never reads a file and holds no one lantern's
// numbers. Whoever wants a particular lantern, such as zappy, reads its
// values from where they are kept and gives them to New, which refuses a
// set that would not draw. Default is a valid lantern of no one's.

// Beamed is a lantern with two beams from its star's poles: zappy, or
// one like it. Lengths are in the unit its world is in, angles in
// degrees.
type Beamed struct {
	// Radius is the star's radius; Kelvin its surface and Green how
	// bright its light is at its own radius, in the green.
	Radius, Kelvin, Green float64
	// Orbits is how many rings of panels, Panels how many to a ring.
	Orbits, Panels int
	// Turn is how long the innermost ring takes to go round its pole;
	// zero holds the swarm still. Fastest is the outermost ring's turn and
	// Tumble the innermost ring's tumble end over end.
	Turn, Fastest, Tumble time.Duration
	// Wide is each ring's width and Narrowest the outermost's, Spread
	// how far each ring is out from the one inside it, all in radii of
	// the star. Wear is how battered the panels are, nought to one, and
	// Glass the index of their black glass, both sides.
	Wide, Narrowest, Spread, Wear, Glass float64
	// Glare is how much brighter along a beam than the star's own light.
	Glare float64
	// Axis is the beams' mean spin axis.
	Axis maths.Vec
	// Beams are the beams' shape and motion.
	Beams Beams
	// Shell is the innermost ring's distance out, in radii of the star;
	// LiningGap is how far inside its skin a lining sheet sits, and
	// Beyond how far out from the star's middle the beams begin, both in
	// the same radii. Zero is the lantern's own: 6, 0.02 and 1.02.
	Shell, LiningGap, Beyond float64
	// Materials are what the panels are made of.
	Materials Materials
}

// Materials are what a beamed lantern's panels are made of: the warm
// metal where there is no glass, and the black glass, whose index is the
// lantern's Glass. All zero is the lantern's own.
type Materials struct {
	Metal Paint
	// MetalIndex is the metal's index.
	MetalIndex float64
	Glass      Paint
}

// Paint is what a surface looks like: its colour, in the light it gives
// back, and how much of a mirror it is, nought to one.
type Paint struct {
	Colour maths.Light
	Gloss  float64
}

// Beams are a beamed lantern's two beams: how far off its pole a beam is
// at full strength (Width) and how much further it fades (Soft); how far
// the second pole is turned off the first's opposite (Offset); how far
// the poles sit off the spin axis (Tilt) and how long they take round it
// (Spin); how far the spin axis leans off the mean axis (Cone) and how
// long it takes round it (Precess). Angles are in degrees.
type Beams struct {
	Width, Soft, Offset, Tilt, Cone float64
	Spin, Precess                   time.Duration
}

// Design is a beamed lantern and the channels music moves it by: the
// whole of what makes one lantern. Build one by hand or from Default,
// and make it with New.
type Design struct {
	Beamed
	// Channels are the things music can move, in the order declared.
	Channels []ChannelSpec
}

// ChannelSpec is one channel as its data writes it: a name, what it
// does, its unit, the least and most it may be, and its rest, a number
// or the name of one of the lantern's own values (kelvin, beam-width,
// beam-cone or glare). A Shell channel is offered for all the shells
// together and for each on its own.
type ChannelSpec struct {
	Name  string  `yaml:"name"`
	Says  string  `yaml:"says"`
	Unit  string  `yaml:"unit"`
	Least float64 `yaml:"least"`
	Most  float64 `yaml:"most"`
	Rest  string  `yaml:"rest"`
	Shell bool    `yaml:"shell"`
}

// the beamed lantern's own paint, as it was fixed in code: a warm metal,
// half a mirror, and an inky black glass
var (
	warmMetal  = Paint{Colour: maths.RGB(0.55, 0.45, 0.25), Gloss: 0.55}
	blackGlass = Paint{Colour: maths.RGB(0.01, 0.018, 0.06), Gloss: 1}
)

// metalIndex is the warm metal's index of refraction.
const metalIndex = 6

// ownMaterials are the lantern's own materials.
func ownMaterials() Materials {
	return Materials{Metal: warmMetal, MetalIndex: metalIndex,
		Glass: blackGlass}
}

// filled is the beamed lantern with each value it left at zero, and so
// meant for the lantern's own, set to it.
func (beamed Beamed) filled() Beamed {
	if beamed.Shell == 0 {
		beamed.Shell = shell
	}
	if beamed.LiningGap == 0 {
		beamed.LiningGap = liningGap
	}
	if beamed.Beyond == 0 {
		beamed.Beyond = beamsBeyond
	}
	if beamed.Materials == (Materials{}) {
		beamed.Materials = ownMaterials()
	}
	return beamed
}

// New is the lantern the design describes, with its zeros set to the
// lantern's own, or the first reason the design would not draw. The
// design is not changed, and the channels are copied.
func New(design Design) (Design, error) {
	made := Design{Beamed: design.Beamed.filled(),
		Channels: append([]ChannelSpec(nil), design.Channels...)}
	if err := made.Beamed.check(); err != nil {
		return Design{}, err
	}
	if _, _, err := channelsOf(made); err != nil {
		return Design{}, err
	}
	return made, nil
}

// check is why the beamed lantern would not draw, or nothing.
func (beamed Beamed) check() error {
	for _, one := range []struct {
		name  string
		valid bool
	}{
		{"radius", beamed.Radius > 0}, {"kelvin", beamed.Kelvin > 0},
		{"green", beamed.Green > 0}, {"orbits", beamed.Orbits >= 1},
		{"panels", beamed.Panels >= 1}, {"band-width", beamed.Wide > 0},
		{"spread", beamed.Spread >= 0}, {"narrowest", beamed.Narrowest >= 0},
		{"wear", beamed.Wear >= 0 && beamed.Wear <= 1},
		{"glass", beamed.Glass >= 0}, {"glare", beamed.Glare >= 0},
		{"axis", beamed.Axis.Dot(beamed.Axis) > 0},
		{"turn", beamed.Turn >= 0}, {"fastest", beamed.Fastest >= 0},
		{"tumble", beamed.Tumble >= 0},
		{"beam-width", beamed.Beams.Width >= 0},
		{"beam-soft", beamed.Beams.Soft >= 0},
		{"shell", beamed.Shell > 0}, {"lining-gap", beamed.LiningGap >= 0},
		{"beams-beyond", beamed.Beyond > 0},
	} {
		if !one.valid {
			return fmt.Errorf("lantern: %s is out of range in %+v",
				one.name, beamed)
		}
	}
	return nil
}

// Lantern is the lantern that draws the beamed one: its star and glass
// swarm, and its beams read at whatever time clock holds. A nil clock
// is refused, since beams with no time cannot be drawn.
func (beamed Beamed) Lantern(clock *time.Duration) (Lantern, error) {
	if clock == nil {
		return Lantern{}, fmt.Errorf("lantern: a beamed lantern needs " +
			"a clock for its beams; give it the time each frame is drawn")
	}
	beamed = beamed.filled()
	skin, lining := beamed.panelSheets()
	beams := &emit.Polar{Width: radians(beamed.Beams.Width),
		Soft:   radians(beamed.Beams.Soft),
		Offset: radians(beamed.Beams.Offset),
		Tilt:   radians(beamed.Beams.Tilt), Spin: beamed.Beams.Spin,
		Axis: beamed.Axis.Unit(), Cone: radians(beamed.Beams.Cone),
		Precess: beamed.Beams.Precess}
	return Lantern{Radius: beamed.Radius, Orbits: beamed.Orbits,
		Panels: beamed.Panels, Kelvin: beamed.Kelvin, Green: beamed.Green,
		Turn: beamed.Turn, Wide: beamed.Wide, Wear: beamed.Wear,
		Skin: skin, Lining: lining, Shell: beamed.Shell,
		LiningGap: beamed.LiningGap, Beyond: beamed.Beyond,
		Shells: Shells{Spread: beamed.Spread, Fastest: beamed.Fastest,
			Narrowest: beamed.Narrowest, Tumble: beamed.Tumble},
		Beams: beams, Clock: clock, Glare: beamed.Glare}, nil
}

// panelSheets are the panels' skin and lining: black glass on both
// sides when the lantern has glass, else the warm metal alone.
func (beamed Beamed) panelSheets() (skin, lining *thing.Material) {
	if beamed.Glass <= 0 {
		return beamed.Materials.Metal.material("panels",
			beamed.Materials.MetalIndex), nil
	}
	glass := beamed.Materials.Glass.material("black glass", beamed.Glass)
	return glass, glass
}

// material is the paint made into a material of that name and index.
func (paint Paint) material(name string, index float64) *thing.Material {
	return &thing.Material{Name: name, Colour: paint.Colour,
		Gloss: paint.Gloss, Index: index}
}

// Place puts the beamed lantern into a world at the middle, its beams
// read at whatever time clock holds, and says how many panels it has.
func (beamed Beamed) Place(world *thing.World,
	clock *time.Duration) (int, error) {
	made, err := beamed.Lantern(clock)
	if err != nil {
		return 0, err
	}
	return made.Place(world)
}

// piDigits is pi as Go's math package writes it, defined, so that an
// angle made from degrees here is the one Go makes of the same degrees
// written as a constant.
const piDigits = "3.14159265358979323846264338327950" +
	"288419716939937510582097494459"

// halfTurnDegrees is the degrees in a half turn, and precision the bits
// the conversion carries before it rounds once to a float64: defined, as
// more than Go's own constant arithmetic carries.
const (
	halfTurnDegrees = 180
	precision       = 512
)

// radians is an angle in degrees as radians, rounded once, exactly as Go
// rounds degrees times maths.Degree written as a constant. Multiplying at
// run time rounds twice, and 15 degrees then lands a bit away.
func radians(degrees float64) float64 {
	pi, _, err := big.ParseFloat(piDigits, 10, precision, big.ToNearestEven)
	if err != nil {
		panic(err)
	}
	angle := new(big.Float).SetPrec(precision).SetFloat64(degrees)
	angle.Mul(angle, pi)
	angle.Quo(angle, new(big.Float).SetPrec(precision).
		SetInt64(halfTurnDegrees))
	rounded, _ := angle.Float64()
	return rounded
}
