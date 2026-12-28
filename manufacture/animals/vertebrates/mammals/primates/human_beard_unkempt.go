package primates

import (
	"math"

	"github.com/slayer-engine/manufactory/bioforms/hair"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Unkempt is what keeps a beard from being a wall of one length and one
// colour. Every number is a share from zero to one, and at nought the beard is
// the plain one.
type Unkempt struct {
	// Patchy is how unevenly the white has come in: by the lock, in drifts,
	// and in two streaks down the chin.
	Patchy float64
	// Thin feathers the edge: fewer hairs, shorter and finer, then stubble.
	Thin float64
	// Part combs the moustache off the lips to either side.
	Part float64
	// Wind blows it to the wearer's left, more here and less there, and pulls
	// single hairs out of it.
	Wind float64
}

// cheekLine is how high the beard grows at a place across the face, in the
// chart. It climbs from the wing of the nose to the sideburn.
func cheekLine(x float64) float64 {
	return mix(1.5335, 1.5290, maths.Smooth(0, .024, x)) + .040*maths.Smooth(.034, .069, x)
}

// inside is how far a place is inside the beard's edge, in metres, with the
// edge ragged.
func (spec Beard) inside(point maths.Vec) float64 {
	ragged := .0050*noiseAt(spec.Seed+21, point.Scale(120)) +
		.0030*noiseAt(spec.Seed+22, point.Scale(330))
	return cheekLine(math.Abs(point.X)) - point.Y + ragged
}

// drifted is the share of white hairs at a place where they have come in
// unevenly.
func (spec Beard) drifted(point maths.Vec, even float64) float64 {
	lock := hair.Clumps{Seed: spec.Seed, Spacing: .45 * beardLockSpacing}.Target(point)
	drift := .75*noiseAt(spec.Seed+23, point.Scale(48)) + .60*noiseAt(spec.Seed+24, lock.Scale(400))
	streak := bell((math.Abs(point.X)-.0165)/.0060) * (1 - maths.Smooth(1.500, 1.514, point.Y))
	uneven := even + drift + .55*streak - .10
	return max(0, min(1, mix(even, uneven, spec.Unkempt.Patchy)))
}

// moustacheAt is how far a place is in the moustache, from nought to one.
func moustacheAt(point maths.Vec) float64 {
	return (1 - maths.Smooth(.024, .034, math.Abs(point.X))) *
		maths.Smooth(1.515, 1.519, point.Y)
}

// blown is how hard the wind has the beard at a place: it comes in gusts.
func (spec Beard) blown(point maths.Vec) float64 {
	return spec.Unkempt.Wind * (.45 + .90*noiseAt(spec.Seed+25, point.Scale(55)))
}

// led is what comb and wind add to the way a strand sets out. At nought it is
// nothing.
func (spec Beard) led(point maths.Vec) maths.Vec {
	combed := spec.Unkempt.Part * moustacheAt(point)
	aside := math.Copysign(maths.Smooth(0, .007, math.Abs(point.X)), point.X)
	return maths.V(2.2*combed*aside+.55*spec.blown(point), .30*combed, 0)
}

// tousled is a strand of the plain beard as it is on somebody who has been out
// in the weather.
func (spec Beard) tousled(strand hair.Strand, site hair.Site) hair.Strand {
	point, loose := site.Chart, spec.Unkempt
	x := math.Abs(point.X)
	moustache := moustacheAt(point)
	// a moustache is narrow, and thins in a third of the way a cheek does
	deep := mix(.017, .006, moustache)
	within := maths.Smooth(-.001, deep, spec.inside(point))
	strand.Coverage *= mix(1, .04+.96*within, loose.Thin)
	strand.Length *= mix(1, mix(.30, 1, within), loose.Thin)
	strand.Radius *= mix(1, mix(.72, 1, within), loose.Thin)

	// bare skin beside the tuft under the lower lip
	bare := bell((x-.0150)/.0055) * bell((point.Y-1.5035)/.0040)
	strand.Coverage *= 1 - .75*loose.Thin*bare

	combed := loose.Part * moustache
	strand.Coverage *= 1 - .85*combed*bell(x/.0020)
	strand.Length *= 1 - .30*combed
	strand.TipLift = max(strand.TipLift, mix(strand.TipLift, .16, combed))

	strand.Sweep += .75 * spec.blown(point)
	strand.Length *= 1 + .5*loose.Wind*(hairRootDraw(spec.Seed+26, site)-.5)
	if hairRootDraw(spec.Seed+27, site) < .05*loose.Wind {
		strand.TipLift = min(1.3, strand.TipLift+.45)
		strand.Wave *= 1.8
		strand.Length *= 1.12
	}
	return strand
}

// stubbleLayer is the stubble of one colour.
func (spec Beard) stubbleLayer(material *thing.Material, white bool) hair.Layer {
	const density, crown = 700_000, 1.588 // roots to the square metre; metres up
	return hair.Layer{
		Seed: noise.Mix(spec.Seed + 30), Density: density, Segments: 4, Sides: 3,
		Material: material, SkinGap: .00006,
		FaceFilter: func(corners [3]maths.Vec) bool {
			return frontFaceBand(corners, beardFoot, crown, -.012)
		},
		Profile: func(site hair.Site) hair.Strand {
			if (hairRootDraw(spec.Seed+34, site) < spec.whiteness(site.Chart)) != white {
				return hair.Strand{}
			}
			return spec.stubble(site)
		},
	}
}

// stubble is the short growth past the edge of the beard, up the cheek and
// down the throat, thinning to nothing.
func (spec Beard) stubble(site hair.Site) hair.Strand {
	const past = .013 // metres it goes on beyond the beard
	point := site.Chart
	inside := spec.inside(point)
	cover := maths.Smooth(-past, .004, inside) * (1 - maths.Smooth(.004, .016, inside)) *
		maths.Smooth(1.458, 1.470, point.Y) * maths.Smooth(-.006, .010, point.Z) *
		offLips(point) * maths.Smooth(.012, .020, math.Abs(point.X))
	if cover == 0 {
		return hair.Strand{}
	}
	draw := hairRootDraw(spec.Seed+31, site)
	turn := noiseAt(spec.Seed+32, point.Scale(260))
	return hair.Strand{Coverage: .85 * spec.Unkempt.Thin * cover,
		Flow:     site.ChartFlow(maths.V(.6*turn, -1, .15)),
		Length:   mix(.0010, .0034, draw) * mix(.6, 1.2, maths.Smooth(-past, .006, inside)),
		Radius:   mix(.000022, .000036, hairRootDraw(spec.Seed+33, site)),
		RootLift: .55, TipLift: .25 + .3*draw, Sweep: .5 * turn,
		Taper: hair.ShaftTaper{Start: .62, TipShare: .30}}
}
