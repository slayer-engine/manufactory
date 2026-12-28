package footwear

import (
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// How trimmings are laid on a shoe, in metres and radians. All picked.
const (
	inward     = .022 // how far up inside a shoe a place is looked for from
	marchMost  = .14  // and how far out
	marchBy    = .0015
	tongueHalf = .0095 // half of what is seen of a tongue between the stays
	capSweep   = 1.95  // how far round a cap's line is followed, each side
	capSteps   = 96
)

// outward is the place on the outside of a field, going one way from inside
// it, all in the foot's own ways.
func outward(field func(maths.Vec) float64, from, way maths.Vec) maths.Vec {
	far := 0.0
	for far < marchMost && field(from.Add(way.Scale(far))) < 0 {
		far += marchBy
	}
	low, high := max(far-marchBy, 0), far
	for range 12 {
		if half := (low + high) / 2; field(from.Add(way.Scale(half))) < 0 {
			low = half
		} else {
			high = half
		}
	}
	return from.Add(way.Scale(high))
}

// sloped is the way out of a field at a place, and how steep it is there.
func sloped(field func(maths.Vec) float64, at maths.Vec) (maths.Vec, float64) {
	const by = .0008
	along := func(way maths.Vec) float64 {
		return (field(at.Add(way.Scale(by))) - field(at.Sub(way.Scale(by)))) / (2 * by)
	}
	made := maths.V(along(maths.XAxis), along(maths.YAxis), along(maths.ZAxis))
	return made.Unit(), made.Len()
}

// settled is a place near a field's skin put on it, and the way out there.
func settled(field func(maths.Vec) float64, at maths.Vec) (maths.Vec, maths.Vec) {
	const rounds = 4
	var out maths.Vec
	for range rounds {
		way, steep := sloped(field, at)
		out = way
		at = at.Sub(way.Scale(field(at) / max(steep, .2)))
	}
	return at, out
}

// grown is the outside of the upper so much bigger, as a field in space.
func (shoe *Shoe) grown(by float64) func(maths.Vec) float64 {
	return func(at maths.Vec) float64 { return shoe.body(at.X, at.Y, by)(at.Z) }
}

// over is what stands on the upper by the laces, as a field: the stays, and
// the tongue between them where there is one.
func (shoe *Shoe) over(by float64) func(maths.Vec) float64 {
	stays := shoe.grown(by)
	if shoe.Row.Tongue == nil {
		return stays
	}
	return func(at maths.Vec) float64 { return min(stays(at), shoe.tongue(at.X, at.Y)(at.Z)) }
}

// tongue is the pad under the laces, thickest in the middle, with its end
// standing out of the opening.
func (shoe *Shoe) tongue(x, y float64) solid.Column {
	const wide, back = .021, .030 // half its width, and from the ankle to its end
	foot, row := shoe.foot, shoe.Row.Tongue
	aside := x - foot.at(foot.middle, y)
	share := aside / tongueHalf
	pad := row.Pad * millimetre * max(1-share*share, -.12)
	body, inside := shoe.bodyTo(x, y, pad, row.High*millimetre), shoe.inside(x, y, 0)
	edge := max(math.Abs(aside)-wide, y-shoe.throatEnd(), foot.ankle+back-y)
	return func(z float64) float64 { return cut(cut(body(z), edge, rolled), -inside(z), rolled/2) }
}

// lining is a thin skin on the inside of the hole, seen round the leg, or all
// the way down in an empty shoe.
func (shoe *Shoe) lining() Part {
	const into, shown, sunk, skin = .0028, .0010, .0007, .0009 // into the wall, and out of it
	return Part{Name: "lining", Stuff: *shoe.Row.Lining, Shape: shoe.contoured(func(x, y float64) solid.Column {
		over, under := shoe.inside(x, y, -into), shoe.inside(x, y, shown)
		line, body := shoe.topline(y)-sunk, shoe.body(x, y, -skin)
		return func(z float64) float64 { return max(over(z), -under(z), z-line, body(z)) }
	})}
}

// insole is the bed of an empty shoe.
func (shoe *Shoe) insole() Part {
	const over, low, in = .0022, -.0010, .0028  // in is how far it goes into the wall
	high := over + shoe.Row.Sole.Lip*millimetre // the sole comes up inside the upper too
	stuff := shoe.Row.Lining
	if shoe.Row.Insole != nil {
		stuff = shoe.Row.Insole
	}
	return Part{Name: "insole", Stuff: *stuff, Shape: shoe.contoured(func(x, y float64) solid.Column {
		plan := shoe.plan(x, y) + shoe.wall - in
		return func(z float64) float64 { return cut(plan, max(z-high, low-z), .0015) }
	})}
}

// piped is a cord along a line, given in the foot's own ways. Side is any way
// that the line does not run.
func (shoe *Shoe) piped(line []maths.Vec, side maths.Vec) Part {
	thick := shoe.Row.Piping.Thick * millimetre / 2
	path := make([]maths.Vec, len(line))
	for i, at := range line {
		path[i] = shoe.foot.place(at.X, at.Y, at.Z)
	}
	return Part{Name: "piping", Stuff: shoe.Row.Piping.Stuff, Shape: solid.Sweep(path, shoe.way(side),
		func(float64) solid.Section { return solid.Section{Side: thick, Up: thick} }, 0)}
}

// piping is all of a shoe's: along the cap, round the stays, up both sides
// of the counter, and round the opening.
func (shoe *Shoe) piping() []Part {
	var all []Part
	if shoe.Row.Cap != nil {
		all = append(all, shoe.piped(shoe.capEdge(0), maths.YAxis))
	}
	if shoe.Row.Stay != nil {
		all = append(all, shoe.piped(shoe.stayEdge(0), maths.ZAxis))
	}
	if shoe.Row.Counter != nil {
		for _, sign := range [2]float64{1, -1} {
			all = append(all, shoe.piped(shoe.counterEdge(sign, 0), maths.XAxis))
		}
	}
	return append(all, shoe.piped(shoe.rim(), maths.ZAxis))
}

// capEdge is the line where the cap begins, or so far ahead of it, from the
// sole on one side over to the sole on the other.
func (shoe *Shoe) capEdge(ahead float64) []maths.Vec {
	field := shoe.grown(proud)
	low := shoe.Row.Sole.Lip * millimetre
	var line []maths.Vec
	for k := range capSteps + 1 {
		sine, cosine := math.Sincos(capSweep * (2*float64(k)/capSteps - 1))
		at := maths.V(shoe.foot.at(shoe.foot.middle, shoe.Row.Cap.At*shoe.foot.long), 0, 0)
		for range 5 { // the line bends back as it goes aside
			y := shoe.capLine(at.X) + ahead
			middle := shoe.foot.at(shoe.foot.middle, y)
			at = outward(field, maths.V(middle, y, inward), maths.V(sine, 0, cosine))
		}
		if at.Z > low {
			line = append(line, at)
		}
	}
	return line
}

// stayEdge goes down one side of the laces, round their foot, and up the
// other, so far in from the edge.
func (shoe *Shoe) stayEdge(in float64) []maths.Vec {
	const round, steps = .012, 10
	half := stayMiddle + stayHalf - in
	foot, field := shoe.foot, shoe.grown(proud)
	// thread that is in from the edge begins where the opening is past, too
	back, end := foot.ankle+lowBack-.010+3*in, shoe.throatEnd()-in
	var plan [][2]float64
	for k := range steps + 1 {
		plan = append(plan, [2]float64{-half, back + float64(k)/steps*(end-round-back)})
	}
	for k := 1; k < steps; k++ {
		sine, cosine := math.Sincos(math.Pi / 2 * float64(k) / steps)
		plan = append(plan, [2]float64{round - half - round*cosine, end - round + round*sine})
	}
	for k := range steps/2 + 1 {
		plan = append(plan, [2]float64{(half - round) * (float64(k)/(steps/2) - 1), end})
	}
	var line []maths.Vec
	for k := range 2*len(plan) - 1 {
		sign, one := 1.0, plan[min(k, 2*len(plan)-2-k)]
		if k >= len(plan) {
			sign = -1
		}
		line = append(line, outward(field, maths.V(foot.at(foot.middle, one[1])+sign*one[0], one[1], inward), maths.ZAxis))
	}
	return line
}

// counterEdge is where the counter ends on one side, from the sole up to the
// opening, so far in from the edge.
func (shoe *Shoe) counterEdge(sign, in float64) []maths.Vec {
	const steps = 24
	under := .006
	if shoe.Row.Collar != nil { // which lies over the top of it
		under = shoe.Row.Collar.Deep*millimetre + .001
	}
	foot, field := shoe.foot, shoe.grown(proud)
	from := shoe.Row.Sole.Lip * millimetre
	edge := func(z float64) float64 { return shoe.Row.Counter.To*foot.long - .55*z - in }
	to := shoe.topline(edge(shoe.Row.Top*millimetre)) - under
	var line []maths.Vec
	for k := range steps + 1 {
		z := from + (to-from)*float64(k)/steps
		y := edge(z)
		line = append(line, outward(field, maths.V(foot.at(foot.middle, y), y, z), maths.V(sign, 0, 0)))
	}
	return line
}

// rim goes round the opening, on top of the wall.
func (shoe *Shoe) rim() []maths.Vec {
	const steps, sunk = 90, .0004
	foot, field := shoe.foot, shoe.grown(0)
	var line []maths.Vec
	for k := range steps + 2 { // a little past where it began
		sine, cosine := math.Sincos(2 * math.Pi * float64(k) / steps)
		z := shoe.Row.Top * millimetre
		at := maths.Vec{}
		for range 4 {
			leg, level := foot.legAt(z), z
			middle := legRoom + (shoe.wall-legRoom)/2 // of the wall's thickness
			at = outward(func(at maths.Vec) float64 { return shoe.legOff(at.X, at.Y, level, middle) },
				maths.V(leg.across, leg.along, 0), maths.V(cosine, sine, 0))
			z = shoe.topline(at.Y)
		}
		top := outward(field, maths.V(at.X, at.Y, max(z-inward, inward)), maths.ZAxis)
		line = append(line, maths.V(at.X, at.Y, top.Z-sunk))
	}
	return line
}

// heelBack is where the outside of the heel is at a height. The opening is
// lower at the ankle than at the heel, so that near the top it is the leg's
// own outline that says.
func (shoe *Shoe) heelBack(z float64) float64 {
	foot := shoe.foot
	from := maths.V(foot.at(foot.middle, 0), foot.ankle, z)
	leg := func(at maths.Vec) float64 { return shoe.legOff(at.X, at.Y, at.Z, shoe.wall+proud) }
	return min(outward(shoe.grown(proud), from, maths.YAxis.Neg()).Y, outward(leg, from, maths.YAxis.Neg()).Y)
}

// loop is a cord at the top of the heel's seam to pull the shoe on by: up one
// side of the seam, over, and down the other, all of it outside.
func (shoe *Shoe) loop() Part {
	const down, leans = .013, .0016 // how far down it is sewn, and how far out its top leans
	row, foot := shoe.Row.Loop, shoe.foot
	thick, half, high := row.Thick*millimetre/2, row.Wide*millimetre/2, row.High*millimetre
	middle, top := foot.at(foot.middle, 0), shoe.topline(0)
	seam := func(z float64) float64 { return shoe.heelBack(min(z, top-.003)) - .6*thick }
	place := func(aside, z, out float64) maths.Vec { return maths.V(middle+aside, seam(z)-out, z) }
	line := []maths.Vec{place(-.7*half, top-down, 0), place(-half, top-down/2, 0), place(-half, top, leans/2),
		place(-.8*half, top+.7*high, leans), place(0, top+high, leans), place(.8*half, top+.7*high, leans),
		place(half, top, leans/2), place(half, top-down/2, 0), place(.7*half, top-down, 0)}
	path := solid.Curved(line, 8)
	for k, at := range path {
		path[k] = foot.place(at.X, at.Y, at.Z)
	}
	return Part{Name: "loop", Stuff: row.Stuff, Shape: solid.Sweep(path, foot.along,
		func(float64) solid.Section { return solid.Section{Side: thick, Up: thick} }, 0)}
}
