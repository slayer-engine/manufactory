package larder

import (
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// What hangs from a deckhead: ham, bacon and sausage on a hook, onions in a
// net, and the netting that holds a stack in a seaway.

// along reads a line of [share, value] at a share, curved from place to place.
func along(line [][2]float64, share float64) float64 {
	last, i := len(line)-1, 0
	for i < last-1 && share > line[i+1][0] {
		i++
	}
	a, b := line[i], line[i+1]
	return geometry.CatmullRom(line[max(i-1, 0)][1], a[1], b[1],
		line[min(i+2, last)][1], (share-a[0])/(b[0]-a[0]))
}

// hamLine is how thick a leg is from its butt to its shank, as shares.
var hamLine = [][2]float64{{0, 0}, {.03, .52}, {.12, .84}, {.32, 1},
	{.52, .86}, {.70, .53}, {.84, .31}, {.92, .29}, {.965, .31}, {.99, .22},
	{1, 0}}

// ham is a cured leg, its shank up, trimmed flat to plus z where the lean
// shows. Bend is how far its shank stands to one side, as a share.
func ham(one piece) Spot {
	const fine, trimmed, backed = 2.2, .62, .85
	return func(u, v float64) maths.Vec {
		sine, cosine := math.Sincos(fullTurn * u)
		out := max(along(hamLine, v), 0) * (1 + one.Rough*
			uneven(one.seed, maths.V(cosine, 2*v, sine), fine))
		deep := backed * sine
		if sine > 0 {
			deep = trimmed * (1 - math.Pow(1-sine, 2.4))
		}
		return one.sized(maths.V(out*cosine+one.Bend*(v*v-.3), 2*v-1,
			out*deep))
	}
}

// flitch is a side of bacon: a slab with its rind behind. Bend is how far its
// edges curl forward.
func flitch(one piece) Spot {
	const square, blunt, close, fine = .30, 12, .35, 2.0
	return func(u, v float64) maths.Vec {
		sine, cosine := math.Sincos(fullTurn * u)
		y := 2*v - 1
		out := math.Pow(1-math.Pow(math.Abs(y), blunt), close)
		x, z := squarer(cosine, square), squarer(sine, square)
		wave := one.Rough * uneven(one.seed, maths.V(x, y, 0), fine)
		return one.sized(maths.V(x*out*(1+.4*wave), y,
			z*out*(1+wave)+one.Bend*(x*x+.3*y*y)))
	}
}

// How a sausage is tied: so many times round, and how wide the string is as a
// share of the way between two.
const (
	salamiTies  = 6
	salamiTwine = .055
)

// salami is a dry sausage in its string. Rough is how far it stands out
// between one tie and the next.
func salami(one piece) Spot {
	const blunt, close, fine, twine = 9, .42, 2.4, .035
	return func(u, v float64) maths.Vec {
		sine, cosine := math.Sincos(fullTurn * u)
		y := 2*v - 1
		out := math.Pow(1-math.Pow(math.Abs(y), blunt), close)
		tied := v*salamiTies - math.Floor(v*salamiTies) - .5
		out *= 1 - one.Rough*4*tied*tied + .10*
			uneven(one.seed, maths.V(cosine, 3*v, sine), fine)
		out += twine * onString(u, v)
		return one.sized(maths.V(out*cosine, y, out*sine))
	}
}

// onString is one where the string is: round it, and twice along it.
func onString(u, v float64) float64 {
	const thin = .011
	round := v*salamiTies - math.Round(v*salamiTies)
	long := 2*u - math.Round(2*u)
	ring := math.Exp(-round * round / (salamiTwine * salamiTwine))
	return max(ring, math.Exp(-long*long/(4*thin*thin)))
}

// egg stands on its blunt end.
func egg(one piece) Spot {
	const pointed = .15
	return func(u, v float64) maths.Vec {
		at := globe(u, v)
		thin := 1 - pointed*at.Y
		return one.sized(maths.V(at.X*thin, at.Y, at.Z*thin))
	}
}

// bulb is an onion or a lemon: a ball drawn up to a neck. Bend is how far the
// neck stands, as a share of half its height.
func bulb(one piece) Spot {
	const wide, fine = .24, 1.6
	return func(u, v float64) maths.Vec {
		at := globe(u, v)
		neck := math.Hypot(at.X, at.Z) / wide
		grown := 1 + one.Rough*uneven(one.seed, at, fine)
		at.Y += one.Bend * maths.Smooth(0, 1, at.Y) * math.Exp(-neck*neck)
		return one.sized(at).Scale(grown)
	}
}

// legged is a ham's colour: rind, and at the front the lean with its fat round
// it.
func (paint *Paint) legged(at spotOn) maths.Light {
	const low, high, middle, edge = .10, .56, .74, .05
	wander := .07 * paint.noisy(at, 2, 3)
	inside := min(at.v-low, high-at.v)/2 + wander
	face := min(inside, (at.sine-middle)*.5+wander)
	fat := maths.Smooth(0, .3*edge, face)
	lean := maths.Smooth(edge, 1.5*edge, face+.4*wander)
	rind := paint.mottled(at)
	return mixed(mixed(rind, paint.second(), fat), paint.third(), lean)
}

// streaked is a flitch's colour: its rind behind, and at the front lean and
// fat lying along it.
func (paint *Paint) streaked(at spotOn) maths.Light {
	const streaks, edge = 7.5, .22
	if at.sine < .12 {
		return paint.first()
	}
	lies := math.Sin(streaks*at.off + 2.2*paint.noisy(at, .8, 1))
	return mixed(paint.third(), paint.second(),
		maths.Smooth(-edge, edge, lies+.35))
}

// bloomed is a sausage's colour: its white mould over the red, and string.
func (paint *Paint) bloomed(at spotOn) maths.Light {
	skin := mixed(paint.first(), paint.second(),
		maths.Smooth(-.30, .30, paint.noisy(at, 2.4, 1)))
	return mixed(skin, paint.third(), maths.Smooth(.3, .6,
		onString(at.u, at.v)))
}

// shelled is an egg's colour: between the first and the second by which it
// is, with freckles of the third.
func (paint *Paint) shelled(at spotOn) maths.Light {
	const most, freckle = .35, .30
	which := math.Mod(at.piece*.618034, 1)
	return mixed(mixed(paint.first(), paint.second(), which), paint.third(),
		most*maths.Smooth(freckle, 1.4*freckle, paint.noisy(at, 9, 1)))
}

// racked stands pieces in rows on the floor of a flat room, each in its own
// place, as many as go.
func racked(cell Cell, bit Bit, seed uint64) []resting {
	const apart, lean = 1.16, .06
	pitch := apart * bit.Size[0]
	across := max(1, int(2*cell.Half[0]/pitch))
	deep := max(1, int(2*cell.Half[1]/pitch))
	all := make([]resting, min(bit.Count, across*deep))
	for i := range all {
		one, drawn := bit.one(seed, i)
		x := float64(i%across) - float64(across-1)/2
		z := float64(i/across) - float64(deep-1)/2
		all[i] = resting{one, maths.V(x*2*cell.Half[0]/float64(across),
			cell.Floor+one.half.Y+pressGap,
			z*2*cell.Half[1]/float64(deep)),
			maths.Rotation(maths.XAxis, lean*drawn.either()).
				Then(maths.Rotation(maths.YAxis, fullTurn*drawn.next()))}
	}
	return all
}

// hung hangs pieces from the top of a room, one straight down and more in a
// bunch.
func hung(cell Cell, bit Bit, seed uint64) []resting {
	const snug, turned, lean = 1.05, .35, .035
	out := 0.0
	if bit.Count > 1 {
		out = snug * bit.Size[0] / 2 / math.Sin(math.Pi/float64(bit.Count))
	}
	all := make([]resting, bit.Count)
	for i := range all {
		one, drawn := bit.one(seed, i)
		sine, cosine := math.Sincos(fullTurn * float64(i) /
			float64(bit.Count))
		all[i] = resting{one, maths.V(out*sine, cell.Level-one.half.Y-
			pressGap, out*cosine),
			maths.Rotation(maths.YAxis, turned*drawn.either()).
				Then(maths.Rotation(maths.ZAxis, lean*drawn.either()))}
	}
	return all
}

// How a hook is bent, in metres under the place it hangs from.
const (
	hookRound = .014 // each of its two turns
	hookWire  = .0032
	hookLong  = .085
	hookDrop  = .125 // to the top of what hangs on it
)

// hooked is a steel hook over a rail, and string from it to each place.
func (on *bench) hooked(to ...maths.Vec) {
	const pieces, past = 18, 1.25
	var line []maths.Vec
	for i := range pieces + 1 { // over the rail, from its far side
		sine, cosine := math.Sincos(math.Pi * past * (1 -
			float64(i)/pieces))
		line = append(line, maths.V(hookRound*cosine, hookRound*sine, 0))
	}
	for i := range pieces + 1 { // and under what hangs on it
		sine, cosine := math.Sincos(math.Pi * past * float64(i) / pieces)
		line = append(line, maths.V(hookRound*cosine,
			hookRound-hookLong-hookRound*sine, 0))
	}
	steel := &Skin{}
	steel.Cord(line, hookWire, 12, 0, nil)
	on.put(steel, Edged, &thing.Material{Name: "meat hook",
		Colour: maths.RGB(.20, .19, .18), Gloss: .8, Index: 2.2, Satin: .35})
	const thick, into = .0016, .012
	twine := &Skin{}
	from := maths.V(0, -hookLong+hookWire, 0)
	for i, end := range to {
		twine.Cord([]maths.Vec{from, from.Add(end).Scale(.5), end,
			end.Add(maths.V(0, -into, 0))}, thick, 8, float64(i), nil)
	}
	on.put(twine, Edged, twined("butcher's string", paleTwine))
}

// hanging is what hangs from a hook: one piece or a bunch.
func (ware Ware) hanging(on *bench, form wareForm) {
	high := form.high()
	cell := RoundCell(-high, -hookDrop, func(float64) float64 {
		return form.Size[0]
	})
	var tops []maths.Vec
	for i, bit := range on.inside.Bits {
		for _, lies := range hung(cell, bit, on.seed+uint64(i)*rowApart) {
			tops = append(tops, lies.at.Add(lies.turn.Out(
				maths.V(0, .97*lies.one.half.Y, 0))))
		}
	}
	on.hooked(tops...)
	on.pieces(ware.Holds, cell)
}

// netLine is how wide a full net is from its foot to where it is gathered, as
// shares.
var netLine = [][2]float64{{0, .14}, {.05, .42}, {.18, .84}, {.38, 1},
	{.60, .94}, {.78, .62}, {.90, .22}, {1, .07}}

// How a net is knotted.
const (
	netCord   = .0013
	netCords  = 13 // each way round
	netPlaces = 72 // along each
	netFull   = .74
)

// netted is onions in a net on a hook. The net lies on the onions.
func (ware Ware) netted(on *bench, form wareForm) {
	high := form.high()
	wide := func(y float64) float64 {
		share := (y + high) / (high - hookDrop)
		return form.Size[0] * along(netLine, min(max(share, 0), 1))
	}
	low, foot := .02*high, 3*netCord-high
	cell := RoundCell(low-high, -high+netFull*(high-hookDrop), wide)
	var held []resting
	for i, bit := range on.inside.Bits {
		held = append(held, settled(cell, bit,
			on.seed+uint64(i)*rowApart)...)
	}
	on.hooked(maths.V(0, -hookDrop, 0))
	on.pieces(ware.Holds, cell)
	skin := &Skin{}
	for i := range 2 * netCords {
		hand := float64(1 - 2*(i%2))
		places := make([]maths.Vec, netPlaces+1)
		for k := range places {
			share := float64(k) / netPlaces
			sine, cosine := math.Sincos(fullTurn * (float64(i/2)/netCords +
				hand*.8*share))
			y := foot + share*(-hookDrop-foot)
			way := maths.V(cosine, 0, sine)
			places[k] = way.Scale(leaningOn(held, way, y, wide(y))).
				Add(maths.V(0, y, 0))
		}
		skin.Cord(drawnTight(places), netCord, 6, float64(i), nil)
	}
	on.put(skin, Edged, twined("onion net", tarredTwine))
}

// leaningOn is how far out a net is at a height and a way round: on whatever
// is behind it, and in where there is nothing.
func leaningOn(held []resting, way maths.Vec, y, wide float64) float64 {
	const slack, soft = .62, .92
	out := slack * wide
	for _, lies := range held {
		round := lies.one.reach() / soft
		off := maths.V(lies.at.X, lies.at.Y-y, lies.at.Z)
		toward := off.Dot(way)
		if left := round*round - off.Dot(off) + toward*toward; left > 0 {
			out = max(out, toward+math.Sqrt(left))
		}
	}
	return out + netCord
}

// drawnTight is a line pulled out over its own hollows.
func drawnTight(places []maths.Vec) []maths.Vec {
	const pulls = 6
	for range pulls {
		for i := 1; i < len(places)-1; i++ {
			across := places[i-1].Add(places[i+1]).Scale(.5)
			own, over := places[i], math.Hypot(across.X, across.Z)
			if over > math.Hypot(own.X, own.Z) {
				places[i] = maths.V(across.X, own.Y, across.Z)
			}
		}
	}
	return places
}

// netRope is half the thickness of the rope round a cargo net's edge, in
// metres.
const netRope = .0075

// netting is a cargo net before a stack, roped round its edge, its foot at
// nought. Its size's second is how far it bellies out, and its third how wide
// a mesh is.
func (ware Ware) netting(on *bench, form wareForm) {
	const cord, knot = .0032, .0058
	wide, high := form.Size[0], form.high()
	of := meshes{form: form,
		across: max(1, int(math.Round(2*wide/form.Size[2]))),
		up:     max(1, int(math.Round(high/form.Size[2])))}
	skin := &Skin{}
	for start := 1 - of.up; start < of.across; start++ {
		skin.Cord(of.cord(start, false), cord, 6, float64(start), nil)
		skin.Cord(of.cord(start, true), cord, 6, float64(start), nil)
	}
	for i := range (2*of.up + 1) * (2*of.across + 1) {
		x, y := i%(2*of.across+1), i/(2*of.across+1)
		if (x+y)%2 == 0 {
			skin.knot(of.at(float64(x)/2, float64(y)/2), knot)
		}
	}
	const lapped = -.012 // its end lies past its beginning
	top := high - netRope
	corners := []maths.Vec{maths.V(0, netRope, 0), maths.V(-wide, netRope, 0),
		maths.V(-wide, top, 0), maths.V(wide, top, 0),
		maths.V(wide, netRope, 0), maths.V(lapped, netRope, 0)}
	const step = .02
	skin.Cord(taut(corners, step), netRope, 10, 0, nil)
	on.put(skin, Edged, twined("cargo net", [3]float64{.30, .20, .095}))
}

// taut is a straight line from place to place, cut into steps.
func taut(places []maths.Vec, step float64) []maths.Vec {
	line := places[:1:1]
	for i, to := range places[1:] {
		way := to.Sub(places[i])
		cuts := math.Ceil(way.Len() / step)
		for k := 1.0; k <= cuts; k++ {
			line = append(line, places[i].Add(way.Scale(k/cuts)))
		}
	}
	return line
}

// meshes are a net's:how many there are across it and up it.
type meshes struct {
	form       wareForm
	across, up int
}

// cord is one cord from edge to edge aslant, or its mirror's.
func (of meshes) cord(start int, mirrored bool) []maths.Vec {
	const steps = 6 // to a mesh
	first, last := max(-start, 0), min(of.across-start, of.up)
	line := make([]maths.Vec, (last-first)*steps+1)
	for i := range line {
		y := float64(first) + float64(i)/steps
		x := float64(start) + y
		if mirrored {
			x = float64(of.across) - x
		}
		line[i] = of.at(x, y)
	}
	return line
}

// at is where a net hangs, so many meshes across and up: out in its middle,
// and slack between its knots.
func (of meshes) at(x, y float64) maths.Vec {
	const slack = .12
	across, up := x/float64(of.across), y/float64(of.up)
	belly := math.Sin(math.Pi*across) * math.Sin(math.Pi*up)
	loose := math.Sin(fullTurn*x) * math.Sin(fullTurn*y)
	return maths.V(of.form.Size[0]*(2*across-1),
		netRope+(of.form.high()-2*netRope)*up,
		of.form.Size[1]*belly*(1+slack*loose))
}

// knot is a lump in a cord.
func (skin *Skin) knot(at maths.Vec, size float64) {
	skin.Wrap(8, 10, false, 0, func(u, v float64) maths.Vec {
		return at.Add(globe(u, v).Scale(size))
	})
}
