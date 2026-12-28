package eyewear

import (
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// Flowers are small flowers of cut stones on each side of a front, piled over
// its rim between two angles up from straight out, in degrees: five petals of
// one stuff round a stone of another. Wide is a usual one, in millimetres.
type Flowers struct {
	Petal Stuff   `yaml:"petal"`
	Stone Stuff   `yaml:"stone"`
	Count int     `yaml:"count"`
	Wide  float64 `yaml:"wide"`
	From  float64 `yaml:"from"`
	To    float64 `yaml:"to"`
}

// How flowers are piled. All picked.
const (
	petals     = 5
	petalWide  = .40 // half a petal's width, as a share of its length
	petalFrom  = .13 // where one begins, as a share of a flower's radius
	petalLift  = .20 // radians a petal stands up from flat
	stoneWide  = .24 // a stone's radius, as a share of the flower's
	stoneSides = 8
	pileAcross = 1.9 // the pile's width, in rims
	pileHigh   = .50 // how far the highest stands over the lowest, in flowers
	pileLean   = .50 // radians a flower may lean from straight ahead
	pileOdd    = .38 // how much smaller the smallest is than the largest
)

// blossom is one flower's petals, or its stone, a metre in radius, facing z.
func blossom() (petal, stone *solid.Shape) {
	one := solid.Marquise(petalWide)
	var all []*solid.Shape
	for k := range petals {
		turn := maths.About(maths.ZAxis, 2*math.Pi*float64(k)/petals).Then(maths.About(maths.YAxis, -petalLift))
		all = append(all, one.Set(turn.Out(maths.V(petalFrom, 0, 0)), turn, 1-petalFrom))
	}
	return solid.Together(all), solid.Brilliant(stoneSides).Set(maths.V(0, 0, .16), maths.About(maths.ZAxis, 0), stoneWide)
}

// scattered is one of a run of numbers from nought to one that fall evenly
// however many are taken, in a base of its own. (Halton 1960.)
func scattered(number, base int) float64 {
	share, made := 1.0, 0.0
	for number++; number > 0; number /= base {
		share /= float64(base)
		made += share * float64(number%base)
	}
	return made
}

// flowers are where each flower goes, on the head: over the rim, the first
// flat against it and the later ones on top, each with a lean and a turn of
// its own. The two sides are not alike.
func (made *Glasses) flowers() []maths.Subspace {
	row, one := made.Row.Made.Flowers, made.front
	var all []maths.Subspace
	for k := range row.Count * len(signs) {
		sign := signs[k%len(signs)]
		angle := (row.From + (row.To-row.From)*scattered(k, 2)) * math.Pi / 180
		size := one.unit * row.Wide / 2 * (1 - pileOdd*scattered(k, 5))
		rise := float64(k) / float64(row.Count*len(signs))
		at := one.onRim(angle, .5+pileAcross*(scattered(k, 3)-.5))
		flat := maths.V(sign*(one.middle+at[0]), at[1], one.unit*(row.Wide*pileHigh*rise+made.Row.Rim.Deep/2+.2))
		lean := maths.V(pileLean*(scattered(k, 7)-.5), pileLean*(scattered(k, 11)-.5), 1).Unit()
		// a petal out to one side of it, and round by some amount
		sine, cosine := math.Sincos(2 * math.Pi * scattered(k, 13))
		aside := maths.V(cosine, sine, 0)
		aside = aside.Sub(lean.Scale(aside.Dot(lean))).Unit()
		way := func(to maths.Vec) maths.Vec { return made.turn.Out(one.turned(flat, to)) }
		all = append(all, maths.NewSubspace(made.placed(flat),
			maths.Orientation{X: way(aside), Y: way(lean.Cross(aside)), Z: way(lean)}, size))
	}
	return all
}

// onRim is a place on the rim at an angle up from straight out, by the lens's
// own proportions, and a share of the way from its hole to its edge.
func (one *front) onRim(angle, share float64) [2]float64 {
	sine, cosine := math.Sincos(angle)
	x, y := cosine*one.row.Lens.Wide, sine*one.row.Lens.High
	long := math.Hypot(x, y)
	x, y = x/long, y/long
	far := 0.0
	for step := one.unit / 4; one.open(far*x, far*y) < 0; {
		far += step
	}
	far += share * one.width(x, y)
	return [2]float64{far * x, far * y}
}
