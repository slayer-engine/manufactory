package walking

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/bioforms/muscle"
	"github.com/slayer-engine/manufactory/bioforms/way"
	"github.com/slayer-engine/scrith/maths"
)

// What can be wrong with a walk that its author cannot see in the numbers.
const (
	FaultSlide   = "foot-slides"     // a foot that is down and moves
	FaultFloat   = "foot-floats"     // a foot that is down and off the ground
	FaultReach   = "leg-too-short"   // a foot its leg cannot reach
	FaultFast    = way.FaultFast     // quicker than its quickest gait
	FaultTight   = "turns-too-tight" // a corner sharper than its back bends
	FaultInStep  = "in-step"         // two animals going like one
	FaultClose   = way.FaultClose    // two animals in one place
	FaultThrough = way.FaultThrough  // through a post, a chair, a wall
)

// Fault is one thing wrong with a walk.
type Fault = way.Fault

// How a walk is looked over. Each is chosen.
const (
	slideSlack = .02 // of its height a foot may move before it is said
	fastSlack  = 1.4 // times its quickest gait's speed
	tightest   = .55 // heights: the least circle its back goes round
	stepSlack  = .06 // of a stride: nearer than this two are in step
	stepLong   = 1.5 // seconds they are before it is worth saying
	goesAt     = .2  // metres a second, under which it is not stepping
	roomFor    = .15 // heights to leave between two
)

// drawn is the bones of a moment, where they are drawn.
func (made *Walk) drawn(now Moment) (*muscle.Stance, error) {
	stood, err := muscle.Stand(made.body.Bones, now.Turns)
	if err != nil {
		return nil, err
	}
	return stood.Raised(now.Raised), nil
}

// ToesAt is where the toes of a foot are drawn at a moment, in the scene: the
// legs' own word for it, and not where the walk means them to be.
func (made *Walk) ToesAt(foot Foot, at float64) (maths.Vec, error) {
	now, err := made.At(at)
	if err != nil {
		return maths.Vec{}, err
	}
	bones, err := made.drawn(now)
	if err != nil {
		return maths.Vec{}, err
	}
	return made.toes(foot, now, bones)
}

// toes is where the toes of a foot are on bones that stand.
func (made *Walk) toes(foot Foot, now Moment, bones *muscle.Stance) (maths.Vec, error) {
	one := made.limbs[foot.end()]
	moved, err := bones.On(one.names[len(one.names)-1], foot.right())
	if err != nil {
		return maths.Vec{}, err
	}
	rest := one.toes()
	if !foot.right() {
		rest = muscle.Across(rest)
	}
	at := moved.Frame.Apply(rest)
	at.Y -= rest.Y + made.body.Raised
	return now.Place.Out(at.Scale(made.body.Size)), nil
}

// Faults looks a walk over from its first second to its last.
func (made *Walk) Faults() ([]Fault, error) {
	var slide, float, reach, fast, tight way.Watch
	quickest := fastSlack * made.moves.Gaits[len(made.moves.Gaits)-1].Speed
	for at := 0.; at <= made.Ends(); at += way.LookStep {
		now, err := made.At(at)
		if err != nil {
			return nil, err
		}
		bones, err := made.drawn(now)
		if err != nil {
			return nil, err
		}
		for foot := range feet {
			toes, err := made.toes(foot, now, bones)
			if err != nil {
				return nil, err
			}
			placed := now.Feet[foot]
			off := toes.Sub(placed.At).Scale(1 / made.tall())
			along, up := math.Hypot(off.X, off.Z), math.Abs(off.Y)
			slide.Note(at, along, placed.Down() && along > slideSlack)
			float.Note(at, up, placed.Down() && up > slideSlack)
		}
		reach.Note(at, now.Short, now.Short > slideSlack)
		fast.Note(at, now.Speed, now.Speed > quickest)
		round := made.circle(at)
		tight.Note(at, 1/round, now.Speed > goesAt && round < tightest)
	}
	return made.said(slide, float, reach, fast, tight), nil
}

// circle is how wide a circle its way goes round at a moment, from its middle,
// in its heights.
func (made *Walk) circle(at float64) float64 {
	state := made.course.at(at)
	const apart = .5 // heights
	far := apart * made.tall()
	turned := made.course.ground(state.along+far).heading -
		made.course.ground(state.along-far).heading
	return 2 * apart / math.Max(math.Abs(turned), 1e-9)
}

// said is what the watches gathered, each in words with what to change.
func (made *Walk) said(slide, float, reach, fast, tight way.Watch) []Fault {
	var found []Fault
	add := func(kept way.Watch, code, said, hint string) {
		if kept.Seen {
			found = append(found, kept.Fault(code, said, hint))
		}
	}
	centimetres := 100 * made.tall()
	near := "look near %.1f s: go slower there, or start the posture when it " +
		"has stopped, for its legs do not reach where its feet are"
	add(slide, FaultSlide, fmt.Sprintf("a foot that is down slides by %.1f cm",
		slide.Amount*centimetres), fmt.Sprintf(near, slide.Most))
	add(float, FaultFloat, fmt.Sprintf("a foot that is down is %.1f cm off the "+
		"ground", float.Amount*centimetres), fmt.Sprintf(near, float.Most))
	add(reach, FaultReach, fmt.Sprintf("a leg is %.1f cm too short for its step",
		reach.Amount*made.body.Size*100), fmt.Sprintf(near, reach.Most))
	add(fast, FaultFast, fmt.Sprintf("it goes %.1f m/s, and its quickest gait "+
		"is %.1f", fast.Amount, made.moves.Gaits[len(made.moves.Gaits)-1].Speed),
		"give the way more seconds, or write a quicker gait in its book")
	add(tight, FaultTight, fmt.Sprintf("it goes round a circle %.0f cm from its "+
		"middle, and its back bends to %.0f", centimetres/math.Max(tight.Amount,
		1e-9), tightest*centimetres), fmt.Sprintf("round the corner off near "+
		"%.1f s: less turn a second, or less speed with the same turn for longer",
		tight.Most))
	return found
}

// balls is the body's rings at a moment, in the scene.
func (made *Walk) balls(at float64) ([]way.Ball, error) {
	now, err := made.At(at)
	if err != nil {
		return nil, err
	}
	bones, err := made.drawn(now)
	if err != nil {
		return nil, err
	}
	var found []way.Ball
	for _, ring := range made.body.Rings {
		moved, err := bones.On(ring.On, ring.Right)
		if err != nil {
			return nil, err
		}
		found = append(found, way.Ball{
			At: now.Place.Out(moved.Frame.Apply(ring.At).
				Scale(made.body.Size)), Radius: ring.Radius * made.body.Size})
	}
	return found, nil
}

// Meets is what is wrong between two walkers over the time both say anything
// about: where one is in the other, and when they go in step.
func Meets(name string, one, other *Walk, otherName string) ([]Fault, error) {
	var close, step, now way.Watch
	for at := 0.; at <= math.Max(one.Ends(), other.Ends()); at += way.LookStep {
		a, b := one.course.at(at), other.course.at(at)
		apart := math.Mod(math.Abs(a.strides-b.strides), .5)
		apart = math.Min(apart, .5-apart)
		if apart < stepSlack && math.Min(a.speed, b.speed) > goesAt {
			now.Note(at, stepSlack-apart, true)
		} else {
			now = way.Watch{}
		}
		if now.Seen && now.Until-now.From > stepLong &&
			now.Until-now.From > step.Until-step.From {
			step = now
		}
		reach := one.tall() + other.tall()
		if a.place.Sub(b.place).Len() > 2*reach {
			continue
		}
		some, err := one.balls(at)
		if err != nil {
			return nil, err
		}
		others, err := other.balls(at)
		if err != nil {
			return nil, err
		}
		deep := way.Deepest(some, others)
		close.Note(at, deep, deep > way.TouchSlack)
	}
	return between(name, otherName, close, step, one.tall()), nil
}

// between is what two walkers do to one another, in words.
func between(name, otherName string, close, step way.Watch, tall float64) []Fault {
	var found []Fault
	if close.Seen {
		found = append(found, close.Fault(FaultClose, fmt.Sprintf(
			"%s and %s are through one another by %.2f m", name, otherName,
			close.Amount), fmt.Sprintf("give after a wider gap or more beside, "+
			"%.2f m, or move one way so much aside about %.1f s",
			close.Amount+roomFor*tall, close.Most)))
	}
	if step.Seen {
		found = append(found, step.Fault(FaultInStep, fmt.Sprintf(
			"%s and %s step together for %.1f s, like horses on a carousel", name,
			otherName, step.Until-step.From), "give one another seed, and "+
			"temper: step: 1.07, or another speed: no two dogs keep step"))
	}
	return found
}

// into is how deep a ball of a body is in the sill, a bar with square edges on
// the floor, and under nought by how far it is clear.
func (sill Sill) into(one way.Ball) float64 {
	bar := vec(sill.To).Sub(vec(sill.From))
	off := one.At.Sub(vec(sill.From))
	along := off.Dot(bar.Unit())
	aside := math.Abs(off.Dot(maths.YAxis.Cross(bar).Unit())) - sill.Deep/2
	above := off.Y - sill.High
	past := math.Max(-along, along-bar.Len())
	if out := maths.V(math.Max(past, 0), math.Max(aside, 0),
		math.Max(above, 0)).Len(); out > 0 {
		return one.Radius - out
	}
	return one.Radius - math.Max(aside, above)
}

// bars is every sill, and then the edge of every step.
func (made *Walk) bars() []Sill {
	return slices.Concat(made.spec.Sills, made.spec.edges())
}

// Solids is every solid the author named that the body goes through, and every
// sill or step it does not clear.
func (made *Walk) Solids() ([]Fault, error) {
	solids, sills := made.spec.ClearOf, made.bars()
	through := make([]way.Watch, len(solids)+len(sills))
	part := make([]string, len(through)) // the bone that is deepest in each
	for at := 0.; len(through) > 0 && at <= made.Ends(); at += way.LookStep {
		balls, err := made.balls(at)
		if err != nil {
			return nil, err
		}
		for ring, one := range balls {
			note := func(i int, deep float64) {
				if deep > through[i].Amount {
					part[i] = made.body.Rings[ring].On
				}
				through[i].Note(at, deep, deep > way.TouchSlack)
			}
			for i, solid := range solids {
				note(i, one.Into(vec(solid.From), vec(solid.To), solid.Radius))
			}
			for i, sill := range sills {
				note(len(solids)+i, sill.into(one))
			}
		}
	}
	return made.throughSolids(through, part), nil
}

// throughSolids is what the watches of solids and then of sills gathered, in
// words, with the part of the body that was deepest in each.
func (made *Walk) throughSolids(through []way.Watch, part []string) []Fault {
	var found []Fault
	for i, kept := range through {
		if !kept.Seen {
			continue
		}
		name, hint := "", ""
		if solids := made.spec.ClearOf; i < len(solids) {
			name = solids[i].Name
			hint = fmt.Sprintf("move its way at least %.2f m off %s about %.1f s",
				kept.Amount+roomFor*made.tall(), name, kept.Most)
		} else {
			name = made.bars()[i-len(solids)].Name
			hint = fmt.Sprintf("go over %s slower, or straight, or a tenth of a "+
				"second sooner or later: it is about %.1f s", name, kept.Most)
		}
		found = append(found, kept.Fault(FaultThrough, fmt.Sprintf(
			"its %s goes %.2f m into %s", part[i], kept.Amount, name), hint))
	}
	return found
}
