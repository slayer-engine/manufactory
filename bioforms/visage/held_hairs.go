package visage

import (
	"math"
	"sync"

	"github.com/slayer-engine/scrith/maths"
)

// Hairs is how the hair round a held thing goes past it for the whole of a shot.
// A hair that lies near the middle of the thing may be nearer one side of it in one
// frame and the other side in the next, and to be brought out to the nearer side
// each time it would jump across. So the shot is looked through first, moment by
// moment, and the few hairs that the thing goes through are left out of all of it.
//
// Hairs close to the lips are not judged: they lie over the thing or hang under it
// by where they grow, and do not change.
type Hairs struct {
	lock    sync.Mutex
	settled bool
	moment  int
	notes   map[maths.Vec]hairNote
}

// hairNote is what has been seen of one hair: how it lay at the last moment it was
// seen and at the one before, whether the thing goes through it, and whether it
// touches the thing near the lips.
type hairNote struct {
	moment        int
	now, was      heldNear
	through, lips bool
}

// heldNear is where a place is about the nearest part of a held thing: which part,
// how far out as a share of the way to that part's surface, the way there from the
// part's middle, whether it is near the lips, and the place brought out of it.
type heldNear struct {
	part  int
	share float64
	off   maths.Vec
	lips  bool
	out   maths.Vec
}

// How a hair is judged, in shares of the way from the middle of the thing to its
// surface, all picked by trial: how near a hair is watched, how near it touches, how
// near its middle a hair may lie and still be brought out, and how near a hair that
// was brought out may cut the corner between two of its joints.
const (
	hairWatched = 4
	hairTouches = 1.5
	hairLeast   = .55
	hairClear   = .95
	// hairLips is the share of the stem, from its end in the mouth, that is near the
	// lips.
	hairLips = .5
	// hairLooks is how many places along a hair, from one joint to the next, are
	// looked at.
	hairLooks = 6
)

// roundSquare is how squared the shape is that hair is brought out to about a round
// part, and roundSpare how much larger it is than the part, to have all of the part
// inside it, its rims too.
const roundSquare = 24

var roundSpare = math.Pow(2, 1./roundSquare)

// NewHairs begins to look through a shot.
func NewHairs() *Hairs { return &Hairs{moment: 1, notes: map[maths.Vec]hairNote{}} }

// Next ends one moment of the shot: a hair that has gone too near the middle of the
// thing since the moment before, or past it to the other side, is one that the thing
// goes through.
func (hairs *Hairs) Next() {
	for root, one := range hairs.notes {
		if one.moment == hairs.moment && one.between() < hairLeast {
			one.through = true
			hairs.notes[root] = one
		}
	}
	hairs.moment++
}

// between is how near a hair came to the middle of the thing on its way from the
// moment before to this one, had it gone straight.
func (one hairNote) between() float64 {
	way := one.now.off.Sub(one.was.off)
	if one.now.part != one.was.part || way == (maths.Vec{}) {
		return one.now.share
	}
	when := max(0, min(1, -one.was.off.Dot(way)/way.Dot(way)))
	return one.now.share * mixed(one.was.off, one.now.off, when).Len() / one.now.off.Len()
}

// Settle ends the looking.
func (hairs *Hairs) Settle() { hairs.settled = true }

// LeftOut is how many hairs the thing goes through.
func (hairs *Hairs) LeftOut() int {
	count := 0
	for _, one := range hairs.notes {
		if one.through && !one.lips {
			count++
		}
	}
	return count
}

// note keeps what was seen of a hair at this moment.
func (hairs *Hairs) note(root maths.Vec, near heldNear, through bool) {
	hairs.lock.Lock()
	defer hairs.lock.Unlock()
	one, seen := hairs.notes[root]
	if one.moment != hairs.moment {
		one.was = heldNear{part: -1}
		if seen && one.moment == hairs.moment-1 {
			one.was = one.now
		}
		one.moment, one.now = hairs.moment, heldNear{share: math.Inf(1)}
	}
	if near.share < one.now.share {
		one.now = near
	}
	one.through = one.through || through
	one.lips = one.lips || near.lips && near.share < hairTouches
	hairs.notes[root] = one
}

// Strand is how one hair, known by where it grows at rest, goes past the held thing,
// and whether it is there at all. While a shot is looked through, every hair is left
// as it was and only noted.
func (held *Held) Strand(root maths.Vec) (func(from, to maths.Vec, room float64) maths.Vec, bool) {
	if held.Hairs == nil {
		return held.Round, true
	}
	if !held.Hairs.settled {
		return held.noting(root), true
	}
	one, found := held.Hairs.notes[root]
	if !found || one.lips {
		return held.Round, true
	}
	return held.aside, !one.through
}

// noting follows one hair from joint to joint, and notes how near it comes to the
// held thing, and whether it would still cut into it after it was brought out.
func (held *Held) noting(root maths.Vec) func(from, to maths.Vec, room float64) maths.Vec {
	var last maths.Vec
	begun := false
	return func(from, to maths.Vec, room float64) maths.Vec {
		if !begun {
			last, begun = from, true
		}
		next := held.aside(from, to, room)
		least, clear := heldNear{share: math.Inf(1)}, math.Inf(1)
		for i := 1; i <= hairLooks; i++ {
			share := float64(i) / hairLooks
			if near := held.near(mixed(from, to, share), room); near.share < least.share {
				least = near
			}
			clear = min(clear, held.near(mixed(last, next, share), 0).share)
		}
		last = next
		if least.share < hairWatched || clear < hairClear {
			held.Hairs.note(root, least, least.share < hairLeast || clear < hairClear)
		}
		return to
	}
}

// aside is where a hair goes instead of a place in the held thing: straight out from
// the middle of it, to its surface, with so much room. A place that moves a little is
// brought out to a place that has moved a little, but for the very middle.
func (held *Held) aside(_, to maths.Vec, room float64) maths.Vec {
	to = held.nearStem(to, room).out
	for _, part := range held.Rounds {
		to = part.near(to, room).out
	}
	return to
}

// near is where a place is about the part of the held thing that it is nearest.
func (held *Held) near(place maths.Vec, room float64) heldNear {
	best := held.nearStem(place, room)
	for i, part := range held.Rounds {
		if near := part.near(place, room); near.share < best.share {
			near.part = i + 1
			best = near
		}
	}
	return best
}

// nearStem is where a place is about the part that lips close on. Past the ends of
// it there is nothing to be near.
func (held *Held) nearStem(place maths.Vec, room float64) heldNear {
	from, out, across := held.ways()
	far := place.Sub(from).Dot(out)
	last := held.Sections[len(held.Sections)-1].Middle.Sub(from).Dot(out)
	if far < 0 || far > last {
		return heldNear{share: math.Inf(1), out: place}
	}
	at := held.sectionAt(place, from, out, across, far)
	high := place.Y - at.middle
	share := math.Pow(math.Pow(math.Abs(at.aside)/(at.wide+room), heldSquare)+
		math.Pow(math.Abs(high)/(at.high+room), heldSquare), 1/heldSquare)
	off := across.Scale(at.aside).Add(maths.YAxis.Scale(high))
	near := heldNear{share: share, off: off, lips: at.out < hairLips*last, out: place}
	if share > 0 && share < 1 {
		near.out = place.Add(off.Scale(1/share - 1))
	}
	return near
}

// near is where a place is about a round part.
func (part HeldRound) near(place maths.Vec, room float64) heldNear {
	middle, along := mixed(part.Foot, part.Top, .5), part.Top.Sub(part.Foot)
	long := along.Len()
	along = along.Unit()
	off := place.Sub(middle)
	run := off.Dot(along)
	wide := off.Sub(along.Scale(run)).Len() / (roundSpare*part.Thick + room)
	share := math.Pow(math.Pow(wide, roundSquare)+
		math.Pow(math.Abs(run)/(roundSpare*long/2+room), roundSquare), 1./roundSquare)
	near := heldNear{share: share, off: off, out: place}
	if share > 0 && share < 1 {
		near.out = middle.Add(off.Scale(1 / share))
	}
	return near
}
