package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// A bulkhead is a flat wall cut to the round of the hull it stands in. It is
// one piece with a smooth edge, where a wall laid up of strips climbs the hull
// in steps. Size is its width, height and thickness, and it stands on its
// middle, facing plus z.

// vehicleUnder is the round a bulkhead is cut to.
type vehicleUnder struct {
	// Middle is the hull's own middle, from the middle of the wall.
	Middle [2]float64 `yaml:"middle"`
	// Radius is the hull's, inside its plate.
	Radius float64 `yaml:"radius"`
}

// bulkheadCuts is how many places its curved edge is cut at: over a hull five
// metres round, steps no longer than 5 cm that turn by half a degree.
const bulkheadCuts = 192

// top is how high the wall may stand at a place across it.
func (under vehicleUnder) top(x, tall float64) float64 {
	out := x - under.Middle[0]
	room := under.Radius*under.Radius - out*out
	return min(tall/2, under.Middle[1]+math.Sqrt(max(room, 0)))
}

// reach is where the wall starts and stops, across, once it is cut: the round
// may be narrower at the wall's foot than the wall is.
func (under vehicleUnder) reach(wide, tall float64) (from, to float64) {
	down := -tall/2 - under.Middle[1]
	half := math.Sqrt(max(under.Radius*under.Radius-down*down, 0))
	return max(-wide/2, under.Middle[0]-half), min(wide/2, under.Middle[0]+half)
}

// checkBulkhead refuses a wall with no round, or one all outside it.
func (spec vehiclePartSpec) checkBulkhead() (maths.Box, error) {
	wide, tall, deep := spec.Size[0], spec.Size[1], spec.Size[2]
	if spec.Under == nil || !vehicleDims(wide, tall, deep, spec.Under.Radius) ||
		!vehicleValues(spec.Under.Middle[:], 10000) {
		return maths.Box{}, fmt.Errorf("bulkhead requires size [width, height, " +
			"depth] and under: {middle: [x, y], radius}")
	}
	from, to := spec.Under.reach(wide, tall)
	if down := -tall/2 - spec.Under.Middle[1]; to-from < deep ||
		math.Abs(down) >= spec.Under.Radius || down < 0 {
		return maths.Box{}, fmt.Errorf("the bulkhead's foot must be over the "+
			"hull's middle and inside its round of %.3f m", spec.Under.Radius)
	}
	return maths.NewBox(maths.V(from, -tall/2, -deep/2),
		maths.V(to, tall/2, deep/2)), nil
}

// bulkhead is the wall as a closed solid: two faces, and an edge all round.
func (spec vehiclePartSpec) bulkhead() bentSkin {
	wide, tall, half := spec.Size[0], spec.Size[1], spec.Size[2]/2
	from, to := spec.Under.reach(wide, tall)
	low := -tall / 2
	var made shell
	for i := range bulkheadCuts {
		a := from + (to-from)*float64(i)/bulkheadCuts
		b := from + (to-from)*float64(i+1)/bulkheadCuts
		up, on := spec.Under.top(a, tall), spec.Under.top(b, tall)
		made.flat(maths.V(a, low, half), maths.V(b, low, half),
			maths.V(b, on, half), maths.V(a, up, half))
		made.flat(maths.V(b, low, -half), maths.V(a, low, -half),
			maths.V(a, up, -half), maths.V(b, on, -half))
		made.flat(maths.V(a, up, half), maths.V(b, on, half),
			maths.V(b, on, -half), maths.V(a, up, -half))
		made.flat(maths.V(b, low, half), maths.V(a, low, half),
			maths.V(a, low, -half), maths.V(b, low, -half))
	}
	left, right := spec.Under.top(from, tall), spec.Under.top(to, tall)
	made.flat(maths.V(from, low, -half), maths.V(from, low, half),
		maths.V(from, left, half), maths.V(from, left, -half))
	made.flat(maths.V(to, low, half), maths.V(to, low, -half),
		maths.V(to, right, -half), maths.V(to, right, half))
	return made.form()
}
