package barber

import (
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// What a reading says of the front of a head, where faces are looked at: the
// stripe of scalp along a parting, crop left bare between long pieces, and how
// the hairline goes round the temple.

// How a parting is looked at from above: in slabs from front to back, and in
// narrow bins to either side of it, in metres.
const (
	slabDeep = .012
	slabs    = 9
	binWide  = .0005
	binsHalf = 30
)

// stripe is the shade over one slab of a parting, bin by bin from its right.
type stripe [2 * binsHalf]float64

// partOver is how wide a stripe of scalp shows along the parting, in
// millimetres: the middle slab's, where less than half the skin is covered.
func (chair *chair) partOver(all []strandSeen) float64 {
	if chair.parting.None {
		return 0
	}
	var over [slabs]stripe
	var sown [slabs]int
	for _, one := range all {
		if slab := chair.slabOf(one.root); slab >= 0 {
			sown[slab]++
		}
		chair.shadeParting(&over, one)
	}
	const least = 40 // hairs in a slab that is on the scalp
	var widths []float64
	for i := range over {
		if sown[i] >= least {
			widths = append(widths, over[i].bare())
		}
	}
	slices.Sort(widths)
	return partOf(widths, .5) / mm
}

// slabOf is the slab of the parting a place is in, or less than nought. The
// first is where the whorl has let go of the hair.
func (chair *chair) slabOf(place maths.Vec) int {
	const begins = .055 // metres ahead of the whorl
	slab := math.Floor((place.Z - chair.at.whorl.Z - begins) / slabDeep)
	if slab < 0 || slab >= slabs || place.Y < chair.at.middle.Y {
		return -1
	}
	return int(slab)
}

// shadeParting adds what one hair covers near the parting, step by step.
func (chair *chair) shadeParting(over *[slabs]stripe, one strandSeen) {
	const reach = binsHalf * binWide
	from := one.root
	for _, place := range one.places {
		if math.Abs(from.X-chair.partingAt(from)) > reach {
			return
		}
		steps := max(1, math.Ceil(place.Sub(from).Len()/binWide))
		for i := range int(steps) {
			at := mixed(from, place, (float64(i)+.5)/steps)
			slab := chair.slabOf(at)
			bin := math.Floor((at.X - chair.partingAt(at) + reach) / binWide)
			if slab >= 0 && bin >= 0 && bin < 2*binsHalf {
				over[slab][int(bin)] += one.wide * place.Sub(from).Len() / steps
			}
		}
		from = place
	}
}

// bare is how wide the stripe is that is less than half covered, in metres.
func (over stripe) bare() float64 {
	const half = .5
	wide := 0.0
	for _, shade := range over {
		if math.Exp(-shade/(binWide*slabDeep)) > half {
			wide += binWide
		}
	}
	return wide
}

// How the edge of the hair is looked at along the face: in steps round the
// head from the middle of the forehead to the ear.
const (
	stepRound = .05 // radians
	stepsHalf = 25  // to either side
	edgeGirth = .09 // metres from the middle of the skull to the hairline
)

// stepOf is the step round the front that a place is in, or less than nought.
func (chair *chair) stepOf(place maths.Vec) int {
	round := math.Copysign(chair.at.round(place), place.X)
	step := math.Floor(round/stepRound) + stepsHalf
	if step < 0 || step >= 2*stepsHalf {
		return -1
	}
	return int(step)
}

// gapOf is the longest stretch of the hairline, in millimetres, that has only
// cropped hair with long hair on both sides of it.
func (chair *chair) gapOf(all []strandSeen) float64 {
	const rim, few = .025, 6 // metres in from the hairline, and hairs
	var long [2 * stepsHalf]int
	for _, one := range all {
		if step := chair.stepOf(one.root); step >= 0 && one.inside < rim &&
			one.long > cropped {
			long[step]++
		}
	}
	most, last := 0, -1
	for step, count := range long {
		if count < few {
			continue
		}
		if last >= 0 {
			most = max(most, step-last-1)
		}
		last = step
	}
	return float64(most) * stepRound * edgeGirth / mm
}

// cornerOf is how far the hairline stands out, in millimetres, from the
// straight way between the side of the forehead and the front of the ear. A
// hairline that comes down in a curve stands out a little, and a square one far.
func (chair *chair) cornerOf(all []strandSeen) float64 {
	const from, to = 8, 20 // steps round from the front
	line := chair.lineOf(all)
	most := 0.0
	for _, side := range []func(int) int{
		func(step int) int { return stepsHalf + step },
		func(step int) int { return stepsHalf - 1 - step }} {
		first, last := line[side(from)], line[side(to)]
		if first == 0 || last == 0 {
			continue // no hair grows there
		}
		falls := (last - first) / (to - from)
		slant := math.Cos(math.Atan(falls / (stepRound * edgeGirth)))
		for step := from + 1; step < to; step++ {
			off := line[side(step)] - first - falls*float64(step-from)
			most = max(most, off*slant)
		}
	}
	return most / mm
}

// lineOf is how high the hairline is at each step round the front, over the
// level of the eyes, and nought where no hair grows over it.
func (chair *chair) lineOf(all []strandSeen) (line [2 * stepsHalf]float64) {
	const low = .05 // the share of a step's hairs that are under its line
	var heights [2 * stepsHalf][]float64
	for _, one := range all {
		if step := chair.stepOf(one.root); step >= 0 && one.root.Y > chair.Eyes {
			heights[step] = append(heights[step], one.root.Y)
		}
	}
	for step := range heights {
		slices.Sort(heights[step])
		line[step] = partOf(heights[step], low)
	}
	return line
}
