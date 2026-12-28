package clothing

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// The wool's colours as linear reflectances; picked by eye.
var (
	navy  = maths.RGB(.0125, .0175, .0345)
	slate = maths.RGB(.058, .072, .098)
	brine = maths.RGB(.215, .225, .230)
)

// Wool is old navy melton: faded where the sun and hands reach, tide
// marked near the hem, with a fine nap. It is arithmetic on the place in
// the rest pose.
type Wool struct {
	Seed uint64
	// Wear is nought for a new coat and one for a lifetime at sea.
	Wear float64
}

// At is the paint at a place, seen from no distance.
func (wool Wool) At(at maths.Vec) maths.Light { return wool.Within(at, 0) }

// Within is the paint under a pixel footprint metres wide; marks smaller
// than the pixel fade to their mean.
func (wool Wool) Within(at maths.Vec, footprint float64) maths.Light {
	seed := wool.Seed
	near := func(size float64) float64 { return ease(1.5*size, .4*size, footprint) }
	nap := noise.Fractal(seed, at.X*420, at.Y*260, at.Z*420, 3) * near(.004)
	felt := noise.Fractal(seed+1, at.X*46, at.Y*46, at.Z*46, 3) * near(.03)
	broad := noise.Fractal(seed+2, at.X*7, at.Y*7, at.Z*7, 4)
	colour := navy.Scale(1 + .55*nap + .30*felt + .25*broad)

	ragged := broad + .5*felt
	shoulders := ease(1.27, 1.42, at.Y+.05*ragged)
	cuffs := ease(.19, .225, math.Abs(at.X)) * ease(.872, .815, at.Y+.03*ragged)
	mouths := ease(.024, .006, math.Hypot(math.Abs(at.X)-.145, max(0, math.Abs(at.Y-.975)-.058)))
	faded := max(.75*shoulders, .9*cuffs, .32*mouths*ease(.05, .10, at.Z))
	colour = mix(colour, slate.Scale(1+.5*nap+.3*felt), wool.Wear*faded*(.8+.6*ragged))
	colour = colour.Scale(1 + .9*stitching(at)*near(.0016))

	// salt dries in ragged lines where the wet reached, the highest faintest
	for k, line := range [3]struct{ height, strength float64 }{
		{.752, .70}, {.778, .36}, {.815, .18},
	} {
		tide := line.height + .050*noise.Fractal(seed+3+uint64(k), at.X*11, 0, at.Z*11, 4)
		// a crisp upper edge, and a stain fading away under it
		edge := ease(.0075, .0006, math.Abs(at.Y-tide)) +
			.55*ease(tide+.002, tide-.004, at.Y)*ease(tide-.05, tide-.004, at.Y)
		// the line breaks up where the nap held less water
		broken := noise.Fractal(seed+6+uint64(k), at.X*38, at.Y*38, at.Z*38, 3)
		colour = mix(colour, brine, wool.Wear*line.strength*min(1, edge)*
			ease(-.30, .25, broken+.4*broad)*.36)
	}
	return colour
}

// stitchLength is one stitch and its gap, in metres.
const stitchLength = .006

// stitching is how much of a row of top stitching is at a place: round the
// hem, round each cuff, and down the edge of the lapped front.
func stitching(at maths.Vec) float64 {
	const thread = .0012
	row := func(off float64) float64 { return ease(thread, thread/3, math.Abs(off)) }
	dashes := func(run float64) float64 {
		return ease(.15, .35, math.Abs(math.Sin(math.Pi*run/stitchLength)))
	}
	angle, radius := around(at)
	hem := row(at.Y-hemHeight-.014) * dashes(angle*radius)
	cuff := 0.0
	if math.Abs(at.X) > .205 {
		cuff = row(at.Y-.838) * dashes(at.Z+at.X)
	}
	edge := 0.0
	if at.Y < 1.13 {
		edge = row((angle-(2*math.Pi-lapOver+.065))*radius) * dashes(at.Y)
	}
	return max(hem, cuff, edge)
}

// Knit is a ribbed wool scarf, its ribs running down it.
type Knit struct {
	Base maths.Light
	Seed uint64
}

// At is the paint at a place.
func (knit Knit) At(at maths.Vec) maths.Light { return knit.Within(at, 0) }

// Within is the paint under a pixel footprint metres wide.
func (knit Knit) Within(at maths.Vec, footprint float64) maths.Light {
	near := ease(.008, .002, footprint)
	angle := math.Atan2(at.X, at.Z)
	rib := math.Sin(angle*150+9*noise.Fractal(knit.Seed, at.X*20, at.Y*20, at.Z*20, 2)) * near
	stitch := noise.Fractal(knit.Seed+1, at.X*330, at.Y*330, at.Z*330, 2) * near
	broad := noise.Fractal(knit.Seed+2, at.X*14, at.Y*14, at.Z*14, 3)
	return knit.Base.Scale(1 + .28*rib + .40*stitch + .30*broad)
}

// ease goes smoothly from nought at from to one at to, which may be the
// less, as maths.Smooth's may not.
func ease(from, to, at float64) float64 {
	along := min(max((at-from)/(to-from), 0), 1)
	return along * along * (3 - 2*along)
}

// mix is share of the way from one colour to another.
func mix(from, to maths.Light, share float64) maths.Light {
	share = min(max(share, 0), 1)
	return from.Scale(1 - share).Add(to.Scale(share))
}
