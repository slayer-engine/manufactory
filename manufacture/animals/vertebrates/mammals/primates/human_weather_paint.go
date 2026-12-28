package primates

import (
	"math"

	"github.com/slayer-engine/manufactory/bioforms/pigment"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// Weather's colour lies in the skin, not on it: light goes in through brown and
// red and comes out by the same way, so each is a filter, twice passed, and
// not a paint laid over. The wet layer that shines is another thing, made by
// oilFilm, and has no colour.

// The filters, as the light a full measure of each takes from every band.
// Picked by eye; the reds pass, as they do through blood and brown.
var (
	bloodTakes = maths.RGB(.12, .50, .36)
	veinTakes  = maths.RGB(.34, 1.05, .78) // blood standing in a vein, near
	brownTakes = maths.RGB(.42, .66, .86)
	blueTakes  = maths.RGB(.42, .26, .12) // a vein deep in the skin
)

// takenBy is what a measure of a filter leaves of a colour.
func takenBy(colour, takes maths.Light, measure float64) maths.Light {
	return colour.Times(maths.RGB(math.Exp(-measure*takes.R),
		math.Exp(-measure*takes.G), math.Exp(-measure*takes.B)))
}

// weatherPaint is a face's weather in colour.
type weatherPaint struct {
	shape                        *weatherShape
	marks                        faceMarks
	spots, freckles, dots, veins pigment.Mask
}

// newWeatherPaint scatters a face's spots and runs its broken veins.
func newWeatherPaint(shape *weatherShape) (*weatherPaint, error) {
	seed, marks := noise.Mix(shape.spec.Seed+101), shape.marks
	sunned := pigment.MaskFunc(func(at maths.Vec, _ float64) float64 {
		return marks.sun(at) * maths.Smooth(-.25, .35, noiseAt(seed+1, at.Scale(38)))
	})
	paint := &weatherPaint{shape: shape, marks: marks}
	for _, one := range []struct {
		into                              *pigment.Mask
		spacing, radius, density, feather float64
		region                            pigment.Mask
	}{
		{&paint.spots, .0130, .0042, .50, .42, sunned},
		{&paint.freckles, .0048, .0013, .50, .60, sunned},
		{&paint.dots, .00125, .00026, .85, .80, pigment.MaskFunc(marks.pores)},
	} {
		mask, err := markScatter(seed, uint64(one.spacing*1e6), one.spacing,
			one.radius, one.density, one.feather, one.region)
		if err != nil {
			return nil, err
		}
		*one.into = mask
	}
	veins, err := marks.brokenVeins(seed + 9)
	paint.veins = veins
	return paint, err
}

// brokenVeins grows the net of them between the wings of the nose and its
// bridge, and out over the cheeks.
func (marks faceMarks) brokenVeins(seed uint64) (pigment.Mask, error) {
	side := marks.cheekbone.X + .015
	return pigment.NewThreads(pigment.Threads{Seed: seed, Count: 900,
		Length: .0095, Radius: .00015, Wander: .75,
		Least:  maths.V(-side, marks.noseWing.Y-.008, .03),
		Most:   maths.V(side, marks.noseBridge.Y+.008, .11),
		Region: pigment.MaskFunc(marks.veins)})
}

// toFront is how far a place is on the front of the head, from nought at the
// sides to one.
func toFront(at maths.Vec) float64 { return maths.Smooth(.030, .065, at.Z) }

// nose is how much a place is on the nose, from its root to its tip.
func (marks faceMarks) nose(at maths.Vec) float64 {
	middle := marks.noseRoot.Add(marks.noseTip).Scale(.5)
	return around(at, middle, .018, .022) * toFront(at)
}

// forehead is how much a place is on the forehead.
func (marks faceMarks) forehead(at maths.Vec) float64 {
	return bell(at.X/.055) * bell((marks.foreheadAt(at.Y)-.60)/.62) * toFront(at)
}

// ears is how much a place is on an ear.
func (marks faceMarks) ears(at maths.Vec) float64 {
	return around(at, marks.ear, .019, .037) * bell((at.Z-marks.ear.Z)/.025)
}

// sun is how much sun a place on the head has had: most on the nose, the brow,
// the tops of the cheeks and the ears.
func (marks faceMarks) sun(at maths.Vec) float64 {
	front := maths.Smooth(marks.chin.Y-.013, marks.chin.Y+.007, at.Y) *
		maths.Smooth(0, .03, at.Z)
	return min(1, max(marks.ears(at), front*(.30+.55*marks.forehead(at)+
		.75*marks.nose(at)+.60*around(at, marks.cheekbone, .026, .022)+
		.75*around(at, marks.temple, .021, .033))))
}

// pores is where pores are wide enough to see: the nose and beside it.
func (marks faceMarks) pores(at maths.Vec, _ float64) float64 {
	return min(1, marks.nose(at)+.35*around(at, marks.noseWing, .016, .018)*toFront(at))
}

// veins is where veins break: the wings and sides of the nose, and the round
// of the cheek.
func (marks faceMarks) veins(at maths.Vec, _ float64) float64 {
	wing := 1.1 * around(at, marks.noseWing.Add(maths.V(0, .0035, 0)), .0062, .0085)
	cheek := .85 * around(at, marks.cheekbone.Add(maths.V(-.0050, -.0075, 0)), .0120, .0100)
	return min(1, max(wing, cheek))
}

// ruddy is how much blood weather brings up at a place.
func (marks faceMarks) ruddy(at maths.Vec) float64 {
	cheek := around(at, marks.cheekbone.Add(maths.V(-.0020, -.0110, 0)), .026, .022)
	lid := around(at, marks.eye.Add(maths.V(0, -.0045, 0)), .0150, .0085)
	return .12 + .75*marks.ears(at) + toFront(at)*(.62*marks.nose(at)+
		.50*around(at, marks.noseTip, .0125, .0095)+.62*cheek+
		.25*around(at, marks.chin, .029, .018)+.42*lid)
}

// over is the weather's colour on the skin beneath it. Footprint is a pixel's.
func (paint *weatherPaint) over(colour maths.Light, at maths.Vec, footprint float64) maths.Light {
	marks, spec := paint.marks, paint.shape.spec
	if at.Y < marks.chin.Y-.080 || at.Z < -.075 {
		return colour
	}
	head := maths.Smooth(marks.chin.Y-.040, marks.chin.Y, at.Y)
	colour = takenBy(colour, bloodTakes, spec.Sun*head*marks.ruddy(at)*
		max(0, .55+1.6*paint.blotch(at, footprint)))
	colour = takenBy(colour, brownTakes, spec.Sun*paint.brown(at, head, footprint))
	colour = takenBy(colour, veinTakes, 1.2*spec.Veins*paint.veins.Coverage(at, footprint))
	colour = takenBy(colour, blueTakes, spec.Age*marks.templeVein(at))
	pores := .30 * spec.Sun * paint.dots.Coverage(at, footprint)
	return paint.folded(colour.Scale(1-pores), at, footprint)
}

// blotch is the unevenness of blood in skin, broad, middling and fine, each
// left out where a pixel is too wide for it.
func (paint *weatherPaint) blotch(at maths.Vec, footprint float64) float64 {
	seed := paint.shape.spec.Seed
	near := func(size float64) float64 { return 1 - maths.Smooth(.3*size, size, footprint) }
	return .60*noiseAt(seed+41, at.Scale(85)) +
		.45*noiseAt(seed+42, at.Scale(240))*near(.004) +
		.35*noiseAt(seed+43, at.Scale(720))*near(.0014)
}

// brown is what sun has left of itself: a tan that drifts, spots, and less than
// none above the line a cap comes down to.
func (paint *weatherPaint) brown(at maths.Vec, head, footprint float64) float64 {
	marks, seed := paint.marks, paint.shape.spec.Seed
	sun := marks.sun(at)
	drift := .9*noiseAt(seed+44, at.Scale(52)) + .4*noiseAt(seed+45, at.Scale(150))
	kept := maths.Smooth(-.003, .004,
		at.Y-marks.hairline.Y-.0016*noiseAt(seed+46, at.Scale(60)))
	spots := 1.05*paint.spots.Coverage(at, footprint) +
		.70*paint.freckles.Coverage(at, footprint)
	return head*(.16*sun+.24*max(0, drift)*sun-.34*kept) + spots*(1-.8*kept)
}

// folded is the colour at the bottom of a line, and the chalk of dry skin on
// the ridges between.
func (paint *weatherPaint) folded(colour maths.Light, at maths.Vec, footprint float64) maths.Light {
	if !paint.marks.onFace(at) {
		return colour
	}
	spec, seed := paint.shape.spec, paint.shape.spec.Seed
	_, deep := paint.shape.out(at)
	colour = takenBy(colour, bloodTakes, .55*deep).Scale(1 - .16*deep)
	flake := noise.Fractal(seed+51, at.X*900, at.Y*900, at.Z*900, 3)
	patch := maths.Smooth(.02, .32, noiseAt(seed+52, at.Scale(70)))
	sharp := 1 - maths.Smooth(.0004, .0016, footprint)
	chalk := spec.Dry * patch * maths.Smooth(.05, .30, flake) * sharp * (1 - deep)
	return mixLight(colour, maths.RGB(.58, .47, .39), .10*chalk)
}

// templeVein is the blue vein that stands at an old man's temple.
func (marks faceMarks) templeVein(at maths.Vec) float64 {
	const long = .034 // metres
	run := (at.Y - (marks.temple.Y - .010)) / long
	if run < 0 || run > 1 || at.Z < 0 {
		return 0
	}
	line := marks.temple.X - .0040 + .0035*run +
		.0030*math.Sin(7.5*run+math.Copysign(.6, at.X))
	return .55 * bell((math.Abs(at.X)-line)/.0011) * math.Sin(math.Pi*run)
}

// oil is how much oil and wet gathers at a place: the nose, the middle of the
// brow, the lids and the lower lip.
func (marks faceMarks) oil(at maths.Vec) float64 {
	if at.Z < .03 || at.Y < marks.chin.Y+.007 {
		return 0
	}
	across := at.X / marks.mouthCorner.X
	lip := .95 * max(0, 1-across*across) * bell((at.Y-marks.lowerLip.Y)/.0030)
	lid := .85 * around(at, marks.eye.Add(maths.V(0, .0068, 0)), .0125, .0032)
	under := .75 * around(at, marks.eye.Add(maths.V(0, -.0068, 0)), .0120, .0024)
	cheek := .55 * around(at, marks.cheekbone.Add(maths.V(-.0050, .0015, 0)), .0100, .0070)
	brow := .50 * marks.forehead(at) * bell(at.X/.034)
	ridge := .90 * marks.nose(at) * bell(at.X/.0085)
	tip := around(at, marks.noseTip, .0095, .0070)
	return min(1, max(ridge, tip, brow, lip, lid, under, cheek))
}
