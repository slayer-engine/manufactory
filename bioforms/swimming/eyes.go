package swimming

import (
	"math"

	"github.com/slayer-engine/manufactory/bioforms/way"
	"github.com/slayer-engine/scrith/maths"
)

// How an animal's eyes go. Each is chosen; no count of a dolphin's blinks was
// found.
const (
	blinkEvery = 7.0 // seconds it blinks once in, by itself
	blinkFor   = .10 // seconds it stays shut
	blinkEdge  = .11 // seconds to shut, and to open
	lookEdge   = .14 // seconds an eye takes to turn
	narrowEdge = .35 // seconds a lid takes to narrow
)

// Looks and blinks an author may leave numbers out of. Chosen.
const (
	defaultLook  = 1.5 // seconds
	defaultBlink = .1  // seconds shut
	mostGaze     = 40. // degrees an eye turns in its socket
)

// looking is how far the eyes are asked to turn at a second, forward and up,
// in radians.
func (made *course) looking(at float64) (fore, up float64) {
	for _, act := range made.looks {
		held := act.span().During(at, lookEdge)
		fore += held * act.Turn * maths.Degree
		up += held * act.Up * maths.Degree
	}
	return fore, up
}

// span is when an act goes on.
func (act Act) span() way.Span {
	return way.Span{From: act.At, To: act.At + act.For}
}

// lids is how far the eyes are shut at a second, nought to one.
func (made *course) lids(at float64) float64 {
	shut := 0.
	for _, act := range made.looks {
		shut = math.Max(shut, act.Narrow*act.span().During(at, narrowEdge))
	}
	for _, act := range made.blinks {
		shut = math.Max(shut, act.span().During(at, blinkEdge))
	}
	how := way.Blinks{Every: blinkEvery, For: blinkFor, Edge: blinkEdge}
	return math.Max(shut, how.Shut(made.spec.Seed, at))
}
