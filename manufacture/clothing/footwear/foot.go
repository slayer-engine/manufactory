package footwear

import (
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
)

// ErrFootwear is a shoe that cannot be made, or a foot it cannot be made for.
var ErrFootwear = errors.New("wardrobe/footwear: this cannot be worn")

// How a foot is measured, in metres. All picked.
const (
	stations  = 32   // places along the foot it is measured at
	footReach = .30  // from the ankle, past which nothing is of this foot
	soleHigh  = .055 // under this a foot is measured for its length
	treadHigh = .028 // and under this for its width, clear of the ankle bones
	legLow    = .07  // the leg is measured from here
	legStep   = .01
	legCuts   = 24
	evenings  = 4 // times the measures are evened, so that a shoe has no toes in it
)

// round is one level cut of the leg: its middle along the foot and across
// it, and half its size each way.
type round struct{ across, along, wide, deep float64 }

// Foot is one foot as a shoemaker has it: how wide and high it is at places
// along it, and the leg over it. It is measured each time and kept nowhere.
type Foot struct {
	heel, across, along maths.Vec // the back of the heel on the ground, and two ways
	long                float64
	half, middle, high  []float64
	leg                 []round
	ankle               float64 // how far along the leg comes in
	outline             outline
}

// Seen measures a foot that stands on level ground: the skin's points, and
// where its ankle and the other one are.
func Seen(skin []maths.Vec, ankle, other maths.Vec) (*Foot, error) {
	var near []maths.Vec
	ground := math.Inf(1)
	for _, at := range skin {
		mine := math.Hypot(at.X-ankle.X, at.Z-ankle.Z)
		if mine < footReach && mine < math.Hypot(at.X-other.X, at.Z-other.Z) && at.Y < ankle.Y+footReach {
			near = append(near, at)
			ground = min(ground, at.Y)
		}
	}
	if len(near) == 0 {
		return nil, fmt.Errorf("%w: there is no skin near the ankle", ErrFootwear)
	}
	made := &Foot{}
	made.along = footWay(near, ground)
	made.across = made.along.Cross(maths.YAxis)
	low, high := math.Inf(1), math.Inf(-1)
	for _, at := range near {
		if at.Y < ground+soleHigh {
			low, high = min(low, at.Dot(made.along)), max(high, at.Dot(made.along))
		}
	}
	aside := ankle.Dot(made.across)
	made.heel = made.along.Scale(low).Add(made.across.Scale(aside)).Add(maths.V(0, ground, 0))
	made.long, made.ankle = high-low, ankle.Dot(made.along)-low
	if made.long < 2*soleHigh || made.long > footReach {
		return nil, fmt.Errorf("%w: a foot that is not flat on the ground", ErrFootwear)
	}
	made.measured(near)
	return made, nil
}

// footWay is which way a foot points: the long way of its print.
func footWay(near []maths.Vec, ground float64) maths.Vec {
	var count, x, z, xx, xz, zz float64
	for _, at := range near {
		if at.Y < ground+soleHigh/2 {
			count, x, z = count+1, x+at.X, z+at.Z
			xx, xz, zz = xx+at.X*at.X, xz+at.X*at.Z, zz+at.Z*at.Z
		}
	}
	xx, xz, zz = xx/count-x*x/count/count, xz/count-x*z/count/count, zz/count-z*z/count/count
	sine, cosine := math.Sincos(.5 * math.Atan2(2*xz, zz-xx))
	return maths.V(sine, 0, cosine) // a wearer faces along z
}

// flat is a place in the foot's own ways: across, along, and up.
func (foot *Foot) flat(at maths.Vec) (across, along, up float64) {
	off := at.Sub(foot.heel)
	return off.Dot(foot.across), off.Dot(foot.along), off.Y
}

// place is flat undone.
func (foot *Foot) place(across, along, up float64) maths.Vec {
	return foot.heel.Add(foot.across.Scale(across)).Add(foot.along.Scale(along)).Add(maths.V(0, up, 0))
}

// span is the least and the most of some numbers.
type span struct{ low, high float64 }

// add takes one more number in.
func (one *span) add(value float64) { one.low, one.high = min(one.low, value), max(one.high, value) }

// spans are so many of them with nothing in yet.
func spans(count int) []span {
	made := make([]span, count)
	for i := range made {
		made[i] = span{math.Inf(1), math.Inf(-1)}
	}
	return made
}

// measured takes the foot's widths and heights, and the leg's.
func (foot *Foot) measured(near []maths.Vec) {
	wide, high := spans(stations), spans(stations)
	legWide, legDeep := spans(legCuts), spans(legCuts)
	for _, at := range near {
		across, along, up := foot.flat(at)
		if k := int(along / foot.long * stations); k >= 0 && k < stations && up < 2*soleHigh {
			if up < treadHigh {
				wide[k].add(across)
			}
			high[k].add(up)
		}
		if k := int((up - legLow) / legStep); k >= 0 && k < legCuts && up >= legLow && along < foot.ankle+soleHigh*1.6 {
			legWide[k].add(across)
			legDeep[k].add(along)
		}
	}
	for k := range stations {
		foot.half = append(foot.half, (wide[k].high-wide[k].low)/2)
		foot.middle = append(foot.middle, (wide[k].high+wide[k].low)/2)
		foot.high = append(foot.high, high[k].high)
	}
	for k := range legCuts {
		foot.leg = append(foot.leg, round{across: (legWide[k].high + legWide[k].low) / 2, along: (legDeep[k].high + legDeep[k].low) / 2,
			wide: (legWide[k].high - legWide[k].low) / 2, deep: (legDeep[k].high - legDeep[k].low) / 2})
	}
	for _, line := range [][]float64{foot.half, foot.middle, foot.high} {
		mended(line)
	}
	foot.legMended()
	foot.outlined(near)
}

// mended fills the places where nothing was found, and evens the rest.
func mended(line []float64) {
	empty := func(value float64) bool { return math.IsNaN(value) || math.IsInf(value, 0) }
	// the first places may be empty too, and take the first that is not
	for k := len(line) - 2; k >= 0; k-- {
		if empty(line[k]) && !empty(line[k+1]) && k < len(line)/4 {
			line[k] = line[k+1]
		}
	}
	for k, value := range line {
		if empty(value) {
			line[k] = line[max(k-1, 0)]
		}
	}
	for range evenings {
		before := line[0]
		for k := 1; k < len(line)-1; k++ {
			was := line[k]
			line[k] = was/2 + (before+line[k+1])/4
			before = was
		}
	}
}

// legMended is mended for each number of the leg's cuts.
func (foot *Foot) legMended() {
	for _, pick := range []func(*round) *float64{
		func(one *round) *float64 { return &one.across }, func(one *round) *float64 { return &one.along },
		func(one *round) *float64 { return &one.wide }, func(one *round) *float64 { return &one.deep }} {
		line := make([]float64, len(foot.leg))
		for k := range foot.leg {
			line[k] = *pick(&foot.leg[k])
		}
		mended(line)
		for k := range foot.leg {
			*pick(&foot.leg[k]) = line[k]
		}
	}
}

// at is a measure at a place along the foot, between the stations.
func (foot *Foot) at(line []float64, along float64) float64 {
	from := min(max(along/foot.long*stations-.5, 0), stations-1)
	k := min(int(from), stations-2)
	share := from - float64(k)
	return line[k]*(1-share) + line[k+1]*share
}

// legAt is the leg's cut at a height.
func (foot *Foot) legAt(up float64) round {
	from := min(max((up-legLow)/legStep-.5, 0), legCuts-1)
	k := min(int(from), legCuts-2)
	share := from - float64(k)
	one, two := foot.leg[k], foot.leg[k+1]
	mix := func(a, b float64) float64 { return a*(1-share) + b*share }
	return round{mix(one.across, two.across), mix(one.along, two.along), mix(one.wide, two.wide), mix(one.deep, two.deep)}
}

// print is the outline a shoe has on the ground, so much bigger than the
// foot, rounded at the heel and the toe.
func (foot *Foot) print(wall, toe float64) []pattern.Flat {
	const heelRound, bluntest, longer, steps = .034, .026, 1.1, 44
	first, last := -wall, foot.long+toe
	// a shoe with room past the toes comes to more of a point
	toeRound := bluntest + longer*toe
	var left, right []pattern.Flat
	for k := range steps + 1 {
		// closer together at the ends, where it turns
		share := (1 - math.Cos(math.Pi*float64(k)/steps)) / 2
		along := first + share*(last-first)
		inner := min(max(along, heelRound), foot.long-.028)
		half := foot.at(foot.half, inner) + wall
		if past := (first + heelRound - along) / heelRound; past > 0 {
			half *= math.Sqrt(max(1-past*past, 0))
		}
		if past := (along - last + toeRound) / toeRound; past > 0 {
			half *= math.Pow(max(1-math.Pow(past, 2.3), 0), 1/2.1)
		}
		middle := foot.at(foot.middle, inner)
		right = append(right, pattern.Flat{middle + half, along})
		left = append(left, pattern.Flat{middle - half, along})
	}
	made := right
	for k := steps - 1; k > 0; k-- {
		made = append(made, left[k])
	}
	return made
}
