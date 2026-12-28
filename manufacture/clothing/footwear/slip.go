package footwear

import (
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// How a slip-on's apron, strap and buckle are made, in metres and radians.
// All picked.
const (
	apronOver    = .0007 // how far an apron stands out
	apronBack    = .012  // how far behind the opening's front it begins
	strapOver    = .0034 // how far a strap stands out, to go over the seam
	pucker       = .0052 // from one gather of the seam to the next
	puckered     = .24   // of its thickness, that each gather is
	seamSunk     = .30   // of its thickness, that is in the leather
	buckleTurn   = .98   // how far round from the top of the foot a buckle is
	buckleWire   = .0010 // half the thickness of its frame
	buckleTurned = .0026 // how round its corners are
)

// aproned is how far a place on the plan is outside the apron: a strip down
// the middle of the foot with a round end.
func (shoe *Shoe) aproned(x, y float64) float64 {
	row, foot := shoe.Row.Apron, shoe.foot
	half := row.Wide * millimetre / 2
	return math.Hypot(x-foot.at(foot.middle, y), max(y-row.To*foot.long+half, 0)) - half
}

// apronFrom is where an apron begins, by the front of the opening.
func (shoe *Shoe) apronFrom() float64 {
	return shoe.foot.ankle + lowBack - apronBack + shoe.Row.Throat*millimetre
}

// strapped is how far a place on the plan is outside the strap.
func (shoe *Shoe) strapped(y float64) float64 {
	row := shoe.Row.Strap
	return math.Abs(y-row.At*shoe.foot.long) - row.Wide*millimetre/2
}

// puckering is the raised seam round an apron, gathered all along as it is
// where a wide piece is sewn to a narrow one.
func (shoe *Shoe) puckering() Part {
	const side, end, finer = 90, 60, 5 // steps
	row, foot, field := shoe.Row.Apron, shoe.foot, shoe.grown(0)
	half, from := row.Wide*millimetre/2, shoe.apronFrom()
	to := row.To*foot.long - half
	var plan [][2]float64 // aside, and along
	for k := range side {
		plan = append(plan, [2]float64{-half, from + (to-from)*float64(k)/side})
	}
	for k := range end + 1 {
		sine, cosine := math.Sincos(math.Pi * float64(k) / end)
		plan = append(plan, [2]float64{-half * cosine, to + half*sine})
	}
	for k := side - 1; k >= 0; k-- {
		plan = append(plan, [2]float64{half, plan[k][1]})
	}
	thick := row.Seam * millimetre / 2
	var line []maths.Vec
	for _, one := range plan {
		at := outward(field, maths.V(foot.at(foot.middle, one[1])+one[0], one[1], inward), maths.ZAxis)
		at, out := settled(field, at)
		at = at.Add(out.Scale(thick * (1 - 2*seamSunk)))
		line = append(line, foot.place(at.X, at.Y, at.Z))
	}
	line = solid.Curved(line, finer)
	long := 0.0
	for k := 1; k < len(line); k++ {
		long += line[k].Sub(line[k-1]).Len()
	}
	return Part{Name: "seam", Stuff: row.Stuff, Shape: solid.Sweep(line, maths.YAxis, func(share float64) solid.Section {
		full := thick * (1 - puckered/2 + puckered/2*math.Cos(2*math.Pi*share*long/pucker))
		return solid.Section{Side: full, Up: full}
	}, 0)}
}

// outerSide is which way across a shoe its wearer's other foot is not.
func (shoe *Shoe) outerSide() float64 {
	if shoe.Right {
		return 1
	}
	return -1
}

// strapHigh is how far a strap stands out.
func (shoe *Shoe) strapHigh() float64 {
	if shoe.Row.Strap.Over > 0 {
		return shoe.Row.Strap.Over * millimetre
	}
	return strapOver
}

// strap is the strap itself: as high over the foot as it must be, and close to
// the upper where it goes down to the sole.
func (shoe *Shoe) strap() Part {
	const low, high, close = .010, .034, .0022
	return Part{Name: "strap", Stuff: shoe.Row.Strap.Stuff, Shape: shoe.contoured(func(x, y float64) solid.Column {
		over, by, far := shoe.upper(x, y, shoe.strapHigh()), shoe.upper(x, y, close), shoe.strapped(y)
		return func(z float64) float64 {
			up := maths.Smooth(low, high, z)
			return cut(by(z)*(1-up)+over(z)*up, far, proud)
		}
	})}
}

// buckled is where a strap's buckle is, on the strap at the outer side, the
// way out there, and the way on down the strap, all in space.
func (shoe *Shoe) buckled() (at, up, down maths.Vec) {
	foot, field := shoe.foot, shoe.grown(shoe.strapHigh())
	along := shoe.Row.Strap.At * foot.long
	sine, cosine := math.Sincos(buckleTurn)
	on := outward(field, maths.V(foot.at(foot.middle, along), along, inward), maths.V(shoe.outerSide()*sine, 0, cosine))
	on, out := settled(field, on)
	up = shoe.way(out)
	down = foot.along.Cross(up).Unit()
	if down.Y > 0 {
		down = down.Neg()
	}
	return foot.place(on.X, on.Y, on.Z), up, down
}

// buckle is a small open frame on the strap, at the outer side, and the
// tongue of metal across it.
func (shoe *Shoe) buckle() []Part {
	row := shoe.Row.Strap.Buckle
	at, up, down := shoe.buckled()
	ahead := up.Cross(down)
	middle := at.Add(up.Scale(buckleWire * .8))
	wide, high := row.Long*millimetre/2, row.High*millimetre/2
	var path []maths.Vec
	const round = 6 // steps to a corner
	for n, corner := range [4][2]float64{{1, 1}, {-1, 1}, {-1, -1}, {1, -1}} {
		for k := range round + 1 {
			sine, cosine := math.Sincos(math.Pi / 2 * (float64(n) + float64(k)/round))
			x := corner[0]*(wide-buckleTurned) + buckleTurned*cosine
			y := corner[1]*(high-buckleTurned) + buckleTurned*sine
			path = append(path, middle.Add(down.Scale(x)).Add(ahead.Scale(y)))
		}
	}
	// its ends go past each other, one a hair over the other
	path = append(path, path[0].Add(up.Scale(buckleWire/6)), path[1].Add(up.Scale(buckleWire/6)))
	wire := func(float64) solid.Section { return solid.Section{Side: buckleWire, Up: buckleWire} }
	pin := []maths.Vec{middle.Sub(down.Scale(wide)).Add(up.Scale(buckleWire)), middle.Add(up.Scale(1.7 * buckleWire)),
		middle.Add(down.Scale(wide * 1.06)).Add(up.Scale(1.5 * buckleWire))}
	return []Part{
		{Name: "buckle", Stuff: row.Stuff, Shape: solid.Sweep(path, up, wire, 0)},
		{Name: "pin", Stuff: row.Stuff, Shape: solid.Sweep(solid.Curved(pin, 6), up, wire, 0)},
	}
}

// slipped is what a slip-on has: an apron, the seam round it, and a strap.
func (shoe *Shoe) slipped() []Part {
	var all []Part
	over := func(name string, stuff Stuff, by float64, outside func(x, y float64) float64) {
		all = append(all, Part{Name: name, Stuff: stuff, Shape: shoe.contoured(func(x, y float64) solid.Column {
			upper, far := shoe.upper(x, y, by), outside(x, y)
			return func(z float64) float64 { return cut(upper(z), far, proud) }
		})})
	}
	if shoe.Row.Apron != nil {
		from := shoe.apronFrom()
		over("apron", shoe.Row.Apron.Stuff, apronOver, func(x, y float64) float64 { return max(shoe.aproned(x, y), from-y) })
		all = append(all, shoe.puckering())
	}
	if shoe.Row.Strap != nil {
		all = append(all, shoe.strap())
		if shoe.Row.Strap.Buckle != nil {
			all = append(all, shoe.buckle()...)
		}
		if shoe.Row.Strap.Tail > 0 {
			all = append(all, shoe.tail())
		}
	}
	if shoe.Row.Panel != nil {
		all = append(all, shoe.paneled())
	}
	if shoe.Row.Band != nil {
		all = append(all, shoe.banded()...)
	}
	return append(all, shoe.charmed()...)
}
