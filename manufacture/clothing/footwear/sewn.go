package footwear

import (
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// How a guard, a collar and stitches are made, in metres and shares. All
// picked.
const (
	guardOver  = 2 * proud // it is sewn over the cap, which is over the upper
	guardLeans = .5        // how far its back edge leans ahead for each metre up
	guardTurn  = .84       // the share of the foot that its edge fans round from
	collarTo   = .040      // how far ahead of the ankle a collar comes
	collarUp   = .0012     // how far its roll stands over the opening
	collarSkin = .0006     // how far it comes over onto the inside
	stitchGap  = .45       // of a stitch, to the next
	stitchSunk = .12       // of its thickness, that is in the leather
	plateClear = .0002     // between a plate and the lace under it
)

// guardTop is how high a guard is at a place along the foot: lowest at the
// toe's tip.
func (shoe *Shoe) guardTop(along float64) float64 {
	guard := shoe.Row.Guard
	back := (1 - along/shoe.foot.long) / (1 - guard.To)
	return (guard.High + guard.Climb*min(max(back, 0), 1.2)) * millimetre
}

// guard is a third piece round the toe's edge, over the cap, along the sole.
func (shoe *Shoe) guard() Part {
	back := shoe.Row.Guard.To * shoe.foot.long
	return Part{Name: "guard", Stuff: shoe.Row.Guard.Stuff, Shape: shoe.contoured(func(x, y float64) solid.Column {
		upper, top := shoe.upper(x, y, guardOver), shoe.guardTop(y)
		return func(z float64) float64 { return cut(upper(z), max(z-top, back+guardLeans*z-y), proud) }
	})}
}

// guardEdge is a guard's edge, or a line so far in from it: up its back on
// one side, round the toe, and down its back on the other.
func (shoe *Shoe) guardEdge(in float64) []maths.Vec {
	const up, sides, fan = 6, 16, 44 // steps
	foot, field, row := shoe.foot, shoe.grown(guardOver), shoe.Row.Guard
	back := func(z float64) float64 { return row.To*foot.long + guardLeans*z + in }
	low, turn := shoe.Row.Sole.Lip*millimetre, guardTurn*foot.long
	corner := shoe.guardTop(row.To*foot.long) - in
	aside := func(y, z, sign float64) maths.Vec {
		return outward(field, maths.V(foot.at(foot.middle, y), y, z), maths.V(sign, 0, 0))
	}
	half := func(sign float64) []maths.Vec { // from the sole to where the toe turns
		var line []maths.Vec
		for k := range up {
			z := low + (corner-low)*float64(k)/up
			line = append(line, aside(back(z), z, sign))
		}
		for k := range sides {
			y := back(corner) + (turn-back(corner))*float64(k)/sides
			line = append(line, aside(y, shoe.guardTop(y)-in, sign))
		}
		return line
	}
	line := half(-1)
	for k := range fan + 1 {
		sine, cosine := math.Sincos(math.Pi * (float64(k)/fan - .5))
		at := maths.V(0, turn, 0)
		for range 4 { // it is lower the nearer it comes to the tip
			at = outward(field, maths.V(foot.at(foot.middle, turn), turn, shoe.guardTop(at.Y)-in), maths.V(sine, cosine, 0))
		}
		line = append(line, at)
	}
	other := half(1)
	for k := len(other) - 1; k >= 0; k-- {
		line = append(line, other[k])
	}
	return line
}

// collar is a padded roll round the opening, behind the laces.
func (shoe *Shoe) collar() Part {
	row, foot := shoe.Row.Collar, shoe.foot
	deep, pad := row.Deep*millimetre, row.Pad*millimetre
	return Part{Name: "collar", Stuff: row.Stuff, Shape: shoe.contoured(func(x, y float64) solid.Column {
		body, inside := shoe.bodyTo(x, y, proud, collarUp), shoe.inside(x, y, collarSkin)
		line := shoe.topline(y) + collarUp
		return func(z float64) float64 {
			down := min(max((line-z)/deep, 0), 1)
			full := body(z) - pad*math.Sqrt(4*down*(1-down)) // fattest in its middle
			return cut(cut(full, max(line-deep-z, y-foot.ankle-collarTo), rolled), -inside(z), rolled/2)
		}
	})}
}

// seams are the lines a shoe is stitched along, so far in from the edges of
// its pieces, each with how far out its piece stands.
func (shoe *Shoe) seams(in float64) map[float64][][]maths.Vec {
	made := map[float64][][]maths.Vec{}
	if shoe.Row.Guard != nil {
		made[guardOver] = append(made[guardOver], shoe.guardEdge(in))
	}
	if shoe.Row.Stay != nil {
		made[proud] = append(made[proud], shoe.stayThreads(in)...)
	}
	if shoe.Row.Counter != nil {
		made[proud] = append(made[proud], shoe.counterEdge(1, in), shoe.counterEdge(-1, in))
	}
	return made
}

// stayThreads is stayEdge in two lines, one on each stay. The stays do not
// meet at the foot of the laces, and thread cannot go over where they are not.
func (shoe *Shoe) stayThreads(in float64) [][]maths.Vec {
	left, right := []maths.Vec{}, []maths.Vec{}
	for _, at := range shoe.stayEdge(in) {
		aside := at.X - shoe.foot.at(shoe.foot.middle, at.Y)
		switch inner := stayMiddle - stayHalf + in; {
		case aside <= -inner:
			left = append(left, at)
		case aside >= inner:
			right = append(right, at)
		}
	}
	return [][]maths.Vec{left, right}
}

// stitches are a shoe's: one shape, and every place it is at.
func (shoe *Shoe) stitches() Part {
	row := shoe.Row.Stitch
	long, thick := row.Long*millimetre, row.Thick*millimetre
	made := Part{Name: "stitch", Stuff: row.Stuff, Shape: solid.Ball(maths.Vec{},
		[3]maths.Vec{maths.ZAxis, maths.XAxis, maths.YAxis}, [3]float64{long / 2, thick / 2, thick / 2})}
	for n := range max(row.Lines, 1) {
		for _, by := range []float64{proud, guardOver} { // in one order every time
			field := shoe.grown(by)
			for _, line := range shoe.seams((row.In + float64(n)*row.Apart) * millimetre)[by] {
				made.Each = append(made.Each, shoe.stitched(field, line, long, thick)...)
			}
		}
	}
	return made
}

// stitched is a stitch lying on a field at every step along a line.
func (shoe *Shoe) stitched(field func(maths.Vec) float64, line []maths.Vec, long, thick float64) []maths.Subspace {
	var made []maths.Subspace
	gone, next := 0.0, long
	for k := range len(line) - 1 {
		step := line[k+1].Sub(line[k])
		far := step.Len()
		for ; next < gone+far; next += long * (1 + stitchGap) {
			at, out := settled(field, line[k].Add(step.Scale((next-gone)/far)))
			along := step.Sub(out.Scale(step.Dot(out))).Unit()
			up, way := shoe.way(out), shoe.way(along)
			middle := shoe.foot.place(at.X, at.Y, at.Z).Add(up.Scale(thick * (.5 - stitchSunk)))
			made = append(made, maths.NewSubspace(middle, maths.Orientation{X: up.Cross(way), Y: up, Z: way}, 1))
		}
		gone += far
	}
	return made
}

// plate is a small flat plate threaded on the lowest lace.
func (shoe *Shoe) plate() Part {
	row := shoe.Row.Laces.Plate
	at, out := shoe.surface(0, 0, proud)
	thick := row.Thick * millimetre
	lace := shoe.Row.Laces.Thick * millimetre * (1 + laceBow) / 2 // to the top of it
	middle := shoe.foot.place(at.X, at.Y, at.Z).Add(shoe.way(out).Scale(lace + plateClear + thick/2))
	up, half := shoe.way(out), shoe.foot.across.Scale(row.Long*millimetre/2)
	return Part{Name: "plate", Stuff: row.Stuff, Shape: solid.Ribbon(
		[]maths.Vec{middle.Sub(half), middle.Add(half)}, []maths.Vec{up, up}, row.High*millimetre, thick)}
}

// sewn is what a shoe has over its pieces: a guard, a collar and stitches.
func (shoe *Shoe) sewn() []Part {
	var all []Part
	if shoe.Row.Guard != nil {
		all = append(all, shoe.guard())
	}
	if shoe.Row.Collar != nil {
		all = append(all, shoe.collar())
	}
	if shoe.Row.Stitch != nil {
		all = append(all, shoe.stitches())
	}
	if shoe.Row.Laces.Plate != nil {
		all = append(all, shoe.plate())
	}
	return all
}
