package larder

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Plan is what a tin, a box or a crock is seen from above: a rectangle with
// round corners. A corner as big as both halves is a circle, and one as big as
// the smaller is a tin with round ends. Wide and Deep are half across.
type Plan struct{ Wide, Deep, Corner float64 }

// How a plan is cut.
const (
	planArc  = 24    // pieces round each corner
	planSide = 6     // pieces along each side
	planLeft = .0003 // the smallest corner left when it is drawn inward
)

// station is a place on a plan's edge: its corner's middle, the way out, and
// how far round the edge it is.
type station struct {
	middle, out [2]float64
	round       float64
}

// stations go once round from the middle of the back, by the left as one looks
// at the front, and end where they began.
func (plan Plan) stations() []station {
	hands := [4][2]float64{{-1, -1}, {-1, 1}, {1, 1}, {1, -1}}
	back := station{middle: [2]float64{0, -(plan.Deep - plan.Corner)},
		out: [2]float64{0, -1}}
	all := []station{back}
	side := func(to station) {
		from := all[len(all)-1]
		for i := 1; i < planSide; i++ {
			share := float64(i) / planSide
			all = append(all, station{out: to.out, middle: [2]float64{
				from.middle[0] + (to.middle[0]-from.middle[0])*share,
				from.middle[1] + (to.middle[1]-from.middle[1])*share}})
		}
	}
	for corner, hand := range hands {
		middle := [2]float64{hand[0] * (plan.Wide - plan.Corner),
			hand[1] * (plan.Deep - plan.Corner)}
		for i := range planArc + 1 {
			angle := math.Pi / 2 * (float64(corner) + float64(i)/planArc)
			sine, cosine := math.Sincos(angle)
			here := station{middle: middle, out: [2]float64{-sine, -cosine}}
			if i == 0 {
				side(here)
			}
			all = append(all, here)
		}
	}
	side(back)
	return plan.measured(append(all, back))
}

// measured says how far round the edge each station is, as a share.
func (plan Plan) measured(all []station) []station {
	for i := range all {
		if i == 0 {
			continue
		}
		a, b := plan.at(all[i-1], 0), plan.at(all[i], 0)
		all[i].round = all[i-1].round + math.Hypot(b[0]-a[0], b[1]-a[1])
	}
	whole := all[len(all)-1].round
	for i := range all {
		all[i].round /= whole
	}
	return all
}

// Edge is how long the plan's edge is.
func (plan Plan) Edge() float64 {
	return 4*(plan.Wide+plan.Deep-2*plan.Corner) + fullTurn*plan.Corner
}

// at is a station moved so far in from the edge.
func (plan Plan) at(here station, in float64) [2]float64 {
	past := max(0, in-plan.Corner+planLeft)
	left := max(plan.Corner-in, planLeft)
	var place [2]float64
	for axis, middle := range here.middle {
		middle = math.Copysign(max(math.Abs(middle)-past, 0), middle)
		place[axis] = middle + left*here.out[axis]
	}
	return place
}

// room is how far a place is from the plan's edge, and the way to it.
func (plan Plan) room(at maths.Vec) (float64, maths.Vec) {
	x := math.Abs(at.X) - (plan.Wide - plan.Corner)
	z := math.Abs(at.Z) - (plan.Deep - plan.Corner)
	right, front := math.Copysign(1, at.X), math.Copysign(1, at.Z)
	if x > 0 && z > 0 {
		off := math.Hypot(x, z)
		return plan.Corner - off, maths.V(right*x/off, 0, front*z/off)
	}
	if x > z {
		return plan.Corner - x, maths.V(right, 0, 0)
	}
	return plan.Corner - z, maths.V(0, 0, front)
}

// Loft carries a line of [how far in, how high] round the plan. A line that
// goes up its outside faces out. Shift, where it is not nil, moves the surface
// in at a share of the way round. Closed joins the last ring to its middle.
func (skin *Skin) Loft(plan Plan, line [][2]float64, closed bool,
	shift func(round float64) float64) {
	stations := plan.stations()
	across := len(stations) - 1
	const inner = 5 // rings from a lid's last step to its middle
	first, rings := len(skin.Corners), len(line)
	low, high := line[0][1], line[0][1]
	for _, p := range line {
		low, high = min(low, p[1]), max(high, p[1])
	}
	add := func(p [2]float64, shrunk float64) {
		for _, here := range stations {
			in := p[0]
			if shift != nil {
				in += shift(here.round)
			}
			spot := plan.at(here, in)
			skin.Corners = append(skin.Corners,
				maths.V(spot[0]*shrunk, p[1], spot[1]*shrunk))
			skin.Paint = append(skin.Paint, maths.V(here.round,
				(p[1]-low)/max(high-low, 1e-9), 0))
		}
	}
	for _, p := range line {
		add(p, 1)
	}
	if closed {
		for i := range inner {
			add(line[len(line)-1], 1-float64(i+1)/inner)
		}
		rings += inner
	}
	skin.Grid(first, rings-1, across)
}

// FromAbove makes a skin's chart what is seen from over it, so that a picture
// lies on a lid: across the plan, and from its front to its back.
func (skin *Skin) FromAbove(plan Plan, in float64) {
	wide, deep := plan.Wide-in, plan.Deep-in
	for i, at := range skin.Corners {
		skin.Paint[i] = maths.V(.5+at.X/(2*wide), .5-at.Z/(2*deep), 0)
	}
}
