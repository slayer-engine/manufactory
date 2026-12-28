package walking

import (
	"cmp"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/bioforms/way"
	"github.com/slayer-engine/scrith/maths"
)

// Step is a place where the floor goes up and stays up: the edge of it, as a
// line on the floor from one side to the other, which way is up, in degrees as
// a heading, and how high. Crossed the other way it goes down. With over it is
// no edge but a slope, that many metres long, beginning at the line.
type Step struct {
	Name   string     `yaml:"name"`
	From   [3]float64 `yaml:"from"`
	To     [3]float64 `yaml:"to"`
	Toward float64    `yaml:"toward"`
	High   float64    `yaml:"high"`
	Over   float64    `yaml:"over"`
}

// Ride is a floor that carries it: from when to when, in seconds, and how far
// up, in metres. It starts and stops as a lift's clip does between two keys.
type Ride struct {
	From float64 `yaml:"from"`
	To   float64 `yaml:"to"`
	By   float64 `yaml:"by"`
}

// How it goes up and down, and how careful it is. Each is chosen.
const (
	climbMost  = .45  // heights: a step higher than this it cannot take
	climbToes  = .16  // before an edge going up, for the shin over its toes
	climbPaw   = .14  // and past it, for the whole paw to be on the step
	climbBrink = .03  // before an edge going down, where its toes may be
	climbHeel  = .30  // and past that, for the leg behind the paw
	climbBack  = .38  // how far before and after an edge its back rises
	careFor    = 3.0  // seconds it is careful
	careEase   = .5   // seconds it takes to be so, and to leave off
	careLooks  = 14.0 // degrees its head is down, for it watches its feet
)

// checkFloors refuses a step or a ride that is not one.
func (spec Spec) checkFloors() error {
	for i, step := range spec.Steps {
		if step.Name == "" || step.From == step.To || !(step.High > 0) ||
			!(step.Over >= 0) || !within(mostPlace, step.High, step.Over) ||
			!within(mostTurn, step.Toward) ||
			!within(mostPlace, step.From[:]...) ||
			!within(mostPlace, step.To[:]...) {
			return refuse("step %d needs a name, from, to, toward, high, and "+
				"over for a slope", i+1)
		}
	}
	last := math.Inf(-1)
	for i, ride := range spec.Rides {
		if !(ride.To > ride.From) || ride.By == 0 ||
			!within(mostSeconds, ride.From, ride.To) ||
			!within(mostPlace, ride.By) {
			return refuse("ride %d needs from, a later to, and by", i+1)
		}
		if ride.From < last {
			return refuse("ride %d begins before the one before it ends", i+1)
		}
		last = ride.To
	}
	return nil
}

// climb is a step as one walker comes to it: from where to where along its way
// the floor changes, and by how much, under nought for down.
type climb struct {
	name     string
	from, to float64
	high     float64
}

// climbs is the steps that lie across the way, in order along it.
func (made *Walk) climbs() ([]climb, error) {
	var found []climb
	for _, step := range made.spec.Steps {
		if step.Over == 0 && step.High > climbMost*made.tall() {
			return nil, refuse("%s is %.2f m high, and it can take %.2f: give "+
				"it a lift", step.Name, step.High, climbMost*made.tall())
		}
		line := []Sill{{Name: step.Name, From: step.From, To: step.To}}
		for _, met := range made.course.meets(line) {
			goes := made.course.spot(met.from).heading
			one := climb{step.Name, met.from, met.from + step.Over, step.High}
			if math.Cos(goes-step.Toward*maths.Degree) < 0 {
				one = climb{step.Name, met.from - step.Over, met.from,
					-step.High}
			}
			found = append(found, one)
		}
	}
	slices.SortStableFunc(found, func(a, b climb) int {
		return cmp.Compare(a.from, b.from)
	})
	return found, nil
}

// floor is how high the floor is at a place along the way, over where the way
// has it.
func (made *Walk) floor(along float64) float64 {
	high := 0.
	for _, one := range made.rises {
		switch {
		case along >= one.to:
			high += one.high
		case along > one.from:
			high += one.high * (along - one.from) / (one.to - one.from)
		}
	}
	return high
}

// carried is how high an end of its back is carried for the floor under it: as
// the floor, begun sooner and ended later, in its heights.
func (made *Walk) carried(along float64) float64 {
	high, reach := 0., climbBack*made.tall()
	for _, one := range made.rises {
		high += one.high * way.Ease(one.from-reach, one.to+reach, along)
	}
	return high / made.tall()
}

// edged is a place along the way moved off the edge of any step, to the nearer
// side of it, so that a paw is on one floor or on the other.
func (made *Walk) edged(along float64) float64 {
	for _, one := range made.rises {
		if one.to > one.from {
			continue // a slope can be stood on
		}
		before, past := climbToes, climbPaw
		if one.high < 0 {
			before, past = climbBrink, climbHeel
		}
		low, high := one.from-before*made.tall(), one.from+past*made.tall()
		if along > low && along < high {
			if along-low < high-along {
				return low
			}
			return high
		}
	}
	return along
}

// overEdge is how high a foot must be over the straight line from one place to
// the next, so as to be up before it is at an edge and not down before it is
// past one. Lengths are shares of its height.
func (made *Walk) overEdge(now, next footfall, share float64) float64 {
	high, long := 0., next.along-now.along
	for _, one := range made.rises {
		if one.to > one.from || now.along > one.from || next.along < one.from {
			continue
		}
		much, gone := math.Abs(one.high)/made.tall(), goneBy(share)
		if one.high > 0 {
			up := way.Ease(0, whenGone((one.from-now.along)/long), share)
			lands := way.Ease(whenGone((one.from+climbPaw*made.tall()-
				now.along)/long), 1, share)
			high = math.Max(high, up*(much*(1-gone)+overBy*(1-lands)))
			continue
		}
		past := one.from + climbHeel*made.tall()/2
		level := 1 - way.Ease(whenGone((past-now.along)/long), 1, share)
		high = math.Max(high, level*(much*gone+
			overBy*way.Ease(0, whenGone((one.from-now.along)/long), share)))
	}
	return high
}

// ridden is how far it has been carried up at a time, in metres.
func (made *Walk) ridden(at float64) float64 {
	high := 0.
	for _, ride := range made.spec.Rides {
		share := min(max((at-ride.From)/(ride.To-ride.From), 0), 1)
		high += ride.By * share * share * (3 - 2*share)
	}
	return high
}

// lifted is a place on the floor that carries it, where that is at a time.
func (made *Walk) lifted(place maths.Vec, at float64) maths.Vec {
	place.Y += made.ridden(at)
	return place
}

// carry takes a moment up by as far as it has been carried.
func (made *Walk) carry(moment *Moment, at float64) {
	up := maths.V(0, made.ridden(at), 0)
	moment.Place.Origin = moment.Place.Origin.Add(up)
	for foot := range moment.Feet {
		moment.Feet[foot].At = moment.Feet[foot].At.Add(up)
	}
}

// care is how careful it is at a time, nought to one: as its acts ask.
func (made *Walk) care(at float64) float64 {
	much := 0.
	for _, act := range made.spec.Acts {
		if act.Act == ActCareful {
			much = math.Max(much, act.much(at, careFor, careEase, careEase))
		}
	}
	return much
}

// poise is how a body is held over the ground it is on: how high each end of its
// back is for that, in its heights, and how far it has gone ahead of its way and
// to its right, in metres.
type poise struct {
	high        [ends]float64
	along, side float64
}

// How a careful body goes with its feet. Each is chosen, by eye.
const (
	poiseLow  = .25 // between two feet of an end, how far up it is carried
	poiseLean = .55 // of the way over the feet that bear, how far it leans
	poiseHop  = .35 // of a hop over a sill, how much is left of it
)

// poised is how the body is held at a moment. Going along, it goes by the way,
// and rises for what is on it. Careful, it goes by its feet: its middle is over
// theirs, off the one that is up, and each end is near the lower of its two, for
// a leg folds and does not stretch.
func (made *Walk) poised(at float64, state row, gait Gait) poise {
	goes := poise{high: [ends]float64{made.hop(state.along),
		made.hop(state.along - made.hips)}}
	if len(made.rises) > 0 {
		goes.high[0] += made.carried(state.along)
		goes.high[1] += made.carried(state.along - made.hips)
	}
	care := made.care(at)
	if care == 0 {
		return goes
	}
	var held poise
	var floors [ends][]float64
	bears := 0.
	var ahead [feet]float64
	for foot := range feet {
		now := made.footing(foot, at)
		end := foot.end()
		floors[end] = append(floors[end], now.high/made.tall())
		ahead[foot] = now.along - state.along - gait.Under[end]*made.tall()
		held.side += now.bears * now.side
		bears += now.bears
	}
	held.along = amid(ahead)
	for end, two := range floors {
		held.high[end] = mix(min(two[0], two[1]), max(two[0], two[1]), poiseLow)
		if end == 0 {
			held.high[end] += poiseHop * made.hop(state.along)
		} else {
			held.high[end] += poiseHop * made.hop(state.along-made.hips)
		}
		goes.high[end] = mix(goes.high[end], held.high[end], care)
	}
	goes.along = care * held.along
	goes.side = care * poiseLean * held.side / math.Max(bears, 1)
	return goes
}

// amid is a place among four from which the furthest is about as near as it can
// be, and which has no jerk in it as they pass each other: where the cubes of
// how far each is from it come to nothing. The mean leaves one that is alone,
// behind a sill the others are over, too far for its leg.
func amid(four [feet]float64) float64 {
	const halvings = 40
	low, high := slices.Min(four[:]), slices.Max(four[:])
	for range halvings {
		middle, pull := (low+high)/2, 0.
		for _, one := range four {
			pull += (one - middle) * (one - middle) * (one - middle)
		}
		if pull > 0 {
			low = middle
		} else {
			high = middle
		}
	}
	return (low + high) / 2
}

// footing is where a foot is on the way: how far along it and to its right, how
// high the floor is there, and how much it bears, from one to nought and back as
// it goes through the air.
type footing struct{ along, side, high, bears float64 }

// footing is where a foot is on the way at a moment.
func (made *Walk) footing(which Foot, at float64) footing {
	steps := made.prints[which]
	i := len(steps) - 1
	for i > 0 && steps[i].from > at {
		i--
	}
	now := steps[i]
	stands := footing{now.along, now.side, made.floor(now.along), 1}
	if i+1 == len(steps) || at <= now.to {
		return stands
	}
	next := steps[i+1]
	share := (at - now.to) / (next.from - now.to)
	gone, up := goneBy(share), math.Sin(math.Pi*share)
	return footing{mix(now.along, next.along, gone),
		mix(now.side, next.side, gone),
		mix(stands.high, made.floor(next.along), gone), 1 - up*up}
}

// Aloft is the most of its feet that are in the air at once between two
// seconds: one at the most when it is careful.
func (made *Walk) Aloft(from, to float64) int {
	most := 0
	for at := from; at <= to; at += way.TableStep {
		up := 0
		for foot := range feet {
			if !made.foot(foot, at).Down() {
				up++
			}
		}
		most = max(most, up)
	}
	return most
}

// edges are its steps as sills, for the look at what its body goes through.
func (spec Spec) edges() []Sill {
	const thin = .01 // metres: only the edge itself is asked about
	var made []Sill
	for _, step := range spec.Steps {
		if step.Over == 0 {
			made = append(made, Sill{Name: step.Name, From: step.From,
				To: step.To, High: step.High, Deep: thin})
		}
	}
	return made
}
