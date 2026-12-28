package swimming

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/bioforms/way"
	"github.com/slayer-engine/scrith/maths"
)

// Joint is one bone of the back, skull first: its name, where along the body
// it turns, and the most it turns up or down and to either side, in radians.
type Joint struct {
	Bone       string
	X          float64
	Flex, Bend float64
}

// Ring is how thick the body is at a place along it, for keeping it clear of
// others: the middle of a ball inside it, at rest, and the ball's radius.
type Ring = way.Ball

// Pair is the bones of the right side and the left. Empty names have none.
type Pair struct{ Right, Left string }

// Body is what a maker says of a body that swims, at rest: its nose along
// +x. Bones named here must be in the skeleton the swim is made for.
type Body struct {
	Length   float64   // from its snout to the notch of its flukes
	Snout    float64   // x of the snout
	Middle   maths.Vec // the middle of its mass
	Blowhole maths.Vec
	Back     []Joint // the skull and the backbone, front to back
	Hinge    float64 // x behind which the flukes pitch by themselves
	Flippers Pair    // each bone lies along its flipper
	Tips     Pair    // the flukes' two halves
	Jaw      string  // turns about z; open at rest by Open
	Open     float64
	Eyes     Pair
	Rings    []Ring
}

// Swim is a body on its course: ask it for any moment.
type Swim struct {
	body   Body
	bones  *skeleton.Skeleton
	course *course
	table  table
	middle int // the place in Back of the bone the middle rides on
	spans  [2]maths.Vec
}

// New checks a swim and works its course out for a body and its bones.
func New(bones *skeleton.Skeleton, body Body, spec Spec) (*Swim, error) {
	if err := spec.Check(); err != nil {
		return nil, err
	}
	if len(body.Back) < 2 || !(body.Length > 0) {
		return nil, fmt.Errorf("swimming: a body needs a back and a length")
	}
	made := &Swim{body: body, bones: bones}
	for i, joint := range body.Back {
		if _, found := bones.Find(joint.Bone); !found {
			return nil, fmt.Errorf("swimming: %w: %s", skeleton.ErrNoBone,
				joint.Bone)
		}
		if joint.X >= body.Middle.X {
			made.middle = i
		}
	}
	for side, name := range []string{body.Flippers.Right, body.Flippers.Left} {
		if at, found := bones.Find(name); found {
			bone := bones.Bone(at)
			made.spans[side] = bone.Tail().Sub(bone.Head()).Unit()
		}
	}
	made.course = newCourse(body, spec)
	made.table = newTable(made.course)
	return made, nil
}

// Moment is a body at one moment of its swim.
type Moment struct {
	// Pose is the turn of every joint, and where the whole is.
	Pose skeleton.Pose
	// Blow is how far its blowhole is open, nought to one.
	Blow float64
	// Lids is how far its eyes are shut, nought to one.
	Lids float64
	// Middle is where the middle of its mass is, Going how fast that moves
	// through the scene, and Speed how fast it goes through the water.
	Middle, Going maths.Vec
	Speed         float64
	// Rate is how many times a second its tail beats, Work how hard, from
	// nought to a little over one, and Air how far it is out of the water.
	Rate, Work, Air float64
	// Asked is the bend asked of its back behind its middle that it could
	// not give, in radians: nought in anything it can do.
	Asked float64
}

// The wave that swims it, as a share of the body's length: how far each part
// goes up and down, at three places from snout to flukes, and how long the
// wave is. The ends are published (Fish 1993; Fish and others 2003: a tenth
// of its length each way at the flukes, little at the snout); the still place
// behind the head and the wave's length are chosen.
const (
	waveSnout  = .020
	waveFall   = -.0825
	waveRise   = .1625
	waveLong   = 1.2
	stillSpeed = .5 // lengths a second a slow body's bends are read at
)

// swing is how far a place along the body goes each way, as a share of its
// length, and how that changes toward the flukes; from is nought at the snout
// and one at the notch.
func swing(from float64) (far, grows float64) {
	from = math.Min(math.Max(from, 0), 1)
	return waveSnout + from*(waveFall+from*waveRise), waveFall + 2*from*waveRise
}

// wave is the height of the body's wave at rest place x at a moment, and its
// slope there, nose up.
func (made *Swim) wave(now row, x float64) (height, slope float64) {
	body := made.body
	far, grows := swing((body.Snout - x) / body.Length)
	turn := 2 * math.Pi * (now.beats + (x-body.Middle.X)/(waveLong*body.Length))
	height = now.work * far * body.Length * math.Sin(turn)
	slope = now.work * (far*math.Cos(turn)*2*math.Pi/waveLong -
		grows*math.Sin(turn))
	return height, slope
}

// give is how much of an asked turn a joint gives, of the most it can: all
// of it up to three quarters, then less and less.
func give(asked, most float64) float64 {
	const free = .75
	if most <= 0 {
		return 0
	}
	share := math.Abs(asked) / most
	if share > free {
		share = free + (1-free)*math.Tanh((share-free)/(1-free))
	}
	return math.Copysign(share*most, asked)
}

// bent is how one bone of the back stands against the body's facing: how far
// its nose is up, and to the left.
type bent struct{ up, left float64 }

// wanted is how each bone of the back would stand if every joint were free:
// along the body's own way, as a train lies along its track, with the wave
// on it.
func (made *Swim) wanted(moment float64, now row) []bent {
	body, facing := made.body, now.facing()
	fast := math.Hypot(now.speed, stillSpeed*body.Length)
	asked := make([]bent, len(body.Back))
	for i, joint := range body.Back {
		then := made.table.at(moment + (joint.X-body.Middle.X)/fast)
		way := facing.In(then.toward())
		_, slope := made.wave(now, joint.X)
		asked[i] = bent{up: math.Atan2(way.Y, math.Hypot(way.X, way.Z)) + slope,
			left: math.Atan2(-way.Z, way.X)}
	}
	made.feather(now, asked)
	return asked
}

// How the flukes meet the water. They stand between the body's own line and
// the way they are being swept, so that they push: Fish 1993 found the angle
// between the two to shrink with speed. Each share is chosen.
const (
	featherShare = .62 // of the angle they are swept at, that they turn to
	featherReach = .05 // lengths over which the hinge takes it up
	tipTrails    = .26 // radians a fluke's tip lags at the middle of a beat
)

// swept is how fast the flukes go up through the water at a moment.
func (made *Swim) swept(now row) float64 {
	body := made.body
	from := (body.Middle.X - body.Hinge) / (waveLong * body.Length)
	turn := 2 * math.Pi * (now.beats - from)
	return 2 * math.Pi * now.rate * now.work * Stroke / 2 * body.Length *
		math.Cos(turn)
}

// feather turns the flukes at their hinge toward the way they are swept.
func (made *Swim) feather(now row, asked []bent) {
	body := made.body
	fast := math.Hypot(now.speed, stillSpeed*body.Length)
	angle := featherShare * math.Atan2(made.swept(now), fast)
	for i, joint := range body.Back {
		share := way.Ease(0, featherReach*body.Length, body.Hinge-joint.X)
		if share == 0 {
			continue
		}
		_, slope := made.wave(now, joint.X)
		asked[i].up += share * (angle - slope)
	}
}

// given is how each bone does stand: from the middle outward each joint gives
// what it can and passes the rest on to the next. What is left at the flukes
// is a bend the body does not have in it.
func (made *Swim) given(asked []bent) (stands []bent, over float64) {
	stands = make([]bent, len(asked))
	stands[made.middle] = bent{up: asked[made.middle].up}
	for i := made.middle + 1; i < len(asked); i++ {
		stands[i] = passed(stands[i-1], asked[i], made.body.Back[i])
	}
	for i := made.middle - 1; i >= 0; i-- {
		stands[i] = passed(stands[i+1], asked[i], made.body.Back[i+1])
	}
	last := len(asked) - 1
	over = math.Hypot(asked[last].up-stands[last].up,
		asked[last].left-stands[last].left)
	return stands, over
}

// passed is how a bone stands beside its neighbour, asked to stand one way
// and joined to it by a joint that gives so much.
func passed(beside, asked bent, joint Joint) bent {
	return bent{up: beside.up + give(asked.up-beside.up, joint.Flex),
		left: beside.left + give(asked.left-beside.left, joint.Bend)}
}

// turned is a bend as an orientation within the body's facing.
func (one bent) turned() maths.Orientation {
	return maths.Rotation(maths.YAxis, one.left).
		Then(maths.Rotation(maths.ZAxis, one.up))
}

// At is the body at a moment, in seconds: the same body for the same moment,
// whatever was asked before.
func (made *Swim) At(moment float64) Moment {
	now := made.table.at(moment)
	stands, over := made.given(made.wanted(moment, now))
	facing := now.facing()
	pose := skeleton.Pose{}
	for i, joint := range made.body.Back {
		if i == 0 {
			continue
		}
		axis, angle := stands[i-1].turned().Apart(stands[i].turned())
		// a joint turns inside the bone before it
		pose = pose.With(joint.Bone, skeleton.NewTurn(
			stands[i-1].turned().In(axis), angle))
	}
	pose = made.limbs(pose, moment, now)
	root := facing.Then(stands[0].turned())
	pose = made.placed(pose, root, now)
	return Moment{Pose: pose, Blow: made.course.blow(moment),
		Lids:   made.course.lids(moment),
		Middle: now.place, Going: now.going, Speed: now.speed, Rate: now.rate,
		Work: now.work, Air: now.air, Asked: over}
}

// placed carries the whole body so that the middle of its mass is where its
// way says, moved by its own beat as the rest of it is.
func (made *Swim) placed(pose skeleton.Pose, root maths.Orientation,
	now row) skeleton.Pose {
	turned := pose.Carried(skeleton.NewFrame(root, maths.Vec{}))
	at, _ := made.bones.Find(made.body.Back[made.middle].Bone)
	held := made.bones.Frames(turned)[at].Apply(made.body.Middle)
	height, _ := made.wave(now, made.body.Middle.X)
	place := now.place.Add(now.facing().Out(maths.YAxis).Scale(height))
	return pose.Carried(skeleton.NewFrame(root, place.Sub(held)))
}

// What the flippers, eyes and head do by themselves, in radians. Each is
// chosen: small, so that they are felt and not watched.
const (
	flipperTrim   = .13 // turns against the body's roll, now and then
	flipperSpread = .20 // lifts out from the flank when it is pushed
	flipperTuck   = .30 // lies back along the flank in the air and at speed
	flipperBeat   = .05 // answers the tail
	flipperSteer  = .35 // turns as it leans
	trimRate      = 1.3 // how quickly it trims, in radians a second
	gazeFar       = .22 // how far an eye wanders
	gazeRate      = .9  // and how quickly
	tuckSpeed     = 9.  // metres a second at which flippers lie well back
)

// limbs turns the flippers, the flukes' halves, the jaw and the eyes.
func (made *Swim) limbs(pose skeleton.Pose, moment float64,
	now row) skeleton.Pose {
	body, seed := made.body, made.course.spec.Seed
	trim := flipperTrim * way.Drift(seed, driftTrim, trimRate, moment)
	later := made.table.at(moment + smoothLean)
	steer := flipperSteer * math.Tanh(later.roll-now.roll)
	pushed := made.course.riding(moment)
	lift := flipperSpread*pushed*
		(1+way.Drift(seed, driftLift, trimRate, moment)/2) +
		flipperBeat*now.work*math.Sin(2*math.Pi*now.beats)
	tuck := flipperTuck * math.Max(now.air,
		math.Min(now.speed/tuckSpeed, 1)*(1-pushed))
	for side, name := range []string{body.Flippers.Right, body.Flippers.Left} {
		sign := 1 - 2*float64(side)
		pose = turnIn(pose, name, made.spans[side], sign*trim+steer)
		pose = turnIn(pose, name, maths.XAxis, -sign*lift)
		pose = turnIn(pose, name, maths.YAxis, -sign*tuck)
	}
	full := math.Pi * now.rate * Stroke * body.Length
	lag := tipTrails * made.swept(now) / math.Max(full, slowestWater)
	pose = turnIn(pose, body.Tips.Right, maths.XAxis, lag)
	pose = turnIn(pose, body.Tips.Left, maths.XAxis, -lag)
	pose = turnIn(pose, body.Jaw, maths.ZAxis, body.Open-made.course.gape(moment))
	return made.gazing(pose, moment)
}

// gazing turns both eyes: where they are asked to look, and a little about.
func (made *Swim) gazing(pose skeleton.Pose, moment float64) skeleton.Pose {
	eyes := made.body.Eyes
	fore, up := made.course.looking(moment)
	fore += gazeFar *
		way.Drift(made.course.spec.Seed, driftGaze, gazeRate, moment)
	pose = turnIn(pose, eyes.Right, maths.XAxis, -up)
	pose = turnIn(pose, eyes.Left, maths.XAxis, up)
	pose = turnIn(pose, eyes.Right, maths.YAxis, fore)
	return turnIn(pose, eyes.Left, maths.YAxis, -fore)
}

// turnIn is the pose with a named bone turned further; a body without that
// bone is left as it is.
func turnIn(pose skeleton.Pose, name string, axis maths.Vec,
	angle float64) skeleton.Pose {
	if name == "" {
		return pose
	}
	return pose.Compose(name, skeleton.NewTurn(axis, angle))
}

// Ends is the last second the swim says anything about.
func (made *Swim) Ends() float64 { return made.course.spec.Ends() }

// Balls is where the body's rings are at a moment: balls that fill it, to
// keep it clear of what is about it.
func (made *Swim) Balls(moment float64) []Ring {
	frames := made.bones.Frames(made.At(moment).Pose)
	balls := make([]Ring, len(made.body.Rings))
	for i, ring := range made.body.Rings {
		near := 0
		for j, joint := range made.body.Back {
			if joint.X >= ring.At.X {
				near = j
			}
		}
		at, _ := made.bones.Find(made.body.Back[near].Bone)
		balls[i] = Ring{At: frames[at].Apply(ring.At), Radius: ring.Radius}
	}
	return balls
}
