package primates

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/bioforms/hair"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Beard grows a full beard: the sideburns, the cheeks, the moustache, the
// chin and the upper throat. Density is candidate roots per square metre.
// Length is the longest strand, at the chin, and Radius the widest shaft
// radius, both in metres. Zero selects reference values for those three.
// Grey is the share of white strands on the cheeks, from zero to one; the
// chin and the moustache whiten first and always carry more.
type Beard struct {
	Seed                    uint64
	Density, Length, Radius float64
	Grey                    float64
	Dark, White             *thing.Material
	// Unkempt is how far it is from freshly combed.
	Unkempt Unkempt

	// chinned is whether the skin it grows on has a chin of its own, as a
	// visage has: then that skin says which way is down, and not the chart.
	chinned bool
}

// Landmarks of the beard in the reference chart, in metres.
const (
	// beardFoot and beardCrown bound the faces that may carry a root.
	beardFoot, beardCrown = 1.455, 1.572
	// beardLockSpacing is the distance between neighbouring locks.
	beardLockSpacing = .0085
)

// layers builds the dark and the white strands of the beard.
func (spec Beard) layers() ([]hair.Layer, error) {
	if spec.Density == 0 {
		spec.Density = 900_000
	}
	if spec.Length == 0 {
		spec.Length = .085
	}
	if spec.Radius == 0 {
		spec.Radius = .000062
	}
	if spec.Dark == nil || spec.White == nil || !between(spec.Density, 1, 3_000_000) ||
		!between(spec.Length, .004, .16) || !between(spec.Radius, .000015, .00015) ||
		!between(spec.Grey, 0, 1) {
		return nil, fmt.Errorf("adult human: a beard requires two materials and controls in the supported range")
	}
	locks := hair.Clumps{Seed: noise.Mix(spec.Seed), Spacing: beardLockSpacing}
	layer := func(material *thing.Material, white bool) hair.Layer {
		return hair.Layer{
			Seed: noise.Mix(spec.Seed + 1), Density: spec.Density, Segments: 12, Sides: 4,
			Material: material, SkinGap: .00012,
			FaceFilter: func(corners [3]maths.Vec) bool {
				return frontFaceBand(corners, beardFoot, beardCrown, -.012)
			},
			Profile: func(site hair.Site) hair.Strand {
				// Both layers draw the same roots, and each root is one colour.
				if (hairRootDraw(spec.Seed+9, site) < spec.whiteness(site.Chart)) != white {
					return hair.Strand{}
				}
				return spec.strand(site, locks)
			},
		}
	}
	layers := []hair.Layer{layer(spec.Dark, false), layer(spec.White, true)}
	if spec.Unkempt.Thin > 0 {
		layers = append(layers, spec.stubbleLayer(spec.Dark, false),
			spec.stubbleLayer(spec.White, true))
	}
	return layers, nil
}

// whiteness is the share of white strands at a chart point.
func (spec Beard) whiteness(point maths.Vec) float64 {
	front := 1 - maths.Smooth(.012, .044, math.Abs(point.X))
	even := spec.Grey + (1-spec.Grey)*.62*front*maths.Smooth(0, .2, spec.Grey)
	if spec.Unkempt.Patchy == 0 {
		return even
	}
	return spec.drifted(point, even)
}

// beardCover is how thickly the beard grows at a chart point: nothing on the
// lips, above the cheek line, below the throat line or behind the jaw.
func beardCover(point maths.Vec) float64 {
	x := math.Abs(point.X)
	line := cheekLine(x)
	above := 1 - maths.Smooth(line-.004, line+.002, point.Y)
	below := maths.Smooth(1.462, 1.478, point.Y)
	behind := maths.Smooth(-.010, .004, point.Z)
	return above * below * behind * offLips(point)
}

// offLips is nought on the red of the lips and one a hair clear of them.
func offLips(point maths.Vec) float64 {
	lips := lipsAt(point.X)
	offset := point.Y - lips.line
	if lips.span == 0 {
		return 1
	}
	return max(maths.Smooth(lips.upper, lips.upper+.0012, offset),
		maths.Smooth(lips.lower, lips.lower+.0012, -offset))
}

// strand combs one beard strand down and a little outward, gathered into
// locks, short on the cheeks and longest at the chin.
func (spec Beard) strand(site hair.Site, locks hair.Clumps) hair.Strand {
	point := site.Chart
	cover := beardCover(point)
	if cover == 0 {
		return hair.Strand{}
	}
	x, side := math.Abs(point.X), math.Copysign(1, point.X)
	chin := (1 - maths.Smooth(.018, .052, x)) * (1 - maths.Smooth(1.500, 1.512, point.Y))
	moustache := (1 - maths.Smooth(.024, .034, x)) * maths.Smooth(1.515, 1.519, point.Y)
	burn := maths.Smooth(1.530, 1.556, point.Y) * maths.Smooth(.045, .060, x)
	reach := mix(mix(mix(.33, 1, chin), .34, moustache), .17, burn)

	draw := hairRootDraw(spec.Seed+2, site)
	lock := locks.Target(point)
	gather := lock.Sub(point).Scale(.55 / beardLockSpacing)
	turn := noise.Gradient(spec.Seed+3, 160*lock.X, 160*lock.Y, 160*lock.Z)
	// A moustache parts under the nose and is combed to the corners.
	outward := side * mix(.05, 1.15*maths.Smooth(0, .010, x)+.12, moustache)
	heading := maths.V(outward+.35*turn, -1, .22).Add(gather).Add(spec.led(point))
	// Skin that faces the ground has no down along it: there a strand
	// stands off the skin to hang. A chin of its own turns under slowly, and
	// hairs that ran aside over the front of it would lie across it.
	under, aside := maths.Smooth(.05, .85, -site.ChartNormal.Y), 1.0
	if spec.chinned {
		under, aside = maths.Smooth(.35, .95, -site.Normal.Y), 1-.6*chin
	}
	root := mix(mix(.50, .34, moustache), 1.32, under)
	combed := hair.Strand{
		Coverage: cover,
		Flow:     site.ChartFlow(heading),
		Length:   spec.Length * reach * mix(.55, 1.08, math.Sqrt(draw)),
		Radius:   spec.Radius * mix(.70, 1, hairRootDraw(spec.Seed+4, site)),
		RootLift: root,
		TipLift:  mix(mix(.10, .02, moustache), 1.38, under) + .22*(draw-.5),
		Sweep:    .55*turn - .18*side*chin,
		Wave:     1.1 * noise.Gradient(spec.Seed+5, 210*lock.X, 210*lock.Y, 210*lock.Z),
		Taper:    hair.ShaftTaper{Start: .62, TipShare: .18},
	}
	if spec.Unkempt != (Unkempt{}) {
		combed = spec.tousled(combed, site)
	}
	combed.Sweep *= aside
	return combed
}
