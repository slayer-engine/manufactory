package weathering

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// Timber is one piece of cabinet wood as it is under varnish, or a sole laid
// of many. It is painted in the piece's own space, so the grain is cut by the
// piece: Along is the way the grain runs and Across the way of the piece's
// width. Every Seed is a different plank from a different log.
type Timber struct {
	Base          maths.Light
	Along, Across maths.Vec
	// Board is a board's width where many lie side by side, and Seam the
	// caulk between them. Nought is one piece.
	Board, Seam float64
	Seed        uint64
	// Grain is what the open pores were filled with, as lime or a silver wax
	// rubbed into dark oak and wiped off again. None leaves them the wood's own.
	Grain maths.Light
}

// The figure of a flat-sawn hardwood, in metres; picked by eye after
// varnished mahogany in yachts of the 1930s.
const (
	timberRing   = .011 // one year to the next
	timberPore   = .0016
	timberRibbon = .035 // a stripe of turned grain
	timberBoard  = 2.9  // a laid board's length
)

// At is the wood at a place, seen from no distance.
func (wood Timber) At(point maths.Vec) maths.Light { return wood.Within(point, 0) }

// Within is the wood under a pixel footprint metres wide. Rings and pores
// smaller than the pixel fade to their mean instead of sparkling.
func (wood Timber) Within(point maths.Vec, footprint float64) maths.Light {
	near := func(size float64) float64 { return ease(1.5*size, .4*size, footprint) }
	along, across := point.Dot(wood.Along), point.Dot(wood.Across)
	depth := point.Dot(wood.Along.Cross(wood.Across))
	seed, seam := wood.Seed, 1.0
	if wood.Board > 0 {
		row := math.Floor(across / wood.Board)
		laid := along/timberBoard + noise.Hash2(seed, int64(row), 0)
		butt := math.Floor(laid)
		side := (.5 - math.Abs(across/wood.Board-row-.5)) * wood.Board
		end := (.5 - math.Abs(laid-butt-.5)) * timberBoard
		seam = 1 - .85*ease(wood.Seam, wood.Seam*.4, min(side, end+wood.Seam*.3))*
			near(wood.Seam*2)
		seed ^= uint64(noise.Hash2(seed+9, int64(row), int64(butt)) * (1 << 50))
		across -= (row + .5) * wood.Board
	}
	draw := func(of int64) float64 { return noise.Hash2(seed, of, 77) }
	shift := 60 * draw(1)

	// rings about a pith that runs off to one side, a little askew: they
	// cut the face as arches in one board and as stripes in the next
	wander := noise.Fractal(seed+1, across*5, depth*5, along*.9+shift, 2)
	radius := math.Hypot(across-(draw(2)-.5)*.34, depth+.03+.10*draw(3)) +
		along*(.006+.030*draw(4)) + .016*wander
	year, dark := grownYear(seed, radius/(timberRing*(.7+.8*draw(5))))
	late := ease(.35, .92, year) * (1 - ease(.93, 1, year))
	late = dark * (.36 + (late-.36)*near(timberRing))

	ribbon := noise.Fractal(seed+2, across/timberRibbon, depth/timberRibbon, along*1.3+shift, 2)
	pore := ease(.12, .42, noise.Fractal(seed+3, across/timberPore, depth/timberPore,
		along*22+shift, 2)) * near(timberPore)
	light := (.74 + .52*draw(6)) * (1 - .42*late) * (1 + .38*ribbon) * (1 - .45*pore)
	warm := .90 + .20*draw(7) // some boards are redder than others
	if wood.Grain != (maths.Light{}) {
		return wood.filled(across, depth, along, shift, year, light, footprint, seed).Scale(seam)
	}
	return maths.RGB(wood.Base.R*light, wood.Base.G*light*warm,
		wood.Base.B*light*warm*warm).Scale(seam)
}

// How one year differs from the next. Without it a board is a comb: every ring
// as wide and as dark as the last. Picked by eye after flat-sawn mahogany.
const (
	yearSwing = 1.15 // years a run of good summers puts the rings ahead
	yearSlow  = .31  // of a year, how soon good summers turn to poor
	yearPale  = .22  // the least of a ring's darkness that a year may have
)

// grownYear is how far through its year the wood at a count of even years from
// the pith is, and how dark that year's late wood came, of the darkest.
func grownYear(seed uint64, years float64) (through, dark float64) {
	years += yearSwing * noise.Gradient(seed+6, years*yearSlow, .5, .5)
	which := math.Floor(years)
	return years - which, yearPale +
		(1-yearPale)*noise.Hash2(seed+7, int64(which), 0)
}

// How a filled grain lies: the open wood of a year holds the filler in short
// strokes drawn out along the plank. Picked by eye after cerused oak.
const (
	fillPore   = .0034 // from one stroke to the next, across
	fillStroke = 9.    // strokes to a metre, along
	fillOpen   = .55   // of a year's wood is open enough to fill
)

// filled is the wood with its pores full of the grain's colour.
func (wood Timber) filled(across, depth, along, shift, year, light, footprint float64,
	seed uint64) maths.Light {
	open := 1 - ease(fillOpen*.6, fillOpen, year)
	strokes := ease(-.05, .30, noise.Fractal(seed+5, across/fillPore, depth/fillPore,
		along*fillStroke+shift, 2))
	strokes = .38 + (strokes-.38)*ease(1.5*fillPore, .4*fillPore, footprint)
	share := .82 * strokes * (.16 + .84*open)
	body := wood.Base.Scale(.7 + .3*light)
	return body.Scale(1 - share).Add(wood.Grain.Scale(share))
}
