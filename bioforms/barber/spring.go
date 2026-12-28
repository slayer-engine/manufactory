package barber

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Curls. Hair that is wavy goes its own way and swings from side to side on it.
// Hair that is curly goes with its lock: the lock has an axis, which springs off
// the head and gives in to its weight, and its hairs wind round that together,
// like a ribbon round a finger. No two locks wind alike.
//
// The hair is some three times as long as the axis, so a cut's length is what a
// comb would pull it out to, and it hangs far shorter.

// spring is the spiral that the hairs of one lock wind along.
type spring struct {
	axis trail
	// beside is a way square to the axis at each of its places. It goes along
	// with the axis and never turns about it.
	beside []maths.Vec
	// wide is how far the lock winds from its axis, and long how far along the
	// axis one turn goes, in metres.
	wide, long float64
	// thick and tall are half of the lock's own body, out from the axis and
	// along it, in metres.
	thick, tall float64
	// hand is 1 for a lock that winds to the left and -1 for one to the right,
	// and phase where it begins, in radians.
	hand, phase float64
}

// winds says whether the hair is worn in curls: some grows so, and somebody who
// irons it has none.
func (made style) winds() bool {
	const seen = .5 // of the texture's own wave
	return made.texture.Winds && made.worn.Wave > seen
}

// coil is how wide the curls of hair so long are, how far one turn goes, and how
// long the axis is, all in metres. The weight of long hair pulls them out. Ends
// that are cut to a line are cut as they hang, and there the axis is the length.
func (made style) coil(long float64) (wide, turn, axis float64) {
	const heavy = .2 // metres of axis whose weight doubles the length of a turn
	wide = made.texture.Wide * mm * min(1, made.worn.Wave)
	turn, axis = made.texture.Long*mm, long
	if made.cut.Line == nil {
		axis /= stretch(wide, turn)
	}
	return wide, turn * (1 + axis/heavy), axis
}

// stretch is how many times longer than its axis a spiral is.
func stretch(wide, turn float64) float64 {
	return math.Hypot(1, 2*math.Pi*wide/turn)
}

// springOf is the spiral of a hair's lock: the first hair to be cut finds it.
func (chair *chair) springOf(one *root, lock *lock) *spring {
	if lock.spring != nil {
		return lock.spring
	}
	// one lock is wider than the next, and at the nape they are all closer
	const closer = .28 // a share
	long := min(chair.longest(), chair.cut.long(one.spot)*chair.length+chair.grown)
	wide, turn, _ := chair.coil(long)
	own := (1 + chair.texture.Loose*(lock.chance-.5)) *
		(1 - closer*one.spot.low*one.spot.behind)
	made := &spring{wide: own * wide, long: own * turn,
		hand: math.Copysign(1, lock.aside), phase: lock.phase}
	made.fills(chair.worn.Lock * mm)
	way := chair.way(one, lock)
	made.lies(chair, &way, long)
	lock.spring = made
	return made
}

// fills gives the lock its body. That is as thick as the hair of a patch of skin
// so wide drawn together, however wide it winds, and no thicker than leaves its
// turns apart.
func (made *spring) fills(patch float64) {
	const (
		drawn  = .24 // half its thickness, of the patch
		oval   = 1.25
		inside = .42 // of the way to its axis, at the most
		apart  = .17 // of the way to the next turn
	)
	made.thick = min(inside*made.wide, drawn*patch)
	made.tall = min(apart*made.long, oval*drawn*patch)
}

// lies finds where the axis goes, for the hair of a way that is so long.
func (made *spring) lies(chair *chair, way *way, long float64) {
	const (
		springs = .52 // how much of it stands by itself while it is short
		short   = .04 // metres of axis that still does
		falls   = .16 // and that no longer does
		leans   = .9  // radians that one lock leans aside of its neighbour
		lifts   = .45 // and how much more or less it is lifted
	)
	way.most = long
	if chair.cut.Line == nil {
		way.most /= stretch(made.wide, made.long)
	}
	way.stands = springs * (1 - maths.Smooth(short, falls, way.most))
	way.turned += leans * way.draw(drawAside) * made.hand
	way.lift = min(math.Pi/2, max(0, way.lift+lifts*(2*way.draw(drawLift)-1)))
	way.room = max(way.room, made.wide)
	made.axis = chair.hang(way)
	made.beside = made.axis.squared()
}

// squared is a way square to a trail at each of its places, carried along it.
func (on trail) squared() []maths.Vec {
	made := make([]maths.Vec, len(on.at))
	last := maths.V(.36, .48, .8) // any way that nothing goes along by chance
	for i := range made {
		along := on.at[min(i+1, len(on.at)-1)].Sub(on.at[max(0, i-1)]).Unit()
		last = last.Sub(along.Scale(last.Dot(along))).Unit()
		made[i] = last
	}
	return made
}

// at is the axis so far along it: the place, the way it goes there, and the way
// beside it.
func (made *spring) at(along float64) (place, ahead, beside maths.Vec) {
	const step = .001 // metres
	place = made.axis.place(along)
	ahead = made.axis.place(along + step).Sub(place).Unit()
	share := along / made.axis.long() * float64(len(made.beside)-1)
	from := max(0, min(len(made.beside)-2, int(share)))
	beside = mixed(made.beside[from], made.beside[from+1], share-float64(from))
	return place, ahead, beside.Sub(ahead.Scale(beside.Dot(ahead))).Unit()
}

// wound is the places of one hair that winds with its lock, and how long the
// hair is.
func (chair *chair) wound(way *way, lock *lock, segments int) ([]maths.Vec, float64) {
	made := chair.springOf(way.root, lock)
	times, whole := stretch(made.wide, made.long), made.axis.long()
	long := way.most
	if chair.cut.Line != nil {
		const uneven = .3 // a share of the hair, where the ends are not blunt
		long = whole * times * (1 - uneven*(1-chair.cut.Blunt)*way.draw(drawLong))
	}
	places := make([]maths.Vec, segments)
	for i := range places {
		along := long / times * float64(i+1) / float64(segments)
		place := made.place(way, along, min(1, along/whole))
		const skin = .0009 // metres
		if off, away := chair.block.off(place); off < skin {
			place = place.Add(away.Scale(min(skin-off, .8*along)))
		}
		places[i] = place
	}
	return places, long
}

// place is where a hair of the lock is so far along the axis, which is such a
// share of all of it. It leaves its own root, and is in the lock's band before
// the first turn is done.
func (made *spring) place(way *way, along, share float64) maths.Vec {
	const (
		joins, begins = .85, .6  // turns until it is in the lock, and winds
		apart         = .22      // radians that hairs of a lock are out of step
		opens, slows  = .35, .12 // how much looser the ends are, and slower
		wild          = 2.6      // times all of these, for a hair astray
	)
	loose := 1.0
	if way.stray {
		loose = wild
	}
	centre, ahead, beside := made.at(along)
	across := ahead.Cross(beside).Scale(made.hand)
	turns := along / made.long * (1 - slows*share*share)
	angle := made.phase + 2*math.Pi*turns + loose*apart*(2*way.draw(drawWave)-1)
	sine, cosine := math.Sincos(angle)
	out := beside.Scale(cosine).Add(across.Scale(sine))
	open := maths.Smooth(0, begins, turns) * (1 + opens*share*share)
	off, up := way.within(turns)
	place := centre.Add(out.Scale(open * (made.wide + made.thick*loose*off))).
		Add(ahead.Scale(made.tall * loose * up))
	from := way.site.Point.Add(way.site.Normal.Scale(along))
	return mixed(from, place, maths.Smooth(0, joins, turns))
}

// within is where in its lock a hair is after so many turns, as seen where the
// lock is cut across: off to one side and up, in halves of its thickness. A lock
// has a body, round or nearly, and is no ribbon. Its hairs go round in it at a
// pace of their own, and so cross each other, and a few lie loose beside it.
func (way *way) within(turns float64) (off, up float64) {
	const (
		crosses = .12 // turns round the lock's own middle, to one of the lock
		few     = .9  // of the hairs that are in it, and the others beside
		beside  = .8  // how much farther out the loosest is
	)
	own := way.draw(drawFine)
	far := math.Sqrt(own) * (1 + beside*maths.Smooth(few, 1, own))
	sine, cosine := math.Sincos(2 * math.Pi *
		(way.draw(drawRoom) + crosses*turns*(2*way.draw(drawCross)-1)))
	return far * cosine, far * sine
}
