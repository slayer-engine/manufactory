// Package weathering paints old metal: what decades at sea leave on a hull.
//
// The paint is arithmetic on a place in the vehicle's own space, up along +Y,
// so rust runs down every part alike and carries on from one part to the next.
package weathering

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// Metal is an old metal surface. Wear is nought for new and one for half a
// century without a refit. Space puts the painted thing in its vehicle.
type Metal struct {
	Space  maths.Subspace
	Base   maths.Light
	Seed   uint64
	Wear   float64
	Plates bool    // riveted strakes, for a hull lying along Z
	Copper bool    // bronze or brass: it goes green and brown, not red
	Rings  float64 // how many of the marks barnacles leave, nought to one
}

// The colours of age; picked by eye.
var (
	rustDark  = maths.RGB(.085, .034, .017)
	rustFresh = maths.RGB(.30, .115, .035)
	patina    = maths.RGB(.075, .050, .026)
	verdigris = maths.RGB(.095, .235, .180)
	salt      = maths.RGB(.50, .52, .49)
	slime     = maths.RGB(.060, .085, .045)
	soot      = maths.RGB(.020, .022, .024)
)

// The plating, in metres; picked after riveted hulls.
const (
	Strake = 2.6 // a plate's length along the hull
	Course = 1.9 // its width around
	seam   = .022
	pitch  = .16 // from rivet to rivet
	head   = .030
	ghost  = .34 // the cell one barnacle mark is drawn in
)

// Plate is the plate a place on a hull along Z falls in: its two numbers, and
// how far in from its nearest edge along the hull and around it, in metres.
func Plate(at maths.Vec) (row, column int64, along, around float64) {
	run := at.Z / Strake
	row = int64(math.Floor(run))
	girth := math.Max(math.Hypot(at.X, at.Y), .3)
	count := math.Max(4, math.Round(2*math.Pi*girth/Course))
	turn := (math.Atan2(at.Y, at.X)/(2*math.Pi) + .5) * count
	turn += .5 * float64(row&1)
	column = int64(math.Floor(turn))
	along = (.5 - math.Abs(run-float64(row)-.5)) * Strake
	around = (.5 - math.Abs(turn-float64(column)-.5)) * 2 * math.Pi * girth / count
	return row, column, along, around
}

// At is the paint at a place, seen from no distance.
func (metal Metal) At(point maths.Vec) maths.Light { return metal.Within(point, 0) }

// Within is the paint under a pixel footprint metres wide. Marks smaller than
// the pixel fade to their mean instead of sparkling.
func (metal Metal) Within(point maths.Vec, footprint float64) maths.Light {
	at := metal.Space.Out(point)
	seed, wear := metal.Seed, metal.Wear
	near := func(size float64) float64 { return ease(1.5*size, .4*size, footprint) }

	broad := noise.Fractal(seed, at.X*.21, at.Y*.21, at.Z*.21, 4)
	fine := noise.Fractal(seed+1, at.X*3.1, at.Y*3.1, at.Z*3.1, 3) * near(.3)
	colour := metal.Base.Scale(1 + wear*(.55*broad+.35*fine))

	edge := 0.0
	if metal.Plates {
		row, column, along, around := Plate(at)
		tone := noise.Hash3(seed+2, row, column, 0)
		colour = colour.Scale(.80 + .40*tone)
		if noise.Hash3(seed+3, row, column, 0) < .07*wear {
			colour = mix(colour, rustFresh, .35) // a plate put in later
		}
		close := math.Min(along, around)
		edge = ease(.34, .02, close)
		colour = mix(colour, soot, .85*ease(seam*1.6, seam*.5, close)*near(seam*4))
		colour = mix(colour, salt, .55*rivet(along, around, at)*near(head*2))
	}

	// rust starts at seams and in blooms, and runs down from both
	bloom := noise.Fractal(seed+4, at.X*.75, at.Y*.75, at.Z*.75, 4)
	run := noise.Fractal(seed+5, at.X*3.4, at.Y*.16, at.Z*3.4, 3)
	rust := ease(.02, .34, bloom+.30*edge) * .9
	rust = math.Max(rust, ease(.04, .36, run+.18*bloom+.10*edge)*.75)
	dark, fresh := rustDark, rustFresh
	if metal.Copper {
		dark, fresh = patina, verdigris
	}
	hue := noise.Fractal(seed+6, at.X*6, at.Y*2, at.Z*6, 2)
	colour = mix(colour, mix(dark, fresh, ease(-.25, .3, hue)), rust*wear)

	// salt dries pale in fine runs; slime keeps to what faces the light
	pale := noise.Fractal(seed+7, at.X*5.5, at.Y*.30, at.Z*5.5, 3)
	colour = mix(colour, salt, wear*.42*ease(.14, .42, pale))
	green := noise.Fractal(seed+8, at.X*.5, at.Y*.5, at.Z*.5, 3)
	colour = mix(colour, slime, wear*.55*ease(.0, .35, green))

	if metal.Rings > 0 {
		colour = mix(colour, salt, .8*metal.Rings*metal.mark(at)*near(.10))
	}
	pit := noise.Gradient(seed+9, at.X*17, at.Y*17, at.Z*17)
	return colour.Scale(1 - .45*wear*ease(.28, .55, pit)*near(.06))
}

// rivet is how much of a rivet's head is at a place, by its plate's edges.
func rivet(along, around float64, at maths.Vec) float64 {
	const inset = .085
	off := func(edge, run float64) float64 {
		step := math.Mod(math.Mod(run, pitch)+pitch, pitch) - pitch/2
		return math.Hypot(edge-inset, step)
	}
	turn := math.Atan2(at.Y, at.X) * math.Hypot(at.X, at.Y)
	least := math.Min(off(along, turn), off(around, at.Z))
	return ease(head, head*.6, least)
}

// mark is the pale ring a barnacle leaves when it goes. The marks crowd
// together, as they do on a whale.
func (metal Metal) mark(at maths.Vec) float64 {
	crowd := noise.Fractal(metal.Seed+20, at.X*.42, at.Y*.42, at.Z*.42, 3)
	here := ease(.02, .22, crowd)
	if here == 0 {
		return 0
	}
	most := 0.0
	x, y, z := math.Floor(at.X/ghost), math.Floor(at.Y/ghost), math.Floor(at.Z/ghost)
	for i := -1.0; i <= 1; i++ {
		for j := -1.0; j <= 1; j++ {
			for k := -1.0; k <= 1; k++ {
				a, b, c := int64(x+i), int64(y+j), int64(z+k)
				draw := func(use uint64) float64 {
					return noise.Hash3(metal.Seed+21+use, a, b, c)
				}
				if draw(0) > here*.62 {
					continue
				}
				middle := maths.V(x+i+draw(1), y+j+draw(2), z+k+draw(3)).Scale(ghost)
				size := .05 + .12*draw(4)
				far := at.Sub(middle).Len() / size
				ring := ease(1, .90, far) * ease(.60, .74, far)
				dot := .5 * ease(.26, .16, far)
				most = math.Max(most, math.Max(ring, dot))
			}
		}
	}
	return most
}

// Shell is what grows on a hull: a clean colour, dirtied from place to place.
type Shell struct {
	Space        maths.Subspace
	Clean, Dirty maths.Light
	Seed         uint64
}

// At is the shell's colour at a place.
func (shell Shell) At(point maths.Vec) maths.Light {
	at := shell.Space.Out(point)
	dirt := .6*noise.Fractal(shell.Seed, at.X*2.3, at.Y*2.3, at.Z*2.3, 3) +
		.6*noise.Fractal(shell.Seed+1, at.X*23, at.Y*23, at.Z*23, 2)
	return mix(shell.Clean, shell.Dirty, ease(-.28, .42, dirt))
}

// ease goes smoothly from nought at from to one at to, which may be the less.
func ease(from, to, at float64) float64 {
	t := min(max((at-from)/(to-from), 0), 1)
	return t * t * (3 - 2*t)
}

// mix is share of the way from one colour to another.
func mix(from, to maths.Light, share float64) maths.Light {
	return from.Scale(1 - share).Add(to.Scale(share))
}
