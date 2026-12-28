package briar

import (
	"math"

	"github.com/slayer-engine/scrith/maths/noise"
)

// chasing is the raised work of one gold band: flowers, scrolls and plain
// bosses in turn around it, leaves between them, on a punched ground, between
// two rows of beads.
type chasing struct {
	seed  uint64
	units int     // ornaments around, together
	girth float64 // m around the band
	tall  float64 // m from the belt's foot to its top
	wear  float64
}

// The shape of the work, as shares of the belt's height; picked by eye from
// the photograph.
const (
	petals      = 2.5  // half the petals a flower has
	flowerSize  = .40  // a flower's reach
	bossSize    = .28  // the flower's middle, of its reach
	coilSize    = .34  // a scroll's reach
	coilGap     = .15  // from one turn of a scroll to the next
	coilThick   = .055 // half the width of a scroll's ridge
	beadAt      = .06  // a bead row from the belt's edge
	beadSize    = .045
	beadGap     = .11
	stippleSize = .00075 // m, the punched ground between the work
	stippleHigh = .20    // of the relief's height
	rubbed      = .78    // the height a lifetime wears the work down to
	wanderSize  = .0030  // m, the engraver's unsteady hand
	wanderShare = .045   // how far it strays, of the belt's height
	leafLong    = .27    // half a leaf's length
	leafWide    = .115   // half its width
	leafHigh    = .62
	ornaments   = 3 // flower, scroll and boss, in turn
	vineHigh    = .45
	vineSwing   = .20
)

// height is how high the work stands at a place, as a share of its most:
// run m around the band and up m above the belt's foot.
func (art chasing) height(run, up float64) float64 {
	wide := art.girth / float64(art.units)
	unit := math.Floor(run / wide)
	stray := func(use uint64) float64 {
		return wanderShare * noise.Fractal(art.seed+use, run/wanderSize,
			up/wanderSize, 0, 2)
	}
	x := (run-(unit+.5)*wide)/art.tall + stray(1)
	y := up/art.tall - .5 + stray(2)
	var work float64
	switch int(unit) % ornaments {
	case 0:
		work = flower(x, y)
	case 1:
		work = scroll(x, y)
	default:
		work = boss(x, y)
	}
	work = math.Max(work, foliage(x, y, wide/art.tall/2))
	work = math.Max(work, beads(run/art.tall, up/art.tall))
	ground := stippleHigh * noise.Fractal(art.seed, run/stippleSize,
		up/stippleSize, 0, 2)
	work = math.Max(work, math.Abs(ground))
	return math.Min(work, 1-(1-rubbed)*art.wear)
}

// dome is a rounded rise: one in the middle, nought at its edge and past it.
func dome(far float64) float64 {
	if far >= 1 {
		return 0
	}
	return math.Sqrt(1 - far*far)
}

// flower is a flower's petals and boss at a place from its middle.
func flower(x, y float64) float64 {
	far, turn := math.Hypot(x, y), math.Atan2(y, x)
	lobe := math.Abs(math.Cos(petals * turn))
	edge := flowerSize * (.66 + .34*math.Sqrt(lobe))
	petal := .75 * dome(far/edge) * (.55 + .45*math.Sqrt(lobe))
	return math.Max(petal, dome(far/(flowerSize*bossSize)))
}

// boss is a smooth oval shield inside a rolled rim.
func boss(x, y float64) float64 {
	far := math.Hypot(x/1.5, y)
	const shield, rim, roll = .25, .31, .05
	return math.Max(.9*dome(far/shield), .8*dome(math.Abs(far-rim)/roll))
}

// leaf is a pointed leaf with a crease down it, from its middle, lying at a
// slant given by the rise of its long axis.
func leaf(x, y, slant float64) float64 {
	sin, cos := math.Sincos(slant)
	along, off := x*cos+y*sin, y*cos-x*sin
	if math.Abs(along) >= leafLong {
		return 0
	}
	share := along / leafLong
	wide := leafWide * (1 - share*share)
	crease := 1 - .45*dome(math.Abs(off)/.022)
	return leafHigh * dome(math.Abs(off)/wide) * crease
}

// foliage is the vine that runs from ornament to ornament and the four
// leaves it bears where two units meet; half is half a unit's width.
func foliage(x, y, half float64) float64 {
	seam := math.Abs(x) - half
	wave := vineSwing * math.Sin(math.Pi*x/half)
	most := vineHigh * dome(math.Abs(y-wave)/coilThick)
	for _, side := range []float64{-1, 1} {
		most = math.Max(most, leaf(seam+.04, y-.22*side, -.75*side))
		most = math.Max(most, leaf(seam-.04, y-.22*side, .75*side))
	}
	return most
}

// scroll is two coils leaning apart, the S of engraver's work.
func scroll(x, y float64) float64 {
	const apart, stagger = .20, .12
	one := coil(x+apart, y-stagger, 1)
	two := coil(x-apart, y+stagger, -1)
	stalk := .6 * dome(math.Abs(y+x*stagger/apart)/coilThick)
	if math.Abs(x) > apart {
		stalk = 0
	}
	return math.Max(math.Max(one, two), stalk)
}

// coil is a spiral ridge about a middle, turning one way or the other.
func coil(x, y, hand float64) float64 {
	far := math.Hypot(x, y)
	if far > coilSize {
		return .65 * dome((far-coilSize)/coilThick)
	}
	turn := hand*math.Atan2(y, x)/(2*math.Pi) + .5
	off := math.Mod(far-coilGap*turn+coilGap*4, coilGap)
	off = math.Min(off, coilGap-off)
	boss := dome(far / (coilThick * 1.6))
	return math.Max(.85*dome(off/coilThick), boss)
}

// beads is a row of small domes along each edge of the belt.
func beads(run, up float64) float64 {
	off := math.Min(math.Abs(up-beadAt), math.Abs(up-1+beadAt))
	along := math.Mod(run, beadGap) - beadGap/2
	return .7 * dome(math.Hypot(along, off)/beadSize)
}
