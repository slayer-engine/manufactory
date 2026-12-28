// Package walking moves a body that goes on four legs: along a way, round
// corners, over a sill, and through what it does on the way, from a trot to
// lying down. It is given the way and the acts, and gives the turn of every
// joint at any moment. It knows no species: a maker says what its bones are, and
// a book how such an animal steps.
//
// Feet are put down on the ground and each leg is worked out from its foot, so a
// foot that bears never slides. Ears and a tail follow by themselves.
//
// Lengths of the way are metres, times seconds, angles degrees where an author
// writes them. The body's rest space has its nose along +x, up along +y and its
// right side along +z.
package walking

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// The acts any walker can do. A book adds postures to them, such as sitting.
const (
	ActLook   = "look"   // turns its head, its ears going first
	ActListen = "listen" // turns its ears and not its head
	ActShake  = "shake"  // shakes itself, head first and rump last
	ActWag    = "wag"    // wags its tail
	ActBlink  = "blink"  // shuts its eyes, and opens them
	// ActCareful is one foot at a time, watching where they go. Its book must
	// have a gait for it.
	ActCareful = "careful"
)

// Acts is every act any walker can do, in the order a guide tells them.
func Acts() []string {
	return []string{ActLook, ActListen, ActShake, ActWag, ActBlink, ActCareful}
}

// ErrWalk is what every refusal of an author's walk wraps.
var ErrWalk = errors.New("walks")

// Spec is a walk as an author writes it: a way, and what is done along it. The
// way is points in time, or legs from a start, or another walker to go after;
// one of them.
type Spec struct {
	// Seed is the animal's own temper: when it looks about, listens, wanders.
	Seed int `yaml:"seed"`
	// Path is where its withers are: second, x, height of the floor, z.
	Path [][4]float64 `yaml:"path"`
	// From is where it starts, and Legs what it does from there.
	From *Start `yaml:"from"`
	Legs []Leg  `yaml:"legs"`
	// After is whom it goes after, in the same book.
	After *After `yaml:"after"`
	// Sills are what lies across the way, to be stepped over.
	Sills []Sill `yaml:"sills"`
	// Steps are where the floor goes up or down, and Rides when it does.
	Steps []Step `yaml:"steps"`
	Rides []Ride `yaml:"rides"`
	// Acts are what it does, each at its moment.
	Acts []Act `yaml:"acts"`
	// Temper is how it differs from the next one.
	Temper Temper `yaml:"temper"`
	// ClearOf are solid things it must not go through, for assess.
	ClearOf []Solid `yaml:"clear-of"`
}

// Start is where a walk by legs begins: its place, where it heads in degrees
// from +x round toward -z, and how fast it is going.
type Start struct {
	At      [3]float64 `yaml:"at"`
	Heading float64    `yaml:"heading"`
	Speed   float64    `yaml:"speed"`
}

// Leg is a stretch of the way: for how long, how fast, and how quickly it
// turns, in degrees a second to its left. A speed of nought is a stop.
type Leg struct {
	For   float64 `yaml:"for"`
	Speed float64 `yaml:"speed"`
	Turn  float64 `yaml:"turn"`
}

// After is a walker that goes after another, over the ground the other went:
// so many seconds late, a gap in metres behind that, and to the right.
type After struct {
	Who    string  `yaml:"who"`
	By     float64 `yaml:"by"`
	Gap    float64 `yaml:"gap"`
	Beside float64 `yaml:"beside"`
}

// Sill is a bar across the way: its middle line on the floor from one side to
// the other, how high it stands, and how deep it is along the way.
type Sill struct {
	Name string     `yaml:"name"`
	From [3]float64 `yaml:"from"`
	To   [3]float64 `yaml:"to"`
	High float64    `yaml:"high"`
	Deep float64    `yaml:"deep"`
}

// Act is one thing done. A look takes how far it turns to its left and how far
// up, in degrees; a listen how far its ears turn out; a wag how wide; a blink
// how long the eyes stay shut. A posture of the book takes only when, and for
// how long; one that slides, a skid, takes how far its hips swing out to its
// right as well.
type Act struct {
	Act  string  `yaml:"act"`
	At   float64 `yaml:"at"`
	For  float64 `yaml:"for"`
	Turn float64 `yaml:"turn"`
	Up   float64 `yaml:"up"`
}

// Temper is how one animal differs from the next. Each is a measure whose
// nought is the plain animal, but for Step, left out for one.
type Temper struct {
	// Step is its steps against the usual for its speed.
	Step *float64 `yaml:"step"`
	// Wander is how far it drifts off its way, in metres.
	Wander float64 `yaml:"wander"`
	// Looks is how far it turns its head now and then, in degrees.
	Looks float64 `yaml:"looks"`
	// Listens is how far its ears turn about by themselves, in degrees.
	Listens float64 `yaml:"listens"`
	// Wags is how wide its tail goes when it is only going along, in degrees.
	Wags float64 `yaml:"wags"`
}

// Solid is a round bar from one place to another: a post, a table's leg.
type Solid struct {
	Name   string     `yaml:"name"`
	From   [3]float64 `yaml:"from"`
	To     [3]float64 `yaml:"to"`
	Radius float64    `yaml:"radius"`
}

// The most an author may ask, so that a slip of a number is refused by name and
// not drawn. Each is chosen, and wide of anything on four legs.
const (
	mostSeconds = 3600.0 // the longest walk
	mostPoints  = 2000   // points in a way, legs, sills or acts
	mostPlace   = 1e5    // metres from the scene's middle
	mostSpeed   = 20.0   // metres a second
	mostTurn    = 720.0  // degrees, or degrees a second
	leastApart  = 1e-3   // the least time between two points
	mostWander  = 5.0    // metres off its way
	mostAngle   = 90.0   // degrees a head, an ear or a tail is asked to turn
	mostStep    = 3.0    // times the usual step
	leastStep   = .3     // and the least
)

// What an act is when the author leaves a number out. Each is chosen, but for
// the wag, which is the middle of what a dog on its feet does by eye.
const (
	defaultLook   = 1.6  // seconds of a look
	defaultTurn   = 40.0 // degrees of a look
	defaultListen = 1.2  // seconds the ears are turned
	defaultOut    = 35.0 // degrees they turn
	defaultShake  = 1.1  // seconds of a shake
	defaultWag    = 2.5  // seconds of a wag
	defaultWide   = 32.0 // degrees of a wag, each way
)

// refuse is a refusal of an author's walk.
func refuse(format string, values ...any) error {
	return fmt.Errorf("%w: %s", ErrWalk, fmt.Sprintf(format, values...))
}

// Check refuses a walk that cannot be worked out, saying what and where.
// Postures are what a book adds to the acts, by name.
func (spec Spec) Check(postures map[string]Posture) error {
	if err := errors.Join(spec.checkWay(), spec.checkLegs(),
		spec.checkSills(), spec.checkFloors(), spec.checkTemper()); err != nil {
		return err
	}
	return spec.checkActs(postures)
}

// within is whether every number is one, and no further from nought than most.
func within(most float64, values ...float64) bool {
	for _, value := range values {
		if math.IsNaN(value) || math.Abs(value) > most {
			return false
		}
	}
	return true
}

// checkWay refuses a way that is missing, doubled or out of order.
func (spec Spec) checkWay() error {
	ways := 0
	for _, given := range []bool{len(spec.Path) > 0,
		spec.From != nil || len(spec.Legs) > 0, spec.After != nil} {
		if given {
			ways++
		}
	}
	if ways != 1 {
		return refuse("give a path, or from and legs, or after; one of them")
	}
	if len(spec.Path) > mostPoints {
		return refuse("a path takes at most %d points", mostPoints)
	}
	for i, point := range spec.Path {
		if !within(mostSeconds, point[0]) || !within(mostPlace, point[1:]...) {
			return refuse("path point %d is out of range", i+1)
		}
		if i > 0 && point[0]-spec.Path[i-1][0] < leastApart {
			return refuse("path point %d, at %g s, must come after the one "+
				"before it, at %g s", i+1, point[0], spec.Path[i-1][0])
		}
	}
	after := spec.After
	if after != nil && (after.Who == "" || !(after.By >= 0) || !(after.Gap >= 0) ||
		!within(mostPlace, after.By, after.Gap, after.Beside)) {
		return refuse("after needs who, and by and gap from nought up")
	}
	return nil
}

// checkLegs refuses a start with no legs, or a leg that is not one.
func (spec Spec) checkLegs() error {
	if spec.From == nil && len(spec.Legs) == 0 {
		return nil
	}
	if spec.From == nil || len(spec.Legs) == 0 || len(spec.Legs) > mostPoints {
		return refuse("legs need a from to start at, and from needs legs")
	}
	if !within(mostPlace, spec.From.At[:]...) || spec.From.Speed < 0 ||
		!within(mostSpeed, spec.From.Speed) ||
		!within(mostTurn, spec.From.Heading) {
		return refuse("from is out of range")
	}
	for i, leg := range spec.Legs {
		if !(leg.For > 0) || !within(mostSeconds, leg.For) {
			return refuse("leg %d needs for, the seconds it lasts", i+1)
		}
		if leg.Speed < 0 || !within(mostSpeed, leg.Speed) ||
			!within(mostTurn, leg.Turn) {
			return refuse("leg %d is out of range", i+1)
		}
		if leg.Speed == 0 && leg.Turn != 0 {
			return refuse("leg %d turns and does not go: it turns by walking, "+
				"so give it a speed", i+1)
		}
	}
	return nil
}

// checkSills refuses a sill or a solid with no name or no size.
func (spec Spec) checkSills() error {
	for i, sill := range spec.Sills {
		if sill.Name == "" || sill.From == sill.To || !(sill.High > 0) ||
			!(sill.Deep > 0) || !within(mostPlace, sill.High, sill.Deep) ||
			!within(mostPlace, sill.From[:]...) ||
			!within(mostPlace, sill.To[:]...) {
			return refuse("sill %d needs a name, from, to, high and deep", i+1)
		}
	}
	for i, solid := range spec.ClearOf {
		if solid.Name == "" || !(solid.Radius > 0) ||
			!within(mostPlace, solid.Radius) ||
			!within(mostPlace, solid.From[:]...) ||
			!within(mostPlace, solid.To[:]...) {
			return refuse("clear-of %d needs a name, from, to and a radius",
				i+1)
		}
	}
	return nil
}

// checkActs refuses an act that is not among those known, or a number it
// cannot take.
func (spec Spec) checkActs(postures map[string]Posture) error {
	known := slices.Concat(Acts(), slices.Sorted(maps.Keys(postures)))
	if len(spec.Acts) > mostPoints {
		return refuse("a walk takes at most %d acts", mostPoints)
	}
	for i, act := range spec.Acts {
		if !slices.Contains(known, act.Act) {
			return refuse("act %d: there is no act %q; there are %v", i+1,
				act.Act, known)
		}
		if act.At < 0 || act.For < 0 || !within(mostSeconds, act.At, act.For) {
			return refuse("act %d, %s: at and for are seconds, from nought",
				i+1, act.Act)
		}
		if !within(mostAngle, act.Turn, act.Up) {
			return refuse("act %d, %s: turn and up are degrees, to %g",
				i+1, act.Act, mostAngle)
		}
		turns := act.Act == ActLook || act.Act == ActListen ||
			act.Act == ActWag || postures[act.Act].Slides
		if act.Turn != 0 && !turns || act.Up != 0 && act.Act != ActLook {
			return refuse("act %d: %s does not take a turn or an up", i+1,
				act.Act)
		}
	}
	return nil
}

// checkTemper refuses a temper outside its ranges.
func (spec Spec) checkTemper() error {
	temper := spec.Temper
	step := temper.Step
	switch {
	case step != nil && !(*step >= leastStep && *step <= mostStep):
		return refuse("temper: step is times the usual, %g to %g", leastStep,
			mostStep)
	case temper.Wander < 0 || !within(mostWander, temper.Wander):
		return refuse("temper: wander is metres, 0 to %g", mostWander)
	case min(temper.Looks, temper.Listens, temper.Wags) < 0 ||
		!within(mostAngle, temper.Looks, temper.Listens, temper.Wags):
		return refuse("temper: looks, listens and wags are degrees, 0 to %g",
			mostAngle)
	}
	return nil
}

// or is value, or what stands for it when it was left out.
func or(value, otherwise float64) float64 {
	if value == 0 {
		return otherwise
	}
	return value
}

// vec is three written numbers as a place.
func vec(three [3]float64) maths.Vec {
	return maths.V(three[0], three[1], three[2])
}

// Ends is the last second the walk says anything about.
func (spec Spec) Ends() float64 {
	last := 0.
	if n := len(spec.Path); n > 0 {
		last = spec.Path[n-1][0]
	}
	for _, leg := range spec.Legs {
		last += leg.For
	}
	for _, act := range spec.Acts {
		last = math.Max(last, act.At+act.For)
	}
	return last
}
