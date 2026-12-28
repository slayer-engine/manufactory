package eyewear

import (
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// front is the part of a pair before the face, as a field of distances on
// the flat: x to the wearer's left from the middle of the bridge, y up from
// the lenses' middle, z out ahead. It is bent round the face afterwards.
// All of it is in metres.
type front struct {
	row  Row
	unit float64 // metres to one of the row's millimetres
	// hole is the left lens's outline about its own middle, and planes its
	// straight sides, when it has them.
	hole   []pattern.Flat
	planes [][3]float64
	// ridges are the sides of the line its facets fall away from.
	ridges []ridge
	middle float64 // how far each lens's middle is from the bridge's
	end    float64 // and how far out the arms join
	pads   [2]*pad
}

// halfApart is half of what there is between two usual pupils, in millimetres.
const halfApart = 31.5

// eye is how far out from the bridge's middle a pupil should be: the middle of
// a lens, but for a whole one.
func (one *front) eye() float64 {
	if one.row.Lens.Whole {
		return one.unit * halfApart
	}
	return one.middle
}

// ridge is one straight side of a line round a lens: where it begins, the way
// it goes and the way out from it, and how long each point cut on it is, or
// nought where none are.
type ridge struct {
	from, along, out pattern.Flat
	point            float64
}

// off is how far a place is out from a ridge, and how far along it from the
// middle of the nearest point.
func (one ridge) off(x, y float64) (out, along float64) {
	x, y = x-one.from[0], y-one.from[1]
	out = one.out[0]*x + one.out[1]*y
	if one.point > 0 {
		at := (one.along[0]*x + one.along[1]*y) / one.point
		along = one.point * math.Abs(at-math.Floor(at)-.5)
	}
	return out, along
}

// pad is what rests on one side of the nose: an oval ball in the front's
// own space, and the place on the rim it stands on.
type pad struct {
	middle maths.Vec
	ways   [3]maths.Vec
	half   [3]float64
	root   maths.Vec
}

// How the parts of a front run together, in millimetres. All picked.
const (
	bridgeRun = 3.5 // a moulded bridge into its rims
	endRun    = 1.8 // the ends the arms join
	padRun    = 1.6
	cutRun    = .15 // and all of them, on a front with cut edges
	endOut    = 3.0 // how far an end stands out past its rim
	endBack   = 4.5 // and how far back it goes behind the front
	stemThick = 1.3 // half of what a pad stands on
)

// newFront is a pair's front at a size.
func newFront(row Row, unit float64) *front {
	made := &front{row: row, unit: unit, middle: unit * (row.Lens.Bridge + row.Lens.Wide) / 2}
	if row.Lens.Whole {
		made.middle = 0
	}
	for _, at := range row.outlined() {
		made.hole = append(made.hole, pattern.Flat{unit * at[0], unit * at[1]})
	}
	if row.Straight {
		count := len(row.Outline)
		for k, a := range row.Outline {
			b := row.Outline[(k+1)%count]
			x, y := unit*row.Lens.Wide/2, unit*row.Lens.High/2
			out := pattern.Flat{y * (b[1] - a[1]), -x * (b[0] - a[0])}
			if out[0]*x*(a[0]+b[0])+out[1]*y*(a[1]+b[1]) < 0 {
				out = pattern.Flat{-out[0], -out[1]}
			}
			long := math.Hypot(out[0], out[1])
			made.planes = append(made.planes, [3]float64{out[0] / long, out[1] / long,
				(out[0]*x*a[0] + out[1]*y*a[1]) / long})
		}
	}
	made.end = made.outer(unit*row.Hinge) + unit*endOut
	if row.Facets != nil {
		made.ridged(row.Facets.Sides)
	}
	return made
}

// ridged finds the straight sides that go round a lens along the middle of its
// rim.
func (one *front) ridged(sides int) {
	corner := func(k int) pattern.Flat {
		at := one.hole[(k%sides)*len(one.hole)/sides]
		long := math.Hypot(at[0], at[1])
		out := 1 + one.width(at[0], at[1])/2/long
		return pattern.Flat{at[0] * out, at[1] * out}
	}
	for k := range sides {
		a, b := corner(k), corner(k+1)
		x, y := b[0]-a[0], b[1]-a[1]
		long := math.Hypot(x, y)
		// the hole goes round anticlockwise, so that out is to the right
		side := ridge{from: a, along: pattern.Flat{x / long, y / long}, out: pattern.Flat{y / long, -x / long}}
		if points := one.unit * one.row.Facets.Points; points > 0 {
			side.point = long / math.Max(1, math.Round(long/points)) // a whole number of them
		}
		one.ridges = append(one.ridges, side)
	}
}

// faceted is how far a place is over the facets, or well under where there
// are none.
func (one *front) faceted(aside, y float64) solid.Column {
	if one.ridges == nil {
		return func(float64) float64 { return math.Inf(-1) }
	}
	far, along := math.Inf(-1), 0.0
	for _, side := range one.ridges {
		if out, at := side.off(aside, y); out > far {
			far, along = out, at
		}
	}
	const deepest = .55 // of the front's depth, and no farther in, across the bridge
	slope, cut := one.row.Facets.Slope, one.row.Facets.Cut
	top := one.unit*one.row.Rim.Deep/2 - min(slope*math.Abs(far)+cut*along, deepest*one.unit*one.row.Rim.Deep)
	return func(z float64) float64 { return (z - top) / math.Sqrt(1+slope*slope+cut*cut) }
}

// outer is how far out the rim goes at a height.
func (one *front) outer(high float64) float64 {
	const step = 1e-4
	x := one.unit * one.row.Lens.Wide / 4
	for one.open(x, high) < one.width(x, high) {
		x += step
	}
	return one.middle + x
}

// open is how far a place, from a lens's middle, is outside its hole.
func (one *front) open(x, y float64) float64 {
	if one.planes != nil {
		far := math.Inf(-1)
		for _, side := range one.planes {
			far = max(far, side[0]*x+side[1]*y-side[2])
		}
		return far
	}
	far := pattern.ToLine(one.hole, pattern.Flat{x, y}, true)
	if pattern.Inside(one.hole, pattern.Flat{x, y}) {
		return -far
	}
	return far
}

// width is how wide the rim is in the direction of a place.
func (one *front) width(x, y float64) float64 {
	rim, tip := one.row.Rim, one.row.Tip
	if rim.Wire {
		return one.unit * rim.Deep / 2
	}
	// by the lens's own proportions, so that a wide lens's corner is at 45
	sine, cosine := y/one.row.Lens.High, x/one.row.Lens.Wide
	long := max(math.Hypot(sine, cosine), 1e-12)
	sine, cosine = sine/long, cosine/long
	across, along := rim.Outer, rim.Top
	if cosine < 0 {
		across = rim.Nose
	}
	if sine < 0 {
		along = rim.Bottom
	}
	wide := across*cosine*cosine + along*sine*sine
	if tip.More > 0 {
		off := (math.Atan2(sine, cosine)*180/math.Pi - tip.At) / tip.Over
		wide += tip.More * math.Exp(-off*off)
	}
	return one.unit * wide
}

// joined is the lesser of two distances, run together over a width.
func joined(one, two, over float64) float64 {
	near := max(over-math.Abs(one-two), 0) / over
	return min(one, two) - over*near*near/4
}

// run is how far parts run together on this front.
func (one *front) run(over float64) float64 {
	if one.row.Bevel > 0 {
		over = cutRun
	}
	return one.unit * over
}

// milled is a flat shape's edge and its two faces as one field, with the
// edge between them rounded or cut off.
func (one *front) milled(edge, face float64) float64 {
	if one.row.Bevel > 0 {
		return max(edge, face, (edge+face+one.unit*one.row.Bevel)/math.Sqrt2)
	}
	off := one.unit * one.row.Round
	edge, face = edge+off, face+off
	return math.Hypot(max(edge, 0), max(face, 0)) + min(max(edge, face), 0) - off
}

// arched is how high the bridge's line is at a place across it.
func (one *front) arched(x, high float64) float64 {
	share := x / (one.unit * one.row.Lens.Bridge / 2)
	return one.unit * (high + one.row.Bridge.Arch*(1-share*share))
}

// column is the front's field down a line through it.
func (one *front) column(x, y float64) solid.Column {
	aside := math.Abs(x) - one.middle
	open := one.open(aside, y)
	end := max(math.Abs(math.Abs(x)-one.end+one.unit*endOut)-one.unit*endOut,
		math.Abs(y-one.unit*one.row.Hinge)-one.unit*(one.row.Temple.High/2+.4))
	flat := one.moulded(x, y, aside, open)
	if one.row.Rim.Wire {
		flat = one.wired(x, y, aside, open)
	}
	deep := one.unit * one.row.Rim.Deep / 2
	back := one.unit * endBack
	return func(z float64) float64 {
		// the ends begin at the front's face and go back to the hinges
		far := joined(flat(z), one.milled(end, math.Abs(z+back/2)-deep-back/2), one.run(endRun))
		if one.row.Rim.Wire {
			return far
		}
		return one.padded(far, maths.V(x, y, z))
	}
}

// moulded is a front of one thickness: rims and bridge, less the holes.
func (one *front) moulded(x, y, aside, open float64) solid.Column {
	half := one.unit * one.row.Lens.Bridge / 2
	edge := open - one.width(aside, y)
	share := x / half
	// it is thicker where it goes into the rims
	thick := one.unit * one.row.Bridge.Thick / 2 * (1 + .4*share*share)
	bridge := max(math.Abs(y-one.arched(x, one.row.Bridge.High))-thick, math.Abs(x)-half-one.unit)
	if !one.row.Lens.Whole { // which has its rim for a bridge
		edge = joined(edge, bridge, one.run(bridgeRun))
	}
	edge = max(edge, -open)
	if key := one.unit * one.row.Bridge.Key; key > 0 {
		// round at the top, and as wide all the way down
		foot := one.arched(0, one.row.Bridge.High) - one.unit*one.row.Bridge.Thick/2
		edge = max(edge, key-math.Hypot(x, max(y-foot, 0)))
	}
	deep := one.unit * one.row.Rim.Deep / 2
	cut := one.faceted(aside, y)
	return func(z float64) float64 { return max(one.milled(edge, math.Abs(z)-deep), cut(z)) }
}

// wired is a front of wire: a ring round each lens that goes with the lens's
// curve, and a bridge or two between them.
func (one *front) wired(x, y, aside, open float64) solid.Column {
	thick, half := one.unit*one.row.Rim.Deep/2, one.unit*one.row.Lens.Bridge/2
	bulge := one.bulge(aside, y)
	beside := one.bulge(max(aside, -one.unit*one.row.Lens.Wide/2), y) // where a bridge joins
	highs := []float64{one.row.Bridge.High}
	if one.row.Bridge.Bar != nil {
		highs = append(highs, *one.row.Bridge.Bar)
	}
	reach := half + thick
	if one.row.Rim.None {
		// the bars lie on the lenses' faces, a little way in
		beside, reach = one.bulge(aside, y)+one.unit*barAhead, half+one.unit*onGlass
	}
	return func(z float64) float64 {
		far := math.Hypot(open-.3*thick, z-bulge) - thick
		if one.row.Rim.None {
			far = max(math.Abs(z-beside), math.Abs(y-one.unit*one.row.Hinge), one.middle+aside-one.end,
				one.end-one.unit*(endOut+onGlass)-one.middle-aside) - 1.05*thick
		}
		for _, high := range highs {
			// a bar stands a little ahead in the middle, clear of the nose
			off := math.Hypot(y-one.arched(x, high), z-beside-one.unit*(1-min(x*x/(half*half), 1)))
			far = joined(far, max(off-1.15*thick, math.Abs(x)-reach), .6*thick)
		}
		return far
	}
}

// rimlessBar is how thick a rimless pair's bars are over the glass, from their
// middles, in millimetres: a screw's head sits on them.
const rimlessBar = .9

// bulge is how far ahead of the front's own bend the middle of a lens's glass
// is, about nought round its rim: a lens is ground rounder than a front is
// bent.
func (one *front) bulge(aside, y float64) float64 {
	// the front's bend has some of it already, across but not up and down
	across := (1/one.row.Lens.Base - 1/one.row.Wrap) / one.unit
	along := 1 / one.row.Lens.Base / one.unit
	wide, high := one.unit*one.row.Lens.Wide/2, one.unit*one.row.Lens.High/2
	return (wide*wide*across+high*high*along)/4 - (aside*aside*across+y*y*along)/2
}

// padded adds the pads a moulded front has on it.
func (one *front) padded(far float64, flat maths.Vec) float64 {
	const near = .016 // metres past which a pad has no say
	for _, rest := range one.pads {
		if rest == nil {
			continue
		}
		at := one.bent(flat)
		if at.Sub(rest.middle).Len() > near {
			continue
		}
		far = joined(far, min(rest.off(at), rest.stem(at, one.unit*stemThick)), one.unit*padRun)
	}
	return far
}

// off is about how far a place is outside a pad's ball.
func (rest *pad) off(at maths.Vec) float64 {
	away := at.Sub(rest.middle)
	near, steep := 0.0, 0.0
	for k, way := range rest.ways {
		share := away.Dot(way) / rest.half[k]
		near += share * share
		steep += share * share / (rest.half[k] * rest.half[k])
	}
	if steep == 0 {
		return -min(rest.half[0], rest.half[1], rest.half[2])
	}
	near = math.Sqrt(near)
	return near * (near - 1) / math.Sqrt(steep)
}

// stem is how far a place is outside what a pad stands on.
func (rest *pad) stem(at maths.Vec, thick float64) float64 {
	along := rest.middle.Sub(rest.root)
	share := min(max(at.Sub(rest.root).Dot(along)/max(along.Dot(along), 1e-12), 0), 1)
	return at.Sub(rest.root.Add(along.Scale(share))).Len() - thick
}

// bent is a place of the flat front, bent round the face.
func (one *front) bent(flat maths.Vec) maths.Vec {
	wrap := one.unit * one.row.Wrap
	sine, cosine := math.Sincos(flat.X / wrap)
	return maths.V((wrap+flat.Z)*sine, flat.Y, (wrap+flat.Z)*cosine-wrap)
}

// flattened is bent undone.
func (one *front) flattened(at maths.Vec) maths.Vec {
	wrap := one.unit * one.row.Wrap
	return maths.V(wrap*math.Atan2(at.X, at.Z+wrap), at.Y, math.Hypot(at.X, at.Z+wrap)-wrap)
}

// turned is a way at a place of the flat front, bent with it.
func (one *front) turned(flat, way maths.Vec) maths.Vec {
	sine, cosine := math.Sincos(flat.X / (one.unit * one.row.Wrap))
	return maths.V(cosine*way.X+sine*way.Z, way.Y, cosine*way.Z-sine*way.X)
}

// box is a box the flat front is well inside.
func (one *front) box() maths.Box {
	row, unit := one.row, one.unit
	const room = .0015
	high := unit*(row.Lens.High/2+max(row.Rim.Top, row.Rim.Bottom, row.Rim.Deep)+row.Tip.More) + room
	deep := unit * row.Rim.Deep / 2
	low := -deep - unit*endBack - room
	for _, at := range one.hole {
		if row.Rim.Wire {
			low = min(low, one.bulge(at[0], at[1])-deep-room)
		}
	}
	for _, rest := range one.pads {
		if rest != nil && !row.Rim.Wire {
			low = min(low, one.flattened(rest.middle).Z-rest.half[2]-room)
		}
	}
	wide := one.end + room
	for k := range one.hole {
		wide = max(wide, one.middle+one.hole[k][0]+one.width(one.hole[k][0], one.hole[k][1])+room)
	}
	ahead := deep + unit*.6 + room
	if row.Rim.Wire { // which goes with the glass, and bows out between
		most := 0.0
		for _, at := range one.hole {
			most = max(most, one.bulge(at[0], at[1]))
		}
		ahead += most + unit*2
		for _, y := range [2]float64{one.arched(0, row.Bridge.High), 0} {
			ahead = max(ahead, one.bulge(-one.middle, y)+unit*3+room)
		}
	}
	return maths.Box{Min: maths.V(-wide, -high, low), Max: maths.V(wide, high, ahead)}
}
