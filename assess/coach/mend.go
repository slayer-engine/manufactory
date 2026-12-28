package coach

import (
	"math"
	"slices"
)

// This file mends a draft. Each mend writes whole numbers into a copy of the
// author's file, so that what is printed is worked out and never left to the
// author to work out.

const (
	// archOver is how much larger an arch is than the tyre in it. The two
	// coupes in the library have 1.12 and 1.14.
	archOver = 1.12
	// archLip is how far an arch's edge is turned in, in metres.
	archLip = .05
	// wallThick is how thick the dark wall behind an arch is, in metres.
	wallThick = .02
	// wallUnder is how far under the skin the wall's top stays, in metres.
	wallUnder = .012
	// wallFoot is how far its foot goes past the body's underside, in metres:
	// enough to shut out the light and too little to be seen.
	wallFoot = .005
	// wallUneven is how much the underside may rise along a wall before a
	// box's square foot would show under one end of it, in metres.
	wallUneven = .012
)

// dressArch cuts the arch of one wheel to its tyre and stands a dark wall
// behind it, inside the skin, so that nobody sees through the car.
func (draft *Draft) dressArch(name string) {
	body, hub := draft.body(), draft.part(name)
	radius := fine(archOver * hub.Size[0])
	beyond := fine(hub.At[0] - hub.Size[1]/2 - .07) // clear of the tyre
	arch := body.archOver(*hub)
	if arch == nil {
		body.Openings = append(body.Openings, Opening{View: "side",
			Oval: &[4]float64{}, Mirror: true, Lip: archLip, Beyond: beyond})
		arch = &body.Openings[len(body.Openings)-1]
	}
	if !body.fits(*arch, *hub) { // an arch that is right is left alone
		*arch.Oval = [4]float64{hub.At[2] - body.At[2],
			hub.At[1] - body.At[1], radius, radius}
	}
	arch.Beyond = min(arch.Beyond, beyond)
	draft.put(body.wall(*hub, wallName(*hub), beyond,
		max(arch.Oval[2], arch.Oval[3])))
}

// overTyre is how many times the size of its tyre an arch is, and how far its
// middle is from the hub.
func (part Part) overTyre(arch Opening, hub Part) (over, astray float64) {
	return max(arch.Oval[2], arch.Oval[3]) / hub.Size[0],
		math.Hypot(arch.Oval[0]+part.At[2]-hub.At[2],
			arch.Oval[1]+part.At[1]-hub.At[1])
}

// fits is whether an arch goes round its tyre with a little to spare.
func (part Part) fits(arch Opening, hub Part) bool {
	const small, large, aside = 1.03, 1.3, .05 // shares; metres
	over, astray := part.overTyre(arch, hub)
	return over >= small && over <= large && astray <= aside
}

// wallName is what the wall behind a wheel is called.
func wallName(hub Part) string {
	if hub.At[2] < 0 {
		return "arch/front-wall"
	}
	return "arch/rear-wall"
}

// wall is the dark box behind an arch: from the body's underside to just over
// the arch, and no higher than the skin above either end of it.
// Where a low bonnet leaves no room for a box's corners, it is a thin body
// that rises and falls with the arch.
func (part Part) wall(hub Part, name string, out, radius float64) Part {
	const over, steps = .02, 8 // metres past the arch; places looked at
	reach, out := radius+over, fine(out-wallThick)
	low, rise, high := math.Inf(1), math.Inf(-1), hub.At[1]+reach
	var tops [][3]float64
	for i := range steps + 1 {
		off := reach * (2*float64(i)/steps - 1)
		along := hub.At[2] + off
		roof := part.skin(along, out, false) - wallUnder
		// no lower than the skin at its own place, or its foot is seen
		foot := part.skin(along, out, true) - wallFoot
		low, rise = min(low, foot), max(rise, foot)
		high = min(high, roof)
		arc := hub.At[1] + math.Sqrt(max(0, reach*reach-off*off))
		tops = append(tops, [3]float64{fine(along), fine(min(roof, arc+over)),
			fine(foot)})
	}
	if high < hub.At[1]+reach || rise-low > wallUneven {
		return arched(name, out, tops)
	}
	low, high = fine(low), fine(high)
	return Part{Name: name, Shape: "box", Finish: "dark", Mirror: true,
		At:   [3]float64{out, fine((low + high) / 2), hub.At[2]},
		Size: [3]float64{wallThick, fine(high - low), fine(2 * reach)}}
}

// arched is a wall as a thin body made of rails: at each place along, how high
// its top is and how high its foot.
func arched(name string, out float64, tops [][3]float64) Part {
	made := Part{Name: name, Shape: "body", Finish: "dark", Mirror: true,
		At: [3]float64{out, 0, 0}, Rails: []Rail{{Name: "wall-top"},
			{Name: "wall-side", Edge: true}, {Name: "wall-foot", Edge: true},
			{Name: "wall-under"}}}
	for _, p := range tops {
		for i, at := range [][2]float64{{0, p[1]}, {wallThick / 2, p[1]},
			{wallThick / 2, p[2]}, {0, p[2]}} {
			made.Rails[i].Points = append(made.Rails[i].Points,
				[3]float64{p[0], at[0], at[1]})
		}
	}
	return made
}

const (
	// noseShare is how much of a body's front may be the flat ring its rails
	// end in. The check allows .06.
	noseShare = .045
	// noseRise is how steeply the skin may leave that ring: metres out for
	// each metre aft. Over 3.7 it still reads as flat.
	noseRise = 3.0
	// noseBend shapes the turn: over 1, it is quick at the ring and slow
	// where it meets the side.
	noseBend = 1.6
	// noseLong is the least the turn takes, in metres.
	noseLong = .15
)

// noseAt are the shares of the turn where rails are given points.
var noseAt = []float64{.1, .3, .6}

// turnedNose ends a body's rails in a smaller ring and turns the skin back at
// once from it. Every rail is moved alike, so none of them cross.
func turnedNose(rails []Rail) []Rail {
	shrink, middle := noseRing(rails)
	nose := rails[0].Points[0][0]
	turn := noseLong
	for range 3 { // the further back, the wider, so it is gone at again
		most := 0.0
		for _, rail := range rails {
			out, _ := rail.at(nose + turn)
			most = max(most, out-shrink*rail.Points[0][1])
		}
		turn = max(noseLong, noseBend*most/noseRise)
	}
	made := make([]Rail, len(rails))
	for i, rail := range rails {
		first := rail.Points[0]
		end := [2]float64{shrink * first[1],
			middle + shrink*(first[2]-middle)}
		made[i] = rail.turned(nose, turn, end)
	}
	return made
}

// turned is one rail from a new end to where it was at the end of the turn.
func (rail Rail) turned(nose, turn float64, end [2]float64) Rail {
	out, up := rail.at(nose + turn)
	points := [][3]float64{{nose, fine(end[0]), fine(end[1])}}
	for _, share := range noseAt {
		by := 1 - math.Pow(1-share, noseBend)
		points = append(points, [3]float64{fine(nose + share*turn),
			fine(end[0] + by*(out-end[0])), fine(end[1] + by*(up-end[1]))})
	}
	points = append(points, [3]float64{fine(nose + turn), fine(out), fine(up)})
	const clear = .04 // metres to the next point, or the skin kinks
	for _, p := range rail.Points {
		if p[0] > nose+turn+clear {
			points = append(points, p)
		}
	}
	rail.Points = points
	return rail
}

const (
	// bluntBack is how far from a blunt end the body is as it was, in metres.
	bluntBack = .20
	// bluntEdge is the radius its edge is turned over, in metres.
	bluntEdge = .065
	// bluntTaper is how much narrower to a side the body is at the edge, in
	// metres: a blunt end is a little bowed from above.
	bluntTaper = .025
	// bluntFall is the most a bonnet or a boot may fall on the way to its
	// edge, in metres down for each metre along.
	bluntFall = .2
)

// bluntAt are the turns, in degrees, where a rounded edge is given points.
var bluntAt = []float64{0, 30, 60, 90}

// bluntNose ends a body's rails in a wide upright ring, its edge turned over
// all round with no step in it, as a saloon's nose is.
func bluntNose(rails []Rail) []Rail {
	nose := rails[0].Points[0][0]
	wide, low, high := 0.0, math.Inf(1), math.Inf(-1)
	for _, rail := range rails {
		out, up := rail.at(nose + bluntBack)
		wide, low, high = max(wide, out), min(low, up), max(high, up)
	}
	middle, half := (low+high)/2, (high-low)/2
	made := make([]Rail, len(rails))
	for i, rail := range rails {
		out, up := rail.at(nose + bluntBack)
		// the bonnet goes on falling to the edge as it falls before it
		_, before := rail.at(nose + 2*bluntBack)
		fall := 0.0
		if up > middle {
			fall = min(bluntFall, max(0, (before-up)/bluntBack))
		}
		rail.Points = slices.DeleteFunc(slices.Clone(rail.Points),
			func(p [3]float64) bool { return p[0] < nose+bluntBack*1.2 })
		var edge [][3]float64
		for _, turn := range bluntAt {
			sine, cosine := math.Sincos(turn * math.Pi / 180)
			back := bluntEdge * (1 - cosine)
			in := bluntEdge * (1 - sine)
			taper := bluntTaper * (1 - back/bluntBack)
			edge = append(edge, [3]float64{fine(nose + back),
				fine(out * (1 - (in+taper)/wide)),
				fine(middle + (up-middle)*(1-in/half) -
					fall*(bluntBack-back))})
		}
		// one more on the way, or the skin swings out past the tight turn
		const on = .12 // metres
		edge = append(edge, [3]float64{fine(nose + on),
			fine(out * (1 - bluntTaper*(1-on/bluntBack)/wide)),
			fine(up - fall*(bluntBack-on))},
			[3]float64{fine(nose + bluntBack), fine(out), fine(up)})
		rail.Points = append(edge, rail.Points...)
		made[i] = rail
	}
	return made
}

// turnedRound is rails seen from the other end, so that a tail can be mended
// as a nose is.
func turnedRound(rails []Rail) []Rail {
	made := make([]Rail, len(rails))
	for i, rail := range rails {
		rail.Points = slices.Clone(rail.Points)
		slices.Reverse(rail.Points)
		for k := range rail.Points {
			rail.Points[k][0] *= -1
		}
		made[i] = rail
	}
	return made
}

// ended gives a body the nose and the tail of its kind.
func (kind Kind) ended(rails []Rail) []Rail {
	rails = kind.nosed(rails)
	if kind.Tail == blunt {
		rails = turnedRound(bluntNose(turnedRound(rails)))
	}
	return rails
}

// nosed gives a body the nose of its kind: blunt with a round edge, or round.
func (kind Kind) nosed(rails []Rail) []Rail {
	if kind.Nose == blunt {
		return bluntNose(rails)
	}
	return turnedNose(rails)
}

// noseRing is how much to shrink the ring that rails end in, and about which
// height.
func noseRing(rails []Rail) (shrink, middle float64) {
	area, wide, low, high := 0.0, 0.0, math.Inf(1), math.Inf(-1)
	for i, rail := range rails {
		for _, p := range rail.Points {
			wide, low, high = max(wide, p[1]), min(low, p[2]), max(high, p[2])
		}
		if i > 0 { // both sides of the car, so no half
			a, b := rails[i-1].Points[0], rail.Points[0]
			area += (a[1] + b[1]) * math.Abs(a[2]-b[2])
		}
	}
	last := len(rails) - 1
	middle = (rails[0].Points[0][2] + rails[last].Points[0][2]) / 2
	if area == 0 {
		return 1, middle
	}
	return min(1, math.Sqrt(noseShare*2*wide*(high-low)/area)), middle
}

// levelled lets no rail under the widest one rise as it goes in toward the
// middle: each is at most as high as the one outside it, at every place.
func levelled(part *Part) {
	for i := part.waist() + 1; i < len(part.Rails); i++ {
		above := part.Rails[i-1]
		for k, p := range part.Rails[i].Points {
			_, up := above.at(p[0])
			part.Rails[i].Points[k][2] = min(p[2], fine(up-.002))
		}
	}
}

// domed gives a body a rail half way between the middle of its top and the
// next one, a quarter of the way down, so that the skin does not swell there.
func domed(part *Part) {
	top, next := part.Rails[0], part.Rails[1]
	between := Rail{Name: "between-" + top.Name + "-and-" + next.Name}
	for _, p := range top.Points {
		out, up := next.at(p[0])
		between.Points = append(between.Points, [3]float64{p[0], fine(out / 2),
			fine(p[2] - (p[2]-up)/4)})
	}
	part.Rails = slices.Insert(part.Rails, 1, between)
}

// held gives a body one more rail just past its last corner, on the way to the
// middle of the belly, so that the floor between them does not hang down.
func held(part *Part) {
	const hold, most = .05, 1. / 3 // shares of the way
	last := len(part.Rails) - 1
	corner, belly := part.Rails[last-1], part.Rails[last]
	made := Rail{Name: corner.Name + "-hold"}
	for _, p := range corner.Points {
		out, up := belly.at(p[0])
		share := min(most, max(hold, .02/max(.02, p[1]-out)))
		made.Points = append(made.Points, [3]float64{p[0],
			fine(p[1] + share*(out-p[1])), fine(p[2] + share*(up-p[2]))})
	}
	part.Rails = slices.Insert(part.Rails, last, made)
}

// folded makes a rail that is a knife edge into two that round it, 2 cm to
// either side, and a third before a long flat so that the flat stays flat.
func folded(part *Part, name string) {
	const fold, long, on = .02, .3, .05 // metres, metres, a share
	at := slices.IndexFunc(part.Rails, func(rail Rail) bool {
		return rail.Name == name
	})
	if at < 1 || at+1 >= len(part.Rails) {
		return
	}
	edge := part.Rails[at]
	first, second := Rail{Name: name}, Rail{Name: name + "-under"}
	third := Rail{Name: name + "-floor"}
	wide := 0.0
	for _, p := range edge.Points {
		toward := func(rail Rail, by float64) [3]float64 {
			out, up := rail.at(p[0])
			return [3]float64{p[0], fine(p[1] + by*(out-p[1])),
				fine(p[2] + by*(up-p[2]))}
		}
		gap := func(rail Rail) float64 {
			out, up := rail.at(p[0])
			return math.Hypot(out-p[1], up-p[2])
		}
		before, after := part.Rails[at-1], part.Rails[at+1]
		wide = max(wide, gap(after))
		first.Points = append(first.Points,
			toward(before, min(.4, fold/max(fold, gap(before)))))
		second.Points = append(second.Points,
			toward(after, min(.4, fold/max(fold, gap(after)))))
		third.Points = append(third.Points,
			toward(after, min(.6, fold/max(fold, gap(after))+on)))
	}
	made := []Rail{first, second}
	if wide > long {
		made = append(made, third)
	}
	part.Rails = slices.Replace(part.Rails, at, at+1, made...)
}
