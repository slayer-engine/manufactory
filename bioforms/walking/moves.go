package walking

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/bioforms/muscle"
	"github.com/slayer-engine/manufactory/bioforms/way"
	"github.com/slayer-engine/scrith/maths"
)

// Moves is how an animal of one build goes, as its book writes it. Lengths are
// shares of its height at the withers and angles are degrees.
type Moves struct {
	// Size is the height, in metres, the gaits were measured on: a smaller
	// animal steps quicker, by the root of its size.
	Size float64
	// Gaits are how it steps, slowest first, and the first is standing.
	Gaits []Gait
	// Careful is how it steps when it is asked to be careful, whatever its
	// speed: one foot at a time. A book may leave it out.
	Careful *Gait
	// Feet are the angles its feet and pasterns are carried at.
	Feet Feet
	// Postures are the ways it holds itself that are not a gait.
	Postures map[string]Posture
	// Ears and Tail are what hangs on it and follows after.
	Ears, Tail Spring
	// Shake is how it shakes itself.
	Shake Shake
}

// Gait is how it steps at one speed.
type Gait struct {
	Name   string
	Speed  float64 // metres a second
	Stride float64 // seconds from a foot's touching to its touching again
	// Fore and Hind are the shares of a stride those feet are down.
	Fore, Hind float64
	// Touch is when, in shares of a stride, each foot touches: the left hind,
	// the left fore, the right hind, the right fore. Between two gaits it goes
	// from the one number to the other: 1.03 and .03 are one time in a gait, and
	// not on the way to the next.
	Touch [feet]float64
	// Bounce is how far its back rises and falls, lowest when a foot has gone
	// half its time; under nought, highest then, as at a walk.
	Bounce float64
	// Crouch is how much lower it goes than it stands.
	Crouch float64
	// Lift is how high a fore and a hind foot are picked up, Track how far each
	// is set from the middle, and Under where it is, from the withers, when it
	// has gone half its time.
	Lift, Track, Under [ends]float64
	// Sway is how far the hips turn each way, and Roll how far they tip.
	Sway, Roll float64
	// Nod is how far the head goes down and up at each fore foot.
	Nod float64
	// Flex is how far the back bends under and out again once a stride, as at a
	// gallop, and Rock how far the front rises and falls with it.
	Flex, Rock float64
}

// Keys are angles round a foot's step: each a place in it, from nought to one
// while it is down and from one to two in the air, and an angle there. An angle
// is against how the animal stands, and lifts what is in front.
type Keys [][2]float64

// Feet is how the ends of the legs are carried through a step as long as Long;
// a shorter one bends them less.
type Feet struct {
	Long float64
	// Toes is where the toes of a fore and a hind foot end at rest, ahead and
	// up, just behind the claws: a foot rolls over this place when it leaves
	// the ground, and set further back it puts its claws through the floor.
	Toes        [ends][2]float64
	ForePastern Keys `yaml:"fore-pastern"`
	ForeFoot    Keys `yaml:"fore-foot"`
	HindPastern Keys `yaml:"hind-pastern"`
	HindFoot    Keys `yaml:"hind-foot"`
	// Blade is how far the shoulder blade swings with a foot one height ahead.
	Blade float64
}

// Posture is a way of holding itself: sitting, lying, sniffing the floor.
type Posture struct {
	// Drop lowers the hips, Shift takes the body forward, and Pitch lifts the
	// front of it about the hips.
	Drop, Shift, Pitch float64
	Loin, Rump         float64
	NeckLow            float64 `yaml:"neck-low"`
	NeckHigh           float64 `yaml:"neck-high"`
	Head               float64
	TailLow            float64 `yaml:"tail-low"`
	Blade              float64
	// Step is how far ahead the fore and the hind feet are put, and Wide how
	// much further out.
	Step, Wide [ends]float64
	// Pasterns is how far the fore and hind pasterns are laid down.
	Pasterns [ends]float64
	// Nose is how high over the floor the nose is held; nought is anywhere.
	Nose float64
	// Slides is whether it stops stepping and slides on its feet as they are:
	// a skid. An act of it may turn: how far its hips swing out to its right.
	Slides bool
	// Turned is how far an act has swung it round, and Slid how much of it is
	// sliding: not a book's to write, but what the acts come to at a moment.
	Turned float64 `yaml:"-"`
	Slid   float64 `yaml:"-"`
	// Into is the seconds it takes to take it up, and Out to leave it.
	Into, Out float64
}

// Spring is a soft part that hangs on: Rate is how often a second it swings by
// itself, Damp how soon it stops, one being at once, Give how many degrees it
// goes for each height a second a second its root is shaken by, and Most how
// far it can go.
type Spring struct{ Rate, Damp, Give, Most float64 }

// Shake is an animal shaking itself: how many times a second it goes round and
// back, how far its head, neck, trunk and rump turn, and how many seconds after
// the head each begins.
type Shake struct {
	Rate       float64
	Turn, Late [shaken]float64
}

// The parts a shake goes through.
const (
	shakeHead = iota
	shakeNeck
	shakeTrunk
	shakeRump
	shaken
)

// ends is the two ends of an animal: fore is nought, hind is one.
const ends = 2

// Body is what a maker says of a body that walks, at rest.
type Body struct {
	// Bones are the animal's. They must have the joints named below.
	Bones []muscle.Bone
	// Size is how many metres one of the lengths of its bones is.
	Size float64
	// Raised is how far it is raised to stand on the ground.
	Raised float64
	// Tall is its height at the withers in the lengths of its bones.
	Tall float64
	// Rings is how thick it is here and there, for keeping it clear of others.
	Rings []Ring
	// Charm is what hangs from its collar, or nil.
	Charm *Charm
}

// Ring is a ball inside a body at rest, on a bone and on one side of the body
// where that bone is one of two.
type Ring struct {
	On     string
	Right  bool
	At     maths.Vec
	Radius float64
}

// The joints a walker has. A name in paired has a right one and a left.
const (
	trunk    = "trunk"
	loin     = "loin"
	rump     = "rump"
	neckLow  = "neck-low"
	neckHigh = "neck-high"
	head     = "head"
	ear      = "ear"
	tailLow  = "tail-low"
	tailMid  = "tail-mid"
	tailHigh = "tail-high"
)

// legBones are the bones of a fore leg and of a hind one, from the body down.
// The fore leg has the blade more.
var legBones = [ends][]string{
	{"scapula", "humerus", "forearm", "fore-pastern", "fore-foot"},
	{"femur", "tibia", "hind-pastern", "hind-foot"},
}

// bone is the row of a name among the body's bones.
func (body Body) bone(name string) (muscle.Bone, error) {
	at := slices.IndexFunc(body.Bones, func(row muscle.Bone) bool {
		return row.Name == name
	})
	if at < 0 {
		return muscle.Bone{}, fmt.Errorf("walking: a body needs a bone %q", name)
	}
	return body.Bones[at], nil
}

// checked is why the body cannot walk, or nil.
func (body Body) checked() error {
	if !(body.Size > 0) || !(body.Tall > 0) {
		return errors.New("walking: a body needs a size and a height")
	}
	for _, name := range slices.Concat([]string{trunk, loin, rump, neckLow,
		neckHigh, head, ear, tailLow, tailMid, tailHigh}, legBones[0],
		legBones[1]) {
		if _, err := body.bone(name); err != nil {
			return err
		}
	}
	return nil
}

// Checked is why a book's moves cannot be used, or nil.
func (moves Moves) Checked() error {
	if !(moves.Size > 0) || len(moves.Gaits) == 0 || !(moves.Feet.Long > 0) {
		return errors.New("moves need a size, a gait and how long a step is")
	}
	last := math.Inf(-1)
	for _, gait := range moves.Gaits {
		if !(gait.Speed > last) || !(gait.Stride > 0) ||
			!(min(gait.Fore, gait.Hind) > 0 && max(gait.Fore, gait.Hind) < 1) {
			return fmt.Errorf("gait %s: gaits go from slow to quick, each with a "+
				"stride and feet that are down for a share of it", gait.Name)
		}
		last = gait.Speed
	}
	if careful := moves.Careful; careful != nil && !(careful.Stride > 0 &&
		min(careful.Fore, careful.Hind) >= carefulLeast &&
		max(careful.Fore, careful.Hind) < 1) {
		return fmt.Errorf("careful: it needs a stride, and each foot down for "+
			"%g of it or more, so that one at a time is up", carefulLeast)
	}
	for _, keys := range []Keys{moves.Feet.ForePastern, moves.Feet.ForeFoot,
		moves.Feet.HindPastern, moves.Feet.HindFoot} {
		if err := keys.checked(); err != nil {
			return err
		}
	}
	for name, held := range moves.Postures {
		if !(held.Into > 0 && held.Out > 0) {
			return fmt.Errorf("posture %s: into and out are seconds", name)
		}
	}
	if !(min(moves.Ears.Rate, moves.Tail.Rate, moves.Shake.Rate) > 0 &&
		min(moves.Ears.Most, moves.Tail.Most) > 0) {
		return errors.New("ears, a tail and a shake each need a rate, and ears " +
			"and a tail a most")
	}
	return nil
}

// carefulLeast is the least share of a stride a foot is down when four of them
// take turns.
const carefulLeast = .75

// wholeStep is a foot's whole round: one down, and one in the air.
const wholeStep = 2.

// checked is why some keys cannot be read, or nil.
func (keys Keys) checked() error {
	if len(keys) < 3 {
		return errors.New("feet: a round of a foot takes three keys or more")
	}
	last := -1.
	for _, key := range keys {
		if !(key[0] > last && key[0] >= 0 && key[0] < wholeStep) {
			return errors.New("feet: keys go from 0 to under 2, in order")
		}
		last = key[0]
	}
	return nil
}

// at is the angle at a place in the foot's round, smooth through every key and
// round again.
func (keys Keys) at(round float64) float64 {
	round = math.Mod(round, wholeStep)
	key := func(i int) (place, angle float64) {
		turns := math.Floor(float64(i) / float64(len(keys)))
		one := keys[i-int(turns)*len(keys)]
		return one[0] + wholeStep*turns, one[1]
	}
	i := len(keys) - 1
	for i >= 0 && keys[i][0] > round {
		i--
	}
	before, was := key(i - 1)
	from, start := key(i)
	to, end := key(i + 1)
	after, then := key(i + 2)
	long := to - from
	leaves := (end - was) / (to - before) * long
	comes := (then - start) / (after - from) * long
	t := (round - from) / long
	return (2*t*t*t-3*t*t+1)*start + (t*t*t-2*t*t+t)*leaves +
		(3*t*t-2*t*t*t)*end + (t*t*t-t*t)*comes
}

// mix is a, and then b, by a share.
func mix(a, b, share float64) float64 { return a + (b-a)*share }

// gait is how it steps at a speed, between the two gaits that lie about it, for
// an animal of a height in metres; and by as much as it is careful, how it steps
// then.
func (moves Moves) gait(speed, tall, care float64) Gait {
	made := moves.Gaits[0]
	for i, next := range moves.Gaits[1:] {
		if last := moves.Gaits[i]; speed >= last.Speed {
			made = last.toward(next, way.Ease(last.Speed, next.Speed, speed))
		}
	}
	if care > 0 && moves.Careful != nil {
		made = made.toward(*moves.Careful, care)
	}
	made.Stride *= math.Sqrt(tall / moves.Size)
	return made
}

// toward is a gait part of the way to another.
func (gait Gait) toward(other Gait, share float64) Gait {
	gait.Stride = 1 / mix(1/gait.Stride, 1/other.Stride, share)
	gait.Fore = mix(gait.Fore, other.Fore, share)
	gait.Hind = mix(gait.Hind, other.Hind, share)
	for i := range gait.Touch {
		gait.Touch[i] = mix(gait.Touch[i], other.Touch[i], share)
	}
	gait.Bounce = mix(gait.Bounce, other.Bounce, share)
	gait.Crouch = mix(gait.Crouch, other.Crouch, share)
	for i := range ends {
		gait.Lift[i] = mix(gait.Lift[i], other.Lift[i], share)
		gait.Track[i] = mix(gait.Track[i], other.Track[i], share)
		gait.Under[i] = mix(gait.Under[i], other.Under[i], share)
	}
	gait.Sway = mix(gait.Sway, other.Sway, share)
	gait.Roll = mix(gait.Roll, other.Roll, share)
	gait.Nod = mix(gait.Nod, other.Nod, share)
	gait.Flex = mix(gait.Flex, other.Flex, share)
	gait.Rock = mix(gait.Rock, other.Rock, share)
	return gait
}

// share is the share of a stride a foot is down.
func (gait Gait) share(foot Foot) float64 {
	if foot.end() == 0 {
		return gait.Fore
	}
	return gait.Hind
}
