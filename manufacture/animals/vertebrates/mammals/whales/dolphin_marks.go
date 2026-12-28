package whales

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// dolphinPaint is the colour of a dolphin's skin, dry, at a point of it at
// rest: by where the point lies on the animal, never by where it is.
type dolphinPaint struct {
	shape       *dolphinShape
	self        DolphinSelf
	size        float64 // the animal against the shape it was cut at
	cape, belly dolphinCurve
	stripes     []paintedStripe
	own         uint64 // what makes its marks' unevenness its own
}

// paintedStripe is a stripe ready to be read: its height and half width at
// every place along, and where it begins and ends.
type paintedStripe struct {
	DolphinStripe
	height, wide dolphinCurve
	from, to     float64
}

// newDolphinPaint readies the marks of one animal of a form.
func newDolphinPaint(shape *dolphinShape, self DolphinSelf, size float64) dolphinPaint {
	marks := shape.form.Marks
	made := dolphinPaint{shape: shape, self: self, size: size,
		cape: markCurve(marks.Cape), belly: markCurve(marks.Belly),
		own: math.Float64bits(size*or1(self.Dark) + or1(self.Tan) + self.Shift)}
	for _, stripe := range marks.Stripes {
		one := paintedStripe{DolphinStripe: stripe}
		for _, point := range stripe.Through {
			one.height.at = append(one.height.at, point[0])
			one.wide.at = append(one.wide.at, point[0])
			one.height.value = append(one.height.value, point[1])
			one.wide.value = append(one.wide.value, point[2])
		}
		one.from, one.to = one.height.at[0], one.height.at[len(one.height.at)-1]
		made.stripes = append(made.stripes, one)
	}
	return made
}

// spot is a point of the skin told by where it lies on the animal: how far
// along, how far up its section, which side, and half its section's height,
// lengths in hundredths.
type spot struct {
	p         maths.Vec // with the mouth shut
	along, up float64
	right     bool
	half      float64
	off       float64 // how far off the body it is, on a fin
}

// spotOf is where a point of the skin as it was made lies on the animal.
func (paint dolphinPaint) spotOf(p maths.Vec) spot {
	shape := paint.shape
	unit := shape.unit
	shut := p
	if p.X > shape.corner.X-dolphinHeadBack*unit {
		shut, _, _ = shape.jaw(p)
	}
	along := shape.form.Middle - shut.X/unit
	// the beak's own height goes over into the head's across the crease
	const crease = 5 // hundredths it takes to
	first := shape.form.Body[0][0]
	body, beak := shape.body.at(shut.X), shape.beak.at(shut.X)
	share := orcaStep(first, first+crease, along)
	mix := func(from, to float64) float64 { return from + share*(to-from) }
	return spot{p: shut, along: along,
		up:    mix(beak.height(shut.Y), body.height(shut.Y)),
		right: p.Z >= 0,
		half:  mix(beak.top-beak.bottom, body.top-body.bottom) / 2 / unit,
		off:   shape.head(shut) / unit}
}

// Where along the body the tail begins to darken toward the flukes, and
// where it is as dark as they are, in hundredths. Chosen by eye.
const (
	tailPale = 84.0
	tailDark = 95.0
)

// How far from a fin's root the skin is its own colour, and how near it is as
// dark as the fin, in hundredths. Chosen by eye.
const (
	rootPale = 1.7
	rootDark = .5
)

// At is the colour at a point of the skin at rest.
func (paint dolphinPaint) At(rest maths.Vec) maths.Light {
	p := rest.Scale(1 / paint.size)
	shape, colours := paint.shape, paint.shape.form.Colours
	at := paint.spotOf(p)
	colour := paint.flank(at)
	colour = orcaMix(colour, paint.dark(colours.Stripe), paint.striped(at))
	// the tail darkens into the flukes; a fin is dark from its root, and a
	// little of the skin round the root with it
	flukes := orcaStep(tailPale, tailDark, at.along)
	root := math.Max(orcaStep(.05, .5, at.off),
		orcaStep(rootPale, rootDark, shape.rootAway(p)/shape.unit))
	colour = orcaMix(colour, paint.finned(at), math.Max(root, flukes))
	colour = paint.head(p, at, colour)
	colour = orcaMix(colour, colours.Scar, paint.scarred(at))
	mottle := shape.form.Marks.Mottle * paint.cloud(p, 9)
	brushed := streakTone * paint.streak(at, streakFine) *
		(1 - orcaStep(.05, .5, at.off))
	return colour.Scale(1 + mottle + brushed)
}

// Streaks run along a dolphin's flank with the water, as if she were brushed.
// They are so many to half her height and so long in hundredths; a coarse one
// moves an edge between two colours, a fine one is a little of their tone.
// All chosen by eye.
const (
	streakCoarse = 5.0
	streakFine   = 21.0
	streakLong   = 13.0
	streakTone   = .075
	streakEdge   = .055 // shares of her height that an edge is moved
	streakWash   = .34  // most of the front patch that is washed with grey
	streakCrisp  = .35  // an edge at its crispest, of its usual softness
	streakBlurs  = 1.5  // and how much more at its softest
)

// streak is how much of a streak a place is in, minus one to one, with so
// many to half her height. There are none along her back or keel, where her
// two sides meet.
func (paint dolphinPaint) streak(at spot, often float64) float64 {
	side := 0.
	if at.right {
		side = 1
	}
	sum := paint.uneven(maths.V(at.along/streakLong, at.up*often, side*often),
		uint64(often)) + paint.uneven(maths.V(at.along/streakLong*2.3,
		at.up*often*2.1, side*often), uint64(often)+1)/2
	return sum / 1.5 * orcaStep(.97, .75, math.Abs(at.up))
}

// dark is a dark colour as dark as this animal's are.
func (paint dolphinPaint) dark(colour maths.Light) maths.Light {
	return colour.Scale(1 / or1(paint.self.Dark))
}

// or1 is a share, or one where it was left out.
func or1(share float64) float64 {
	if share == 0 {
		return 1
	}
	return share
}

// cloud is a slow unevenness over the skin, minus one to one, with patches
// so many to a length.
func (paint dolphinPaint) cloud(p maths.Vec, often float64) float64 {
	return paint.uneven(p.Scale(often/(100*paint.shape.unit)), uint64(often))
}

// uneven is a smooth unevenness at a place told in patches, minus one to one:
// another for each kind of mark, and for each animal.
func (paint dolphinPaint) uneven(q maths.Vec, kind uint64) float64 {
	kind ^= paint.own
	cell := maths.V(math.Floor(q.X), math.Floor(q.Y), math.Floor(q.Z))
	f := q.Sub(cell)
	sum := 0.
	for corner := range 8 {
		dx, dy, dz := float64(corner&1), float64(corner>>1&1), float64(corner>>2)
		weight := orcaStep(0, 1, 1-math.Abs(f.X-dx)) *
			orcaStep(0, 1, 1-math.Abs(f.Y-dy)) * orcaStep(0, 1, 1-math.Abs(f.Z-dz))
		value := noise.Hash3(kind, int64(cell.X+dx), int64(cell.Y+dy),
			int64(cell.Z+dz))
		sum += weight * (2*value - 1)
	}
	return sum
}

// flank is the body's own colours: the cape above, the two patches of the
// flank under it, white below.
func (paint dolphinPaint) flank(at spot) maths.Light {
	marks, colours := paint.shape.form.Marks, paint.shape.form.Colours
	coarse := paint.streak(at, streakCoarse)
	shift := paint.self.Shift + .035*paint.cloud(at.p, 14) + streakEdge*coarse
	// an edge is firm in one place and brushed out in the next
	soft := streakCrisp + streakBlurs*math.Pow((1+paint.cloud(at.p, 6))/2, 2)
	tan := orcaMix(colours.Rear, colours.Front, math.Min(or1(paint.self.Tan), 1.3))
	tan = orcaMix(tan, colours.Rear, streakWash*
		orcaStep(-.1, .8, coarse+paint.streak(at, streakFine)/2))
	// the front patch gives way along a slant, not straight down
	cross := marks.Cross + marks.CrossSoft*(at.up+.1)
	side := orcaMix(tan, colours.Rear,
		orcaStep(cross-marks.CrossSoft, cross+marks.CrossSoft, at.along))
	belly := paint.belly.read(at.along) + shift
	colour := orcaMix(colours.Belly, side,
		orcaStep(belly-marks.BellySoft*soft, belly+marks.BellySoft*soft, at.up))
	cape := paint.cape.read(at.along) + shift
	return orcaMix(colour, paint.dark(colours.Cape),
		orcaStep(cape-marks.CapeSoft*soft, cape+marks.CapeSoft*soft, at.up))
}

// striped is how dark the stripes make a place.
func (paint dolphinPaint) striped(at spot) float64 {
	most := 0.
	for _, stripe := range paint.stripes {
		if at.along < stripe.from-1 || at.along > stripe.to+1 {
			continue
		}
		held := math.Min(math.Max(at.along, stripe.from), stripe.to)
		const near = .25 // hundredths each side the line's slope is read over
		rise := (stripe.height.read(held+near) - stripe.height.read(held-near)) /
			(2 * near) * at.half
		gap := (at.up - stripe.height.read(held)) * at.half / math.Hypot(1, rise)
		gap = math.Hypot(gap, at.along-held)
		wide := stripe.wide.read(held)
		most = math.Max(most, stripe.Dark*
			(1-orcaStep(wide-stripe.Soft, wide+stripe.Soft, gap)))
	}
	return most
}

// finned is the colour of a fin, a flipper or the flukes at a place: dark,
// and paler in the middle of the fin on the back, as many of them are.
func (paint dolphinPaint) finned(at spot) maths.Light {
	shape, colours := paint.shape, paint.shape.form.Colours
	dark := paint.dark(colours.Stripe)
	if at.p.Y < 0 && at.p.X > shape.fin.front-10*shape.unit {
		return dark
	}
	blade, out := shape.fin, at.p.Y-shape.form.Fin.Foot*shape.unit
	pale := shape.form.Marks.FinPale
	if at.p.X < shape.flukes.front+4*shape.unit {
		blade, out, pale = shape.flukes, math.Abs(at.p.Z), pale/2
	}
	front, back, _, _ := blade.edges(out)
	across := orcaClamp01((at.p.X - back) / math.Max(front-back, 1e-6))
	up := orcaClamp01(out / blade.long)
	patch := orcaStep(.12, .42, across) * orcaStep(.95, .6, across) *
		orcaStep(.12, .4, up) * orcaStep(.95, .6, up)
	return orcaMix(dark, colours.Rear, pale*patch)
}

// How the dark of the lips runs: this share of its width at the corner, and
// all of it so many hundredths ahead; and how dark the crease of the beak is.
const (
	lipThin   = .30
	lipFull   = 5.0
	seamShade = .35
)

// head lays the lips, the inside of the mouth, the skin round the eyes and
// the blowhole over the colour of the skin.
func (paint dolphinPaint) head(p maths.Vec, at spot, colour maths.Light) maths.Light {
	shape, colours := paint.shape, paint.shape.form.Colours
	unit := shape.unit
	if p.X < shape.corner.X-dolphinHeadBack*unit {
		return colour
	}
	dark := paint.dark(colours.Stripe)
	from := shape.fromCorner(at.p)
	gap := math.Abs(from.Y*math.Cos(shape.mouthRise) -
		from.X*math.Sin(shape.mouthRise))
	// the dark of the lips narrows to the corner, and goes on as a crease
	lips := shape.form.Marks.Lips * unit * (lipThin +
		(1-lipThin)*orcaStep(0, lipFull, from.X/unit))
	if from.X < 0 {
		gap = unit
	}
	colour = orcaMix(colour, dark, 1-orcaStep(.6*lips, 1.3*lips, gap))
	colour = orcaMix(colour, dark, shape.crease(at.p, 1.2*creaseWide*unit))
	colour = colour.Scale(1 - seamShade*shape.seam(at.p))
	_, _, inside := shape.jaw(p)
	// skin this far in from the outside can only be the mouth's
	deep := shape.head(at.p)
	flesh := orcaStep(-.10*unit, -.24*unit, deep) *
		math.Max(orcaStep(-.3*unit, -.1*unit, inside),
			orcaStep(-.45*unit, -.7*unit, deep))
	colour = orcaMix(colour, colours.Mouth, flesh)
	colour = paint.eyed(at, colour)
	return orcaMix(colour, colours.Pupil, shape.slit(at.p, 2*dolphinSlitWide*unit))
}

// scarred is how much of the skin's colour the scars have taken at a place.
func (paint dolphinPaint) scarred(at spot) float64 {
	most := 0.
	for i, scar := range paint.self.Scars {
		if (scar.Side == "right") != at.right || at.off > 1 {
			continue
		}
		ax, ay := scar.From[0], scar.From[1]*at.half
		bx, by := scar.To[0], scar.To[1]*at.half
		long := math.Max(math.Hypot(bx-ax, by-ay), 1e-6)
		nx, ny := -(by-ay)/long, (bx-ax)/long
		for line := range scar.Lines {
			// each line starts and ends, and lies, a little unlike the next
			uneven := noise.Hash2(uint64(i), int64(line), 3) - .5
			offset := scar.Gap * (float64(line) - float64(scar.Lines-1)/2 + .5*uneven)
			gap, share := orcaSegmentGap(at.along, at.up*at.half, ax+nx*offset+
				uneven*long/4, ay+ny*offset, bx+nx*offset+uneven*long/3, by+ny*offset)
			fades := orcaScratchTaper(share)
			most = math.Max(most, scar.Pale*fades*
				(1-orcaStep(.4*scar.Wide, 1.2*scar.Wide, gap)))
		}
	}
	return orcaClamp01(most)
}
