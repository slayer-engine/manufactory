package footwear

import (
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// Where the laces run: from this share of the foot, back to the leg and up
// it. The gaps are from the middle to an eye, in metres. All picked.
const (
	throatTo = .665 // on a boot
	lowTo    = .80  // on a low shoe, or a little short of its cap
	lowBack  = .066 // metres ahead of the ankle, where the instep meets the leg
	lowLeans = .25  // radians the instep faces forward
	boot     = .1   // metres: a top over this goes round the leg
	eyeGap   = .0115
	acrossBy = 10 // steps along one crossing of a lace
	// how far out of the leather a lace's middle is at an eye, and halfway
	// over, in halves of its thickness
	laceIn, laceBow = -.4, .9
)

// LacePlaces is how many places one crossing of a lace is drawn through, its
// two ends counted.
const LacePlaces = acrossBy + 1

// low is whether the shoe stops under the leg, and so is laced along the top
// of the foot and not up the front of the leg.
func (shoe *Shoe) low() bool { return shoe.Row.Top*millimetre < boot }

// throatEnd is how far along the foot the throat begins.
func (shoe *Shoe) throatEnd() float64 {
	const clear = .006 // of the cap
	if !shoe.low() {
		return throatTo * shoe.foot.long
	}
	end := lowTo * shoe.foot.long
	if shoe.Row.Cap != nil {
		end = min(end, shoe.capLine(shoe.foot.at(shoe.foot.middle, end))-clear)
	}
	return end
}

// throat is a place a share of the way up the throat, inside the shoe, and
// the way out from there, along and up.
func (shoe *Shoe) throat(share float64) (along, up float64, way [2]float64) {
	foot := shoe.foot
	if shoe.low() {
		const inside, eyeIn = .020, .008 // metres up, under the top of any foot, and from the stays' end
		end := shoe.throatEnd()
		sine, cosine := math.Sincos(lowLeans)
		// the way out leans ahead, and the lowest eye must still be on a stay
		from := end - eyeIn - (foot.at(foot.high, end)+shoe.wall-inside)*sine/cosine
		return from + share*(foot.ankle+lowBack-from), inside, [2]float64{sine, cosine}
	}
	high := shoe.topline(foot.ankle+.04) - .004
	from, by := [2]float64{throatTo*foot.long - .008, .012}, [2]float64{foot.ankle + .035, .022}
	to := [2]float64{foot.legAt(high).along, high}
	left := 1 - share
	mix := func(k int) float64 { return left*left*from[k] + 2*left*share*by[k] + share*share*to[k] }
	const last = .10 // radians from level
	sine, cosine := math.Sincos(1.38*left + last*share)
	return mix(0), mix(1), [2]float64{cosine, sine}
}

// surface is a place on the outside of the shoe by the laces, and the way
// out there, in the foot's own ways.
func (shoe *Shoe) surface(share, aside, grown float64) (at, out maths.Vec) {
	along, up, way := shoe.throat(share)
	middle := shoe.foot.at(shoe.foot.middle, along)
	place := func(far float64) maths.Vec {
		return maths.V(middle+aside, along+far*way[0], up+far*way[1])
	}
	field := shoe.over(grown)
	const stride, most = .002, .12
	far := 0.0
	for far < most && field(place(far)) < 0 {
		far += stride
	}
	low, high := max(far-stride, 0), far
	for range 12 {
		if half := (low + high) / 2; field(place(half)) < 0 {
			low = half
		} else {
			high = half
		}
	}
	at = place(high)
	out, _ = sloped(field, at)
	return at, out
}

// tape is a lace's section: half its thickness and half its width. A flat one
// is drawn in where it goes into an eye, at the ends it is told of.
func (shoe *Shoe) tape(thick float64, eyed bool) func(share float64) solid.Section {
	const drawn, into = .42, .16 // to this of its width, over this much of its length
	flat := shoe.Row.Laces.Flat * millimetre / 2
	if flat == 0 {
		return func(float64) solid.Section { return solid.Section{Side: thick * .72, Up: thick * 1.25} }
	}
	return func(share float64) solid.Section {
		wide := flat
		if eyed {
			wide *= drawn + (1-drawn)*maths.Smooth(0, into, min(share, 1-share))
		}
		return solid.Section{Side: thick, Up: wide}
	}
}

// laces are the laces, tied, and the eyes they go through.
func (shoe *Shoe) laces() []Part {
	row := shoe.Row.Laces
	if row.Rows == 0 {
		return nil
	}
	thick := row.Thick * millimetre / 2
	step := row.To / float64(max(row.Rows-1, 1))
	var all []Part
	lace := func(path, out []maths.Vec) {
		for i := range path {
			path[i] = shoe.foot.place(path[i].X, path[i].Y, path[i].Z)
		}
		shape := solid.Laid(path, func(k int) maths.Vec { return shoe.way(out[k]) }, shoe.tape(thick, true), 0)
		all = append(all, Part{Name: "lace", Stuff: row.Stuff, Shape: shape})
	}
	over := 1.5 // half thicknesses that one lace stands over the other
	if row.Flat > 0 {
		over = 2.2
		// a flat one is seen to go straight across at the bottom
		var path, out []maths.Vec
		for m := range acrossBy + 1 {
			share := float64(m) / acrossBy
			at, way := shoe.surface(0, eyeGap*(1-2*share), proud)
			lift := thick * (laceIn + (laceBow-laceIn)*math.Sqrt(math.Sin(math.Pi*share)))
			path, out = append(path, at.Add(way.Scale(lift))), append(out, way)
		}
		lace(path, out)
	}
	// each lace goes from an eye to the one above it on the other side
	for k := range row.Rows - 1 {
		for n, sign := range [2]float64{1, -1} {
			var path, out []maths.Vec
			for m := range acrossBy + 1 {
				share := float64(m) / acrossBy
				at, way := shoe.surface(step*(float64(k)+share), sign*eyeGap*(1-2*share), proud)
				bow := math.Sin(math.Pi * share)
				lift := thick * (laceIn + (laceBow-laceIn)*math.Sqrt(bow) + over*float64(n)*bow)
				path, out = append(path, at.Add(way.Scale(lift))), append(out, way)
			}
			lace(path, out)
		}
	}
	for k := range row.Rows {
		for _, sign := range [2]float64{1, -1} {
			all = append(all, shoe.eye(step*float64(k), sign*eyeGap))
		}
	}
	if row.Dial != nil {
		return append(all, shoe.dialled()...)
	}
	return append(all, shoe.bow(thick)...)
}

// eye is one eyelet: a low ring of metal, or thread, the lace fills.
func (shoe *Shoe) eye(share, aside float64) Part {
	const wide, high = .0031, .0011
	at, out := shoe.surface(share, aside, proud)
	middle, up := shoe.foot.place(at.X, at.Y, at.Z), shoe.way(out)
	side := shoe.foot.across.Sub(up.Scale(shoe.foot.across.Dot(up))).Unit()
	stuff := Stuff{Colour: [3]float64{.10, .10, .10}, Gloss: .5, Satin: .4}
	if shoe.Row.Laces.Eyes != nil {
		stuff = *shoe.Row.Laces.Eyes
	}
	if stuff.Metal != "" { // a rolled ring, with the lace going down through it
		const across, wire, steps, past = .0031, .0009, 30, .1 // its ends go past each other
		var path []maths.Vec
		for k := range steps + 1 {
			sine, cosine := math.Sincos((2*math.Pi + past) * float64(k) / steps)
			path = append(path, middle.Add(side.Scale(across*cosine)).Add(up.Cross(side).Scale(across*sine)))
		}
		return Part{Name: "eye", Stuff: stuff, Shape: solid.Sweep(path, up,
			func(float64) solid.Section { return solid.Section{Side: wire * .8, Up: wire} }, 0)}
	}
	return Part{Name: "eye", Stuff: stuff,
		Shape: solid.Ball(middle, [3]maths.Vec{side, up.Cross(side), up}, [3]float64{wide, wide, high})}
}

// The bow's two loops and two ends, as places aside, down and out from the
// knot, in metres. Drawn by hand.
var (
	bowLoop = [][3]float64{{0, 0, .003}, {.010, -.001, .008}, {.021, .004, .008}, {.031, .013, .004},
		{.027, .021, .003}, {.017, .015, .005}, {.008, .006, .006}, {0, .001, .004}}
	bowEnd = [][3]float64{{0, 0, .004}, {.007, .007, .008}, {.015, .018, .006}, {.020, .032, .004}, {.022, .044, .004}}
)

// flatEdge is how much of a flat lace's width its loops stand out by: it
// cannot turn in its own plane, so a loop of it stands on edge. Picked.
const flatEdge = .75

// knotted is half a knot's size: across, down and out.
func (shoe *Shoe) knotted(thick float64) [3]float64 {
	if flat := shoe.Row.Laces.Flat * millimetre / 2; flat > 0 {
		return [3]float64{.95 * flat, .80 * flat, 2.8 * thick}
	}
	return [3]float64{2.6 * thick, 1.9 * thick, 1.9 * thick}
}

// The bow in a flat lace hangs out to the sides and not down over the rows
// under it: aside, down, and out from the shoe's own surface there.
var (
	flatLoop = [][3]float64{{0, 0, .003}, {.012, -.005, .007}, {.027, -.007, .009}, {.038, .001, .007},
		{.036, .011, .005}, {.024, .011, .006}, {.011, .005, .006}, {0, .001, .004}}
	flatEnd = [][3]float64{{0, 0, .003}, {.010, .006, .004}, {.020, .017, .0022}, {.027, .030, .0014}, {.031, .042, .0012}}
)

// flatTied is the bow of a flat lace, which lies along the shoe as it curves
// away: every place of it is put on the surface, and then so far out.
func (shoe *Shoe) flatTied(at, down maths.Vec, thick float64) []Part {
	lift := flatEdge * shoe.Row.Laces.Flat * millimetre / 2
	loop := func(float64) solid.Section { return solid.Section{Side: lift, Up: thick} }
	var all []Part
	for _, sign := range [2]float64{1, -1} {
		all = append(all, shoe.laidBow(at, down, flatLoop, sign, lift, loop),
			shoe.laidBow(at, down, flatEnd, sign, 0, shoe.tape(thick, false)))
	}
	return all
}

// laidBow is one loop or one end of such a bow, on one side of the knot.
func (shoe *Shoe) laidBow(at, down maths.Vec, line [][3]float64, sign, lift float64, section func(float64) solid.Section) Part {
	field := shoe.over(proud)
	var run, over []maths.Vec
	for _, one := range line {
		run = append(run, at.Add(maths.V(sign*one[0], 0, 0)).Add(down.Scale(one[1])))
		over = append(over, maths.V(one[2]+lift, 0, 0))
	}
	path, heights := solid.Curved(run, 6), solid.Curved(over, 6)
	out := make([]maths.Vec, len(path))
	for k, place := range path {
		on, way := settled(field, place)
		on = on.Add(way.Scale(heights[k].X))
		path[k], out[k] = shoe.foot.place(on.X, on.Y, on.Z), shoe.way(way)
	}
	return Part{Name: "bow", Stuff: shoe.Row.Laces.Stuff,
		Shape: solid.Laid(path, func(k int) maths.Vec { return out[k] }, section, 0)}
}

// bow is a bow tied at the top of the laces.
func (shoe *Shoe) bow(thick float64) []Part {
	stuff := shoe.Row.Laces.Stuff
	tied := shoe.Row.Laces.To
	at, out := shoe.surface(tied, 0, proud)
	below, _ := shoe.surface(tied-.25, 0, proud)
	down := below.Sub(at)
	down = down.Sub(out.Scale(down.Dot(out))).Unit()
	aside := maths.V(1, 0, 0)
	knot := shoe.foot.place(at.X, at.Y, at.Z).Add(shoe.way(out).Scale(1.6 * thick))
	all := []Part{{Name: "knot", Stuff: stuff, Shape: solid.Ball(knot,
		[3]maths.Vec{shoe.way(aside), shoe.way(down), shoe.way(out)}, shoe.knotted(thick))}}
	if shoe.Row.Laces.Flat > 0 {
		return append(all, shoe.flatTied(at, down, thick)...)
	}
	for _, line := range [][][3]float64{bowLoop, bowEnd} {
		for _, sign := range [2]float64{1, -1} {
			var path []maths.Vec
			for _, one := range line {
				path = append(path, knot.Add(shoe.way(aside.Scale(sign*one[0]).Add(down.Scale(one[1])).Add(out.Scale(one[2]-.003)))))
			}
			all = append(all, Part{Name: "bow", Stuff: stuff, Shape: solid.Sweep(solid.Curved(path, 6), shoe.way(out),
				shoe.tape(thick, false), 0)})
		}
	}
	return all
}
