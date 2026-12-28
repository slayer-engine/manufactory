package walking

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/bioforms/muscle"
	"github.com/slayer-engine/manufactory/bioforms/way"
	"github.com/slayer-engine/scrith/maths"
)

// Walk is a body on its way: ask it for any moment.
type Walk struct {
	body   Body
	moves  Moves
	spec   Spec
	course *course
	sills  []lying
	rises  []climb
	limbs  [ends]limb
	prints [feet][]footfall
	soft   []trailing
	hangs  []Hanging
	struck []Knock
	ends   float64
	hips   float64 // from its withers back to its hips, in metres
}

// New checks a walk and works it out for a body. A walker that goes after
// another is given that one as leader, and any other none.
func New(body Body, moves Moves, spec Spec, leader *Walk) (*Walk, error) {
	if err := body.checked(); err != nil {
		return nil, err
	}
	if err := moves.Checked(); err != nil {
		return nil, fmt.Errorf("walking: %w", err)
	}
	if err := spec.Check(moves.Postures); err != nil {
		return nil, err
	}
	if moves.Careful == nil && slices.ContainsFunc(spec.Acts, func(act Act) bool {
		return act.Act == ActCareful
	}) {
		return nil, refuse("its book has no careful gait")
	}
	made := &Walk{body: body, moves: moves, spec: spec, ends: spec.Ends()}
	var ahead *course
	if spec.After != nil {
		if leader == nil {
			return nil, refuse("there is no %q to go after", spec.After.Who)
		}
		ahead = leader.course
		made.ends = math.Max(made.ends, leader.ends)
	}
	back, err := body.bone(trunk)
	if err != nil {
		return nil, err
	}
	made.hips = -back.From[0] * body.Size
	for end := range ends {
		if made.limbs[end], err = body.limbOf(end, moves.Feet.Toes[end]); err != nil {
			return nil, err
		}
	}
	made.course = newCourse(spec, ahead, made.ends)
	made.sills = made.course.meets(spec.Sills)
	if made.rises, err = made.climbs(); err != nil {
		return nil, err
	}
	made.slide()
	made.step()
	if err := made.follow(); err != nil {
		return nil, err
	}
	return made, made.hang()
}

// Ends is the last second the walk says anything about.
func (made *Walk) Ends() float64 { return made.ends }

// tall is its height at the withers, in metres.
func (made *Walk) tall() float64 { return made.body.Tall * made.body.Size }

// gait is how it steps at a speed, at a second of its walk.
func (made *Walk) gait(speed, at float64) Gait {
	return made.moves.gait(speed, made.tall(), made.care(at))
}

// Moment is a body at one moment of its walk.
type Moment struct {
	// Turns are the turns of its joints, in the words a book's poses are in.
	Turns []muscle.Turn
	// Raised is how far its bones are raised, in their own lengths, and Place
	// is where they stand in the scene: metres, and the ground at nought.
	Raised float64
	Place  maths.Subspace
	// Feet is where each foot is.
	Feet [feet]Placed
	// Short is how much longer a leg would have to be to reach a foot that is
	// down, in the lengths of its bones: nought in anything it can do.
	Short float64
	// Speed is how fast it goes, in metres a second.
	Speed float64
	// Charm is how what is on its collar hangs.
	Charm Hanging
	// Lids is how far its eyes are shut, nought to one.
	Lids float64
}

// stood is a body at a moment without its legs: its turns, how far it is raised,
// where it stands, and its bones.
type stood struct {
	turns  []muscle.Turn
	raised float64
	place  maths.Subspace
	bones  *muscle.Stance
	pose   Posture
}

// At is the body at any moment.
func (made *Walk) At(at float64) (Moment, error) {
	now, err := made.held(at)
	if err != nil {
		return Moment{}, err
	}
	moment := Moment{Speed: made.course.at(at).speed, Charm: made.hanging(at),
		Lids: made.lids(at)}
	var legs []muscle.Turn
	for sunk, tries := 0., 0; ; tries++ {
		legs, moment.Short = nil, 0
		for foot := range feet {
			moment.Feet[foot] = made.foot(foot, at)
			turns, short, err := made.leg(foot, moment.Feet[foot], now)
			if err != nil {
				return Moment{}, err
			}
			legs = append(legs, turns...)
			if moment.Feet[foot].Down() { // in the air it only reaches less far
				moment.Short = math.Max(moment.Short, short)
			}
		}
		// an animal that brakes sinks until its feet reach where they are
		more := math.Min(sinksBy*moment.Short, sinksMost-sunk)
		if moment.Short < reached || more <= 0 || tries == sinks {
			break
		}
		sunk += more
		now.raised -= more
		if now.bones, err = muscle.Stand(made.body.Bones, now.turns); err != nil {
			return Moment{}, err
		}
		now.bones = now.bones.Raised(now.raised)
	}
	moment.Raised, moment.Place = now.raised, now.place
	moment.Turns = append(append(now.turns, legs...), made.softly(at)...)
	made.carry(&moment, at)
	return moment, nil
}

// How a body sinks for a leg that is too short. Chosen, but for the first,
// which is one over the slope a leg stands at when it is stretched out behind.
const (
	sinksBy   = 1.4  // of what a leg is short by, how far it sinks at a time
	sinksMost = .12  // heights it sinks at the most
	sinks     = 8    // times it is tried
	reached   = 2e-4 // heights a leg may be short: under a tenth of a millimetre
)

// held is the body at a moment, before its legs and what hangs on it.
func (made *Walk) held(at float64) (stood, error) {
	state := made.course.at(at)
	gait, pose := made.gait(state.speed, at), made.posture(at)
	front := made.course.spot(state.along)
	back := made.course.spot(state.along - made.hips)
	line := front.place.Sub(back.place)
	heading := way.NearTurn(math.Atan2(-line.Z, line.X), front.heading)
	rises := func(end int) float64 {
		// lowest when that end's feet have gone half their time
		first, share := LeftFore, gait.Fore
		if end == 1 {
			first, share = LeftHind, gait.Hind
		}
		return -gait.Bounce * math.Cos(4*math.Pi*(state.strides-
			gait.Touch[first]-share/2))
	}
	heading += pose.Turned * maths.Degree // a skid swings its hips out
	held := made.poised(at, state, gait)
	hips, withers := rises(1)+held.high[1], rises(0)+held.high[0]
	now := stood{pose: pose, raised: made.body.Raised + hips - gait.Crouch -
		pose.Drop}
	at0 := front.place.Add(toward(heading).Scale(pose.Shift*made.tall() +
		held.along))
	if held.side != 0 {
		at0 = at0.Add(rightOf(heading).Scale(held.side))
	}
	now.place = maths.NewSubspace(at0, maths.Rotation(maths.YAxis, heading), 1)
	pitch := pose.Pitch + math.Atan2(withers-hips,
		made.hips/made.body.Size)/maths.Degree +
		gait.Rock*math.Cos(2*math.Pi*(state.strides-rocksAt))
	now.turns = made.back(at, state, gait, pose, pitch,
		heading-pose.Turned*maths.Degree, back.heading)
	if err := made.nosed(&now); err != nil {
		return stood{}, err
	}
	return now, nil
}

// How an animal hops over a sill: how much of its feet's height over it each end
// of its back rises as it passes, and how many heights before and after. Chosen:
// with less its legs fold up into its flanks.
const (
	hopShare = .45
	hopReach = .85
)

// hop is how much higher an end of its back is where it is on the way, in its
// heights.
func (made *Walk) hop(along float64) float64 {
	high := 0.
	for _, sill := range made.sills {
		high = math.Max(high, hopShare*(sill.high/made.tall()+overBy)*
			way.Swell((sill.from+sill.to)/2, hopReach*made.tall(), along))
	}
	return high
}

// How the back and the neck go with the legs. Each is chosen.
const (
	loinShare = .45 // of the hips' sway, taken back by the loin
	bendLoin  = .35 // of a corner's bend, how much the loin has
	bendRump  = .35 // and the rump
	leadsBy   = .7  // heights ahead of its withers its head looks round a bend
	neckShare = .30 // of a turn of the head, how much each part of the neck has
	headShare = .40 // and the head itself
	steady    = .85 // how much of its back's pitch its neck takes up
	leansMost = 9.  // degrees it leans into the tightest corner
	leansAt   = 6.  // metres a second squared of turning that leans it well
	rocksAt   = .12 // of a stride, when the front is highest: the hind feet push
	flexAt    = .02 // and when the back is bent the most: they have just landed
	flexLoin  = .5  // of that bend, how much the loin has, and the rump the rest
)

// back is the turns of its back, its neck and its head at a moment: with its
// legs, round the way's bends, and as its acts ask.
func (made *Walk) back(at float64, state row, gait Gait, pose Posture, pitch,
	heading, behind float64) []muscle.Turn {
	round := 2 * math.Pi * state.strides
	sway := gait.Sway * math.Cos(round)
	roll := gait.Roll * math.Sin(round)
	// turns are to the right, and headings go round to the left
	bend := (heading - behind) / maths.Degree
	ahead := made.course.spot(state.along + leadsBy*made.tall())
	leads := -(ahead.heading - heading) / maths.Degree
	leans := leansMost * math.Tanh(state.speed*(ahead.heading-behind)/
		(made.hips+leadsBy*made.tall())*state.speed/leansAt)
	look, raised := made.looking(at)
	turn := leads - look
	shook := made.shaking(at)
	nod := gait.Nod * math.Cos(2*(round-2*math.Pi*(gait.Touch[LeftFore]+
		gait.Fore/2)))
	up := raised + nod - steady*(pitch-pose.Pitch)
	flex := gait.Flex * math.Cos(round-2*math.Pi*flexAt)
	return []muscle.Turn{
		{Joint: trunk, Swing: pitch, Roll: shook[shakeTrunk] - leans},
		{Joint: loin, Swing: pose.Loin + flexLoin*flex,
			Turn: bend*bendLoin - loinShare*sway},
		{Joint: rump, Swing: pose.Rump + (1-flexLoin)*flex,
			Turn: bend*bendRump + sway,
			Roll: roll + shook[shakeRump] - shook[shakeTrunk]},
		{Joint: neckLow, Swing: pose.NeckLow + up*neckShare,
			Turn: turn * neckShare},
		{Joint: neckHigh, Swing: pose.NeckHigh + up*neckShare,
			Turn: turn * neckShare,
			Roll: shook[shakeNeck] - shook[shakeTrunk]},
		{Joint: head, Swing: pose.Head + up*headShare, Turn: turn * headShare,
			Roll: shook[shakeHead] - shook[shakeNeck]},
	}
}

// How a neck goes down to put its nose where a posture asks: how much of the
// way each part of it has, in degrees, at the most.
const (
	lowMost  = -95.
	highMost = -40.
	headMost = 66.
	noseTurn = 14 // halvings, to a tenth of a millimetre on a dog
)

// nosed stands the body on its turns, its neck bent until its nose is as high
// as its posture asks, where it asks.
func (made *Walk) nosed(now *stood) error {
	bones := made.body.Bones
	stand := func(share float64) (*muscle.Stance, []muscle.Turn, error) {
		turns := slices.Clone(now.turns)
		turns = append(turns, muscle.Turn{Joint: neckLow, Swing: lowMost * share},
			muscle.Turn{Joint: neckHigh, Swing: highMost * share},
			muscle.Turn{Joint: head, Swing: headMost * share})
		drawn, err := muscle.Stand(bones, turns)
		if err != nil {
			return nil, nil, err
		}
		return drawn.Raised(now.raised), turns, nil
	}
	if math.IsInf(now.pose.Nose, 1) {
		drawn, err := muscle.Stand(bones, now.turns)
		if err != nil {
			return err
		}
		now.bones = drawn.Raised(now.raised)
		return nil
	}
	skull, err := made.body.bone(head)
	if err != nil {
		return err
	}
	low, high := 0., 1.
	for range noseTurn {
		middle := (low + high) / 2
		drawn, _, err := stand(middle)
		if err != nil {
			return err
		}
		moved, err := drawn.On(head, true)
		if err != nil {
			return err
		}
		if moved.Frame.Apply(vec(skull.To)).Y > now.pose.Nose {
			low = middle
		} else {
			high = middle
		}
	}
	now.bones, now.turns, err = stand(low * now.pose.Into)
	return err
}

// leg is the turns of one leg that put its foot where it is to be.
func (made *Walk) leg(foot Foot, placed Placed, now stood) ([]muscle.Turn, float64, error) {
	end := foot.end()
	one := made.limbs[end]
	hangs := trunk
	if end == 1 {
		hangs = rump
	}
	moved, err := now.bones.On(hangs, true)
	if err != nil {
		return nil, 0, err
	}
	// where the toes are to be, from the scene to the body and then to the part
	at := now.place.In(placed.At).Scale(1 / made.body.Size)
	at.Y += one.toes().Y + made.body.Raised
	back := moved.Back(at)
	if !foot.right() {
		back.Z = -back.Z
	}
	level := moved.Frame.Direction(maths.XAxis)
	tipped := math.Atan2(level.Y, math.Hypot(level.X, level.Z))
	much := math.Min(1, placed.Long/made.moves.Feet.Long)
	keys := [ends][2]Keys{
		{made.moves.Feet.ForePastern, made.moves.Feet.ForeFoot},
		{made.moves.Feet.HindPastern, made.moves.Feet.HindFoot}}[end]
	degrees := func(keys Keys) float64 { return much * keys.at(placed.Round) }
	reach := (back.X - one.toes().X) / made.body.Tall
	tip, swings, short := one.solve(asked{toes: back,
		pastern: (degrees(keys[0])+now.pose.Pasterns[end])*maths.Degree - tipped,
		foot:    degrees(keys[1])*maths.Degree - tipped,
		blade: (now.pose.Blade + made.moves.Feet.Blade*reach) *
			maths.Degree})
	return one.turns(foot.right(), tip, swings), short, nil
}

// How a tail that follows is shared among its parts, and how an ear flops over
// its middle; chosen.
const (
	midShare  = .8 // of the low part's bend, the middle's
	highShare = .6 // and the tip's
	flopTurn  = .5 // of an ear's bend to the side, how much it turns as well
)

// softly is the turns of its ears and its tail at a moment: as they follow, as
// it listens, and as it wags.
func (made *Walk) softly(at float64) []muscle.Turn {
	soft, pose := made.trailingAt(at), made.posture(at)
	ears, tail := made.moves.Ears, made.moves.Tail
	var turns []muscle.Turn
	for part, right := range []bool{softRight: true, softLeft: false} {
		one := soft[part]
		side := ears.held(one.side)
		out := made.listening(right, at)
		if !right {
			out = -out
		}
		turns = append(turns, muscle.Turn{Joint: ear + sideOf(right),
			Swing: ears.held(one.swing), Roll: side, Turn: out + flopTurn*side})
	}
	swing, side := tail.held(soft[softTail].swing), tail.held(soft[softTail].side)
	return append(turns,
		muscle.Turn{Joint: tailLow, Swing: pose.TailLow + swing,
			Roll: side + made.wagging(0, at)},
		muscle.Turn{Joint: tailMid, Swing: midShare * swing,
			Roll: midShare*side + made.wagging(1, at)/2},
		muscle.Turn{Joint: tailHigh, Swing: highShare * swing,
			Roll: highShare*side + made.wagging(2, at)/2})
}

// root is where a soft part's tip would be at a moment if it were stiff, in the
// scene, and the frame it hangs in.
func (made *Walk) root(part int, now stood) (maths.Vec, maths.Orientation, error) {
	hangs, name, side := head, ear, 1.
	switch part {
	case softLeft:
		side = -1
	case softTail:
		hangs, name = rump, tailMid
	}
	row, err := made.body.bone(name)
	if err != nil {
		return maths.Vec{}, maths.Orientation{}, err
	}
	moved, err := now.bones.On(hangs, true)
	if err != nil {
		return maths.Vec{}, maths.Orientation{}, err
	}
	at := vec(row.To)
	at.Z *= side
	frame := maths.NewSubspace(maths.Vec{}, maths.Identity, made.body.Size).
		Within(now.place)
	return frame.Out(moved.Frame.Apply(at)), now.place.Orientation, nil
}
