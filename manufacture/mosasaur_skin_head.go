package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// The head of the mosasaur skin, in parts: the skull with its upper jaw,
// the mandible that opens on a hinge, the teeth of each jaw, a tongue,
// the eye socket and the nostril. All are in the rest frame of the older
// rig, the snout at about x = 4.7.
//
// Sources. The skull is 0.84 m long and 0.35 m wide: the maximum
// preserved length and width in Table 1 of Harrell and Martin (2015),
// Mosasaurus hoffmannii, TLAM NH.HR.2009.032.0001 (doi:10.1017/njg.
// 2014.27, as the earlier plans cite it). That is bone only; no soft
// tissue allowance is added, which makes the head a little small. The
// blunt snout, long jaw, posterior orbit and the tooth row are what the
// earlier plans read from its figures. Every other head dimension is
// authored, and says so below. The nostril lies far forward on the
// snout, as the fleshy nostril of Platecarpus LACM 128319 does
// (Lindgren et al. 2010, a relative).

// The skull, from the snout to the back, in metres.
const (
	// skinSkullBack and skinSkullTip are the ends of the skull: 4.70
	// less 3.86 is the 0.84 m of Harrell and Martin's Table 1.
	skinSkullBack, skinSkullTip = 3.86, 4.70
	// skinSkullWidth is the full width at the back, 0.35 m, Table 1.
	skinSkullWidth = .35
	// skinHingeAt is the jaw hinge: the quadrate, a little in front of
	// the back of the skull and below its middle: authored.
	skinHingeX, skinHingeY = 3.95, -.07
	// skinSkullStep is the ring spacing of the skull and jaw: 4 mm, so
	// the 7 to 20 mm head scales have at least two rings each.
	skinHeadStep = .004
	// skinHeadSides is how many points go round a head ring.
	skinHeadSides = 220
	// skinSnoutScaleFrom is where the snout-tip scales begin.
	skinSnoutScaleFrom = 4.62
	// skinSnoutRound is how far the snout rounds off: authored, the
	// blunt snout of the earlier plans.
	skinSnoutRound = .07
	// skinOcciputRound is how far the back of the skull rounds off, so
	// no flat face of it shows above the neck: authored.
	skinOcciputRound = .06
)

// skinSkullKeys are the skull sections, from the tip's neighbour to the
// back. The half-width at the back is half of Table 1's 0.35 m; the rest
// are authored to give a long, low, tapering skull.
var skinSkullKeys = []skinKey{
	{3.84, [skinFields]float64{.020, .130, .060, skinSkullWidth / 2 * .98, 2.4}},
	{3.90, [skinFields]float64{.020, .130, .060, skinSkullWidth / 2, 2.4}},
	{4.05, [skinFields]float64{.020, .120, .055, .160, 2.4}},
	{4.25, [skinFields]float64{.015, .105, .048, .125, 2.4}},
	{4.45, [skinFields]float64{.010, .085, .040, .090, 2.4}},
	{4.62, [skinFields]float64{.005, .060, .035, .060, 2.4}},
	{4.70, [skinFields]float64{.000, .040, .030, .035, 2.4}},
}

// skinJawKeys are the mandible sections: authored, a long straight
// lower jaw that meets the upper jaw along its length.
var skinJawKeys = []skinKey{
	{3.90, [skinFields]float64{-.060, .055, .060, .130, 2.4}},
	{3.98, [skinFields]float64{-.070, .045, .062, .140, 2.4}},
	{4.10, [skinFields]float64{-.070, .036, .058, .110, 2.4}},
	{4.30, [skinFields]float64{-.065, .030, .048, .078, 2.4}},
	{4.50, [skinFields]float64{-.058, .026, .036, .050, 2.4}},
	{4.64, [skinFields]float64{-.050, .022, .028, .030, 2.4}},
}

// The eye and nostril, authored: the orbit is placed far back, as the
// earlier plans read it from the skull photograph.
const (
	// skinEyeX and skinEyeY are where the eye sits on the skull's side.
	skinEyeX, skinEyeY = 4.02, .075
	// skinEyeRadius is the eyeball's radius.
	skinEyeRadius = .034
	// skinEyeSink is how far the eyeball's centre lies inside the
	// skull's surface.
	// Seat the iris apex at the nominal skin, leaving the pupil exposed.
	skinEyeSink = skinEyeRadius
	// skinSocketDepth and skinSocketReach are how deep and how wide the
	// socket is pressed into the skin.
	skinSocketDepth, skinSocketReach = .012, .045
	// skinRimHeight and skinRimRadius are the raised lid rim round the
	// socket and its distance from the eye's centre.
	skinRimHeight, skinRimRadius = .007, .062
	// skinRimWidth is how thick the rim is.
	skinRimWidth = .014
	// skinNostrilX and skinNostrilZ are the nostril's place on the
	// snout, far forward, and off the midline.
	skinNostrilX, skinNostrilZ = 4.52, .030
	// skinNostrilLength and skinNostrilWidth are the half-sizes of the
	// slit pressed into the snout.
	skinNostrilLength, skinNostrilWidth = .032, .011
	// skinNostrilDepth is how deep the slit is.
	skinNostrilDepth = .010
)

// skinSurfaceHeight is the height of a skull or jaw surface at a place
// and a lateral offset, on the upper side.
func skinSurfaceHeight(keys []skinKey, at, lateral float64) float64 {
	section := skinBlend(keys, at)
	share := math.Pow(math.Abs(lateral)/section[skinKeyHalf],
		section[skinKeyPower])
	return section[skinKeyCentre] + section[skinKeyUp]*
		math.Pow(math.Max(0, 1-share), 1/section[skinKeyPower])
}

// skinSurfaceLateral is the lateral offset of a skull or jaw surface at
// a place and a height; the right side is positive.
func skinSurfaceLateral(keys []skinKey, at, height float64) float64 {
	section := skinBlend(keys, at)
	rise := height - section[skinKeyCentre]
	reach := section[skinKeyUp]
	if rise < 0 {
		reach = section[skinKeyDown]
	}
	share := math.Pow(math.Abs(rise)/reach, section[skinKeyPower])
	return section[skinKeyHalf] *
		math.Pow(math.Max(0, 1-share), 1/section[skinKeyPower])
}

// skinEyeCentre is the centre of an eyeball, on the given side.
func skinEyeCentre(side float64) maths.Vec {
	lateral := skinSurfaceLateral(skinSkullKeys, skinEyeX, skinEyeY)
	surface := maths.V(skinEyeX, skinEyeY, side*lateral)
	return surface.Add(skinEyeOut(side).Scale(-skinEyeSink))
}

// skinEyeOut is the way the eye looks: out and a little up, authored.
func skinEyeOut(side float64) maths.Vec {
	return maths.V(0, .35, side*.94).Unit()
}

// skinNostrilAt is the nostril's place on the snout's surface.
func skinNostrilAt(side float64) maths.Vec {
	height := skinSurfaceHeight(skinSkullKeys, skinNostrilX, skinNostrilZ)
	return maths.V(skinNostrilX, height, side*skinNostrilZ)
}

// skinSkullForm is the skull's surface form beyond its sections: the
// eye sockets with their raised rims, the nostril slits, and the head
// scales.
func skinSkullForm(sample skinSample) float64 {
	return skinHeadRelief(sample, skinSnoutScaleFrom, true) + skinSkullLandmarks(sample.point)
}

// skinSkullLandmarks cuts the eye and nostril recesses into the skull.
func skinSkullLandmarks(point maths.Vec) float64 {
	total := 0.
	for _, side := range []float64{-1, 1} {
		gap := point.Sub(skinEyeCentre(side).
			Add(skinEyeOut(side).Scale(skinEyeSink))).Len()
		total -= skinSocketDepth * math.Exp(-math.Pow(gap/skinSocketReach, 2))
		rim := (gap - skinRimRadius) / skinRimWidth
		total += skinRimHeight * math.Exp(-rim*rim)
		pit := point.Sub(skinNostrilAt(side))
		slit := math.Pow(pit.X/skinNostrilLength, 2) +
			math.Pow(pit.Z/skinNostrilWidth, 2)
		total -= skinNostrilDepth * math.Exp(-slit)
	}
	return total
}

// skinSkullLoft is the skull and upper jaw.
func skinSkullLoft() skinLoft {
	return skinLoft{keys: skinSkullKeys,
		stops: skinStops(skinSkullBack, skinSkullTip, skinHeadStep),
		sides: skinHeadSides, ends: [2]float64{skinSkullBack, skinSkullTip},
		round:    [2]float64{skinOcciputRound, skinSnoutRound},
		displace: skinSkullForm}
}

// skinJawLoft is the mandible.
func skinJawLoft() skinLoft {
	last := len(skinJawKeys) - 1
	from, to := skinJawKeys[0].at, skinJawKeys[last].at
	return skinLoft{keys: skinJawKeys,
		stops: skinStops(from, to, skinHeadStep), sides: skinHeadSides,
		ends: [2]float64{from, to}, round: [2]float64{.02, skinSnoutRound},
		displace: func(sample skinSample) float64 {
			return skinHeadRelief(sample, 99, false)
		}}
}

// The teeth, authored: the cited papers give no tooth count or size
// that this pass could read, so these are marked illustrative.
const (
	// skinUpperTeeth and skinLowerTeeth are the teeth in a row on one
	// side of each jaw.
	skinUpperTeeth, skinLowerTeeth = 14, 15
	// skinToothHeight is a crown's height above the gum.
	skinToothHeight = .040
	// skinToothRadius is a crown's radius at the gum.
	skinToothRadius = .0125
	// skinToothSink is how far a tooth's root lies inside the jaw.
	skinToothSink = .012
	// skinToothSides is how many sides a tooth has.
	skinToothSides = 8
	// skinToothLean is how far the tip lies behind the base, as a share
	// of the height: the recurved crown.
	skinToothLean = .38
	// skinToothRow is where along the jaw a tooth row runs: the first
	// tooth's place and the gap between teeth.
	skinUpperFirst, skinUpperGap = 4.66, .042
	skinLowerFirst, skinLowerGap = 4.60, .040
	// skinToothLateral is how far out on the jaw a row lies, as a share
	// of the jaw's half-width at the place; the upper row lies outside
	// the lower, so the lower teeth shut inside the upper.
	skinUpperLateral, skinLowerLateral = .78, .70
)

// skinTooth is one conical, rearward-curved tooth with its base at a
// point, pointing along the given direction, y up or down.
func skinTooth(base maths.Vec, direction float64) skinSolid {
	radius := skinToothRadius
	keys := []skinKey{
		{0, [skinFields]float64{0, radius, radius, radius * .85, 2}},
		{skinToothHeight * .5, [skinFields]float64{
			skinToothHeight * skinToothLean * .25, radius * .70,
			radius * .70, radius * .60, 2}},
		{skinToothHeight * .85, [skinFields]float64{
			skinToothHeight * skinToothLean * .72, radius * .32,
			radius * .32, radius * .28, 2}},
		{skinToothHeight, [skinFields]float64{
			skinToothHeight * skinToothLean, radius * .06, radius * .06,
			radius * .05, 2}},
	}
	loft := skinLoft{keys: keys, sides: skinToothSides,
		ends: [2]float64{-skinToothSink, skinToothHeight},
		stops: skinStops(-skinToothSink, skinToothHeight,
			skinToothHeight/5)}
	axis := maths.V(0, direction, 0)
	rear := maths.V(-1, 0, 0)
	return loft.build().place(skinFrame{origin: base, ex: axis, ey: rear,
		ez: axis.Cross(rear)})
}

// skinTeeth is every tooth of one jaw, as one surface of separate
// pieces: the upper jaw's point down, the lower jaw's point up.
func skinTeeth(upper bool) skinSolid {
	keys, count := skinJawKeys, skinLowerTeeth
	first, gap, lateral := skinLowerFirst, skinLowerGap, skinLowerLateral
	direction := 1.
	if upper {
		keys, count = skinSkullKeys, skinUpperTeeth
		first, gap, lateral = skinUpperFirst, skinUpperGap, skinUpperLateral
		direction = -1.
	}
	var teeth []skinSolid
	for _, side := range []float64{-1, 1} {
		for i := 0; i < count; i++ {
			at := first - float64(i)*gap
			offset := lateral * skinBlend(keys, at)[skinKeyHalf]
			// the edge a tooth stands on: the skull's lower edge, or
			// the mandible's upper edge
			height := skinSurfaceHeight(keys, at, offset)
			if upper {
				height = skinLowerEdge(keys, at, offset)
			}
			base := maths.V(at, height, side*offset)
			teeth = append(teeth, skinTooth(base, direction))
		}
	}
	return skinMerge(teeth...)
}

// skinLowerEdge is the height of the underside of a skull or jaw at a
// place and a lateral offset.
func skinLowerEdge(keys []skinKey, at, lateral float64) float64 {
	section := skinBlend(keys, at)
	share := math.Pow(math.Abs(lateral)/section[skinKeyHalf],
		section[skinKeyPower])
	return section[skinKeyCentre] - section[skinKeyDown]*
		math.Pow(math.Max(0, 1-share), 1/section[skinKeyPower])
}

// skinEllipsoid is a closed ellipsoid of the given radii about a centre:
// a lofted part whose ring shrinks by a quarter ellipse at both ends.
func skinEllipsoid(centre, radii maths.Vec) skinSolid {
	keys := []skinKey{{centre.X - radii.X, [skinFields]float64{
		centre.Y, radii.Y, radii.Y, radii.Z, 2}}, {centre.X + radii.X,
		[skinFields]float64{centre.Y, radii.Y, radii.Y, radii.Z, 2}}}
	loft := skinLoft{keys: keys, sides: 24,
		ends:  [2]float64{centre.X - radii.X, centre.X + radii.X},
		round: [2]float64{radii.X, radii.X},
		stops: skinStops(centre.X-radii.X, centre.X+radii.X, radii.X/6)}
	return loft.build()
}

// skinTongue is the tongue lying on the floor of the mouth: authored.
func skinTongue() skinSolid {
	return skinEllipsoid(maths.V(4.26, -.032, 0), maths.V(.22, .016, .040))
}

// skinNostril is the dark pit of one nostril, set into the slit.
func skinNostril(side float64) skinSolid {
	at := skinNostrilAt(side)
	centre := maths.V(at.X, at.Y-skinNostrilDepth*.8, 0)
	pit := skinEllipsoid(centre, maths.V(skinNostrilLength*.6, .004,
		skinNostrilWidth*.8))
	return pit.place(skinFrame{origin: maths.V(0, 0, at.Z),
		ex: maths.V(1, 0, 0), ey: maths.V(0, 1, 0), ez: maths.V(0, 0, 1)})
}
