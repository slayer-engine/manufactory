package primates

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/bioforms/pigment"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/texture"
)

// Freckling is how freckled an adult is. Each number but the seed is a share
// from zero to one. Freckles are not weather: they ask for no years and no
// living eyes, and an adult who has both has both.
type Freckling struct {
	Seed uint64
	// Many is how thickly they stand where they stand thickest, over the nose
	// and the tops of the cheeks. At nought there are none.
	Many float64
	// Dark is how dark the darkest of them are beside the skin round them.
	Dark float64
	// Spread is how far out they go from there: at nought no farther, and at one
	// over the whole face, the outer forearms and the tops of the shoulders.
	Spread float64
}

// WithFreckles gives the adult freckles.
func (spec HumanSpec) WithFreckles(freckles Freckling) HumanSpec {
	spec.freckles = &freckles
	return spec
}

// check refuses a share outside its range.
func (freckles Freckling) check() error {
	for _, share := range [...]float64{freckles.Many, freckles.Dark, freckles.Spread} {
		if !between(share, 0, 1) {
			return fmt.Errorf("adult human: freckles' many, dark and spread lie in [0, 1]")
		}
	}
	return nil
}

// frecklePaint is an adult's freckles made ready. They are brown in the skin
// and not on it, a filter as weather's browns are, so that each is the skin's
// own colour, warmer and deeper, on any skin.
type frecklePaint struct {
	spec  Freckling
	marks faceMarks
	// small are the most of them, a millimetre or two across, and large the few
	// that are up to three.
	small, large pigment.Freckles
	// face is where the chart lies on a visage, or nil for the head it was drawn
	// on.
	face *faceMap
}

// freckledSkin is skin with freckles in it. It is a skin of its own, so that
// everybody else's is what it is without the word.
type freckledSkin struct {
	texture.Footprinted
	paint *frecklePaint
}

// At is the colour at a point without filtering.
func (skin freckledSkin) At(rest maths.Vec) maths.Light { return skin.Within(rest, 0) }

// Within is the colour under a pixel footprint.
func (skin freckledSkin) Within(rest maths.Vec, footprint float64) maths.Light {
	return skin.paint.over(skin.Footprinted.Within(rest, footprint), rest, footprint)
}

// freckled is an adult's skin with the freckles they ask for, or the skin itself.
func (spec HumanSpec) freckled(skin texture.Footprinted) (texture.Footprinted, error) {
	if spec.freckles == nil || spec.freckles.Many == 0 {
		return skin, nil
	}
	paint, err := newFrecklePaint(spec)
	return freckledSkin{skin, paint}, err
}

// newFrecklePaint is the paint of the freckles an adult asks for.
func newFrecklePaint(adult HumanSpec) (*frecklePaint, error) {
	spec := adult.freckles
	paint := &frecklePaint{spec: *spec, marks: referenceMarks(),
		small: pigment.Freckles{Seed: noise.Mix(spec.Seed + 201),
			Spacing: .00115, Least: .00050, Most: .0010, Waver: .4},
		large: pigment.Freckles{Seed: noise.Mix(spec.Seed + 202),
			Spacing: .0026, Least: .0010, Most: .0018, Waver: .5}}
	var err error
	if adult.visage != nil {
		paint.face, err = theFaceMap()
	}
	return paint, err
}

// onSkin is where a place of the chart is on the skin itself, so that what is
// strewn there is as round as skin has it, and which share of the freckles there
// it shows: none on what lies behind the face, as the inside of the nose does.
func (paint *frecklePaint) onSkin(chart maths.Vec) (at maths.Vec, shown float64) {
	if paint.face == nil || chart.Y < paint.marks.chin.Y-faceUnder {
		return chart, 1
	}
	at, behind, known := paint.face.at(chart)
	if !known {
		return chart, 0
	}
	return at, 1 - maths.Smooth(.0004, .0012, behind)
}

// over is the freckles on the skin beneath them. Footprint is a pixel's.
func (paint *frecklePaint) over(colour maths.Light, at maths.Vec, footprint float64) maths.Light {
	const (
		darkest = 1.5 // measures of brown, in the darkest at its middle
		// thickens makes a quarter look like one: clusters leave bare skin, and a
		// mark whose middle is off the skin is a small one or none
		thickens = .7
	)
	chance := math.Pow(paint.spec.Many, thickens) * paint.marks.freckled(at, paint.spec.Spread)
	if chance <= 0 {
		return colour
	}
	on, shown := paint.onSkin(at)
	chance *= paint.gathered(on)
	covered := shown * min(1, paint.small.At(on, footprint, chance)+
		paint.large.At(on, footprint, chance))
	// by shares of the one deep brown, and not by its measures, so that skin seen
	// from too far for its freckles has the tone they had together
	return mixLight(colour, takenBy(colour, freckleTakes, darkest*paint.spec.Dark), covered)
}

// freckleTakes is the light that a measure of a freckle takes from every band.
// It is redder than the brown of sun and years, and picked by eye.
var freckleTakes = maths.RGB(.32, .64, .90)

// gathered is the clusters freckles stand in, with bare skin between them. The
// two sides of a face are two places, and have clusters of their own.
func (paint *frecklePaint) gathered(at maths.Vec) float64 {
	const broad, narrow = 85, 210 // turns of the noise to the metre
	seed := paint.spec.Seed
	return maths.Smooth(-.45, .30, noiseAt(seed+203, at.Scale(broad))+
		.5*noiseAt(seed+204, at.Scale(narrow)))
}

// faceUnder is how far under the chin's mark a face goes, in metres. Lower is
// the neck, and the body.
const faceUnder = .013

// freckled is how thickly freckles stand at a place, whatever their clusters.
func (marks faceMarks) freckled(at maths.Vec, spread float64) float64 {
	if at.Y < marks.chin.Y-faceUnder {
		return spread * freckledArms(at)
	}
	middle := marks.cheekbone.Add(maths.V(-.0110, -.0010, 0))
	wide, tall := .020+.009*spread, .0110+.0060*spread
	bridge := .85 * bell(at.X/.045) * bell((at.Y-marks.noseBridge.Y+.003)/tall)
	first := max(marks.nose(at), bridge, around(at, middle, wide, tall)) * toFront(at)
	rest := max(.24, .50*marks.forehead(at), .35*around(at, marks.temple, .021, .030),
		.32*around(at, marks.chin, .030, .022)*toFront(at))
	return max(first, spread*rest) * marks.freckles(at)
}

// freckles is where on the head there may be any: on the face, as low as the
// jaw's edge and as high as the hair, and not on the lids nor the lips. It ends
// before the ears.
func (marks faceMarks) freckles(at maths.Vec) float64 {
	face := maths.Smooth(marks.chin.Y-faceUnder, marks.chin.Y+.007, at.Y) *
		(1 - maths.Smooth(marks.hairline.Y-.004, marks.hairline.Y+.012, at.Y)) *
		maths.Smooth(.004, .030, at.Z)
	lids := math.Hypot((math.Abs(at.X)-marks.eye.X)/(marks.outerCorner.X-marks.eye.X+.003),
		(at.Y-marks.eye.Y)/.0095)
	lips, _, _ := faceFeaturePigment(at)
	return face * maths.Smooth(1, 1.4, lids) * (1 - maths.Smooth(.02, .30, lips))
}

// freckledArms is how thickly they stand on the arms: the outer side of the
// forearm and the top of the shoulder, which the sun finds first.
func freckledArms(at maths.Vec) float64 {
	const thin = .32 // beside the nose
	side, x := humanSides[0], math.Abs(at.X)
	shoulder, elbow, wrist := side.shoulder(), side.elbow(), side.wrist()
	axis := limbAxisAt(at.Y, shoulder, elbow, wrist)
	fore := maths.Smooth(-.004, .022, x-axis.X) * maths.Smooth(wrist.Y, wrist.Y+.050, at.Y) *
		(1 - maths.Smooth(elbow.Y-.010, elbow.Y+.070, at.Y))
	top := maths.Smooth(shoulder.Y-.030, shoulder.Y+.045, at.Y) *
		(1 - maths.Smooth(shoulder.Y+.095, shoulder.Y+.120, at.Y)) *
		maths.Smooth(shoulder.X-.110, shoulder.X-.060, x)
	return thin * max(fore, top)
}
