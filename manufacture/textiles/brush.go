package textiles

import (
	"math"

	"github.com/slayer-engine/scrith/maths/noise"
)

// Brush lays a petal or a leaf down as a loaded brush does, from its foot to
// its tip: in streaks as wide as its hairs, each of its own colour and each
// ending in its own place, and going bare as the paint runs out.
type Brush struct {
	// Colours are what is on the brush, from the deepest to the palest.
	Colours []Colour `yaml:"colours"`
	// Hair is from one streak to the next, in metres.
	Hair float64 `yaml:"hair"`
	// Ragged is how much shorter the shortest streak is, as a share, and Dry
	// how bare the far end goes, from nought to one.
	Ragged float64 `yaml:"ragged"`
	Dry    float64 `yaml:"dry"`
}

// Line is ink drawn over a petal or a leaf by a pen that runs dry: round its
// edge and up the middle, or a leaf's veins.
type Line struct {
	Colour Colour  `yaml:"colour"`
	Wide   float64 `yaml:"wide"`
	// Off is how far the pen missed the paint by, across and up.
	Off [2]float64 `yaml:"off"`
	Dry float64    `yaml:"dry"`
}

// How paint and ink go on. All picked, by eye.
const (
	bareFrom  = .50   // of the noise, over which a wet stroke is bare
	streaky   = .85   // how much two streaks differ
	paler     = .40   // how much paler a stroke is at its tip than its foot
	wavers    = .13   // of its width, how far a stroke's edge wavers
	scratches = .0006 // metres between the breaks across a line
	skips     = .0050 // and along it
	leastInk  = .45   // of its width, where the pen hardly touches
)

// blade is where a place is on one petal or leaf: a share of the way to its
// tip, how far aside, how long it is, and which of its ring it is.
type blade struct {
	share, aside, long float64
	kept               uint64
	mark               *Mark
}

// half is half a blade's width a share of the way to its tip.
func (one blade) half(share float64) float64 {
	if share <= 0 || share >= 1 {
		return 0
	}
	if one.mark.Petals > 0 {
		// fuller toward the tip than a sunflower's petal
		return one.mark.Wide[0] / 2 * 1.62 * math.Pow(share, .75) * math.Pow(1-share, .42)
	}
	return one.mark.Wide[0] / 2 * 2.3 * math.Pow(share, .6) * (1 - share)
}

// blade is the petal or the leaf a place is on, or beside.
func (mark *Mark) blade(u, v float64) blade {
	if mark.Petals == 0 {
		from, to := mark.Leaf[0], mark.Leaf[1]
		x, y := to[0]-from[0], to[1]-from[1]
		long := math.Hypot(x, y)
		x, y = x/long, y/long
		return blade{share: ((u-from[0])*x + (v-from[1])*y) / long, aside: (v-from[1])*x - (u-from[0])*y,
			long: long, kept: uint64(math.Float64bits(from[0]+3*to[0]+7*to[1]) >> 40), mark: mark}
	}
	each := 2 * math.Pi / float64(mark.Petals)
	round := math.Atan2(v, u) - mark.Turn*math.Pi/180
	index := math.Round(round / each)
	kept := math.Mod(index+float64(mark.Petals), float64(mark.Petals))
	long := (mark.To - mark.From) * (1 + .10*math.Sin(5.3*kept+mark.Turn))
	round += .10*each*math.Sin(3.7*kept) - index*each
	sine, cosine := math.Sincos(round)
	far := math.Hypot(u, v)
	return blade{share: (far*cosine - mark.From) / long, aside: far * sine, long: long,
		kept: uint64(kept) + uint64(mark.Petals)*31 + uint64(mark.Turn+360), mark: mark}
}

// painted is a mark's colour where it is laid on with a brush, or inked.
func (mark *Mark) painted(u, v float64) (Colour, bool) {
	colour, on := Colour{}, false
	if mark.Brush != nil {
		colour, on = mark.Brush.at(mark.blade(u, v))
	}
	if mark.Line != nil && mark.Line.on(mark.blade(u-mark.Line.Off[0], v-mark.Line.Off[1])) {
		return mark.Line.Colour, true
	}
	return colour, on
}

// at is the paint at a place on a blade, and whether there is any.
func (brush *Brush) at(one blade) (Colour, bool) {
	hair, seed := one.aside/brush.Hair, 400+one.kept*17
	short := brush.Ragged * (.5 + noise.Gradient(seed, hair, .5, 0))
	share := one.share / (1 - min(max(short, 0), .6))
	edge := one.half(share) * (1 + wavers*noise.Fractal(seed+1, share*7, math.Copysign(3, one.aside), 0, 2))
	if share <= 0 || share >= 1 || math.Abs(one.aside) > edge {
		return Colour{}, false
	}
	if noise.Fractal(seed+2, hair*1.4, share*2.2, 0, 2) > bareFrom-brush.Dry*share*share {
		return Colour{}, false
	}
	tone := .5 + streaky*noise.Fractal(seed+3, hair*.6, share*1.2, 0, 3) + paler*(share-.5)
	last := len(brush.Colours) - 1
	at := min(max(tone, 0), 1) * float64(last)
	k := min(int(at), max(last-1, 0))
	return brush.Colours[k].toward(brush.Colours[min(k+1, last)], at-float64(k)), true
}

// on is whether a pen left ink at a place of a blade.
func (line *Line) on(one blade) bool {
	if one.share <= .02 || one.share >= .985 {
		return false
	}
	seed := 900 + one.kept*13
	half := one.half(one.share)
	press := leastInk + (1-leastInk)*(.5+noise.Gradient(seed, one.share*3.1, math.Copysign(5, one.aside), 0))
	reach := math.Inf(1)
	if one.mark.Petals > 0 {
		reach = math.Abs(math.Abs(one.aside) - half)
		// two or three quick lines up the petal, none of them all the way
		for n, lies := range [3]float64{-.42, .06, .50} {
			ends := .55 + .5*noise.Gradient(seed+uint64(n), .5, 7.5, 0)
			if one.share > .10 && one.share < ends {
				reach = min(reach, math.Abs(one.aside-lies*half)*2.2)
			}
		}
	} else if math.Abs(one.aside) < half {
		slant := math.Mod((one.share-.9*math.Abs(one.aside)/one.long)*6+6, 1)
		reach = min(math.Abs(one.aside), math.Abs(slant-.5)*one.long/6*1.5)
	}
	if reach > line.Wide/2*press {
		return false
	}
	return noise.Fractal(seed+5, one.aside/scratches, one.share*one.long/skips, 0, 2) < bareFrom-line.Dry
}
