package swimming

import (
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/bioforms/way"
	"github.com/slayer-engine/scrith/maths"
)

// Gravity is what a leaping body falls under, in metres a second squared.
const Gravity = 9.81

// How an act bends the way. Each is chosen.
const (
	breathSteep  = .52 // how steeply it rises to breathe, as a slope
	breathClear  = .03 // how far its blowhole clears the water, of its length
	breathShort  = .5  // the least time from below to its breath, seconds
	breathLong   = 2.2 // the most
	breathFrom   = .06 // seconds its blowhole opens before the water is clear
	breathFor    = .42 // seconds it stays open: out, then in
	breathEdge   = .09 // seconds it takes to open or shut
	runUpShare   = 2.2 // a run up's time, of depth over the speed it leaves at
	runUpShort   = .7  // the least run up, seconds
	runUpLong    = 2.6 // the most
	sinkMore     = 1.7 // time to level out after a leap, of its run up
	settleAfter  = 1.3 // seconds to come back to its way after a leap
	leapBreath   = .10 // seconds into a leap that it breathes
	slowestWater = .4  // metres a second below which it is taken as going so
)

// flight is a leap worked out: from its middle leaving the water to its
// middle meeting it again.
type flight struct{ way.Span }

// course is a swim's way with every act laid on it, and what else the acts
// ask for, each kept by when.
type course struct {
	body    Body
	spec    Spec
	way     way.Line
	legs    walked
	flights []flight
	runs    []way.Span // the run up to each leap
	rides   []way.Span // when it is pushed and not swimming
	strokes []float64  // when it works to rise and breathe
	breaths []float64  // when its blowhole opens
	rolls   []Act
	gapes   []Act
	looks   []Act
	blinks  []Act
}

// newCourse lays the acts on the way, in the order of their moments.
func newCourse(body Body, spec Spec) *course {
	made := &course{body: body, spec: spec}
	if len(spec.Path) > 0 {
		made.way = way.Through(spec.Path)
	} else {
		made.legs = spec.walk()
		made.way = made.legs.line()
	}
	made.wander()
	if beside := spec.Beside; beside != nil {
		from, moves, had := vec(beside.At), vec(beside.Moves), made.way
		made.way = func(at float64) maths.Vec {
			return had(at).Add(from).Add(moves.Scale(at))
		}
	}
	acts := slices.Clone(spec.Acts)
	slices.SortStableFunc(acts, func(a, b Act) int {
		switch {
		case a.At < b.At:
			return -1
		case a.At > b.At:
			return 1
		}
		return 0
	})
	for _, act := range acts {
		made.lay(act)
	}
	return made
}

// lay puts one act on the way as the acts before it have left it.
func (made *course) lay(act Act) {
	switch act.Act {
	case ActRide:
		made.rides = append(made.rides,
			way.Span{From: act.At, To: act.At + or(act.For, defaultRide)})
	case ActBreathe:
		made.breathe(act.At)
	case ActLeap:
		made.leap(act.At, or(act.Height, defaultLeap))
	case ActDive:
		made.dive(act.At, or(act.For, defaultDive), or(act.Depth, defaultDeep))
	case ActRoll:
		act.For, act.Turn = or(act.For, defaultRoll), or(act.Turn, defaultTurn)
		made.rolls = append(made.rolls, act)
	case ActGape:
		act.For, act.Turn = or(act.For, defaultGape), or(act.Turn, defaultOpen)
		made.gapes = append(made.gapes, act)
	case ActLook:
		act.For = or(act.For, defaultLook)
		made.looks = append(made.looks, act)
	case ActBlink:
		act.For = or(act.For, defaultBlink)
		made.blinks = append(made.blinks, act)
	}
}

// How an animal drifts off its way: slowly across it and less up and down.
// Each is chosen.
const (
	wanderRate = .8 // how quickly it drifts, in radians a second
	wanderRise = .5 // how far up and down, of how far across
)

// wander drifts the way off itself by the animal's own temper.
func (made *course) wander() {
	far := made.spec.Temper.Wander
	if far == 0 {
		return
	}
	had, seed := made.way, made.spec.Seed
	made.way = func(at float64) maths.Vec {
		return had(at).Add(maths.V(
			far*way.Drift(seed, driftAlong, wanderRate, at),
			far*wanderRise*way.Drift(seed, driftRise, wanderRate, at),
			far*way.Drift(seed, driftAcross, wanderRate, at)))
	}
}

// through is how fast the way goes through the water at a second, level.
func (made *course) through(at float64) float64 {
	past := made.way.Speed(at).Sub(vec(made.spec.Water))
	return math.Max(math.Hypot(past.X, past.Z), slowestWater)
}

// breathe lifts the way so that the blowhole clears the water at a second.
// The blowhole is ahead of the middle, so the middle is highest a little
// after: the whole back rolls over one place.
func (made *course) breathe(at float64) {
	body, had := made.body, made.way
	ahead := body.Blowhole.Sub(body.Middle)
	fast := made.through(at)
	top := at + ahead.X/fast
	high := made.spec.Level + breathClear*body.Length - ahead.Y
	rise := high - had(top).Y
	made.breaths = append(made.breaths, at)
	if rise <= 0 {
		return
	}
	reach := swellSteep * rise / (fast * breathSteep)
	reach = math.Min(math.Max(reach, breathShort), breathLong)
	made.strokes = append(made.strokes, top-reach/2)
	made.way = func(at float64) maths.Vec {
		place := had(at)
		place.Y += (high - place.Y) * way.Swell(top, reach, at)
		return place
	}
}

// dive takes the way down to a depth and keeps it there.
func (made *course) dive(at, long, depth float64) {
	had, deep := made.way, made.spec.Level-depth
	made.way = func(now float64) maths.Vec {
		place := had(now)
		place.Y += (deep - place.Y) * way.Ease(at, at+long, now)
		return place
	}
}

// leap throws the body out of the water at a second, high enough that its
// middle rises by height, and takes it in again. In the air nothing acts on
// it but its weight.
func (made *course) leap(at, height float64) {
	had := made.way
	up := math.Sqrt(2 * Gravity * height)
	air := way.Span{From: at, To: at + 2*up/Gravity}
	from, going := had(at), had.Speed(at)
	run := runUpShare * math.Max(made.spec.Level-from.Y, 0) / up
	run = math.Min(math.Max(run, runUpShort), runUpLong)
	made.flights = append(made.flights, flight{air})
	made.runs = append(made.runs, way.Span{From: at - run, To: at})
	made.breaths = append(made.breaths, at+leapBreath)
	level := made.spec.Level
	thrown := func(now float64) maths.Vec {
		since := now - at
		place := from.Add(going.Scale(since))
		place.Y = level + up*since - Gravity*since*since/2
		return place
	}
	upward := motion{at: level, speed: up}
	downward := motion{at: level, speed: -up}
	before := heightOf(had, at-run)
	sinks := run * sinkMore
	below := heightOf(had, air.To+sinks)
	back := returning(had, thrown, air.To)
	made.way = func(now float64) maths.Vec {
		switch {
		case now <= at-run:
			return had(now)
		case now < at:
			place := had(now)
			place.Y = bridge(before, upward, run, now-at+run)
			return place
		case now <= air.To:
			return thrown(now)
		}
		place := back(now)
		if now < air.To+sinks {
			place.Y = bridge(downward, below, sinks, now-air.To)
		}
		return place
	}
}

// heightOf is a line's height at a second, and how it is changing.
func heightOf(line way.Line, at float64) motion {
	return motion{at: line(at).Y, speed: line.Speed(at).Y,
		quick: line.Quickening(at).Y}
}

// returning is the way after a leap has come down beside it: what lies
// between the two at that moment, and between their speeds, fades away.
func returning(had, thrown way.Line, at float64) way.Line {
	off := thrown(at).Sub(had(at))
	drifting := thrown.Speed(at - way.SpeedStep).Sub(had.Speed(at))
	pulled := had.Quickening(at).Scale(-1)
	fade := func(off, speed, quick, after float64) float64 {
		if after >= settleAfter {
			return 0
		}
		return bridge(motion{off, speed, quick}, motion{}, settleAfter, after)
	}
	return func(now float64) maths.Vec {
		place, after := had(now), now-at
		place.X += fade(off.X, drifting.X, pulled.X, after)
		place.Z += fade(off.Z, drifting.Z, pulled.Z, after)
		return place
	}
}

// inAir is how far the body is out of the water by leaping, nought to one.
func (made *course) inAir(at float64) float64 {
	const edge = .14 // seconds it takes its tail to feel the water go
	out := 0.
	for _, one := range made.flights {
		out = math.Max(out, one.During(at, edge))
	}
	return out
}

// riding is how far it is being pushed and not swimming, nought to one.
func (made *course) riding(at float64) float64 {
	const edge = .8 // seconds to stop beating, or to begin
	pushed := 0.
	for _, one := range made.rides {
		pushed = math.Max(pushed, one.During(at, edge))
	}
	return pushed
}

// How hard it works. One is swimming steadily. Each is chosen.
const (
	rideWork   = .07 // what is left of its beat while it is pushed
	airWork    = .12 // and in the air, where the tail still finishes a stroke
	coastWork  = .10 // and gliding between beats
	strokeWork = .55 // more, to rise and breathe while it is pushed
	runWork    = .30 // more, on the run up to a leap
	strokeFor  = .75 // seconds each side of the middle of that stroke
	coastRate  = .75 // how often it changes its mind, in radians a second
	coastEdge  = .12 // how gradually, of its mind
)

// work is how hard its tail works at a second, as a share of a steady swim.
func (made *course) work(at float64) float64 {
	pushed := made.riding(at)
	work := 1 - (1-rideWork)*pushed
	if share := made.spec.Temper.Coasts; share > 0 {
		mind := (1 + way.Drift(made.spec.Seed, driftCoast, coastRate, at)) / 2
		glide := way.Ease(1-share-coastEdge, 1-share+coastEdge, mind)
		work *= 1 - (1-coastWork)*glide
	}
	for _, stroke := range made.strokes {
		work += strokeWork * pushed * way.Swell(stroke, strokeFor, at)
	}
	for _, run := range made.runs {
		work += runWork * way.Swell((run.From+run.To)/2, run.To-run.From, at)
	}
	return work * (1 - (1-airWork)*made.inAir(at))
}

// blow is how far the blowhole is open at a second, nought to one.
func (made *course) blow(at float64) float64 {
	open := 0.
	for _, breath := range made.breaths {
		one := way.Span{From: breath - breathFrom,
			To: breath - breathFrom + breathFor}
		open = math.Max(open, one.During(at, breathEdge))
	}
	return open
}

// gape is how far the mouth is open at a second, in radians.
func (made *course) gape(at float64) float64 {
	open := 0.
	for _, act := range made.gapes {
		open += act.Turn * maths.Degree *
			way.Swell(act.At+act.For/2, act.For/2, at)
	}
	return open
}

// rollShare is how much of a roll that comes back is spent going over, and
// again coming back; the rest it holds.
const rollShare = .32

// rolled is how far the rolls asked for have turned it, in radians to its
// left. Whole turns go round and are done; any other is held and comes back.
func (made *course) rolled(at float64) float64 {
	turned := 0.
	for _, act := range made.rolls {
		over := act.Turn * maths.Degree
		if math.Mod(act.Turn, defaultTurn) == 0 {
			turned += over * way.Ease(act.At, act.At+act.For, at)
			continue
		}
		edge := rollShare * act.For
		turned += over * way.Ease(act.At, act.At+edge, at) *
			(1 - way.Ease(act.At+act.For-edge, act.At+act.For, at))
	}
	return turned
}
