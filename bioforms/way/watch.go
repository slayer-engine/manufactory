package way

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// What can be wrong with any animal's way that its author cannot see in the
// numbers. A rig adds its own.
const (
	FaultFast    = "too-fast"        // faster than any of its kind
	FaultClose   = "through-another" // two animals in one place
	FaultThrough = "through-a-solid" // through a hull, a post, a rock
)

// How a way is looked over. Each is chosen.
const (
	LookStep   = 1. / 24 // seconds between looks: a frame of film
	TouchSlack = .01     // metres two may overlap before it is said
)

// Fault is one thing wrong: what, from when until when, worst when, how much
// by, in words, and what to change.
type Fault struct {
	Code              string
	From, Until, Most float64 // seconds; Most is when it is worst
	Amount            float64 // by how much, in the unit Said tells
	Said, Hint        string
}

// Watch gathers one kind of fault over time: when, and the worst of it.
type Watch struct {
	Seen              bool
	From, Until, Most float64
	Amount            float64
}

// Note keeps a moment's amount, when it is wrong.
func (kept *Watch) Note(at, amount float64, wrong bool) {
	if !wrong {
		return
	}
	if !kept.Seen {
		kept.Seen, kept.From = true, at
	}
	kept.Until = at
	if amount > kept.Amount {
		kept.Most, kept.Amount = at, amount
	}
}

// Fault is what was gathered, said and hinted at.
func (kept Watch) Fault(code, said, hint string) Fault {
	return Fault{Code: code, From: kept.From, Until: kept.Until,
		Most: kept.Most, Amount: kept.Amount, Said: said, Hint: hint}
}

// Ball is a ball of a body: a body is kept clear of things by a few of them.
type Ball struct {
	At     maths.Vec
	Radius float64
}

// Deepest is how deep any ball of one body is in any of another's, and nought
// when they are apart.
func Deepest(some, others []Ball) float64 {
	deep := 0.
	for _, a := range some {
		for _, b := range others {
			deep = math.Max(deep, a.Radius+b.Radius-a.At.Sub(b.At).Len())
		}
	}
	return deep
}

// Into is how deep the ball is in a round bar from one place to another, and
// under nought by how far it is clear.
func (one Ball) Into(from, to maths.Vec, radius float64) float64 {
	near := nearestOn(from, to, one.At)
	return radius + one.Radius - one.At.Sub(near).Len()
}

// nearestOn is the place on a bar's middle line nearest a point.
func nearestOn(from, to, point maths.Vec) maths.Vec {
	along := to.Sub(from)
	long := along.Dot(along)
	if long == 0 {
		return from
	}
	share := math.Min(math.Max(point.Sub(from).Dot(along)/long, 0), 1)
	return from.Add(along.Scale(share))
}
