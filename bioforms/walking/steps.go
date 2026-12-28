package walking

import (
	"cmp"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/bioforms/way"
	"github.com/slayer-engine/scrith/maths"
)

// Foot is one of the four, in the order they touch at a walk.
type Foot int

// The four feet.
const (
	LeftHind Foot = iota
	LeftFore
	RightHind
	RightFore
	feet
)

// String is what a foot is called.
func (foot Foot) String() string {
	return [feet]string{"left-hind", "left-fore", "right-hind",
		"right-fore"}[foot]
}

// end is nought for a fore foot and one for a hind one.
func (foot Foot) end() int {
	if foot == LeftHind || foot == RightHind {
		return 1
	}
	return 0
}

// right is whether a foot is on the right.
func (foot Foot) right() bool { return foot == RightHind || foot == RightFore }

// How feet are put down. Lengths are shares of the animal's height; chosen by
// looking at dogs of its size.
const (
	leastMove = .035 // a foot this near where it belongs is left there
	toeRoom   = .28  // before a sill, for the shin to lean out over its toes
	heelRoom  = .32  // and past it, for the shin to lean back from them
	overBy    = .06  // how far over a sill a foot goes
	slowMove  = .30  // the least a foot is lifted, of its gait's lift
	liftEarly = .85  // under one, a foot is highest before it is half way
	longStill = .6   // seconds down after which it stands and is not stepping
	settles   = .15  // seconds its toes take to lie down, and to rise, then
	firstPart = .30  // how far through its time down it has got when standing
	ahead     = 7    // how many different feet a seed can start on

	leastDown  = .5  // of its time down, that a foot has before it is lifted
	leastSwing = .6  // of its time in the air, the least it takes
	leftBehind = .36 // how far behind its place a foot is left, and no further
)

// footfall is a foot on the ground: where its toes are, which way it points,
// from when to when it is down, where that is along the way and to its right,
// how far the animal had slid by then, and where the foot was when it left.
type footfall struct {
	place, left maths.Vec
	heading     float64
	from, to    float64
	along, side float64
	slid, swung float64
}

// step puts every foot down along the way, from the rows alone: a foot is down
// for its share of each stride, and where it lands is where its joint will be
// when half of that has gone.
func (made *Walk) step() {
	sum := float64(way.Chance(made.spec.Seed, driftStart, 0) * ahead)
	sum = math.Floor(sum) / ahead
	quick := 1.
	if made.spec.Temper.Step != nil {
		quick = *made.spec.Temper.Step
	}
	for foot := range feet {
		made.prints[foot] = []footfall{made.lands(foot, -way.LeadIn, -way.LeadIn)}
	}
	for i := range made.course.rows {
		one := &made.course.rows[i]
		one.strides = sum
		gait := made.gait(one.speed, way.Second(i))
		gait.Stride /= quick
		sum += way.TableStep / gait.Stride
		for foot := range feet {
			made.lifts(foot, way.Second(i), *one, gait)
		}
	}
}

// lifts picks a foot up at a moment, if it is down and its time has come, or if
// the animal has gone on so far that it must; and writes down where it lands
// and when. One already near where it belongs is left.
func (made *Walk) lifts(foot Foot, at float64, state row, gait Gait) {
	last := &made.prints[foot][len(made.prints[foot])-1]
	share := gait.share(foot)
	stays := share * gait.Stride
	if at < last.from || made.posture(at).Slid > holdsFeet {
		return // in the air, or in a skid
	}
	round := state.strides - gait.Touch[foot]
	round -= math.Floor(round)
	behind := made.left(foot, state, gait) >= leftBehind*made.tall()
	if !behind && (round < share || at < last.from+leastDown*stays) {
		return // its time has not come, or it is only just down
	}
	if made.waits(foot, at, state, gait) {
		return
	}
	swings := (1 - share) * gait.Stride
	if round >= share {
		swings = math.Max((1-round)*gait.Stride, leastSwing*swings)
	}
	// it stays as long as the gait it lands in has it stay: setting off, that is
	// shorter than the one it was lifted in
	lands := at + swings
	next := made.lands(foot, lands, lands+made.staysAt(foot, lands)/2)
	if place := made.laid(foot, *last, at); next.place.Sub(place).Len() >
		leastMove*made.tall() {
		last.to, last.left = at, place
		made.prints[foot] = append(made.prints[foot], next)
	}
}

// left is how far behind its place a foot has been left, in metres.
func (made *Walk) left(foot Foot, state row, gait Gait) float64 {
	last := made.prints[foot][len(made.prints[foot])-1]
	return state.along + gait.Under[foot.end()]*made.tall() - last.along -
		(state.slid - last.slid)
}

// How an animal takes its feet one at a time. The second is chosen: twice what
// a foot is left behind by in the careful gait of a small dog.
const (
	carefully = .5  // how careful it must be
	goesFirst = .24 // heights: a foot this far behind goes before the others
)

// waits is whether a foot has to wait, as it does when it is careful: for
// another that is in the air, or for one that is left further behind.
func (made *Walk) waits(foot Foot, at float64, state row, gait Gait) bool {
	if made.care(at) < carefully {
		return false
	}
	behind := math.Max(made.left(foot, state, gait), goesFirst*made.tall())
	for other := range feet {
		steps := made.prints[other]
		if other != foot && (steps[len(steps)-1].from > at ||
			made.left(other, state, gait) > behind) {
			return true
		}
	}
	return false
}

// staysAt is how many seconds a foot stays down in the gait of a moment.
func (made *Walk) staysAt(foot Foot, at float64) float64 {
	gait := made.gait(made.course.at(at).speed, at)
	if quick := made.spec.Temper.Step; quick != nil {
		gait.Stride /= *quick
	}
	return gait.share(foot) * gait.Stride
}

// lands is where a foot goes down at a time, to be under its joint at the
// middle one. Each end of the animal is on the way where it will be itself, so
// the hind feet follow the fore feet round a corner. One that a sill sends
// further on is longer in the air, by the time the animal takes to be there; but
// a careful one reaches for it, and has it down before the next goes up.
func (made *Walk) lands(foot Foot, from, middle float64) footfall {
	state, care := made.course.at(middle), made.care(middle)
	gait, held := made.gait(state.speed, middle), made.posture(middle)
	end := foot.end()
	side := gait.Track[end] + held.Wide[end]
	if !foot.right() {
		side = -side
	}
	under := state.along + (gait.Under[end]+held.Step[end])*made.tall()
	along := made.edged(made.clear(under))
	if along > under && state.speed > standing {
		from += (along - under) / state.speed * (1 - care)
	}
	here := made.course.spot(along)
	place := here.place.Add(rightOf(here.heading).Scale(side * made.tall()))
	place.Y += made.floor(along)
	then := made.course.at(from)
	return footfall{place: place, left: place, heading: here.heading, from: from,
		to: math.Inf(1), along: along, side: side * made.tall(),
		slid: then.slid, swung: then.swung}
}

// clear is a place along the way moved off any sill, to the nearer side of it.
func (made *Walk) clear(along float64) float64 {
	for _, sill := range made.sills {
		before, past := sill.from-toeRoom*made.tall(), sill.to+heelRoom*made.tall()
		if along <= before || along >= past {
			continue
		}
		if along < (before+past)/2 {
			return before
		}
		return past
	}
	return along
}

// Placed is a foot at a moment: where its toes are and which way they point,
// how far round its step it is, and how long that step is.
type Placed struct {
	At      maths.Vec // metres, in the scene
	Heading float64   // radians
	// Round is from nought to one while it is down and to two in the air.
	Round float64
	Long  float64 // of the animal's height
}

// Down is whether the foot is on the ground.
func (foot Placed) Down() bool { return foot.Round <= 1 }

// round is how far through its time down a foot is. One that stands lies down,
// waits, and rises.
func (now footfall) round(at float64) float64 {
	if now.to-now.from <= longStill {
		return (at - now.from) / (now.to - now.from)
	}
	down := way.Ease(now.from, now.from+settles, at)
	if math.IsInf(now.to, 1) {
		return firstPart * down
	}
	return firstPart*down + (1-firstPart)*way.Ease(now.to-settles, now.to, at)
}

// foot is where a foot is: still where it was put, or on its way to the next
// place.
func (made *Walk) foot(which Foot, at float64) Placed {
	steps := made.prints[which]
	i := len(steps) - 1
	for i > 0 && steps[i].from > at {
		i--
	}
	now := steps[i]
	if i+1 == len(steps) || at <= now.to {
		return Placed{At: made.laid(which, now, at), Heading: now.heading,
			Round: now.round(at), Long: made.longAt(which, i, at)}
	}
	next := steps[i+1]
	share := (at - now.to) / (next.from - now.to)
	gone := goneBy(share)
	placed := Placed{At: now.left.Scale(1 - gone).Add(next.place.Scale(gone)),
		Heading: mix(now.heading, next.heading, way.Ease(0, 1, share)),
		Round:   1 + share, Long: made.long(now, next)}
	placed.At.Y += made.lift(which, now, next, share) * made.tall()
	return placed
}

// long is how long a step from one footfall to the next is, of its height.
func (made *Walk) long(from, to footfall) float64 {
	return to.place.Sub(from.left).Len() / made.tall()
}

// longAt is how long a step a foot that is down is on: from the length of the
// one that brought it to that of the one that takes it on.
func (made *Walk) longAt(which Foot, i int, at float64) float64 {
	steps := made.prints[which]
	came, goes := 0., 0.
	if i > 0 {
		came = made.long(steps[i-1], steps[i])
	}
	if i+1 == len(steps) {
		return came * (1 - way.Ease(steps[i].from, steps[i].from+longStill, at))
	}
	goes = made.long(steps[i], steps[i+1])
	from, to := steps[i].from, steps[i].to
	if to-from <= longStill {
		return mix(came, goes, way.Ease(from, to, at))
	}
	return came*(1-way.Ease(from, from+settles*2, at)) +
		goes*way.Ease(to-settles*2, to, at)
}

// lift is how high a foot is over the floor on its way from one place to the
// next: less for a short step, and enough for whatever it steps over.
func (made *Walk) lift(which Foot, now, next footfall, share float64) float64 {
	middle := (now.to + next.from) / 2
	gait := made.gait(made.course.at(middle).speed, middle)
	much := math.Min(1, slowMove+made.long(now, next))
	high := much * gait.Lift[which.end()] *
		math.Sin(math.Pi*math.Pow(share, liftEarly))
	long := next.along - now.along
	for _, sill := range made.sills {
		if now.along <= sill.from && next.along >= sill.to {
			// up before it is there, over it level, and down when it is well
			// past, for the shin comes after it
			over := sill.high/made.tall() + overBy
			past := sill.to + heelRoom*made.tall()/2
			high = math.Max(high, over*
				way.Ease(0, whenGone((sill.from-now.along)/long), share)*
				(1-way.Ease(whenGone((past-now.along)/long), 1, share)))
		}
	}
	if len(made.rises) > 0 {
		high = math.Max(high, made.overEdge(now, next, share))
	}
	return high
}

// goneBy is how much of its way a foot in the air has gone at a share of its
// time there: it leaves the ground and comes to it with no speed along it.
func goneBy(share float64) float64 {
	return share - math.Sin(2*math.Pi*share)/(2*math.Pi)
}

// whenGone is the share of its time at which a foot has gone so much of its way.
func whenGone(much float64) float64 {
	low, high := 0., 1.
	for range 24 {
		if middle := (low + high) / 2; goneBy(middle) < much {
			low = middle
		} else {
			high = middle
		}
	}
	return high
}

// Touch is a foot meeting the ground, for whoever must hear it.
type Touch struct {
	Foot Foot
	// At is the second its claws touch, and Until the one its toes leave.
	At, Until float64
	Place     maths.Vec
	// Hard is how hard it comes down, to one: by how fast it goes, against its
	// quickest gait, and no two steps the same.
	Hard float64
}

// How hard a foot comes down. Chosen: a quarter for the quietest shuffle, and
// each step up to a fifth harder or softer than its speed would have it.
const (
	softest = .25
	uneven  = .2
)

// Touches is every time a foot meets the ground from nought seconds to the end
// of what the walk says, in order. A foot that was down at nought has not
// touched.
func (made *Walk) Touches() []Touch {
	var found []Touch
	most := made.quickest()
	for foot := range feet {
		for i, one := range made.prints[foot] {
			if i == 0 || one.from < 0 || one.from > made.Ends() {
				continue
			}
			hard := softest + (1-softest-uneven)*
				made.course.at(one.from).speed/most
			hard *= 1 + uneven*(2*way.Chance(made.spec.Seed+int(foot),
				driftSteps, i)-1)
			found = append(found, Touch{Foot: foot, At: one.from, Until: one.to,
				Place: made.lifted(one.place, one.from), Hard: math.Min(1, hard)})
		}
	}
	slices.SortStableFunc(found, func(a, b Touch) int {
		return cmp.Compare(a.At, b.At)
	})
	return found
}
