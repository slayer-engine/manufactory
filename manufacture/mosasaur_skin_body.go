package manufacture

import (
	"math"

	"github.com/janearc/slayer/kernel/maths"
)

// The body of the mosasaur skin, in parts: neck, trunk and tail from one
// run of sections, the shoulder and hip swells, four paddles each with a
// stalk and a leaf blade, and a two-lobed fluke. The skeleton and rig are
// the older model's; this file only gives them a skin, in the older
// model's rest frame (x forward, y up, snout near x = 4.7, tail tip near
// x = -6.6, about 11.3 m).
//
// Sources. The overall length is the older rig's, 11.267 m, read from
// the older model's review, itself an authored figure near 12 m and not
// a specimen's. The qualitative plan, a narrow caudal peduncle, a tail
// axis turned downward, a two-lobed fin with the longer lobe below, and
// a hydrofoil paddle, is from Lindgren et al. (2010), Platecarpus LACM
// 128319, a relative, and Lindgren et al. (2013), Prognathodon sp.
//
// ERMNH HFV 197, a relative, as the earlier plans cite them. No cited
// text this pass could read gives a body section or a paddle outline in
// metres: every section, outline and length below is authored, and the
// report lists them as asks for the source figures.

// Where the parts of the body begin and end along the axis, in metres.
const (
	// skinBodyFront is the front of the neck, inside the back of the skull.
	skinBodyFront = 3.98
	// skinBodyBack is the tail's end, inside the lower lobe of the fluke.
	skinBodyBack = -5.80
	// skinNeckEdge2 is where the neck gives way to the trunk: the place
	// aft of which the older rig begins to bend.
	skinNeckEdge2 = 2.10
	// skinHipEdge is where the trunk gives way to the tail.
	skinHipEdge = -3.00
	// skinBodyStep is the ring spacing of the whole-animal body: 25 mm.
	skinBodyStep = .025
	// skinBodySides is how many points go round a body ring.
	skinBodySides = 160
)

// skinBodyKeys are the body sections from the tail to the neck: centre
// height, dorsal and ventral half-height, half-width, exponent. The
// deepest chest is near x = 0.2; the peduncle, the narrowest part before
// the fluke, is near x = -4.8; the axis turns down toward the tail end.
var skinBodyKeys = []skinKey{
	{-5.80, [skinFields]float64{-.50, .08, .08, .05, 2.0}},
	{-5.30, [skinFields]float64{-.27, .15, .14, .11, 2.0}},
	{-4.80, [skinFields]float64{-.17, .18, .15, .115, 2.0}},
	{-4.30, [skinFields]float64{-.12, .23, .19, .16, 2.1}},
	{-3.70, [skinFields]float64{-.08, .31, .26, .23, 2.2}},
	{-3.00, [skinFields]float64{-.06, .40, .36, .33, 2.3}},
	{-2.20, [skinFields]float64{-.05, .48, .46, .42, 2.4}},
	{-1.00, [skinFields]float64{-.04, .54, .54, .49, 2.5}},
	{.20, [skinFields]float64{-.03, .56, .56, .50, 2.5}},
	{1.30, [skinFields]float64{-.04, .50, .50, .45, 2.4}},
	{2.10, [skinFields]float64{-.05, .38, .42, .36, 2.3}},
	{2.80, [skinFields]float64{-.06, .25, .28, .25, 2.3}},
	{3.40, [skinFields]float64{-.04, .20, .20, .19, 2.3}},
	{4.00, [skinFields]float64{-.02, .17, .15, .17, 2.3}},
}

// Surface form that the sections do not carry, all authored.
const (
	// skinRidgeHeight and skinRidgeWidth are the low median ridge down
	// the back: how high and how wide.
	skinRidgeHeight, skinRidgeWidth = .045, .12
	// skinCreaseDepth and skinCreaseWidth are the belly's midline crease.
	skinCreaseDepth, skinCreaseWidth = .012, .045
	// skinDorsalFrom and skinVentralFrom say how far up or down the
	// outward direction must point for the ridge or the crease to show.
	skinDorsalFrom, skinVentralFrom = .45, -.45
	// skinDetailInset pulls the coarse body in under a detail patch.
	skinDetailInset = .006
)

// skinLimb is one pair of paddles' plan, for the right side; the left is
// its mirror. All lengths are authored.
type skinLimb struct {
	// root is where the stalk begins, inside the body.
	root maths.Vec
	// aim is the unit direction the limb points: out, down, aft.
	aim maths.Vec
	// skin is where the limb leaves the skin.
	skin maths.Vec
	// stalk is the stalk's length.
	stalk float64
	// scale scales the blade outline and the stalk's section.
	scale float64
	// swell and reach are the height and radius of the muscle swell
	// round the girdle.
	swell, reach float64
}

// skinLimbs are the forelimb and the hind limb.
var skinLimbs = [2]skinLimb{
	{root: maths.V(1.15, -.30, .25), aim: maths.V(-.25, -.45, .86),
		skin: maths.V(1.115, -.36, .37), stalk: .36, scale: 1.00,
		swell: .075, reach: .42},
	{root: maths.V(-2.75, -.25, .20), aim: maths.V(-.35, -.40, .85),
		skin: maths.V(-2.80, -.31, .32), stalk: .30, scale: .75,
		swell: .055, reach: .34},
}

// skinMirror is a right-side point on the given side, plus one right,
// minus one left.
func skinMirror(point maths.Vec, side float64) maths.Vec {
	return maths.V(point.X, point.Y, point.Z*side)
}

// skinSkinRoots are the places the limbs leave the skin, both sides.
func skinSkinRoots() []maths.Vec {
	var roots []maths.Vec
	for _, limb := range skinLimbs {
		for _, side := range []float64{-1, 1} {
			roots = append(roots, skinMirror(limb.skin, side))
		}
	}
	return roots
}

// skinBodyForm is the body's surface form beyond its sections: a low
// ridge down the back, a crease along the belly, and the muscle swells
// of the shoulder and hip girdles.
func skinBodyForm(sample skinSample) float64 {
	at := sample.point
	fade := skinStep(2.4, 1.2, at.X) * (1 - skinStep(-5.2, -5.8, at.X))
	ridge := skinRidgeHeight * fade *
		skinStep(skinDorsalFrom, .85, sample.out.Y) *
		math.Exp(-math.Pow(at.Z/skinRidgeWidth, 2))
	crease := -skinCreaseDepth * fade *
		skinStep(skinVentralFrom, -.85, sample.out.Y) *
		math.Exp(-math.Pow(at.Z/skinCreaseWidth, 2))
	total := ridge + crease
	for _, limb := range skinLimbs {
		for _, side := range []float64{-1, 1} {
			root := skinMirror(limb.skin, side)
			gap := at.Sub(root)
			swell := maths.V(gap.X/(1.28*limb.reach),
				(gap.Y-.11-.16*gap.X)/(.70*limb.reach), gap.Z/(.82*limb.reach))
			total += limb.swell * math.Exp(-swell.Dot(swell))
			// Taper the axillary fold into the flank. Leave the socket
			// itself full so the fused body overlaps the paddle stalk.
			fold := maths.V((gap.X+.16)/(.72*limb.reach),
				(gap.Y+.105-.34*gap.X)/(.24*limb.reach), gap.Z/(.80*limb.reach))
			total -= .018 * limb.scale * math.Exp(-fold.Dot(fold))
		}
	}
	return total
}

// skinBodyLoft is the body between two places on the axis. round says
// which ends are real ends of the animal and so rounded; a cut made to
// draw a part alone is flat.
func skinBodyLoft(from, to, step, inset float64, round [2]float64) skinLoft {
	return skinLoft{keys: skinBodyKeys, stops: skinStops(from, to, step),
		sides: skinBodySides, ends: [2]float64{from, to}, round: round,
		inset: inset, displace: skinBodyForm}
}

// skinStalk is a limb's stalk on a side: an arm that flares to the
// blade's width, built along the limb's aim. With scales set it carries
// the trunk scales at their true size, which needs a fine step and many
// sides; without, it is smooth.
func skinStalk(limb skinLimb, side float64, scales bool) skinSolid {
	step, sides := skinStalkStep, skinStalkSides
	var relief func(skinSample) float64
	if scales {
		step, sides = skinPatchStep, skinStalkFineSides
		relief = func(sample skinSample) float64 {
			return skinScale(sample.along, sample.around, skinTrunkScaleLength,
				skinTrunkScaleWidth, skinBodyScaleLean, skinBodyScaleDepth)
		}
	}
	scale := limb.scale / .8
	keys := []skinKey{
		{0, [skinFields]float64{0, .24 * scale, .24 * scale, .16 * scale, 2.2}},
		{limb.stalk * .5, [skinFields]float64{0, .22 * scale, .22 * scale,
			.09 * scale, 2.2}},
		{limb.stalk, [skinFields]float64{0, .21 * scale, .21 * scale,
			.05 * scale, 2.2}},
	}
	loft := skinLoft{keys: keys, stops: skinStops(0, limb.stalk, step),
		sides: sides, ends: [2]float64{0, limb.stalk},
		round: [2]float64{.05, .07}, displace: relief}
	return loft.build().place(skinLimbFrame(limb, side, 0))
}

// The stalk's resolution.
const (
	// skinStalkSides and skinStalkStep are how many points go round a
	// smooth stalk ring and how far apart its rings are.
	skinStalkSides, skinStalkStep = 48, .02
	// skinStalkFineSides is how many go round a ring that carries scales.
	skinStalkFineSides = 400
)

// skinLimbFrame is the frame of a limb's parts on a side, with the
// origin the given distance along the aim from the root: local x is the
// aim, local y the chord, forward.
func skinLimbFrame(limb skinLimb, side, along float64) skinFrame {
	aim := skinMirror(limb.aim, side).Unit()
	forward := maths.V(1, 0, 0)
	chord := forward.Sub(aim.Scale(forward.Dot(aim))).Unit()
	return skinFrame{origin: skinMirror(limb.root, side).Add(aim.Scale(along)),
		ex: aim, ey: chord, ez: aim.Cross(chord)}
}

// skinPaddle is a continuous surface from inside the girdle to the tip.
// The outline's first coordinate is the chord and its second is the span.
func skinPaddle(limb skinLimb, side float64) skinSolid {
	frame := skinLimbFrame(limb, side, 0)
	return skinPaddlePlan(limb).build().place(skinFrame{origin: frame.origin,
		ex: frame.ey, ey: frame.ex, ez: frame.ey.Cross(frame.ex)})
}

// skinPaddlePlan defines the planform outline, thickness and taper of one paddle.
func skinPaddlePlan(limb skinLimb) skinPlan {
	scale := limb.scale
	stalk := limb.stalk
	outline := []skinPlanPoint{
		{.09 * scale, 0}, {.18 * scale, .56 * stalk},
		{.31 * scale, stalk + .18*scale}, {.32 * scale, stalk + .43*scale},
		{.21 * scale, stalk + .86*scale}, {.035 * scale, stalk + 1.23*scale},
		{-.12 * scale, stalk + 1.39*scale}, {-.25 * scale, stalk + 1.23*scale},
		{-.36 * scale, stalk + .90*scale}, {-.41 * scale, stalk + .51*scale},
		{-.31 * scale, stalk + .16*scale}, {-.19 * scale, .58 * stalk},
		{-.08 * scale, 0},
	}
	return skinPlan{outline: outline,
		centre: skinPlanPoint{-.045 * scale, stalk + .32*scale}, perControl: 7, layers: 18,
		thick: .125 * scale,
		taper: func(a, b float64) float64 {
			return 1 - .75*maths.Smooth(stalk*.5, stalk+1.12*scale, b)
		}}
}

// skinFlukeThick is the fluke's half-thickness at its centre: authored.
const skinFlukeThick = .055

// skinFluke is the tail fin: two lobes, the dorsal shorter and the
// ventral longer, with a notch between, swept back, lying in the
// vertical plane. Authored outline.
func skinFluke() skinSolid {
	return skinFlukePlan().build().place(skinFrame{ex: maths.V(1, 0, 0),
		ey: maths.V(0, 1, 0), ez: maths.V(0, 0, 1)})
}

// skinFlukePlan defines the two-lobed tail fin outline and thickness taper.
func skinFlukePlan() skinPlan {
	centre := skinPlanPoint{-5.45, -.20}
	outline := []skinPlanPoint{{-4.80, -.12}, {-5.00, .32}, {-5.28, .75},
		{-5.62, 1.08}, {-5.92, 1.22}, {-6.00, .95}, {-5.93, .55},
		{-5.86, .18}, {-5.90, -.15}, {-6.15, -.55}, {-6.45, -1.05},
		{-6.62, -1.62}, {-6.55, -1.98}, {-6.15, -1.75}, {-5.75, -1.25},
		{-5.35, -.72}, {-5.00, -.35}}
	return skinPlan{outline: outline, centre: centre, perControl: 6,
		layers: 14, thick: skinFlukeThick,
		taper: func(a, b float64) float64 {
			reach := math.Hypot(a-centre.a, b-centre.b)
			return 1 - .35*skinStep(0, 1.6, reach)
		}}
}

// skinWindow is a patch of the body skin to be drawn at the true size of
// the scales: between two places on the axis and two turns round the ring.
type skinWindow struct {
	from, to float64
	turns    [2]float64
}

// The patch's resolution and its blend into the coarse body.
const (
	// skinPatchStep is the spacing of the patch's points: 1.5 mm, so a
	// 4 mm scale has between two and three.
	skinPatchStep = .0015
	// skinPatchMargin is how far in from the patch's edge the surface
	// has come up from the coarse body's inset.
	skinPatchMargin = .03
)

// skinBodyPatch is the open sheet of detailed skin over a window: the
// body form, scales at the true size, and folds. At its edge it sinks to
// the coarse body, which is inset by skinDetailInset under it.
func skinBodyPatch(window skinWindow) skinSolid {
	middle := skinBlend(skinBodyKeys, (window.from+window.to)/2)
	low := skinAround(middle, window.turns[0])
	high := skinAround(middle, window.turns[1])
	sides := int(math.Ceil((high - low) / skinPatchStep))
	roots := skinSkinRoots()
	loft := skinLoft{keys: skinBodyKeys, patch: true, sides: sides,
		stops: skinStopsBetween(window.from, window.to, skinPatchStep),
		turns: window.turns,
		displace: func(sample skinSample) float64 {
			edge := math.Min(math.Min(sample.along-window.from,
				window.to-sample.along), math.Min(sample.around-low,
				high-sample.around))
			inside := skinStep(0, skinPatchMargin, edge)
			return skinBodyForm(sample) + skinBodyRelief(sample)*inside +
				skinFolds(sample.point, roots)*inside -
				skinDetailInset*(1-inside)
		}}
	return loft.build()
}
