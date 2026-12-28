package larder

import (
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// printFine is how many dots go to a millimetre of paper. A label that fills
// a picture 1600 wide is 60 mm across at about 27, and one on a shelf at 2.
const printFine = 16.0

// proof is a label being printed: dots of light, from its lower left.
type proof struct {
	wide, high int
	dots       []maths.Light
}

// newProof is paper of a size in millimetres, all of one colour.
func newProof(wide, high float64, ground maths.Light) *proof {
	made := &proof{wide: int(math.Ceil(wide * printFine)),
		high: int(math.Ceil(high * printFine))}
	made.dots = make([]maths.Light, made.wide*made.high)
	for i := range made.dots {
		made.dots[i] = ground
	}
	return made
}

// ink lays a colour on a dot, over a share of it.
func (made *proof) ink(x, y int, colour maths.Light, share float64) {
	if x < 0 || y < 0 || x >= made.wide || y >= made.high || share <= 0 {
		return
	}
	at := y*made.wide + x
	made.dots[at] = mixed(made.dots[at], colour, share)
}

// fill inks the inside of loops taken together, so that a loop in a loop is a
// hole. Places are in millimetres.
func (made *proof) fill(loops [][][2]float64, colour maths.Light) {
	const lines = 4 // passes over each row of dots
	low, high := math.Inf(1), math.Inf(-1)
	for _, loop := range loops {
		for _, p := range loop {
			low, high = min(low, p[1]), max(high, p[1])
		}
	}
	first := max(int(low*printFine), 0)
	last := min(int(high*printFine), made.high-1)
	for y := first; y <= last; y++ {
		covered := make([]float64, made.wide+1)
		for line := range lines {
			up := (float64(y) + (float64(line)+.5)/lines) / printFine
			met := crossings(loops, up)
			for i := 0; i+1 < len(met); i += 2 {
				spread(covered, met[i]*printFine, met[i+1]*printFine)
			}
		}
		for x := range made.wide {
			made.ink(x, y, colour, covered[x]/lines)
		}
	}
}

// crossings are where loops cross a height, from left to right.
func crossings(loops [][][2]float64, up float64) []float64 {
	var met []float64
	for _, loop := range loops {
		for i, a := range loop {
			b := loop[(i+1)%len(loop)]
			if (a[1] <= up) != (b[1] <= up) {
				met = append(met,
					a[0]+(b[0]-a[0])*(up-a[1])/(b[1]-a[1]))
			}
		}
	}
	slices.Sort(met)
	return met
}

// spread adds a run from one place to another to the dots it covers.
func spread(covered []float64, from, to float64) {
	last := float64(len(covered) - 1)
	from, to = min(max(from, 0), last), min(max(to, 0), last)
	for x := int(from); float64(x) < to; x++ {
		covered[x] += min(to, float64(x+1)) - max(from, float64(x))
	}
}

// stroke draws a line through places with a pen whose width is its own at
// every place. Where it crosses itself it is no darker.
func (made *proof) stroke(line [][2]float64, width func(share float64,
	way [2]float64) float64, colour maths.Light) {
	marks := map[[2]int]float64{}
	last := float64(max(1, len(line)-1))
	for i := range len(line) - 1 {
		a, b := line[i], line[i+1]
		way := [2]float64{b[0] - a[0], b[1] - a[1]}
		half := width((float64(i)+.5)/last, way) / 2
		dab(marks, a, b, half)
	}
	for at, share := range marks {
		made.ink(at[0], at[1], colour, share)
	}
}

// dab marks the dots under one straight piece of a stroke, its ends round.
func dab(marks map[[2]int]float64, a, b [2]float64, half float64) {
	reach := half + 1/printFine
	low := [2]float64{min(a[0], b[0]) - reach, min(a[1], b[1]) - reach}
	high := [2]float64{max(a[0], b[0]) + reach, max(a[1], b[1]) + reach}
	long := (b[0]-a[0])*(b[0]-a[0]) + (b[1]-a[1])*(b[1]-a[1])
	for y := int(low[1] * printFine); float64(y) < high[1]*printFine; y++ {
		for x := int(low[0] * printFine); float64(x) < high[0]*printFine; x++ {
			px := (float64(x)+.5)/printFine - a[0]
			py := (float64(y)+.5)/printFine - a[1]
			along := 0.0
			if long > 0 {
				along = min(max((px*(b[0]-a[0])+py*(b[1]-a[1]))/long, 0), 1)
			}
			off := math.Hypot(px-along*(b[0]-a[0]), py-along*(b[1]-a[1]))
			share := min(max((half-off)*printFine+.5, 0), 1)
			at := [2]int{x, y}
			marks[at] = max(marks[at], share)
		}
	}
}

// smoothed is a line through places as a curve, closed or not.
func smoothed(line [][2]float64, closed bool) [][2]float64 {
	const cut = 10 // pieces from one place to the next
	many := len(line)
	if many < 3 {
		return line
	}
	at := func(i int) [2]float64 {
		if closed {
			return line[(i+many)%many]
		}
		return line[min(max(i, 0), many-1)]
	}
	spans := many - 1
	if closed {
		spans = many
	}
	var curve [][2]float64
	for i := range spans {
		for step := range cut {
			curve = append(curve, between(at(i-1), at(i), at(i+1), at(i+2),
				float64(step)/cut))
		}
	}
	if !closed {
		curve = append(curve, line[many-1])
	}
	return curve
}

// between is a place on the curve from one place to the next.
func between(before, low, high, after [2]float64, share float64) [2]float64 {
	return [2]float64{
		geometry.CatmullRom(before[0], low[0], high[0], after[0], share),
		geometry.CatmullRom(before[1], low[1], high[1], after[1], share)}
}

// Print is a finished label as the paint of a skin whose chart is the paper:
// across it, and up it, each from nought to one.
type Print struct {
	wide, high int
	dots       [][3]uint8 // the square root of the light, to 255
	across, up float64    // how many of itself the skin holds, each way
	tiled      bool       // goes round and round, and is not set in the middle
	ground     maths.Light
}

// over is the print on a skin of a size, whole and in its middle, or going
// round it. The dots are shared.
func (kept Print) over(wide, high float64) *Print {
	own := [2]float64{float64(kept.wide), float64(kept.high)}
	scale := min(wide/own[0], high/own[1])
	if kept.tiled {
		scale = high / own[1]
	}
	kept.across, kept.up = wide/(own[0]*scale), high/(own[1]*scale)
	if kept.tiled {
		kept.across = max(1, math.Round(kept.across))
	}
	return &kept
}

// printed keeps a proof, in an eighth of the room.
func (made *proof) printed(tiled bool, ground maths.Light) *Print {
	kept := &Print{wide: made.wide, high: made.high, tiled: tiled,
		ground: ground, dots: make([][3]uint8, len(made.dots))}
	deep := func(share float64) uint8 {
		return uint8(math.Round(255 * math.Sqrt(min(max(share, 0), 1))))
	}
	for i, dot := range made.dots {
		kept.dots[i] = [3]uint8{deep(dot.R), deep(dot.G), deep(dot.B)}
	}
	return kept
}

// At is the label's colour at a place on the skin's chart.
func (kept *Print) At(p maths.Vec) maths.Light {
	// one of itself is always in the middle, which is a tin's front
	x, y := (p.X-.5)*kept.across+.5, (p.Y-.5)*kept.up+.5
	if kept.tiled {
		x -= math.Floor(x)
	}
	if x < 0 || x > 1 || y < 0 || y > 1 {
		return kept.ground
	}
	across := x*float64(kept.wide) - .5
	up := y*float64(kept.high) - .5
	i, j := math.Floor(across), math.Floor(up)
	low := mixed(kept.dot(i, j), kept.dot(i+1, j), across-i)
	high := mixed(kept.dot(i, j+1), kept.dot(i+1, j+1), across-i)
	return mixed(low, high, up-j)
}

// dot is one dot's light, the nearest there is to it.
func (kept *Print) dot(x, y float64) maths.Light {
	i := min(max(int(x), 0), kept.wide-1)
	j := min(max(int(y), 0), kept.high-1)
	at := kept.dots[j*kept.wide+i]
	lit := func(deep uint8) float64 {
		share := float64(deep) / 255
		return share * share
	}
	return maths.RGB(lit(at[0]), lit(at[1]), lit(at[2]))
}
