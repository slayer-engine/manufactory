package barber

import (
	"math"
	"sort"

	"github.com/slayer-engine/manufactory/bioforms/hair"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// root is one hair where it grows.
type root struct {
	site   hair.Site
	spot   spot
	inside float64 // metres inside the hairline
	thins  float64 // metres over which the hairline thins out there
	seed   uint64
}

// What a hair's chances are drawn for. Panels and streaks have a number each
// from their own first one.
const (
	drawKeep uint64 = 100 * (iota + 1)
	drawThin
	drawLong
	drawFine
	drawFineLong
	drawRoom
	drawLift
	drawStray
	drawAside
	drawWave
	drawRadius
	drawShade
	drawRoots
	drawEnds
	drawPanel
	drawStreak
	drawLock
	drawSide
	drawSeam
	drawCross
)

// draw is one of the hair's own chances, from nought to one: the same for the
// same root whatever else about the head is changed.
func (one *root) draw(number uint64) float64 {
	return noise.Hash3(one.seed+number, int64(one.site.Face),
		int64(math.Float64bits(one.site.Weights[1])),
		int64(math.Float64bits(one.site.Weights[2])))
}

// drawAt is a chance that belongs to a place.
func drawAt(seed uint64, place maths.Vec) float64 {
	return noise.Hash3(seed, int64(math.Float64bits(place.X)),
		int64(math.Float64bits(place.Y)), int64(math.Float64bits(place.Z)))
}

// way is how one hair is made to go.
type way struct {
	*root
	// side is 1 for a hair on the left of the parting and -1 on the right.
	side float64
	// most is as long as it may be, room how far off the head it lies, and
	// soft how far over the line its end is cut, in metres.
	most, room, soft float64
	// lift is how far it stands off its skin and turned how far it is combed
	// aside, in radians.
	lift, turned float64
	// stands is how far it is too short and too upright for a comb to lay it
	// down, nought to one.
	stands float64
	// stray says that it keeps to no lock.
	stray bool
}

// straight is a right angle's half turn, in degrees.
const straight = 180

// way is how the hair at a root goes, in its lock.
func (chair *chair) way(one *root, lock *lock) way {
	cut, worn, blunt := chair.cut, chair.worn, chair.cut.Blunt
	const settled = .03 // metres inside the hairline; none stray by the face
	made := way{root: one, side: -1,
		stray: one.inside > settled && one.draw(drawStray) < worn.Strays}
	if one.spot.left {
		made.side = 1
	}
	ragged := (1 - blunt) * (.35*one.draw(drawLong) + .25*lock.chance)
	made.most = cut.long(one.spot)*chair.length*(1-ragged) + chair.grown
	made.soft = (1 - blunt) * .05 * one.draw(drawLong) * (.4 + .6*lock.chance)
	const fine = 1.5 // times as far in as the edge thins out
	if one.draw(drawFine) > maths.Smooth(.001, fine*one.thins, one.inside) {
		// the hairs at the very edge are short and fine, or it is a wig
		made.most = min(made.most, mix(.007, .026, one.draw(drawFineLong)))
	}
	high := maths.Smooth(chair.Eyes-.6*chair.at.up, chair.at.crown.Y, one.site.Point.Y)
	flat := (1 - lock.pressed) * chair.closes(one.site.Point)
	made.room = .0012 + mm*cut.Body*worn.Body*flat*mix(.2, 1, high)*
		mix(.25, 1, one.draw(drawRoom))
	lift := cut.Lift * worn.Lift * flat * mix(.75, 1.25, one.draw(drawLift))
	short := 1 - maths.Smooth(bristle, 2*bristle, made.most)
	if one.spot.fringe {
		// it lies on the brow, or it stands out over the eyes like an awning,
		// unless it is too short to reach them
		lies := mix(.5, 1, short)
		made.room, lift = lies*made.room, lies*lift
	}
	aside := worn.Mess * lock.aside * (1 + lock.pressed)
	if made.stray {
		lift += 18
		aside += 60 * (one.draw(drawAside) - .5)
	}
	made.lift = min(lift, 85) * math.Pi / straight
	made.turned = aside * math.Pi / straight
	made.stands = short * maths.Smooth(leans, upright, lift)
	return made
}

// Hair stands by itself if it is no longer than a bristle, in metres, and was
// lifted between these many degrees off the scalp.
const (
	bristle        = .035
	leans, upright = 35, 60
)

// closes is how far hair may rise that grows so near the parting, or the whorl
// it runs into: less right beside it, or the two sides stand apart like a slit.
func (chair *chair) closes(place maths.Vec) float64 {
	const least, wide = .5, .02 // a share, and metres
	behind := min(0, place.Z-chair.at.whorl.Z)
	aside := place.X - chair.partingAt(place)
	if chair.parting.None {
		behind, aside = place.Z-chair.at.whorl.Z, place.X-chair.at.whorl.X
	}
	return mix(least, 1, maths.Smooth(0, wide, math.Hypot(aside, behind)))
}

// comb is the way the comb goes at a place, whose skin faces out: along the
// skin, and never off it.
func (chair *chair) comb(way *way, place, out maths.Vec) maths.Vec {
	top := maths.Smooth(.25, .75, out.Y) // of the head, and not its side
	var made maths.Vec
	if way.spot.fringe {
		made = chair.forward(way, top)
	} else {
		made = mixed(chair.beside(way, place), chair.across(way, place), top)
	}
	if off := made.Dot(out); off > 0 {
		made = made.Sub(out.Scale(off))
	}
	return made.Unit()
}

// across is the way over the top of the head: to either side of the parting,
// and behind it all round from the whorl.
func (chair *chair) across(way *way, place maths.Vec) maths.Vec {
	round := place.Sub(chair.at.whorl)
	round.Y = 0
	if chair.parting.None {
		return round.Unit()
	}
	return mixed(round.Unit(), maths.V(way.side, 0, -chair.cut.Open).Unit(),
		chair.at.ahead(place))
}

// beside is the way down the side of the head, or off the forehead to the
// temple. The locks that frame the face are not swept back with the rest.
func (chair *chair) beside(way *way, place maths.Vec) maths.Vec {
	open := chair.cut.Open * (1 - way.spot.before)
	return mixed(maths.V(0, -1, -open).Unit(), maths.V(way.side, -.3, -.15).Unit(),
		chair.onFace(way, place))
}

// onFace is how far a place is on the face, where hair that is parted is combed
// off to the side however loosely it lies and however long ago it was combed.
// Under the eyes it hangs as it likes.
func (chair *chair) onFace(way *way, place maths.Vec) float64 {
	const temple, wide = 1.0, .6 // radians round from the front
	const under = .04            // metres over which it is let go
	if chair.parting.None || way.spot.fringe {
		return 0
	}
	return (1 - over(chair.at.round(place), temple, wide)) *
		over(place.Y, chair.Eyes, under)
}

// forward is the way a fringe is combed: ahead over the top and down the
// forehead, and to either side of the middle, or across to one.
func (chair *chair) forward(way *way, top float64) maths.Vec {
	fringe := chair.cut.Fringe
	aside, falls := .9*fringe.Sweep, .8
	if fringe.Parted {
		aside, falls = math.Copysign(.55, way.site.Point.X), .75
	}
	return mixed(maths.V(aside, -falls, 0), maths.V(aside, 0, .7), top)
}

// leaves is the way a hair sets off from its skin: combed along it, and lifted.
func (chair *chair) leaves(way *way) maths.Vec {
	normal := way.site.Normal
	comb := chair.comb(way, way.site.Point, normal)
	comb = maths.Rotation(normal, way.turned).Out(comb)
	along := comb.Sub(normal.Scale(comb.Dot(normal))).Unit()
	sine, cosine := math.Sincos(way.lift)
	sets := along.Scale(cosine).Add(normal.Scale(sine)).Unit()
	// what stands in front is brushed up, or it is a shelf over the forehead
	const brushed = .75
	steep := brushed * way.stands * max(0, normal.Z)
	return mixed(sets, maths.YAxis, steep).Unit()
}

// How a hair gives in, in metres of its own length: a bristle stands, a short
// one gives a little and a long one hangs; what it was combed is forgotten by
// degrees, and at once where it hangs free of the head or comes under the chin;
// and it takes a finger's breadth or two to rise to where it lies.
const (
	stout, stiff, limp     = .20, .06, .022
	combed                 = .012
	combedFrom, combedTo   = .06, .18
	heldFrom, heldTo       = .004, .020
	neck                   = .05 // of height, about the chin
	rise                   = .035
	longStep, shortestStep = .004, .0004
	leastSteps             = 12
)

// down is the way hair falls.
var down = maths.V(0, -1, 0)

// hang lets one hair fall from its root until it is cut, and says where it
// went.
func (chair *chair) hang(way *way) trail {
	step := max(shortestStep, min(longStep, way.most/leastSteps))
	gives := mix(mix(stiff, limp, maths.Smooth(.03, .12, way.most)), stout, way.stands)
	at, heading := way.site.Point, chair.leaves(way)
	out, free := way.site.Normal, 0.0
	made := trail{at: []maths.Vec{at}, gone: []float64{0}}
	for gone := 0.0; gone < way.most; {
		held := (1 - maths.Smooth(combedFrom, combedTo, gone)) *
			(1 - maths.Smooth(heldFrom, heldTo, free)) * over(at.Y, chair.Chin, neck)
		held = max(held, chair.onFace(way, at))
		falls := down.Add(chair.parts(way, at, heading, out)).Scale(step / gives)
		combs := chair.comb(way, at, out).Scale(held * (1 - way.stands) * step / combed)
		heading = heading.Add(falls).Add(combs).Unit()
		next := at.Add(heading.Scale(step))
		off, away := chair.block.off(next)
		free = off - way.room*maths.Smooth(0, rise, gone+step)
		if free < 0 {
			// out of the skin, but never so fast that the hair has a corner
			next = next.Add(away.Scale(min(-free, .8*step)))
			heading = next.Sub(at).Unit()
		}
		if away != (maths.Vec{}) {
			out = away
		}
		gone += next.Sub(at).Len()
		at = next
		made.at, made.gone = append(made.at, at), append(made.gone, gone)
		if chair.cutHere(way, at) {
			break
		}
	}
	return made
}

// parts is the way hair that has come to lie on a shoulder slides off it: ahead
// of it or behind, as the skin there faces, and not out along it over the arm.
func (chair *chair) parts(way *way, place, heading, out maths.Vec) maths.Vec {
	const steep, lying = .3, .6   // how level the skin is, from upright
	const unlike, slides = .3, .5 // how it is chosen, and for one that it falls
	const rubs = 2                // how the skin stops it, going sideways
	lies := maths.Smooth(steep, lying, out.Y)
	if lies == 0 || place.Y > chair.Chin {
		return maths.Vec{}
	}
	off := math.Copysign(slides, out.Z+unlike*(way.draw(drawAside)-.5))
	// what falls on a slope slides down it, and this pull across it is just
	// enough that none of the slide is outward
	keeps := out.X * (off*out.Z - out.Y) / (1 - out.X*out.X)
	return maths.V(keeps-rubs*heading.X, 0, off).Scale(lies)
}

// level is how high the line is that ends are cut to at a place. Longer hair
// is longer from the crown, where most of it hangs from.
func (chair *chair) level(place maths.Vec) float64 {
	hangs := chair.at.tall + chair.cut.Line.level(chair.at.round(place))
	return chair.at.crown.Y - hangs*chair.length - chair.grown
}

// cutHere says whether a hair that has come so far is cut there.
func (chair *chair) cutHere(way *way, place maths.Vec) bool {
	if way.spot.fringe {
		// the arch goes on so many half widths out, squared, and a fringe's
		// ends are cut that much truer than the rest
		const corner, truer = 2, .4
		fringe := chair.cut.Fringe
		out := place.X / (mm * fringe.Wide)
		under := mm*(fringe.Line+fringe.Arch*min(out*out, corner)) + chair.grown
		return place.Y < chair.Brow-under+truer*way.soft
	}
	return chair.cut.Line != nil && place.Y < chair.level(place)+way.soft
}

// trail is where a hair goes: places, and how far along it each is.
type trail struct {
	at   []maths.Vec
	gone []float64
}

// long is how long the hair is.
func (on trail) long() float64 { return on.gone[len(on.gone)-1] }

// place is where the hair is so far along it. Past its end it goes on the way
// it was going.
func (on trail) place(along float64) maths.Vec {
	next := sort.SearchFloat64s(on.gone, along)
	next = max(1, min(next, len(on.gone)-1))
	from, to := on.gone[next-1], on.gone[next]
	return mixed(on.at[next-1], on.at[next], (along-from)/(to-from))
}
