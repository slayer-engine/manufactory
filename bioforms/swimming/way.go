package swimming

import (
	"math"

	"github.com/slayer-engine/manufactory/bioforms/way"
	"github.com/slayer-engine/scrith/maths"
)

// legStep is how a swim by legs is worked out: seconds between its places.
const legStep = 1. / 240

// lean is how far a leg asks the body to lean, and how much its asking
// counts against the lean a turn gives by itself.
type lean struct{ asked, counts float64 }

// walked is the places a swim by legs passes, and its leans, a step apart.
type walked struct {
	places []maths.Vec
	leans  []lean
}

// walk works a swim by legs out from its start, a step at a time.
func (spec Spec) walk() walked {
	made := walked{}
	place := vec(spec.From.At)
	heading := spec.From.Heading * maths.Degree
	speed := way.Follower{Value: spec.From.Speed}
	height := way.Follower{Value: place.Y}
	var turn, bank, counts way.Follower
	left, leg := 0., -1
	for {
		if left <= 0 {
			if leg++; leg == len(spec.Legs) {
				return made
			}
			left += spec.Legs[leg].For
		}
		now := spec.Legs[leg]
		speed.Follow(now.Speed, legStep)
		turn.Follow(now.Turn*maths.Degree, legStep)
		height.Follow(spec.Level-now.Depth, legStep)
		asked, much := 0., 0.
		if now.Bank != nil {
			asked, much = *now.Bank*maths.Degree, 1
		}
		bank.Follow(asked, legStep)
		counts.Follow(much, legStep)
		made.places = append(made.places, place)
		made.leans = append(made.leans, lean{bank.Value, counts.Value})
		heading += turn.Value * legStep
		place = place.Add(maths.V(math.Cos(heading), 0, -math.Sin(heading)).
			Scale(speed.Value * legStep))
		place.Y = height.Value
		left -= legStep
	}
}

// line is the way through the places walked, straight on at each end.
func (made walked) line() way.Line {
	return func(at float64) maths.Vec {
		place, slope := between(made.places, at/legStep)
		return place.Add(slope)
	}
}

// between is a place among places evenly apart, on the smooth curve through
// them, and how much further on a line past either end has gone.
func between(places []maths.Vec, at float64) (place, beyond maths.Vec) {
	last := float64(len(places) - 1)
	held := math.Min(math.Max(at, 0), last)
	i := min(int(held), max(len(places)-2, 0))
	pick := func(j int) maths.Vec {
		return places[min(max(j, 0), len(places)-1)]
	}
	a, b := pick(i), pick(i+1)
	in := b.Sub(pick(i - 1)).Scale(.5)
	out := pick(i + 2).Sub(a).Scale(.5)
	t := held - float64(i)
	place = a.Scale(1 + t*t*(2*t-3)).Add(b.Scale(t * t * (3 - 2*t))).
		Add(in.Scale(t * (1 - t) * (1 - t))).Add(out.Scale(t * t * (t - 1)))
	return place, b.Sub(a).Scale(at - held)
}

// leaning is the lean a leg asks at a second, and how much it counts.
func (made walked) leaning(at float64) lean {
	if len(made.leans) == 0 {
		return lean{}
	}
	i := math.Min(math.Max(at/legStep, 0), float64(len(made.leans)-1))
	return made.leans[int(i)]
}

// swellSteep is the steepest a swell gets, in heights a reach: worked out,
// 6u(1-u^2)^2 at u^2 = 1/5.
var swellSteep = 6 / math.Sqrt(5) * (4. / 5) * (4. / 5)

// joint of two motions: where a number is, its speed and its quickening.
type motion struct{ at, speed, quick float64 }

// bridge carries a number from one motion to another over long seconds, with
// nothing about it jumping: the fifth power curve that meets both.
func bridge(from, to motion, long, after float64) float64 {
	t := after / long
	p0, v0, a0 := from.at, from.speed*long, from.quick*long*long
	p1, v1, a1 := to.at, to.speed*long, to.quick*long*long
	gap := p1 - p0 - v0 - a0/2
	turn := v1 - v0 - a0
	bend := a1 - a0
	c3 := 10*gap - 4*turn + bend/2
	c4 := -15*gap + 7*turn - bend
	c5 := 6*gap - 3*turn + bend/2
	return p0 + t*(v0+t*(a0/2+t*(c3+t*(c4+t*c5))))
}
