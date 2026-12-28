package swimming

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/bioforms/way"
	"github.com/slayer-engine/scrith/maths"
)

// What can be wrong with a swim that its author cannot see in the numbers.
const (
	FaultBend    = "bends-too-far"  // a joint asked past what it gives
	FaultFall    = "does-not-fall"  // out of the water, and not falling
	FaultBeat    = "beat-unlike"    // a beat that does not fit its speed
	FaultFast    = way.FaultFast    // faster than any of its kind
	FaultClose   = way.FaultClose   // two animals in one place
	FaultThrough = way.FaultThrough // through a hull, a pole, a rock
)

// Fault is one thing wrong with a swim.
type Fault = way.Fault

// How a swim is looked over. Chosen, but for the speeds: measured dolphins
// top out between 8 and 11 metres a second, Rohr and Fish 2002.
const (
	bendSlack  = 7.0  // degrees past the joints before it is worth saying
	fallSlack  = 2.5  // metres a second squared off gravity
	outBy      = .25  // lengths its middle must be up to be out for sure
	leastBeats = .20  // the Strouhal numbers real swims lie between, with
	mostBeats  = .32  // a little room above
	worksHard  = .6   // of a steady swim, over which its beat is judged
	goesAt     = 1.0  // metres a second, under which it is not judged
	fastest    = 11.0 // metres a second
)

// Faults looks a swim over from its first second to its last.
func (made *Swim) Faults() []Fault {
	var bend, fall, fast, slowBeat, quickBeat way.Watch
	slow, quick := math.Inf(1), 0.
	for at := 0.; at <= made.Ends(); at += way.LookStep {
		now := made.At(at)
		asked := now.Asked / maths.Degree
		bend.Note(at, asked, asked > bendSlack)
		off := made.offFalling(at)
		fall.Note(at, off, off > fallSlack)
		fast.Note(at, now.Speed, now.Speed > fastest)
		if now.Work < worksHard || now.Air > 0 || now.Speed < goesAt {
			continue
		}
		number := made.beatNumber(now)
		slowBeat.Note(at, leastBeats-number, number < leastBeats)
		quickBeat.Note(at, number-mostBeats, number > mostBeats)
		slow, quick = math.Min(slow, number), math.Max(quick, number)
	}
	var found []Fault
	if bend.Seen {
		found = append(found, bend.Fault(FaultBend, fmt.Sprintf(
			"its way asks its back to bend %.0f degrees past what its joints give",
			bend.Amount), fmt.Sprintf("round the way off near %.1f s: move the "+
			"points beside it further apart in time, or make the turn wider than "+
			"half its length, %.1f m; for a leap, less height or more speed",
			bend.Most, made.body.Length/2)))
	}
	if fall.Seen {
		found = append(found, made.fallFault(fall))
	}
	if fast.Seen {
		found = append(found, fast.Fault(FaultFast, fmt.Sprintf(
			"it goes %.1f m/s through the water; the fastest measured is %.0f",
			fast.Amount, fastest), "give the way more seconds, or, beside a "+
			"boat, slow the boat; say water: if the sea goes past the scene"))
	}
	if slowBeat.Seen {
		found = append(found, slowBeat.Fault(FaultBeat, beatSaid(slow, "slowly"),
			beatHint))
	}
	if quickBeat.Seen {
		found = append(found, quickBeat.Fault(FaultBeat,
			beatSaid(quick, "quickly"), beatHint))
	}
	return found
}

// beatHint is what to do about a beat that does not fit.
const beatHint = "leave temper: beat out, or keep it between 0.8 and 1.2: the " +
	"beat follows the speed by itself"

// beatSaid says a beat does not fit, and by which number.
func beatSaid(number float64, how string) string {
	return fmt.Sprintf("its tail beats too %s for its speed: Strouhal %.2f, "+
		"where swimming whales and dolphins are %.2f to %.2f", how, number,
		leastBeats, mostBeats)
}

// beatNumber is the Strouhal number of a moment: beats times the stroke they
// would have at full work, over speed.
func (made *Swim) beatNumber(now Moment) float64 {
	quick := lazyBeat + (1-lazyBeat)*math.Min(now.Work, 1)
	idle := idleBeat * made.beatShare()
	steady := math.Sqrt(math.Max(now.Rate*now.Rate/(quick*quick)-idle*idle, 0))
	return steady * Stroke * made.body.Length / math.Max(now.Speed, slowestWater)
}

// beatShare is its beats against the usual.
func (made *Swim) beatShare() float64 {
	if beat := made.course.spec.Temper.Beat; beat != nil {
		return *beat
	}
	return 1
}

// offFalling is how far its middle is from falling freely at a moment when it
// is clear of the water, in metres a second squared; nought in the water.
func (made *Swim) offFalling(at float64) float64 {
	place := made.course.way(at)
	if place.Y < made.course.spec.Level+outBy*made.body.Length {
		return 0
	}
	return made.course.way.Quickening(at).
		Add(maths.V(0, Gravity, 0)).Len()
}

// fallFault says a body hangs in the air, and how it should get there.
func (made *Swim) fallFault(fall way.Watch) Fault {
	return fall.Fault(FaultFall, fmt.Sprintf(
		"it is above the water and not falling: off gravity by %.1f m/s2",
		fall.Amount), fmt.Sprintf("keep every point of the path under the "+
		"water near %.1f s, and write the leap as an act: "+
		"{act: leap, at: %.1f, height: 1}", fall.Most, fall.From))
}

// Meets is where two bodies are deepest in one another over the time both
// say anything about, if they ever are.
func Meets(name string, one, other *Swim, otherName string) (Fault, bool) {
	var close way.Watch
	for at := 0.; at <= math.Max(one.Ends(), other.Ends()); at += way.LookStep {
		if one.table.at(at).place.Sub(other.table.at(at).place).Len() >
			one.body.Length+other.body.Length {
			continue
		}
		deep := way.Deepest(one.Balls(at), other.Balls(at))
		close.Note(at, deep, deep > way.TouchSlack)
	}
	if !close.Seen {
		return Fault{}, false
	}
	return close.Fault(FaultClose, fmt.Sprintf("%s and %s are through one "+
		"another by %.2f m", name, otherName, close.Amount), fmt.Sprintf(
		"move one of them %.1f m aside about %.1f s, or have it pass a second "+
			"later", close.Amount+roomFor(one.body.Length), close.Most)), true
}

// roomFor is the room swimming dolphins leave one another at the least: a
// seventh of a length, chosen by eye.
func roomFor(length float64) float64 { return length / 7 }

// Solids is every solid the author named that the body goes through.
func (made *Swim) Solids() []Fault {
	var found []Fault
	for _, solid := range made.course.spec.ClearOf {
		var through way.Watch
		for at := 0.; at <= made.Ends(); at += way.LookStep {
			moved := vec(solid.Moves).Scale(at)
			from, to := vec(solid.From).Add(moved), vec(solid.To).Add(moved)
			for _, ball := range made.Balls(at) {
				deep := ball.Into(from, to, solid.Radius)
				through.Note(at, deep, deep > way.TouchSlack)
			}
		}
		if through.Seen {
			found = append(found, through.Fault(FaultThrough, fmt.Sprintf(
				"it goes %.2f m into %s", through.Amount, solid.Name),
				fmt.Sprintf("move its way at least %.2f m off %s about %.1f s",
					through.Amount+roomFor(made.body.Length), solid.Name,
					through.Most)))
		}
	}
	return found
}
