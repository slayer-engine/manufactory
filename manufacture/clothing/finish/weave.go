package finish

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"

	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
	"github.com/slayer-engine/manufactory/manufacture/textiles"
)

// Weave paints a cloth in its own flat places, so that the threads run with
// the piece and bend with it. Marks smaller than the pixel fade to their
// mean, so nothing shimmers.
type Weave struct {
	Face textiles.Face
	Seed uint64
	// Rims are each panel's outline: cloth is paler where a seam has rubbed.
	Rims [][]pattern.Flat
	// Print is what is printed on it, or nil, and Lays is how far along the
	// printed cloth each panel was cut from.
	Print *textiles.Print
	Lays  []pattern.Flat
}

// The wear along a seam, in metres, and how strongly threads vary.
const (
	seamDark = .0011 // the groove of the seam itself
	seamPale = .0060 // the ridge beside it, that rubs
	seamOld  = .0110 // and how much wider that is on old cloth
	cloudy   = .12   // metres of a slow change of shade over the cloth
	washed   = .028  // and of the mottling that wear and washing leave
	fibreFar = .0004 // metres of the finest marks
)

// At is the paint at a place, seen from no distance.
func (weave Weave) At(at maths.Vec) maths.Light { return weave.Within(at, 0) }

// Within is the paint under a pixel footprint metres wide.
func (weave Weave) Within(at maths.Vec, footprint float64) maths.Light {
	face := weave.Face
	index := int(math.Round(at.Z))
	seed := weave.Seed + uint64(index)*7919
	near := func(size float64) float64 { return 1 - maths.Smooth(.45*size, 1.3*size, footprint) }
	dip, back := threads(face, at.X, at.Y)
	seen := near(face.Pitch)
	// yarn is thick and thin along its length
	slub := noise.Gradient(seed, at.X/face.Pitch*.9, at.Y*55, 0) + noise.Gradient(seed+1, at.X*55, at.Y/face.Pitch*.9, 0)
	shade := 1 + face.Slub*(.16*slub*near(2*face.Pitch)+.05*noise.Fractal(seed+2, at.X*180, at.Y*180, 0, 2)*near(.006))
	// a thick place in one thread runs a finger's length, and is seen from
	// farther off than the weave is
	long := noise.Gradient(seed+6, at.X/(2.6*face.Pitch), at.Y*21, 0) + noise.Gradient(seed+7, at.X*21, at.Y/(2.6*face.Pitch), 0)
	shade += .13 * face.Slub * long * near(7*face.Pitch)
	shade += .05 * noise.Fractal(seed+3, at.X/cloudy, at.Y/cloudy, 0, 3)
	shade += .10 * face.Worn * noise.Fractal(seed+8, at.X/washed, at.Y/washed, 0, 3)
	shade += .06 * noise.Gradient(seed+4, at.X/fibreFar, at.Y/fibreFar, 0) * near(fibreFar)
	shade *= 1 - face.Depth*(seen*dip+(1-seen)*threadMean)
	colour, pale := light(face.Colour), light(face.Back)
	if weave.Print != nil {
		lay := pattern.Flat{}
		if index < len(weave.Lays) {
			lay = weave.Lays[index]
		}
		colour = light(weave.Print.At(at.X+lay[0], at.Y+lay[1]))
		pale = mixed(colour, maths.Grey(.6), .5) // ink wears off the ridges
	}
	colour = mixed(colour, pale, seen*back+(1-seen)*backMean(face))
	if index < len(weave.Rims) && face.Worn > 0 {
		in := pattern.ToLine(weave.Rims[index], pattern.Flat{at.X, at.Y}, true)
		rough := .6 + .8*noise.Fractal(seed+5, at.X*130, at.Y*130, 0, 3)
		ridge := seamPale + seamOld*face.Worn
		rub := math.Exp(-math.Pow((in-.4*seamPale)/(.6*ridge), 2)) * max(rough, 0)
		colour = mixed(colour, pale, .75*math.Sqrt(face.Worn)*rub)
		shade *= 1 - .45*(1-maths.Smooth(0, seamDark, in))*near(4*seamDark)
	}
	return colour.Scale(max(shade, .05))
}

// threadMean is the mean of a weave's dips, for when they are too small to
// see. It is near enough for each of them.
const threadMean = .42

// backMean is how much of the pale threads shows from far off.
func backMean(face textiles.Face) float64 {
	if face.Weave == "twill" {
		return .17
	}
	return .04
}

// threads is how far a place dips between a cloth's threads, and how much of
// its other thread shows there, both from nought to one.
func threads(face textiles.Face, x, y float64) (dip, back float64) {
	u, v := x/face.Pitch, y/face.Pitch
	hump := func(t float64) float64 { return math.Abs(math.Sin(math.Pi * t)) }
	switch face.Weave {
	case "plain":
		over := (int(math.Floor(u))+int(math.Floor(v)))&1 == 0
		if over {
			return 1 - hump(u)*(.5+.5*hump(v)), 0
		}
		return 1 - hump(v)*(.5+.5*hump(u)), .10
	case "twill":
		// the wale climbs to the right, three over and one under
		wale := u*.92 + v*.40
		at := wale - math.Floor(wale)
		under := maths.Smooth(.66, .76, at) * (1 - maths.Smooth(.90, 1, at))
		return 1 - math.Sin(math.Pi*at)*(.75+.25*hump(2*v)), .55 * under * hump(2.2*v)
	case "knit":
		// each wale is a column of Vs
		column := u - math.Floor(u) - .5
		slant := v*1.35 + 1.1*math.Abs(column)
		return 1 - hump(slant)*(1-1.5*column*column), 0
	case "rib":
		at := math.Sin(2 * math.Pi * u)
		return .5 - .5*at + .12*(1-hump(v*2)), 0
	case "pile":
		return .5 + .5*noise.Gradient(17, u, v*.6, 0), 0
	}
	return 0, 0
}

// mixed is a share of the way from one colour to another.
func mixed(from, to maths.Light, share float64) maths.Light {
	share = min(max(share, 0), 1)
	return from.Scale(1 - share).Add(to.Scale(share))
}
