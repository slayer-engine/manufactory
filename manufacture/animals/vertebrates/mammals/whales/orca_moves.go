package whales

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/scene/thing"
	"github.com/janearc/slayer/manufactory/bioforms/skeleton"
)

// Move is one of the orca's whole-body acts over time, from cruising and
// back: see doc/model/bioform/orca/README.md, "Moves".
type Move string

// The moves an orca performs.
const (
	MoveSpyHop   Move = "spy-hop"
	MoveTailWalk Move = "tail-walk"
	MoveBreach   Move = "breach"
)

// Moves are the moves an orca performs, in a fixed order.
func Moves() []Move { return []Move{MoveSpyHop, MoveTailWalk, MoveBreach} }

// errOrcaMove is a move the orca does not know.
var errOrcaMove = errors.New("orca: no such move")

// Length is how long a move lasts, and whether the orca knows it.
func (m Move) Length() (time.Duration, bool) {
	act, ok := orcaMoves[m]
	return act.length, ok
}

// Perform is the orca a moment into a move: its skin and its skeleton,
// posed alike, each placed at place, whose y = 0 is the water's surface.
// A moment before the move or after it holds the move's first or last.
// It refuses a move the orca does not know.
func (p Profile) Perform(m Move, at time.Duration, place maths.Subspace) (skin, bones []thing.Thing, err error) {
	act, ok := orcaMoves[m]
	if !ok {
		return nil, nil, fmt.Errorf("%w: %q", errOrcaMove, m)
	}
	skeletal, err := p.model.orcaSkeleton()
	if err != nil {
		return nil, nil, err
	}
	at = min(max(at, 0), act.length)
	pose := act.at(at.Seconds()).pose(skeletal)
	if skin, err = p.model.orcaPosed(skeletal, pose, place, p.Palette, p.Satin); err != nil {
		return nil, nil, err
	}
	if bones, err = p.model.orcaBonesPosed(skeletal, pose, place); err != nil {
		return nil, nil, err
	}
	return skin, bones, nil
}

// The water and the cruise every move begins or ends in.
const (
	orcaCruise  = 2.0  // depth of the body's middle while cruising, metres
	orcaGravity = 9.81 // metres per second squared
)

// orcaAct is the body at a moment of a move: where its middle lies in the
// move's own space, its turns about that middle, its tail's stroke, and
// how far its flippers turn out and its caudals curl toward the belly.
type orcaAct struct {
	middle           maths.Vec
	pitch, roll, yaw float64
	beat, phase      float64
	spread, curl     float64
}

// pose is the skeleton doing act: the stroke, the curl and the flippers,
// all carried so the body's middle (orcaSpyHopPivot, near the middle of
// its mass) stands where act puts it, yawed, then pitched head up, then
// rolled about its length.
func (act orcaAct) pose(bones *skeleton.Skeleton) skeleton.Pose {
	pose := orcaStroke(bones, act.phase, act.beat)
	for i := 0; i < bones.Len(); i++ {
		name := bones.Bone(i).Name()
		if region, _ := orcaVertebraOf(name); region == "Ca" && act.curl != 0 {
			pose = pose.Compose(name, skeleton.NewTurn(orcaAcross, act.curl))
		}
	}
	pose = pose.With("right-humerus", skeleton.NewTurn(orcaAlong, -act.spread)).
		With("left-humerus", skeleton.NewTurn(orcaAlong, act.spread))
	turn := maths.Rotation(maths.YAxis, act.yaw).Then(maths.Rotation(orcaAcross, act.pitch)).
		Then(maths.Rotation(orcaAlong, act.roll))
	shift := act.middle.Sub(turn.Out(orcaSpyHopPivot))
	return pose.Carried(skeleton.NewFrame(turn, shift))
}

// orcaMove is a move's length and its act at each second.
type orcaMove struct {
	length time.Duration
	at     func(seconds float64) orcaAct
}

// orcaMoves are the moves the orca knows.
var orcaMoves = map[Move]orcaMove{
	MoveSpyHop:   {orcaSeconds(orcaSpyHopLength), orcaSpyHopAct},
	MoveTailWalk: {orcaSeconds(orcaWalkLength), orcaTailWalkAct},
	MoveBreach:   {orcaSeconds(orcaRunUp + orcaFlight() + orcaSettle), orcaBreachAct},
}

// orcaSeconds is a length in seconds as a duration.
func orcaSeconds(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

// orcaCruising is where a cruising body's middle lies, along x by along.
func orcaCruising(along float64) maths.Vec {
	return maths.V(orcaSpyHopPivot.X+along, -orcaCruise, 0)
}

// The spy-hop's motion, about the spy-hop's own pose (orca_pose.go); the
// stand is how far the middle lies below the surface at the hold, which
// puts the eye about 0.95 m clear, as the spy-hop sea set does.
const (
	orcaSpyHopLength = 8.0 // seconds
	orcaSpyHopStand  = .2  // middle below the surface at the hold, metres
	orcaSpyHopAhead  = 1.5 // how far the body goes on as it rises, and again as it sinks
	orcaSpyHopBob    = .08 // the hold's bob, metres
	orcaSpyHopLook   = .5  // how far it turns each way to look about, radians
	orcaSpyHopScull  = .02 // the hold's sculling, added to the swim's stroke
	orcaSpyHopBeats  = .6  // strokes a second
)

// orcaSpyHopAct is the spy-hop at t seconds: rising and tilting head up
// for 2.5 s, holding, then sinking and levelling from 5.5 s.
func orcaSpyHopAct(t float64) orcaAct {
	up := orcaStep(0, 2.5, t) * (1 - orcaStep(5.5, orcaSpyHopLength, t))
	hold := orcaStep(2, 3, t) * (1 - orcaStep(5, 6, t))
	middle := orcaCruising(orcaSpyHopAhead * (orcaStep(0, 2.5, t) + orcaStep(5.5, orcaSpyHopLength, t)))
	middle.Y += (orcaCruise-orcaSpyHopStand)*up + orcaSpyHopBob*hold*math.Sin(2*math.Pi*.4*t)
	return orcaAct{middle: middle, pitch: orcaSpyHopTilt * up,
		yaw:  orcaSpyHopLook * hold * math.Sin(2*math.Pi*t/6),
		beat: orcaSwimTurn + orcaSpyHopScull*hold, phase: 2 * math.Pi * orcaSpyHopBeats * t,
		spread: orcaSpyHopSpread * up, curl: orcaSpyHopCurl * up}
}

// The tail-walk: upright but leaning a little back, two thirds clear, the
// flukes beating hard beneath, travelling the way the back faces.
const (
	orcaWalkLength = 7.0  // seconds
	orcaWalkTilt   = 1.50 // how far the body turns head up, radians
	orcaWalkHeight = 1.9  // middle above the surface at the walk, metres
	orcaWalkTravel = 4.5  // how far it walks, metres
	orcaWalkBeat   = .06  // the walk's stroke, added to the swim's
	orcaWalkBeats  = 2.0  // strokes a second
	orcaWalkBob    = .1   // the rise and fall with each stroke, metres
	orcaWalkSpread = .6   // flippers out, radians
	orcaWalkRunIn  = 2.0  // how far the body goes on as it rises, metres
)

// orcaTailWalkAct is the tail-walk at t seconds: rising upright for 1.5 s,
// walking backward until 5 s, then falling back and sinking.
func orcaTailWalkAct(t float64) orcaAct {
	up := orcaStep(0, 1.5, t) * (1 - orcaStep(5, orcaWalkLength, t))
	hold := orcaStep(1, 2, t) * (1 - orcaStep(4.5, 5.5, t))
	middle := orcaCruising(orcaWalkRunIn*orcaStep(0, 1.5, t) - orcaWalkTravel*orcaStep(1.5, 5, t))
	middle.Y += (orcaCruise+orcaWalkHeight)*up + orcaWalkBob*hold*math.Sin(2*math.Pi*orcaWalkBeats*t)
	return orcaAct{middle: middle, pitch: orcaWalkTilt * up,
		beat: orcaSwimTurn + orcaWalkBeat*hold, phase: 2 * math.Pi * orcaWalkBeats * t,
		spread: orcaWalkSpread * up}
}

// The breach: a run up along the launch's line, a ballistic flight, and a
// fall back on the side, slowed by the water and righted.
const (
	orcaLaunchSpeed = 9.5  // speed of the middle crossing the surface, m/s
	orcaLaunchAngle = 1.22 // the launch above level, radians: 70 degrees
	orcaRunUp       = 1.5  // seconds of run up
	orcaRunUpFrom   = 3.0  // speed at the run up's start, m/s
	orcaRunUpBeat   = .05  // the run up's stroke
	orcaBreachBeats = 1.5  // strokes a second
	orcaFallBack    = .5   // the body's pitch as it meets the water again, radians
	orcaLandingRoll = 1.6  // the roll onto its side, radians
	orcaBreachSpan  = .5   // flippers out in flight, radians
	orcaDrag        = 2.0  // how fast the water slows it, per second
	orcaSettle      = 2.2  // seconds to slow and right itself
)

// orcaFlight is how long the breach is in the air: until its middle falls
// back to the surface.
func orcaFlight() float64 {
	return 2 * orcaLaunchSpeed * math.Sin(orcaLaunchAngle) / orcaGravity
}

// orcaBreachAct is the breach at t seconds.
func orcaBreachAct(t float64) orcaAct {
	way := maths.V(math.Cos(orcaLaunchAngle), math.Sin(orcaLaunchAngle), 0)
	launch := maths.V(orcaSpyHopPivot.X, 0, 0)
	flight := orcaFlight()
	since := t - orcaRunUp
	phase := 2 * math.Pi * orcaBreachBeats * t
	switch {
	case since < 0:
		speeding := (orcaLaunchSpeed - orcaRunUpFrom) / orcaRunUp
		return orcaAct{middle: launch.Add(way.Scale(orcaLaunchSpeed*since + speeding*since*since/2)),
			pitch: orcaLaunchAngle, beat: orcaRunUpBeat * (1 - orcaStep(-.3, 0, since)), phase: phase}
	case since < flight:
		share := since / flight
		middle := launch.Add(maths.V(way.X*orcaLaunchSpeed*since,
			way.Y*orcaLaunchSpeed*since-orcaGravity*since*since/2, 0))
		return orcaAct{middle: middle,
			pitch: orcaLaunchAngle - (orcaLaunchAngle-orcaFallBack)*orcaStep(0, 1, share),
			roll:  orcaLandingRoll * orcaStep(.2, .9, share), phase: phase,
			spread: orcaBreachSpan * orcaStep(0, .4, since)}
	}
	under := since - flight
	entry := launch.Add(maths.V(way.X*orcaLaunchSpeed*flight, 0, 0))
	going := maths.V(way.X*orcaLaunchSpeed, -way.Y*orcaLaunchSpeed, 0)
	settle := orcaStep(0, orcaSettle, under)
	return orcaAct{middle: entry.Add(going.Scale((1 - math.Exp(-orcaDrag*under)) / orcaDrag)),
		pitch: orcaFallBack * (1 - settle), roll: orcaLandingRoll * (1 - settle),
		beat: orcaSwimTurn * settle, phase: phase, spread: orcaBreachSpan * (1 - settle)}
}
