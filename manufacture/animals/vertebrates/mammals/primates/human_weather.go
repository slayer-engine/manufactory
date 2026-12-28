package primates

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Weathering is what years and weather have done to a face. Each number but
// the seed is a share from zero to one, and an adult who does not ask has the
// smooth skin of the reference.
type Weathering struct {
	Seed uint64
	// Age is the larger shape: bags under the eyes, hooded lids, the fold
	// from nose to mouth, hollows at the temple and the cheek, a heavier nose.
	Age float64
	// Lines are the lines of the brow, the crow's feet, and the net of fine
	// ones on skin that has been squinted with for a lifetime.
	Lines float64
	// Sun is colour in the skin: ruddy nose, cheeks and ears, brown spots,
	// blotches, and the paler brow a cap has kept.
	Sun float64
	// Veins are the broken ones, on the nose and the cheeks.
	Veins float64
	// Dry is flaking and chalkiness. Oil is a wet layer of its own over the
	// skin, on the nose, the brow, the lids and the lower lip.
	Dry, Oil float64
	// Far is for a face seen small, as Grooming's is for hair: its skin is cut
	// so many times coarser, by the half, but beside the eyes. Nought and one
	// are as fine as a portrait wants.
	Far float64
}

// coarser is how many times as long an edge of the skin may be that is wanted
// so long.
func (weather *Weathering) coarser(wanted float64) float64 {
	if weather == nil || wanted == eyeEdge {
		return 1
	}
	return max(1, weather.Far/2)
}

// WithWeathering gives the adult a face that has been lived in. It is for an
// adult with living eyes: plain globes would stare out of such a face.
func (spec HumanSpec) WithWeathering(weather Weathering) HumanSpec {
	spec.weather = &weather
	return spec
}

// check refuses a share outside its range.
func (weather Weathering) check() error {
	for _, share := range [...]float64{weather.Age, weather.Lines, weather.Sun,
		weather.Veins, weather.Dry, weather.Oil} {
		if !between(share, 0, 1) {
			return fmt.Errorf(
				"adult human: age, lines, sun, veins, dry and oil lie in [0, 1]")
		}
	}
	if weather.Far != 0 && !between(weather.Far, 1, farMost) {
		return fmt.Errorf("adult human: far is nought, or 1 to %d", farMost)
	}
	return nil
}

// faceSwell is one of the soft shapes age gives a face: where its middle is in
// the paint chart, how far it reaches across and up, and how far it stands out
// or, below nought, sinks. All in metres. Each is on both sides, but those in
// the middle.
type faceSwell struct {
	at              [2]float64
	wide, tall, out float64
}

// swells are the shapes at full age. Picked by eye against what the anatomy of
// ageing says goes first: the temple, the lid, the lower lid's fat, the cheek.
func (marks faceMarks) swells() []faceSwell {
	return []faceSwell{
		{beside(marks.eye, 0, -.0122), .0100, .0034, .00190}, // the bag
		{beside(marks.temple, 0, 0), .0130, .0170, -.00350},
		{beside(marks.cheekHollow, 0, 0), .0120, .0130, -.00350},
		{beside(marks.cheekbone, 0, 0), .0115, .0065, .00160},
		{beside(marks.browPeak, -.0100, -.0015), .0190, .0050, .00190}, // its ridge
		{beside(marks.eye, .0055, .0125), .0125, .0034, .00170},        // the hood
		{beside(marks.noseTip, 0, 0), .0095, .0060, .00170},
		{beside(marks.noseBridge, 0, 0), .0065, .0070, .00150},
		{beside(marks.noseWing, 0, 0), .0050, .0045, .00090},
		{beside(marks.jowl, 0, 0), .0120, .0100, .00300},
	}
}

// weatherShape is a weathered face made ready: its lines and swells, laid on a
// head by that head's marks.
type weatherShape struct {
	spec   Weathering
	marks  faceMarks
	lines  []faceLine
	swells []faceSwell
	lids   *lidShape
}

// newWeatherShape draws a face's lines from its seed, round its lids.
func newWeatherShape(spec Weathering, marks faceMarks, lids *lidShape) *weatherShape {
	return &weatherShape{spec: spec, marks: marks, lids: lids,
		lines: marks.lines(spec.Seed), swells: marks.swells()}
}

// strength is how much of its depth a line has at a place on this face. A line
// that comes of squinting wavers in depth along its way, and here and there it
// is not folded at all.
func (shape *weatherShape) strength(line faceLine, chart maths.Vec) float64 {
	if line.aged {
		return shape.spec.Age
	}
	whole := .60 + .95*noiseAt(shape.spec.Seed+23, chart.Scale(120))
	return shape.spec.Lines * max(0, min(1, whole))
}

// out is how far the weather pushes the skin out at a chart point, in metres,
// and how deep in a line the point is, from nought to one.
func (shape *weatherShape) out(chart maths.Vec) (out, deep float64) {
	x := math.Abs(chart.X)
	for _, swell := range shape.swells {
		dx, dy := (x-swell.at[0])/swell.wide, (chart.Y-swell.at[1])/swell.tall
		if dx*dx+dy*dy < 9 {
			out += shape.spec.Age * swell.out * bell(math.Hypot(dx, dy))
		}
	}
	// the lines waver as skin does
	at := chart.Scale(190)
	const waver = .00055
	overX := waver * noiseAt(shape.spec.Seed+21, at)
	overY := waver * noiseAt(shape.spec.Seed+22, at)
	for _, line := range shape.lines {
		push, in := line.at(chart.X+overX, chart.Y+overY)
		if push != 0 || in != 0 {
			share := shape.strength(line, chart)
			out += share * push
			deep = max(deep, share*in)
		}
	}
	return out + shape.net(chart), deep
}

// net is the net of fine creases on skin that has been in the sun, thickest
// beside the eyes, less on the brow, and fine enough to be felt and not seen
// from across a table.
func (shape *weatherShape) net(chart maths.Vec) float64 {
	marks := shape.marks
	where := around(chart, marks.outerCorner, .014, .020)
	where = max(where, .5*around(chart, marks.cheekbone, .018, .014))
	where = max(where, .4*around(chart, marks.hairline.Add(marks.glabella).Scale(.5), .045, .018))
	if where < .02 || shape.spec.Lines == 0 {
		return 0
	}
	const coarse, fine = 560, 1100 // turns of the noise to the metre
	first := math.Abs(noiseAt(shape.spec.Seed+31, chart.Scale(coarse)))
	second := math.Abs(noiseAt(shape.spec.Seed+32, chart.Scale(fine)))
	ridge := .00006*maths.Smooth(0, .22, first) + .00004*maths.Smooth(0, .22, second)
	return shape.spec.Lines * where * (ridge - .00006)
}

// moved is how far the weather moves the skin at a chart point: straight out,
// and not at all at the lids' own edges.
func (shape *weatherShape) moved(chart maths.Vec) maths.Vec {
	if !shape.marks.onFace(chart) {
		return maths.Vec{}
	}
	out, _ := shape.out(chart)
	out *= maths.Smooth(.004, .020, chart.Z)
	x := math.Abs(chart.X)
	if math.Abs(x-eyeHalfSpacing) < lidHalfWidth+.004 && math.Abs(chart.Y-eyeHeight) < .010 {
		away, _ := shape.lids.near(x, chart.Y)
		out *= maths.Smooth(.0003, .0030, away)
	}
	return shape.marks.outward(chart).Scale(out)
}

// faceShape is all that moves a living face's skin off the plain one's: lids
// that meet living eyes, and weather, which may be nil.
type faceShape struct {
	lids    *lidShape
	weather *weatherShape
}

// newFaceShape is the shape an adult with living eyes asks for.
func newFaceShape(spec HumanSpec) *faceShape {
	shape := &faceShape{lids: newLidShape(*spec.living)}
	if spec.weather != nil {
		shape.weather = newWeatherShape(*spec.weather, referenceMarks(), shape.lids)
	}
	return shape
}

// moved is how far the skin at a chart point is moved.
func (shape *faceShape) moved(chart maths.Vec) maths.Vec {
	return shape.lids.moved(chart).Add(shape.weathered(chart))
}

// weathered is the part of moved that is weather.
func (shape *faceShape) weathered(chart maths.Vec) maths.Vec {
	if shape.weather == nil {
		return maths.Vec{}
	}
	return shape.weather.moved(chart)
}

// holdAt is how the skin at a chart point goes with living lids.
func (shape *faceShape) holdAt(chart maths.Vec) lidHold {
	return shape.lids.holdAt(chart)
}
