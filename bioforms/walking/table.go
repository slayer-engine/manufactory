package walking

import (
	"math"
	"sort"

	"github.com/slayer-engine/manufactory/bioforms/way"
	"github.com/slayer-engine/scrith/maths"
)

// How a walk goes over the ground. Each is chosen.
const (
	standing = .05 // metres a second under which it keeps its heading
	wanderBy = 1.1 // radians a metre its wandering goes at
	hangs    = .25 // of its gap, how far one who follows hangs back
	hangRate = .8  // radians a second that comes and goes at
)

// row is a walk at one moment.
type row struct {
	place   maths.Vec // where its withers are over the floor, on its way
	heading float64   // which way the way goes there
	along   float64   // metres it has gone
	speed   float64   // metres a second
	strides float64   // how many strides it has taken
	// slid is how many of its metres it has gone on feet that do not step, and
	// swung how far its hips have gone to its right on them.
	slid, swung float64
}

// spot is a place on a way and the way it goes there.
type spot struct {
	place   maths.Vec
	heading float64
}

// course is a walk's way, kept as rows. One that goes after another has that
// one's ground, and rows of its own along it.
type course struct {
	rows   []row
	leader *course
	aside  func(along float64) float64 // metres to its right
}

// newCourse works a walk's way out, for so many seconds.
func newCourse(spec Spec, leader *course, seconds float64) *course {
	made := &course{rows: make([]row, way.Rows(seconds)), leader: leader}
	beside := 0.
	if after := spec.After; after != nil {
		beside = after.Beside
		made.trail(spec)
	} else if len(spec.Path) > 0 {
		made.path(spec)
	} else {
		made.walk(spec)
	}
	made.aside = func(along float64) float64 {
		return beside + spec.Temper.Wander*
			way.Drift(spec.Seed, driftAcross, wanderBy, along)
	}
	return made
}

// path is a way through the author's timed points. Standing, an animal faces
// the way it came; before its first step, the way it will go.
func (made *course) path(spec Spec) {
	line := way.Through(spec.Path)
	turned, moved := 0., false
	for i := range made.rows {
		one := &made.rows[i]
		one.place = line(way.Second(i))
		going := line.Speed(way.Second(i))
		one.speed = math.Hypot(going.X, going.Z)
		if one.speed > standing {
			angle := math.Atan2(-going.Z, going.X)
			if !moved {
				turned, moved = angle, true
				for j := range i {
					made.rows[j].heading = angle
				}
			}
			turned = way.NearTurn(angle, turned)
		}
		one.heading = turned
	}
	made.sum()
}

// walk is a way by legs, worked out from its start a step at a time.
func (made *course) walk(spec Spec) {
	now := row{place: vec(spec.From.At),
		heading: spec.From.Heading * maths.Degree}
	speed, turn := way.Follower{Value: spec.From.Speed}, way.Follower{}
	ends := 0.
	leg := 0
	for i := range made.rows {
		for leg < len(spec.Legs) && way.Second(i) >= ends {
			ends += spec.Legs[leg].For
			leg++
		}
		asked := spec.Legs[max(leg-1, 0)]
		if way.Second(i) < 0 {
			asked = Leg{Speed: spec.From.Speed}
		}
		speed.Follow(asked.Speed, way.TableStep)
		turn.Follow(asked.Turn*maths.Degree, way.TableStep)
		now.speed = math.Max(speed.Value, 0)
		made.rows[i] = now
		// it turns by walking: standing, it has nothing to turn on
		now.heading += turn.Value * way.TableStep *
			way.Ease(0, 2*standing, now.speed)
		now.place = now.place.Add(toward(now.heading).
			Scale(now.speed * way.TableStep))
	}
	made.moved(vec(spec.From.At))
	made.sum()
}

// moved carries the rows so that the way is at a place at nought seconds.
func (made *course) moved(start maths.Vec) {
	off := start.Sub(made.rows[int(way.LeadIn/way.TableStep)].place)
	for i := range made.rows {
		made.rows[i].place = made.rows[i].place.Add(off)
	}
}

// toward is the way a heading goes over the floor, one long.
func toward(heading float64) maths.Vec {
	return maths.V(math.Cos(heading), 0, -math.Sin(heading))
}

// rightOf is the way to the right of a heading, one long.
func rightOf(heading float64) maths.Vec {
	return maths.V(math.Sin(heading), 0, math.Cos(heading))
}

// sum adds up how far it has gone.
func (made *course) sum() {
	for i := range made.rows {
		if i > 0 {
			made.rows[i].along = made.rows[i-1].along +
				made.rows[i-1].speed*way.TableStep
		}
	}
}

// trail is how far along the leader's way one who goes after it is: where the
// leader was a little while ago, less a gap. It hangs back a little and catches
// up, and never walks backwards.
func (made *course) trail(spec Spec) {
	after, lead := spec.After, made.leader
	late := int(after.By / way.TableStep)
	for i := range made.rows {
		had := lead.rows[min(max(i-late, 0), len(lead.rows)-1)].along
		if i < late {
			// what it had gone before the table began, at the speed it began at
			had -= float64(late-i) * way.TableStep * lead.rows[0].speed
		}
		hang := hangs * after.Gap *
			(1 + way.Drift(spec.Seed, driftHang, hangRate, way.Second(i))) / 2
		made.rows[i].along = had - after.Gap - hang
		if i > 0 {
			made.rows[i].along = math.Max(made.rows[i].along,
				made.rows[i-1].along)
		}
	}
	last := len(made.rows) - 1
	for i := range made.rows {
		before, next := max(i-1, 0), min(i+1, last)
		made.rows[i].speed = (made.rows[next].along - made.rows[before].along) /
			(float64(next-before) * way.TableStep)
		here := lead.ground(made.rows[i].along)
		made.rows[i].place, made.rows[i].heading = here.place, here.heading
	}
}

// ground is the place so many metres along the way, before anything to the
// side, and straight on past either end.
func (made *course) ground(along float64) spot {
	if made.leader != nil {
		return made.leader.ground(along)
	}
	last := len(made.rows) - 1
	first, end := made.rows[0], made.rows[last]
	switch {
	case along <= first.along:
		return spot{first.place.Add(toward(first.heading).
			Scale(along - first.along)), first.heading}
	case along >= end.along:
		return spot{end.place.Add(toward(end.heading).
			Scale(along - end.along)), end.heading}
	}
	i := sort.Search(last, func(i int) bool { return made.rows[i].along > along })
	a, b := made.rows[i-1], made.rows[i]
	share := (along - a.along) / (b.along - a.along)
	return spot{a.place.Scale(1 - share).Add(b.place.Scale(share)),
		mix(a.heading, b.heading, share)}
}

// spot is the place so many metres along that the animal itself goes over.
func (made *course) spot(along float64) spot {
	const grain = .01 // metres either side its own heading is read from
	place := func(along float64) maths.Vec {
		here := made.ground(along)
		return here.place.Add(rightOf(here.heading).Scale(made.aside(along)))
	}
	here := made.ground(along)
	here.place = place(along)
	if goes := place(along + grain).Sub(place(along - grain)); goes.Len() > 0 {
		here.heading = way.NearTurn(math.Atan2(-goes.Z, goes.X), here.heading)
	}
	return here
}

// at is the walk at any moment, between two rows by how near it is to each.
func (made *course) at(moment float64) row {
	last := len(made.rows) - 1
	held := math.Min(math.Max((moment+way.LeadIn)/way.TableStep, 0),
		float64(last))
	i := min(int(held), last-1)
	a, b, t := made.rows[i], made.rows[i+1], held-float64(i)
	return row{along: mix(a.along, b.along, t), speed: mix(a.speed, b.speed, t),
		strides: mix(a.strides, b.strides, t),
		slid:    mix(a.slid, b.slid, t), swung: mix(a.swung, b.swung, t),
		heading: mix(a.heading, b.heading, t),
		place:   a.place.Scale(1 - t).Add(b.place.Scale(t))}
}

// lying is a sill as one walker meets it: from where to where along its way it
// lies, and how high.
type lying struct {
	name           string
	from, to, high float64
}

// meets is the sills of an author that lie across the way, in order along it.
func (made *course) meets(sills []Sill) []lying {
	const grain = .02 // metres between looks
	var found []lying
	first := made.rows[0].along
	last := made.rows[len(made.rows)-1].along + 1
	for _, sill := range sills {
		a, b := vec(sill.From), vec(sill.To)
		a.Y, b.Y = 0, 0
		bar := b.Sub(a)
		side := func(p maths.Vec) (across, share float64) {
			q := p.Sub(a)
			return (bar.X*q.Z - bar.Z*q.X) / bar.Len(),
				(q.X*bar.X + q.Z*bar.Z) / bar.Dot(bar)
		}
		was, _ := side(made.spot(first).place)
		for along := first + grain; along < last; along += grain {
			now, share := side(made.spot(along).place)
			// a look that falls on the line itself is a crossing too
			if was != 0 && was*now <= 0 && share >= 0 && share <= 1 {
				middle := along - grain*now/(now-was)
				found = append(found, lying{sill.Name, middle - sill.Deep/2,
					middle + sill.Deep/2, sill.High})
			}
			was = now
		}
	}
	sort.Slice(found, func(i, j int) bool { return found[i].from < found[j].from })
	return found
}
