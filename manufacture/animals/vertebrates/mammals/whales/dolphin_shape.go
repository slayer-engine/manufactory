package whales

import (
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// The shape of a dolphin as a field: how far any point is outside its skin,
// or, below nought, inside. It is worked out for one length and its places
// are metres, x forward from the middle of its mass.

// dolphinSection is the body cut across at one place.
type dolphinSection struct{ top, bottom, wide, middle, corner, grows float64 }

// dolphinTube is sections along a line, ready to be read quickly.
type dolphinTube struct {
	first, step float64
	rows        []dolphinSection
}

// dolphinTubeRows is how many places a tube is worked out at. Chosen: four
// a centimetre on the longest dolphin.
const dolphinTubeRows = 1200

// newDolphinTube works a tube out from a form's rows, unit metres to a
// hundredth, with x forward from middle.
func newDolphinTube(rows [][6]float64, middle, unit float64) *dolphinTube {
	var curves [5]dolphinCurve
	for _, row := range rows {
		for i := range curves {
			curves[i].at = append(curves[i].at, row[0])
			curves[i].value = append(curves[i].value, row[i+1])
		}
	}
	from, to := rows[0][0], rows[len(rows)-1][0]
	step := (to - from) / (dolphinTubeRows - 1)
	made := &dolphinTube{first: (middle - to) * unit, step: step * unit,
		rows: make([]dolphinSection, dolphinTubeRows)}
	for i := range made.rows {
		along := to - float64(i)*step
		made.rows[i] = dolphinSection{top: curves[0].read(along) * unit,
			bottom: curves[1].read(along) * unit,
			wide:   curves[2].read(along) * unit,
			middle: curves[3].read(along) * unit, corner: curves[4].read(along)}
	}
	for i := range made.rows {
		a, b := made.rows[max(i-1, 0)], made.rows[min(i+1, dolphinTubeRows-1)]
		made.rows[i].grows = (b.wide - a.wide + (b.top-b.bottom-
			a.top+a.bottom)/2) / (4 * made.step)
	}
	return made
}

// at is the section at x, held at the tube's ends.
func (tube *dolphinTube) at(x float64) dolphinSection {
	place := (x - tube.first) / tube.step
	i := max(0, min(int(math.Floor(place)), len(tube.rows)-2))
	t := math.Min(math.Max(place-float64(i), 0), 1)
	a, b := tube.rows[i], tube.rows[i+1]
	mix := func(from, to float64) float64 { return from + t*(to-from) }
	return dolphinSection{top: mix(a.top, b.top), bottom: mix(a.bottom, b.bottom),
		wide: mix(a.wide, b.wide), middle: mix(a.middle, b.middle),
		corner: mix(a.corner, b.corner), grows: mix(a.grows, b.grows)}
}

// height is how far up a section y is: minus one its bottom, one its top.
func (one dolphinSection) height(y float64) float64 {
	if y > one.middle {
		return (y - one.middle) / (one.top - one.middle)
	}
	return (y - one.middle) / (one.middle - one.bottom)
}

// away is about how far p is outside the tube, below nought inside: the
// section's own ring, over how steeply that ring rises there.
func (tube *dolphinTube) away(p maths.Vec) float64 {
	one := tube.at(p.X)
	half := one.middle - one.bottom
	if p.Y > one.middle {
		half = one.top - one.middle
	}
	up, out := math.Abs(p.Y-one.middle)/half, math.Abs(p.Z)/one.wide
	ring := math.Pow(math.Pow(up, one.corner)+math.Pow(out, one.corner),
		1/one.corner)
	gap := -math.Min(half, one.wide)
	if ring > 1e-6 {
		steep := math.Hypot(math.Pow(up/ring, one.corner-1)/half,
			math.Pow(out/ring, one.corner-1)/one.wide)
		gap = (ring - 1) / steep
	}
	gap /= math.Hypot(1, one.grows)
	last := tube.first + tube.step*float64(len(tube.rows)-1)
	return math.Max(gap, math.Max(p.X-last, tube.first-p.X))
}

// dolphinBlade is a fin: from its foot out to its tip, its front edge
// sweeping back to it and its back edge hollowed.
type dolphinBlade struct {
	front, back, tip   float64 // x of the edges at the foot, and of the tip
	long               float64
	sweep, hollow      float64
	thick, edge, blunt float64 // half thickness; the edges; the tip's chord
	notch, cleft       float64 // the cut in the middle of flukes
}

// How a fin ends, chosen: how much of its thickness is gone at its tip, and
// how round the tip is, of its own breadth.
const (
	bladeTaper = .62
	bladeTip   = 2.4
)

// edges is the front and back edge at a share of the way out, and how far
// each goes back for each metre out.
func (blade dolphinBlade) edges(out float64) (front, back, frontSteep, backSteep float64) {
	t := math.Min(math.Max(out/blade.long, 0), 1)
	fall := blade.front - blade.tip - blade.blunt
	front = blade.front - fall*math.Pow(t, blade.sweep)
	frontSteep = fall * blade.sweep * math.Pow(t, blade.sweep-1) / blade.long
	back = blade.back - (blade.back-blade.tip)*t +
		blade.hollow*math.Sin(math.Pi*t)
	backSteep = (blade.tip - blade.back +
		blade.hollow*math.Pi*math.Cos(math.Pi*t)) / blade.long
	if blade.cleft > 0 {
		cut := math.Max(0, 1-out/blade.cleft)
		back += blade.notch * cut * cut
	}
	return front, back, frontSteep, backSteep
}

// away is about how far a point is from the fin: x along the body, out
// toward the tip, and through its thickness.
func (blade dolphinBlade) away(x, out, through float64) float64 {
	front, back, frontSteep, backSteep := blade.edges(out)
	outline := math.Max((x-front)/math.Hypot(1, frontSteep),
		(back-x)/math.Hypot(1, backSteep))
	outline = smoothMax(outline, out-blade.long, bladeTip*blade.blunt)
	share := 0.
	if front > back {
		share = orcaClamp01((x - back) / (front - back))
	}
	t := orcaClamp01(out / blade.long)
	half := blade.thick * (1 - bladeTaper*t) * orcaEdgeShape(share)
	// an edge is a rod of its own radius, never a knife the skin cannot hold
	return orcaRounded(outline, math.Abs(through)-math.Max(half, blade.edge),
		blade.edge)
}

// fattened is the shape with its fins' edges thick enough for a lattice to
// see all along them. Their outlines are the same.
func (made *dolphinShape) fattened() *dolphinShape {
	fat := *made
	for _, blade := range []*dolphinBlade{&fat.fin, &fat.flukes, &fat.flipper} {
		blade.edge = dolphinFatEdge * made.unit
	}
	return &fat
}

// How the parts of a dolphin run into one another, and how fine its edges
// are, in hundredths of its length. Each is chosen by eye.
const (
	dolphinBeakBlend    = .45 // the crease between beak and forehead
	dolphinFinBlend     = 1.6
	dolphinFlukeBlend   = 1.7
	dolphinFlipperBlend = 1.1
	dolphinEdge         = .10  // radius of every fin's edges
	dolphinFatEdge      = .29  // and as the lattice sees them
	dolphinTipChord     = .7   // a tip's own breadth
	dolphinLipRound     = .17  // how round the lips are
	dolphinOpen         = .20  // radians the mouth is open when it is made
	dolphinPress        = .004 // radians further the jaw shuts, lip into lip
	dolphinJawFades     = 1.9  // radians below the mouth where the jaw ends
	dolphinSlitDeep     = .16  // the shut blowhole's groove
	dolphinSlitWide     = .15
	dolphinSlitHorn     = .45 // how far its horns lie ahead
	dolphinHeadBack     = 6.  // how far behind the mouth the head's parts lie
)

// dolphinShape is a form at a length: its tubes and fins, and where the
// parts of its head are, in metres.
type dolphinShape struct {
	form         *DolphinForm
	unit         float64 // metres in a hundredth of its length
	body, beak   *dolphinTube
	fin, flukes  dolphinBlade
	flipper      dolphinBlade
	flipperRoot  maths.Vec
	flipperOut   maths.Vec // the way the flipper lies
	flipperFore  maths.Vec // across it, forward
	flipperUp    maths.Vec // through it
	corner       maths.Vec // the mouth's corner, on the midline
	mouthRise    float64   // the mouth line's angle
	mouthLong    float64
	eye          maths.Vec // the middle of the right eye's ball
	eyeOut       maths.Vec // the way the right eye looks
	eyeFore      maths.Vec // forward across it
	eyeUp        maths.Vec // and up
	blow         maths.Vec // the middle of the blowhole
	flipperReach float64
}

// newDolphinShape lays a form out at the length its unit gives.
func newDolphinShape(form *DolphinForm, unit float64) *dolphinShape {
	made := &dolphinShape{form: form, unit: unit,
		body: newDolphinTube(form.Body, form.Middle, unit),
		beak: newDolphinTube(form.Beak, form.Middle, unit)}
	x := made.along
	fin, tail := form.Fin, form.Flukes
	made.fin = dolphinBlade{front: x(fin.Front), back: x(fin.Back),
		tip: x(fin.Tip), long: (fin.High - fin.Foot) * unit, sweep: fin.Sweep,
		hollow: fin.Hollow * unit, thick: fin.Thick * unit}
	made.flukes = dolphinBlade{front: x(tail.Front), back: x(tail.Back),
		tip: x(tail.Tip), long: tail.Span * unit, sweep: tail.Sweep,
		hollow: tail.Hollow * unit, thick: tail.Thick * unit,
		notch: tail.Notch[0] * unit, cleft: tail.Notch[1] * unit}
	made.layFlipper()
	for _, blade := range []*dolphinBlade{&made.fin, &made.flukes, &made.flipper} {
		blade.edge, blade.blunt = dolphinEdge*unit, dolphinTipChord*unit
	}
	made.layHead()
	return made
}

// along is the x of a place so many hundredths back from the snout.
func (made *dolphinShape) along(from float64) float64 {
	return (made.form.Middle - from) * made.unit
}

// layFlipper sets the flipper's own axes: out along it, forward across it,
// and through it.
func (made *dolphinShape) layFlipper() {
	one, unit := made.form.Flippers, made.unit
	made.flipperRoot = maths.V(made.along(one.Root[0]), one.Root[1]*unit,
		one.Root[2]*unit)
	made.flipperOut = maths.V(-one.Toward[0], one.Toward[1], one.Toward[2]).Unit()
	made.flipperFore = maths.XAxis.Sub(made.flipperOut.
		Scale(made.flipperOut.X)).Unit()
	made.flipperUp = made.flipperOut.Cross(made.flipperFore).Unit()
	half := one.Wide / 2 * unit
	made.flipper = dolphinBlade{front: half, back: -half, tip: -one.Trail * unit,
		long: one.Long * unit, sweep: one.Sweep, hollow: one.Hollow * unit,
		thick: one.Thick * unit}
	made.flipperReach = one.Long * unit
}

// layHead finds the mouth's line, the eyes and the blowhole on the head.
func (made *dolphinShape) layHead() {
	form, unit := made.form, made.unit
	mouth := form.Mouth
	made.corner = maths.V(made.along(mouth.Corner[0]), mouth.Corner[1]*unit, 0)
	tip := maths.V(made.along(mouth.Tip[0]), mouth.Tip[1]*unit, 0)
	line := tip.Sub(made.corner)
	made.mouthRise, made.mouthLong = math.Atan2(line.Y, line.X), line.Len()
	eye := maths.V(made.along(form.Eye.At[0]), form.Eye.At[1]*unit, 0)
	skin := made.outward(eye, maths.ZAxis)
	made.eyeOut = slope(made.head, skin).Unit()
	made.eye = skin.Sub(made.eyeOut.Scale(eyeSunk * form.Eye.Radius * unit))
	made.eyeFore = maths.XAxis.Sub(made.eyeOut.Scale(made.eyeOut.X)).Unit()
	made.eyeUp = made.eyeOut.Cross(made.eyeFore).Unit()
	made.blow = made.outward(maths.V(made.along(form.Blowhole.At), 0, 0),
		maths.YAxis)
}

// outward is where the head's plain skin is, going one way from inside it.
func (made *dolphinShape) outward(from, way maths.Vec) maths.Vec {
	const halvings = 40 // enough to reach a float's last places
	low, high := 0., 20*made.unit
	for range halvings {
		middle := (low + high) / 2
		if made.head(from.Add(way.Scale(middle))) < 0 {
			low = middle
		} else {
			high = middle
		}
	}
	return from.Add(way.Scale(low))
}

// head is the body and the beak, with nothing cut in them and no fins.
func (made *dolphinShape) head(p maths.Vec) float64 {
	return geometry.SmoothMin(made.body.away(p), made.beak.away(p),
		dolphinBeakBlend*made.unit)
}

// slope is which way a field rises at a point, and how steeply.
func slope(field func(maths.Vec) float64, p maths.Vec) maths.Vec {
	const step = 2e-4 // metres; chosen, a fifth of the finest thing on a skin
	along := func(way maths.Vec) float64 {
		reach := way.Scale(step)
		return (field(p.Add(reach)) - field(p.Sub(reach))) / (2 * step)
	}
	return maths.V(along(maths.XAxis), along(maths.YAxis), along(maths.ZAxis))
}

// fromCorner is a point as seen from the mouth's corner, with the bend of the
// mouth's line taken out of it.
func (made *dolphinShape) fromCorner(p maths.Vec) maths.Vec {
	return maths.V(p.X-made.corner.X, p.Y-made.corner.Y-made.smile(p.X), 0)
}

// jaw is what the mouth does to a point of the animal as it is made, with
// its mouth open: where that point is when the mouth is shut, how much it
// goes with the jaw, and how far it is into the open mouth, below nought in
// the flesh.
func (made *dolphinShape) jaw(p maths.Vec) (shut maths.Vec, goes, inside float64) {
	from := made.fromCorner(p)
	reach := math.Hypot(from.X, from.Y)
	angle := math.Atan2(from.Y, from.X) - made.mouthRise
	if angle > math.Pi {
		angle -= 2 * math.Pi
	}
	if angle < -math.Pi {
		angle += 2 * math.Pi
	}
	quarter := math.Pi / 2
	switch {
	case angle >= 0:
		return p, 0, -reach * math.Sin(math.Min(angle, quarter))
	case angle > -dolphinOpen:
		goes = made.between(reach, angle)
		inside = math.Min(reach*math.Sin(-angle),
			reach*math.Sin(angle+dolphinOpen)-made.raised(reach))
		return made.turnedShut(p, from, goes), goes, inside
	}
	below := -dolphinOpen - angle
	goes = 1 - orcaStep(0, dolphinJawFades-dolphinOpen, below)
	return made.turnedShut(p, from, goes), goes,
		-reach*math.Sin(math.Min(below, quarter)) - made.raised(reach)*goes
}

// between is how much a point between the lips, as they are made, goes with
// the jaw: the lower lip wholly and the upper not at all, but at the corner
// the skin that joins them goes by degrees, and folds away to a line.
func (made *dolphinShape) between(reach, angle float64) float64 {
	lower := 0.
	if angle < -dolphinOpen/2 {
		lower = 1
	}
	own := orcaStep(cornerWeb, 2*cornerWeb, reach/made.unit)
	return own*lower - (1-own)*angle/dolphinOpen
}

// turnedShut is where a point of the mouth is when it is shut, that goes so
// much with the jaw; from is the point as seen from the mouth's corner.
func (made *dolphinShape) turnedShut(p, from maths.Vec, goes float64) maths.Vec {
	turned := maths.Rotation(maths.ZAxis, dolphinOpen*goes).Out(from)
	shut := maths.V(made.corner.X+turned.X, made.corner.Y+turned.Y, p.Z)
	shut.Y += made.smile(shut.X)
	return shut
}

// flipperAt is a point in the flipper's own places: across it, out along it
// and through it, on whichever side the point is.
func (made *dolphinShape) flipperAt(p maths.Vec) (fore, out, up float64) {
	from := maths.V(p.X, p.Y, math.Abs(p.Z)).Sub(made.flipperRoot)
	return from.Dot(made.flipperFore), from.Dot(made.flipperOut),
		from.Dot(made.flipperUp)
}

// away is about how far a point is outside each fin.
func (made *dolphinShape) finAway(p maths.Vec) float64 {
	return made.fin.away(p.X, p.Y-made.form.Fin.Foot*made.unit, p.Z)
}

// flukesAway is about how far a point is outside the flukes.
func (made *dolphinShape) flukesAway(p maths.Vec) float64 {
	return made.flukes.away(p.X, math.Abs(p.Z),
		p.Y-made.form.Flukes.Level*made.unit)
}

// flippersAway is about how far a point is outside the nearer flipper.
func (made *dolphinShape) flippersAway(p maths.Vec) float64 {
	return made.flipper.away(made.flipperAt(p))
}

// rootAway is how far a point of the skin is from the fin above it or the
// flipper below it.
func (made *dolphinShape) rootAway(p maths.Vec) float64 {
	if p.Y > 0 {
		return made.finAway(p)
	}
	return made.flippersAway(p)
}

// away is about how far a point is outside the skin as it is made, its
// mouth open: below nought inside.
func (made *dolphinShape) away(p maths.Vec) float64 {
	unit := made.unit
	if p.X < made.corner.X-dolphinHeadBack*unit {
		return made.finned(p)
	}
	shut, goes, inside := made.jaw(p)
	cut := 0.
	if goes > 0 {
		shut, cut = made.lowered(shut, inside)
		cut *= goes
	}
	cut += creaseDeep*unit*made.crease(shut, creaseWide*unit) +
		seamDeep*unit*made.seam(shut) +
		dolphinSlitDeep*unit*made.slit(shut, dolphinSlitWide*unit)
	radius := made.form.Eye.Radius * unit
	over, open, fold := made.lids(shut)
	skin := geometry.SmoothMin(made.finned(shut)+cut, over, lidSwell*radius) +
		foldDeep*radius*fold
	skin = smoothMax(skin, open, lidEdge*radius)
	return smoothMax(skin, inside, dolphinLipRound*unit)
}

// smoothMax is the greater of two distances, the corner between them rounded
// over a width.
func smoothMax(a, b, width float64) float64 {
	return -geometry.SmoothMin(-a, -b, width)
}

// finned is the body, beak and every fin, run into one another.
func (made *dolphinShape) finned(p maths.Vec) float64 {
	unit := made.unit
	gap := made.head(p)
	if p.Y > 0 {
		gap = geometry.SmoothMin(gap, made.finAway(p), dolphinFinBlend*unit)
	}
	if p.X < made.flukes.front+4*unit {
		gap = geometry.SmoothMin(gap, made.flukesAway(p), dolphinFlukeBlend*unit)
	}
	if p.Y < 0 && p.X > made.fin.front-10*unit {
		gap = geometry.SmoothMin(gap, made.flippersAway(p),
			dolphinFlipperBlend*unit)
	}
	return gap
}

// slit is how far a point is in the blowhole's line, so wide each side: one
// on it and nought off it. It is a crescent with its horns forward.
func (made *dolphinShape) slit(p maths.Vec, wide float64) float64 {
	unit := made.unit
	half := made.form.Blowhole.Half * unit
	across := math.Abs(p.Z) / half
	if across > 1 || p.Y < made.blow.Y-3*unit {
		return 0
	}
	line := made.blow.X + dolphinSlitHorn*unit*across*across
	return orcaSlit(p.X-line, wide) * orcaStep(1, .75, across)
}
