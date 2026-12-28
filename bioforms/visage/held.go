package visage

import (
	"math"
	"slices"
	"sync"

	"github.com/slayer-engine/scrith/maths"
)

// Held is something stiff that a mouth is closed round, as the bit of a pipe is,
// or a pencil or a straw: the lips part where it goes in, and nowhere else, and
// close on it. It is told as sections across it, from its end inside the mouth
// outward, and may be in any space, and of any length unit, where Y is about up.
//
// Rounds is the rest of the thing, that lips do not touch and hair may, as the
// bowl of a pipe. It is in the same space, and may be left out. Hairs is what is
// known of the hair round it for a whole shot, and may be left out too: then each
// moment stands alone.
type Held struct {
	Sections []HeldSection
	Rounds   []HeldRound
	Hairs    *Hairs
}

// HeldRound is a round part of a held thing, cut square at both its ends, and
// half its width.
type HeldRound struct {
	Foot, Top maths.Vec
	Thick     float64
}

// beside is a place brought out to the side of the round part, with so much room,
// if it was in it.
func (part HeldRound) beside(place maths.Vec, room float64) maths.Vec {
	along := part.Top.Sub(part.Foot)
	share := place.Sub(part.Foot).Dot(along) / along.Dot(along)
	middle := part.Foot.Add(along.Scale(share))
	off := place.Sub(middle)
	far := off.Len()
	if share < 0 || share > 1 || far == 0 || far >= part.Thick+room {
		return place
	}
	return middle.Add(off.Scale((part.Thick + room) / far))
}

// HeldSection is one section: the middle of it, the way along its flat, and half
// its width and half its thickness. It is a squared ellipse.
type HeldSection struct {
	Middle, Side maths.Vec
	Wide, High   float64
}

// heldSquare is how squared a section is: two is an ellipse.
const heldSquare = 2.4

// heldAt is a held thing beside one place, as an upright cut across it there: how
// far out along it the cut is, how far aside in the cut the place is, how high the
// middle of the thing stands under or over it, and half its width and thickness.
type heldAt struct {
	out, aside, middle, wide, high float64
}

// ways are the way out along a held thing and the way across it, both level, and
// where it begins.
func (held *Held) ways() (from, out, across maths.Vec) {
	from = held.Sections[0].Middle
	out = held.Sections[len(held.Sections)-1].Middle.Sub(from)
	out.Y = 0
	out = out.Unit()
	return from, out, maths.V(out.Z, 0, -out.X)
}

// beside is the held thing beside a place. Past either end it goes on as it was.
func (held *Held) beside(place maths.Vec) heldAt {
	from, out, across := held.ways()
	return held.sectionAt(place, from, out, across, place.Sub(from).Dot(out))
}

// sectionAt interpolates the stem at a known distance along its axis.
func (held *Held) sectionAt(place, from, out, across maths.Vec, far float64) heldAt {
	next := 1
	for next < len(held.Sections)-1 && held.Sections[next].Middle.Sub(from).Dot(out) < far {
		next++
	}
	a, b := held.Sections[next-1], held.Sections[next]
	begins := a.Middle.Sub(from).Dot(out)
	long := b.Middle.Sub(from).Dot(out) - begins
	along := (far - begins) / long
	kept := max(0, min(1, along))
	middle := mixed(a.Middle, b.Middle, along)
	steep := (b.Middle.Y - a.Middle.Y) / long
	aside := place.Sub(middle).Dot(across)
	lean := a.Side.Y / a.Side.Dot(across)
	return heldAt{out: far, aside: aside, middle: middle.Y + lean*aside,
		wide: mix(a.Wide, b.Wide, kept),
		high: mix(a.High, b.High, kept) * math.Hypot(1, steep)}
}

// thick is half how thick the thing is, aside from its middle, with so much room
// left round it, and nought past its edge.
func (at heldAt) thick(aside, room float64) float64 {
	share := math.Abs(aside) / (at.wide + room)
	if share >= 1 {
		return 0
	}
	return (at.high + room) * math.Pow(1-math.Pow(share, heldSquare), 1/heldSquare)
}

// Round is where a hair that was going from one place to another goes instead,
// so as to lie over the held thing or hang under it, and not go through. It keeps
// so much room.
func (held *Held) Round(from, to maths.Vec, room float64) maths.Vec {
	to = held.past(from, to, room)
	for _, part := range held.Rounds {
		to = part.beside(to, room)
	}
	return to
}

// past is Round for the part that lips close on.
func (held *Held) past(from, to maths.Vec, room float64) maths.Vec {
	origin, out, across := held.ways()
	far := to.Sub(origin).Dot(out)
	if far < 0 || far > held.Sections[len(held.Sections)-1].Middle.Sub(origin).Dot(out) {
		return to
	}
	at := held.sectionAt(to, origin, out, across, far)
	thick := at.thick(at.aside, room)
	if thick == 0 {
		return to
	}
	before := held.sectionAt(from, origin, out, across, from.Sub(origin).Dot(out))
	high, was := to.Y-at.middle, from.Y-before.middle
	if math.Abs(before.aside) >= before.wide+room {
		if math.Abs(high) < thick { // it came from beside it, and stays there
			edge := math.Copysign(at.wide+room, before.aside)
			to = to.Add(across.Scale(edge - at.aside))
		}
		return to
	}
	if was > 0 {
		to.Y = at.middle + max(high, thick)
	} else {
		to.Y = at.middle + min(high, -thick)
	}
	return to
}

// Holding is the same head with its lips closed round something, which is told in
// the head's own millimetres. Nothing is held where that is nil.
func (head *Head) Holding(held *Held) *Head {
	made := *head
	made.held = held
	return &made
}

// lipSkin is what is known of the mouth on a skin so finely divided: the points
// that go with the lips, how much each does, which lip it is of, from one on the
// upper to minus one on the lower and nought at the corners, and the two lines
// where the lips meet, from the left corner to the right.
type lipSkin struct {
	near      []int
	goes, lip []float64
	top, low  []int
}

// lipSkins are kept once found, for each number of times the net is divided.
var lipSkins [Finest + 1]struct {
	once sync.Once
	made *lipSkin
	err  error
}

// Where on the net the lips are: the ring where they meet, the last ring that
// goes with them, and the rows and columns of the grid about the mouth that do.
// The corners are in cornerRow.
const (
	meetRing, lastLipRing   = 6, 8
	firstLipRow, lastLipRow = 16, 27
	lipColumns              = 9
	cornerRow               = 19
	onLine                  = 1e-4
	offLine                 = -9 // a ring's number where there is none
)

// lipOf is which lip a spot is of, its ring, and whether it goes with the lips.
func lipOf(spot Spot) maths.Vec {
	if spot.Part == "mouth" {
		goes := 1.0
		if spot.Ring > lastLipRing {
			goes = 0
		}
		return maths.V(signOf(math.Round(1e6*math.Sin(spot.Turn))), float64(spot.Ring), goes)
	}
	if spot.Part != "" || spot.Row < firstLipRow || spot.Row > lastLipRow ||
		max(spot.Column, -spot.Column) > lipColumns {
		return maths.V(0, offLine, 0)
	}
	return maths.V(signOf(float64(cornerRow-spot.Row)), 0, 1)
}

// findLips is a lipSkin, found.
func findLips(levels int) (*lipSkin, error) {
	known, err := Over(levels, lipOf)
	if err != nil {
		return nil, err
	}
	turns, err := Over(levels, func(spot Spot) maths.Vec {
		if spot.Part != "mouth" {
			return maths.Vec{}
		}
		return maths.V(math.Cos(spot.Turn), math.Sin(spot.Turn), 0)
	})
	if err != nil {
		return nil, err
	}
	made := &lipSkin{}
	for point, at := range known {
		if at.Z > onLine {
			made.near = append(made.near, point)
			made.goes = append(made.goes, min(1, at.Z))
			made.lip = append(made.lip, max(-1, min(1, at.X)))
		}
		if math.Abs(at.Y-meetRing) < onLine {
			if turns[point].Y > -onLine {
				made.top = append(made.top, point)
			}
			if turns[point].Y < onLine {
				made.low = append(made.low, point)
			}
		}
	}
	for _, line := range [][]int{made.top, made.low} {
		slices.SortFunc(line, func(a, b int) int {
			if turns[a].X > turns[b].X {
				return -1
			}
			return 1
		})
	}
	return made, nil
}

// line is how high a line of points runs at so far across the face, and at its
// ends beyond them. It runs from the left to the right.
func line(places []maths.Vec, across float64) float64 {
	for i, to := range places {
		if across < to.X {
			continue
		}
		if i == 0 {
			return to.Y
		}
		from := places[i-1]
		return mix(from.Y, to.Y, (across-from.X)/(to.X-from.X))
	}
	return places[len(places)-1].Y
}

// How lips close on a thing, in millimetres, by eye. The upper goes over it and
// the lower is pressed down and a little out under it; each gives way less and
// less so far off, and beside the thing they come together again in heldBeside.
const (
	heldRoom, heldUnder = .12, .32 // the lower lip is pressed, and bulges
	heldBeside          = 4.0
	heldFlat            = .72 // of its width, where the lips are full on it
	// the lower lip is squeezed between the thing and the chin: were it to go down
	// whole, it would hang there like a piece beside itself
	upperGives, lowerGives = 15.0, 9.5
	lowerOut               = .5
	heldInside, heldFull   = -6.0, 2.0 // out from its end: where lips begin to go by it
)

// hold closes the lips of a skin so finely divided on what is held.
func (head *Head) hold(points []maths.Vec, levels int) error {
	held := head.held
	if held == nil {
		return nil
	}
	kept := &lipSkins[levels]
	kept.once.Do(func() { kept.made, kept.err = findLips(levels) })
	if kept.err != nil {
		return kept.err
	}
	lips := kept.made
	at := func(line []int) []maths.Vec {
		places := make([]maths.Vec, len(line))
		for i, point := range line {
			places[i] = points[point]
		}
		return places
	}
	top, low := at(lips.top), at(lips.low)
	_, out, _ := held.ways()
	for i, point := range lips.near {
		place, lip := points[point], lips.lip[i]
		here := held.beside(place)
		share := lips.goes[i] * maths.Smooth(heldInside, heldFull, here.out) *
			(1 - maths.Smooth(heldFlat*here.wide, here.wide+heldBeside, math.Abs(here.aside)))
		if share <= 0 {
			continue
		}
		over, under := line(top, place.X), line(low, place.X)
		upper, lower := max(0, lip), max(0, -lip)
		lifts := upper * (1 - maths.Smooth(1, upperGives, place.Y-over))
		drops := lower * (1 - maths.Smooth(0, lowerGives, under-place.Y))
		by := lifts*(here.middle+here.high+heldRoom-over) +
			drops*(here.middle-here.high-heldUnder-under) +
			(1-upper-lower)*(here.middle-.5*(over+under))
		place.Y += share * by
		place = place.Add(out.Scale(lowerOut * share * drops))
		points[point] = held.off(place, lip)
	}
	return nil
}

// off is a place of a lip, brought off the held thing if it was in it.
func (held *Held) off(place maths.Vec, lip float64) maths.Vec {
	at := held.beside(place)
	over, under := at.thick(at.aside, heldRoom), at.thick(at.aside, heldUnder)
	if at.out < heldInside || under == 0 {
		return place
	}
	if lip >= 0 {
		place.Y = max(place.Y, at.middle+over)
	} else {
		place.Y = min(place.Y, at.middle-under)
	}
	return place
}
