// Package swimming moves a body that swims by beating its tail up and down:
// a whale, a dolphin, a porpoise. It is given a way through a scene and what
// is done along it, and gives the turn of every joint at any moment. It knows
// no species: a maker says where its joints are and how far each may go.
//
// Lengths are metres, times seconds, angles degrees where an author writes
// them and radians inside. The body's rest space has its nose along +x, up
// along +y and its right side along +z.
package swimming

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// The acts an author may ask for, by name. Between them a body swims.
const (
	ActRide    = "ride"    // hangs in a push from behind, hardly beating
	ActBreathe = "breathe" // rolls up, clears its blowhole, blows and sinks
	ActLeap    = "leap"    // leaves the water, falls, and goes in again
	ActRoll    = "roll"    // turns about its own length
	ActDive    = "dive"    // goes down and stays down
	ActGape    = "gape"    // opens its mouth
	ActLook    = "look"    // turns its eyes, and may narrow them
	ActBlink   = "blink"   // shuts its eyes, and opens them
)

// Acts is every act, in the order a guide tells them.
func Acts() []string {
	return []string{ActRide, ActBreathe, ActLeap, ActRoll, ActDive, ActGape,
		ActLook, ActBlink}
}

// ErrSwim is what every refusal of an author's swim wraps.
var ErrSwim = errors.New("swims")

// Spec is a swim as an author writes it: a way, and what is done along it.
// The way is points in time, or legs from a start; one, not both.
type Spec struct {
	// Seed is the animal's own temper: when it looks about, trims, drifts.
	Seed int `yaml:"seed"`
	// Path is where the middle of its mass is: second, x, height, z.
	Path [][4]float64 `yaml:"path"`
	// From is where it starts, and Legs what it does from there.
	From *Start `yaml:"from"`
	Legs []Leg  `yaml:"legs"`
	// Beside is a place that may move; the path and start are said from it.
	Beside *Moving `yaml:"beside"`
	// Water is how fast the sea goes past the scene, in metres a second.
	Water [3]float64 `yaml:"water"`
	// Level is the height of the water's surface.
	Level float64 `yaml:"level"`
	// Acts are what it does, each at its moment.
	Acts []Act `yaml:"acts"`
	// Temper is how it differs from the next one.
	Temper Temper `yaml:"temper"`
	// ClearOf are solid things it must not go through, for assess.
	ClearOf []Solid `yaml:"clear-of"`
}

// Start is where a swim by legs begins: its place, where it heads in degrees
// from +x round toward -z, and how fast it is going.
type Start struct {
	At      [3]float64 `yaml:"at"`
	Heading float64    `yaml:"heading"`
	Speed   float64    `yaml:"speed"`
}

// Leg is a stretch of swimming by a few numbers: for how long, how fast,
// how quickly it turns, in degrees a second to its left, and how deep.
type Leg struct {
	For   float64 `yaml:"for"`
	Speed float64 `yaml:"speed"`
	Turn  float64 `yaml:"turn"`
	Depth float64 `yaml:"depth"`
	// Bank is how far it leans, in degrees to its left. Left out, it leans
	// into its turns by itself.
	Bank *float64 `yaml:"bank"`
}

// Moving is a place, and how fast it goes.
type Moving struct {
	At    [3]float64 `yaml:"at"`
	Moves [3]float64 `yaml:"moves"`
}

// Act is one thing done. Which numbers it takes depends on its name: a ride
// and a gape take how long; a leap takes how high its middle rises; a roll
// takes how long and how far; a dive takes how long and how deep. A look
// takes how long, how far the eyes turn forward and up, in degrees, and how
// far they narrow, nought to one; a blink takes how long they stay shut.
type Act struct {
	Act    string  `yaml:"act"`
	At     float64 `yaml:"at"`
	For    float64 `yaml:"for"`
	Height float64 `yaml:"height"`
	Turn   float64 `yaml:"turn"`
	Depth  float64 `yaml:"depth"`
	Up     float64 `yaml:"up"`
	Narrow float64 `yaml:"narrow"`
}

// Temper is how one animal differs from the next. Each is a share or a
// measure whose nought is the plain animal, but for Beat, left out for one.
type Temper struct {
	// Beat is its beats against the usual for its speed.
	Beat *float64 `yaml:"beat"`
	// Wander is how far it drifts off its way, in metres.
	Wander float64 `yaml:"wander"`
	// Looks is how far it leans over now and then to look, in degrees.
	Looks float64 `yaml:"looks"`
	// Coasts is how much of its time it glides between beats, 0 to 1.
	Coasts float64 `yaml:"coasts"`
}

// Solid is a round bar from one place to another: a hull, a pole, a rock.
type Solid struct {
	Name   string     `yaml:"name"`
	From   [3]float64 `yaml:"from"`
	To     [3]float64 `yaml:"to"`
	Radius float64    `yaml:"radius"`
	Moves  [3]float64 `yaml:"moves"`
}

// The most an author may ask, so that a slip of a number is refused by name
// and not drawn. Each is chosen, and wide of anything a whale does.
const (
	mostSeconds = 3600.0 // the longest swim
	mostPoints  = 2000   // points in a way, legs or acts
	mostPlace   = 1e5    // metres from the scene's middle
	mostSpeed   = 40.0   // metres a second
	mostHeight  = 12.0   // how high a leap may be asked to go
	mostTurn    = 3600.0 // degrees of roll, or degrees a second of turn
	leastApart  = 1e-3   // the least time between two points
	mostGape    = 40.0   // degrees a jaw is asked to open
	mostWander  = 5.0    // metres off its way
	mostLook    = 180.0  // degrees over to look
	mostBeat    = 5.0    // times the usual beat
	leastBeat   = .1     // and the least
	halfCircle  = 180.0  // degrees
)

// What an act is when the author leaves a number out. Each is chosen.
const (
	defaultRide = 1e9   // seconds of a ride: to the end
	defaultGape = 1.2   // seconds of a gape
	defaultRoll = 2.5   // seconds of a roll
	defaultDive = 3.0   // seconds of a dive
	defaultDeep = 4.0   // metres of a dive
	defaultLeap = 1.0   // metres its middle rises
	defaultTurn = 360.0 // degrees of a roll
	defaultOpen = 14.0  // degrees of a gape
)

// refuse is a refusal of an author's swim.
func refuse(format string, values ...any) error {
	return fmt.Errorf("%w: %s", ErrSwim, fmt.Sprintf(format, values...))
}

// Check refuses a swim that cannot be worked out, saying what and where.
func (spec Spec) Check() error {
	for _, check := range []func() error{spec.checkWay, spec.checkPlaces,
		spec.checkLegs, spec.checkActs, spec.checkTemper, spec.checkSolids} {
		if err := check(); err != nil {
			return err
		}
	}
	return nil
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
	byLegs := spec.From != nil || len(spec.Legs) > 0
	if byLegs == (len(spec.Path) > 0) {
		return refuse("give a path, or from and legs; one of them, not both")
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
	return nil
}

// checkPlaces refuses a sea, or a place to swim beside, out of range.
func (spec Spec) checkPlaces() error {
	if !within(mostSpeed, spec.Water[:]...) || !within(mostPlace, spec.Level) {
		return refuse("water or level is out of range")
	}
	beside := spec.Beside
	if beside != nil && (!within(mostPlace, beside.At[:]...) ||
		!within(mostSpeed, beside.Moves[:]...)) {
		return refuse("beside is out of range")
	}
	return nil
}

// checkLegs refuses a start with no legs, or a leg that is not one.
func (spec Spec) checkLegs() error {
	if len(spec.Path) > 0 {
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
			!within(mostTurn, leg.Turn) || !within(mostPlace, leg.Depth) ||
			(leg.Bank != nil && !within(halfCircle, *leg.Bank)) {
			return refuse("leg %d is out of range", i+1)
		}
	}
	return nil
}

// checkActs refuses an act that is unknown, or a number it cannot take.
func (spec Spec) checkActs() error {
	if len(spec.Acts) > mostPoints {
		return refuse("a swim takes at most %d acts", mostPoints)
	}
	for i, act := range spec.Acts {
		if !slices.Contains(Acts(), act.Act) {
			return refuse("act %d: there is no act %q; there are %v", i+1,
				act.Act, Acts())
		}
		if act.At < 0 || act.For < 0 || !within(mostSeconds, act.At, act.For) {
			return refuse("act %d, %s: at and for are seconds, from nought",
				i+1, act.Act)
		}
		if stray := act.stray(); stray != "" {
			return refuse("act %d: %s does not take %s", i+1, act.Act, stray)
		}
		if act.strange() {
			return refuse("act %d, %s, at %g s, is out of range", i+1,
				act.Act, act.At)
		}
	}
	return nil
}

// strange is whether an act's height, depth or turn is out of range.
func (act Act) strange() bool {
	most := mostTurn
	switch act.Act {
	case ActGape:
		most = mostGape
	case ActLook:
		most = mostGaze
	}
	return !within(mostGaze, act.Up) || !(act.Narrow >= 0 && act.Narrow <= 1) ||
		act.Height < 0 || !within(mostHeight, act.Height) ||
		act.Depth < 0 || !within(mostPlace, act.Depth) ||
		!within(most, act.Turn)
}

// actTakes is which numbers each act takes, besides when.
var actTakes = map[string][]string{
	ActRide: {"for"}, ActLeap: {"height"}, ActRoll: {"for", "turn"},
	ActDive: {"for", "depth"}, ActGape: {"for", "turn"},
	ActLook: {"for", "turn", "up", "narrow"}, ActBlink: {"for"},
}

// stray is the name of a number given to an act that does not take it.
func (act Act) stray() string {
	for _, each := range []struct {
		name  string
		value float64
	}{{"for", act.For}, {"height", act.Height}, {"turn", act.Turn},
		{"depth", act.Depth}, {"up", act.Up}, {"narrow", act.Narrow}} {
		if each.value != 0 && !slices.Contains(actTakes[act.Act], each.name) {
			return each.name
		}
	}
	return ""
}

// checkTemper refuses a temper outside its ranges.
func (spec Spec) checkTemper() error {
	temper := spec.Temper
	beat := temper.Beat
	switch {
	case beat != nil && !(*beat >= leastBeat && *beat <= mostBeat):
		return refuse("temper: beat is times the usual, %g to %g", leastBeat,
			mostBeat)
	case temper.Wander < 0 || !within(mostWander, temper.Wander):
		return refuse("temper: wander is metres, 0 to %g", mostWander)
	case temper.Looks < 0 || !within(mostLook, temper.Looks):
		return refuse("temper: looks is degrees, 0 to %g", mostLook)
	case !(temper.Coasts >= 0 && temper.Coasts <= 1):
		return refuse("temper: coasts is a share, 0 to 1")
	}
	return nil
}

// checkSolids refuses a solid with no name or no thickness.
func (spec Spec) checkSolids() error {
	for i, solid := range spec.ClearOf {
		if solid.Name == "" || !(solid.Radius > 0) ||
			!within(mostPlace, solid.From[:]...) ||
			!within(mostPlace, solid.To[:]...) ||
			!within(mostPlace, solid.Radius) ||
			!within(mostSpeed, solid.Moves[:]...) {
			return refuse("clear-of %d needs a name, from, to and a radius",
				i+1)
		}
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

// Ends is the last second the swim says anything about.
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
