package footwear

import (
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// How a shoe's shape is found, in metres where it is not said. All picked.
const (
	millimetre = .001
	shoeGrain  = .0018 // the side of the cells a part is found in
	shoeReach  = .0003 // and the step its way out is measured by
	proud      = .0012 // how far a piece sewn over another stands out
	rolled     = .003  // how round its edges are
	hollow     = .015  // how deep the leg goes in before the lining is seen
	legRoom    = .0016 // between the leg and the lining
	fullness   = 2.5   // the power of its cross section: two is an oval
	ridgeDeep  = .0016 // from the top of a ridge on a sole's wall to the groove
	wedgeTo    = .72   // the share of the foot where a wedge is as thick as High
	flareFrom  = .30   // and where a flared sole begins to be drawn out behind
	flareThin  = .66   // how much of its width is gone at the point
)

// Shoe is one shoe on one foot.
type Shoe struct {
	Row   Row
	foot  *Foot
	print []pattern.Flat
	wall  float64
	// High is how far its wearer is off the ground.
	High float64
	// Right is the right foot's, which is cut from its own piece of a print.
	Right bool
	// Empty is a shoe with no foot in it: it is hollow all the way down.
	Empty bool
	// tops is how high the upper is along its middle, for laying a print on.
	tops []float64
}

// Fit is a shoe made on a foot.
func Fit(row Row, foot *Foot) *Shoe {
	wall := row.Wall * millimetre
	made := &Shoe{Row: row, foot: foot, wall: wall, High: row.Sole.High * millimetre,
		print: foot.print(wall, row.Room*millimetre)}
	field := made.grown(0)
	for k := range stations {
		y := (float64(k) + .5) / stations * foot.long
		made.tops = append(made.tops, outward(field, maths.V(foot.at(foot.middle, y), y, inward), maths.ZAxis).Z)
	}
	return made
}

// joined is the lesser of two distances, rounded where they are alike.
func joined(one, two, width float64) float64 {
	near := max(width-math.Abs(one-two), 0) / width
	return min(one, two) - width*near*near/4
}

// cut is the greater of two distances, rounded where they are alike.
func cut(one, two, width float64) float64 { return -joined(-one, -two, width) }

// plan is how far a place is outside the shoe's print, seen from above.
func (shoe *Shoe) plan(x, y float64) float64 {
	far := pattern.ToLine(shoe.print, pattern.Flat{x, y}, true)
	if pattern.Inside(shoe.print, pattern.Flat{x, y}) {
		return -far
	}
	return far
}

// topline is how high the opening is at a place along the foot. Ahead of the
// leg it is over the instep, which it must not cut flat.
func (shoe *Shoe) topline(y float64) float64 {
	const spread = .052         // from the ankle to where it is highest
	const from, to = .046, .064 // and to where the leg ends
	foot, over, along := shoe.foot, .006, y
	if shoe.Row.Throat > 0 {
		over = .0015 // a slip-on's front edge lies on the foot
		y = shoe.behind(y)
	}
	away := min(math.Abs(y-foot.ankle)/spread, 1.2)
	line := (shoe.Row.Top + shoe.Row.Rise*away*away) * millimetre
	if back := shoe.Row.Back * millimetre; back > 0 { // low behind, and up to the instep
		line = back + (line-back)*maths.Smooth(foot.ankle-.014, foot.ankle+from, y)
	}
	instep := foot.at(foot.high, along) + shoe.wall + over
	return line + max(instep-line, 0)*maths.Smooth(foot.ankle+from, foot.ankle+to, y)
}

// highest is the most the opening comes to, anywhere along the foot.
func (shoe *Shoe) highest() float64 {
	const stride = .004
	most := 0.0
	for y := 0.0; y < shoe.foot.long; y += stride {
		most = max(most, shoe.topline(y))
	}
	return most
}

// legOff is about how far a place is from the leg, so much thicker.
func (shoe *Shoe) legOff(x, y, z, thick float64) float64 {
	return shoe.foot.reached(x, shoe.behind(y), z) - thick
}

// behind is a place along the foot as it is to the leg, for an opening that
// comes farther ahead than the leg does: the leg is drawn out that far.
func (shoe *Shoe) behind(y float64) float64 {
	return y - min(max(y-shoe.foot.ankle, 0), shoe.Row.Throat*millimetre)
}

// body is the outside of the upper, so much bigger all round, with no
// opening in it.
func (shoe *Shoe) body(x, y, grown float64) solid.Column { return shoe.bodyTo(x, y, grown, 0) }

// bodyTo is body with its opening so much higher.
func (shoe *Shoe) bodyTo(x, y, grown, raised float64) solid.Column {
	foot := shoe.foot
	plan := shoe.plan(x, y) - grown
	toward := maths.Smooth(.60*foot.long, .86*foot.long, y)
	round := (foot.at(foot.half, y)+shoe.wall)*(1-toward) + .027*toward
	const most = .074 // the leg takes over above this
	top := min(max(foot.at(foot.high, y)+shoe.wall, shoe.Row.Toe*millimetre), most) + grown
	aside := max(1+plan/round, 0)
	return func(z float64) float64 {
		over := math.Pow(math.Pow(aside, fullness)+math.Pow(max(z, 0)/top, fullness), 1/fullness)
		last := (over - 1) * min(round, top)
		line := shoe.topline(y) + raised
		leg := cut(shoe.legOff(x, y, z, shoe.wall+grown), z-line, rolled)
		return cut(cut(joined(last, leg, .020), z-line, rolled), -.004-z, .001)
	}
}

// upper is body with the hole the leg goes in by, set back so far.
func (shoe *Shoe) upper(x, y, grown float64) solid.Column {
	body, inside := shoe.body(x, y, grown), shoe.inside(x, y, -grown)
	return func(z float64) float64 { return cut(body(z), -inside(z), rolled/2) }
}

// inside is the hole the foot goes in by, so much smaller. An empty shoe's
// goes all the way down.
func (shoe *Shoe) inside(x, y, shrunk float64) solid.Column {
	line := shoe.topline(y)
	if !shoe.Empty {
		return func(z float64) float64 {
			return cut(shoe.legOff(x, y, z, legRoom-shrunk), line-hollow-z, rolled)
		}
	}
	last := shoe.body(x, y, -shoe.wall-shrunk)
	// a shoe low behind has its leg's hole no deeper than its own floor
	floor := max(line-2*hollow, rolled)
	return func(z float64) float64 {
		return joined(max(last(z), -z), cut(shoe.legOff(x, y, z, legRoom-shrunk), floor-z, rolled), rolled)
	}
}

// capLine is where the toe's cap begins, so far aside.
func (shoe *Shoe) capLine(x float64) float64 {
	foot := shoe.foot
	at := shoe.Row.Cap.At * foot.long
	aside := math.Abs(x-foot.at(foot.middle, at)) / (foot.at(foot.half, at) + shoe.wall)
	// a wing comes to a point in the middle and sweeps back down each side
	return at + shoe.Row.Cap.Wing*millimetre*(.35-math.Pow(aside, .8)*1.35)
}

// overs are the pieces sewn over the upper.
func (shoe *Shoe) overs() []Part {
	foot, row := shoe.foot, shoe.Row
	var all []Part
	add := func(name string, stuff Stuff, outside func(x, y, z float64) float64) {
		all = append(all, Part{Name: name, Stuff: stuff, Shape: shoe.contoured(func(x, y float64) solid.Column {
			upper := shoe.upper(x, y, proud)
			return func(z float64) float64 { return cut(upper(z), outside(x, y, z), proud) }
		})})
	}
	if row.Cap != nil {
		add("cap", row.Cap.Stuff, func(x, y, _ float64) float64 { return shoe.capLine(x) - y })
	}
	if row.Counter != nil {
		add("counter", row.Counter.Stuff, func(_, y, z float64) float64 {
			return max(y+.55*z-row.Counter.To*foot.long, z-shoe.topline(y)+.008)
		})
	}
	if row.Stay != nil {
		end := shoe.throatEnd()
		add("stay", *row.Stay, func(x, y, _ float64) float64 {
			aside := math.Abs(math.Abs(x-foot.at(foot.middle, y))-stayMiddle) - stayHalf
			return max(aside, y-end, foot.ankle+.014-y)
		})
	}
	return all
}

// The stays, one down each side of the laces: how far the middle of each is
// from the laces' own middle, and half its width, in metres.
const stayMiddle, stayHalf = .0165, .0095

// waisted is how far each side of the sole is drawn in at a place along it:
// most under the arch, and not at all at the heel or the ball.
func (shoe *Shoe) waisted(y float64) float64 {
	const from, narrowest, to = .20, .42, .68 // shares of the foot
	along := y / shoe.foot.long
	return shoe.Row.Sole.Waist * millimetre * maths.Smooth(from, narrowest, along) * (1 - maths.Smooth(narrowest, to, along))
}

// flared is where a place by the heel would be on a plan that is not drawn out
// behind to a point.
func (shoe *Shoe) flared(x, y float64) (float64, float64) {
	from := flareFrom * shoe.foot.long
	if y >= from {
		return x, y
	}
	most := from + (shoe.Row.Wall+shoe.Row.Sole.Edge)*millimetre // to the back of the usual one
	share := (from - y) / (most + shoe.Row.Sole.Flare*millimetre)
	middle := shoe.foot.at(shoe.foot.middle, y)
	return middle + (x-middle)/(1-flareThin*math.Pow(min(share, 1), 2.2)), from - share*most
}

// soles are the sole and what is under it.
func (shoe *Shoe) soles() []Part {
	sole, foot := shoe.Row.Sole, shoe.foot
	high, lip, edge := sole.High*millimetre, sole.Lip*millimetre, sole.Edge*millimetre
	bottom := func(y float64) float64 { // the arch, steep behind and slow ahead
		along := y / foot.long
		return high - sole.Arch*millimetre*maths.Smooth(.285, .305, along)*(1-maths.Smooth(.40, .60, along)) +
			sole.Wedge*millimetre*(1-along/wedgeTo) - sole.Spring*millimetre*math.Pow(maths.Smooth(.62, 1.12, along), 1.3)
	}
	layer := func(x, y, low, top, out float64) solid.Column {
		plan := shoe.plan(x, y) - out + shoe.waisted(y)
		drawn := plan
		if sole.Flare > 0 {
			drawn = shoe.plan(shoe.flared(x, y)) - out
		}
		return func(z float64) float64 {
			lugs, plan := 0.0, plan
			if sole.Flare > 0 { // most a third of the way down
				down := -z / high
				plan += (drawn - plan) * maths.Smooth(-.05, .30, down) * (1 - maths.Smooth(.45, 1.05, down))
			}
			if sole.Ridges > 0 {
				plan += ridgeDeep * (1 - math.Cos(2*math.Pi*z/(sole.Ridges*millimetre))) / 2
			}
			if sole.Lugs > 0 && plan > -.012 && math.Sin(2*math.Pi*y/.0165) > .25 {
				lugs = sole.Lugs * millimetre
			}
			return cut(plan, max(z-top, -z-low+lugs), .0022)
		}
	}
	thin := sole.Thin * millimetre
	if sole.Under == nil {
		return []Part{{Name: "sole", Stuff: sole.Stuff, Shape: shoe.contoured(func(x, y float64) solid.Column {
			return layer(x, y, bottom(y), lip, edge)
		})}}
	}
	return []Part{{Name: "sole", Stuff: sole.Stuff, Shape: shoe.contoured(func(x, y float64) solid.Column {
		upper := layer(x, y, bottom(y)-thin, lip, edge)
		return func(z float64) float64 { return max(upper(z), thin-bottom(y)-z) }
	})}, {Name: "outsole", Stuff: *sole.Under, Shape: shoe.contoured(func(x, y float64) solid.Column {
		return layer(x, y, bottom(y), thin-bottom(y)+.0004, edge+.0006)
	})}}
}

// Along is the way a shoe points, on its wearer.
func (shoe *Shoe) Along() maths.Vec { return shoe.foot.along }

// Pitch is how far a shoe's toe must be tipped up for its sole to lie flat on
// the ground: less than nought where it is thicker under the heel.
func (shoe *Shoe) Pitch() float64 {
	return -math.Atan(shoe.Row.Sole.Wedge * millimetre / (wedgeTo * shoe.foot.long))
}

// contoured is the skin of a field in the foot's own ways, put on the foot.
func (shoe *Shoe) contoured(field func(x, y float64) solid.Column) *solid.Shape {
	return shoe.contouredBy(shoeGrain, field)
}

// contouredBy is contoured, found in cells of another size.
func (shoe *Shoe) contouredBy(grain float64, field func(x, y float64) solid.Column) *solid.Shape {
	room := .012 // the foot and the leg run into each other in five of them
	if shoe.Row.Strap != nil {
		room += shoe.strapHigh()
	}
	low, high := shoe.print[0], shoe.print[0]
	for _, at := range shoe.print {
		low = pattern.Flat{min(low[0], at[0]), min(low[1], at[1])}
		high = pattern.Flat{max(high[0], at[0]), max(high[1], at[1])}
	}
	top := room + shoe.highest()
	if shoe.Row.Tongue != nil {
		top += shoe.Row.Tongue.High * millimetre
	}
	sole := shoe.Row.Sole
	points, faces := solid.Contour(field, maths.NewBox(
		maths.V(low[0]-room, low[1]-room-sole.Flare*millimetre, -shoe.High-sole.Wedge*millimetre-room),
		maths.V(high[0]+room, high[1]+room, top)), grain)
	on, out := solid.Polished(func(at maths.Vec) float64 { return field(at.X, at.Y)(at.Z) }, points, shoeReach)
	made := &solid.Shape{Faces: faces}
	for i, at := range on {
		made.Points = append(made.Points, shoe.foot.place(at.X, at.Y, at.Z))
		made.Out = append(made.Out, shoe.way(out[i]))
	}
	return solid.Tidied(made)
}

// way turns a way in the foot's own ways to one in space.
func (shoe *Shoe) way(at maths.Vec) maths.Vec {
	return shoe.foot.across.Scale(at.X).Add(shoe.foot.along.Scale(at.Y)).Add(maths.V(0, at.Z, 0))
}
