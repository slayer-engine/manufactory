package manufacture

import (
	"math"

	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/maths/noise"
)

// The head of the mosasaur skin, in parts: the skull with its upper jaw,
// the mandible that opens on a hinge, the teeth of each jaw, a tongue,
// the eye socket and the nostril. All are in the existing rig's rest frame.
//
// These proportions are authored. Harrell and Martin (2015,
// doi:10.1017/njg.2014.27) inform the blunt rostrum, posterior orbit and
// recurved marginal teeth, with the largest crowns near the middle.
// The forward nostril follows Platecarpus LACM 128319, a relative
// (Lindgren et al. 2010).

// The skull, from the snout to the back, in metres.
const (
	// The sculpt extends the skull forward from its existing hinge.
	skinSkullBack, skinSkullTip = 3.86, 5.12
	skinMandibleTip             = 5.105
	// The head is widest immediately ahead of the hinge.
	skinSkullWidth = .468
	// skinHingeAt is the jaw hinge: the quadrate, a little in front of
	// the back of the skull and below its middle: authored.
	skinHingeX, skinHingeY = 3.95, -.07
	// skinSkullStep is the ring spacing of the skull and jaw: 4 mm, so
	// the 7 to 20 mm head scales have at least two rings each.
	skinHeadStep = .004
	// skinHeadSides is how many points go round a head ring.
	skinHeadSides = 220
	// skinSnoutScaleFrom is where the snout-tip scales begin.
	skinSnoutScaleFrom = 4.99
	// skinSnoutRound is how far the snout rounds off: authored, the
	// blunt snout of the earlier plans.
	skinSnoutRound = .084
	// skinOcciputRound is how far the back of the skull rounds off, so
	// no flat face of it shows above the neck: authored.
	skinOcciputRound = .06
)

// skinSkullKeys give the skull a deep maxilla that tapers toward the snout.
var skinSkullKeys = []skinKey{
	{3.84, [skinFields]float64{.032, .151, .090, .195, 2.3}},
	{4.04, [skinFields]float64{.038, .156, .095, skinSkullWidth / 2, 2.4}},
	{4.23, [skinFields]float64{.033, .132, .088, .215, 2.55}},
	{4.49, [skinFields]float64{.027, .108, .078, .178, 2.65}},
	{4.74, [skinFields]float64{.017, .084, .061, .144, 2.65}},
	{4.98, [skinFields]float64{.007, .059, .049, .110, 2.5}},
	{skinSkullTip, [skinFields]float64{.000, .045, .037, .069, 2.3}},
}

// skinJawKeys are the mandible sections: authored, a long straight
// lower jaw that meets the upper jaw along its length.
var skinJawKeys = []skinKey{
	{3.90, [skinFields]float64{-.076, .055, .070, .147, 2.4}},
	{4.01, [skinFields]float64{-.093, .065, .085, .174, 2.45}},
	{4.21, [skinFields]float64{-.093, .057, .078, .166, 2.55}},
	{4.47, [skinFields]float64{-.086, .049, .067, .138, 2.55}},
	{4.73, [skinFields]float64{-.076, .043, .056, .107, 2.55}},
	{4.96, [skinFields]float64{-.064, .034, .046, .080, 2.45}},
	{skinMandibleTip, [skinFields]float64{-.052, .029, .034, .063, 2.3}},
}

// The eye and nostril, authored: the orbit is placed far back, as the
// earlier plans read it from the skull photograph.
const (
	// skinEyeX and skinEyeY are where the eye sits on the skull's side.
	skinEyeX, skinEyeY = 4.09, .096
	// skinEyeRadius is the eyeball's radius.
	skinEyeRadius = .038
	// skinEyeSink is how far the eyeball's centre lies inside the
	// skull's surface.
	// Seat the corneal apex at the nominal skin inside the raised lid.
	skinEyeSink = skinEyeRadius
	// skinSocketDepth and skinSocketReach are how deep and how wide the
	// socket is pressed into the skin.
	skinSocketDepth, skinSocketReach = .016, .052
	// skinRimHeight and skinRimRadius are the raised lid rim round the
	// socket and its distance from the eye's centre.
	skinRimHeight, skinRimRadius = .010, .050
	// skinRimWidth is how thick the rim is.
	skinRimWidth = .010
	// skinNostrilX and skinNostrilZ are the nostril's place on the
	// snout, far forward, and off the midline.
	skinNostrilX, skinNostrilZ = 4.86, .060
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

// skinScaledEyeCentre returns the eyeball centre offset inward as the eye scales up.
func skinScaledEyeCentre(side, scale float64) maths.Vec {
	return skinEyeCentre(side).Sub(skinEyeOut(side).Scale(skinEyeSink * max(0, scale-1)))
}

// skinEyeOut is the way the eye looks: out and a little up, authored.
func skinEyeOut(side float64) maths.Vec {
	return maths.V(.24, .19, side*.95).Unit()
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
		orbit := point.Sub(skinEyeCentre(side).Add(skinEyeOut(side).Scale(skinEyeSink)))
		// The aperture is longer front to back than it is high.
		gap := maths.V(orbit.X, orbit.Y*2.35, orbit.Z).Len()
		total -= skinSocketDepth * math.Exp(-math.Pow(gap/skinSocketReach, 2))
		rim := (gap - skinRimRadius) / skinRimWidth
		upper := .55 + .45*skinStep(-.020, .025, orbit.Y)
		total += upper * skinRimHeight * math.Exp(-rim*rim)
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
		ends: [2]float64{from, to}, round: [2]float64{.02, .067},
		displace: func(sample skinSample) float64 {
			// The lip margins carry shallower scales than the lower jaw.
			margin := skinStep(-.12, .65, sample.out.Y)
			return skinHeadRelief(sample, 99, false) * (1 - .65*margin)
		}}
}

// The marginal rows use authored dimensions for this model.
const (
	// skinUpperTeeth and skinLowerTeeth are the teeth in a row on one
	// side of each jaw.
	skinUpperTeeth, skinLowerTeeth = 14, 15
	// skinToothSink is how far a tooth's root lies inside the jaw.
	skinToothSink = .016
	// skinToothSides is how many sides a tooth has.
	skinToothSides = 12
	// skinToothLean is how far the tip lies behind the base, as a share
	// of the height: the recurved crown.
	skinToothLean = .40
	// skinToothRow is where along the jaw a tooth row runs: the first
	// tooth's place and the gap between teeth.
	skinUpperFirst, skinUpperGap = 5.009, .069
	skinLowerFirst, skinLowerGap = 4.980, .063
	// skinToothLateral is how far out on the jaw a row lies, as a share
	// of the jaw's half-width at the place; the upper row lies outside
	// the lower, so the lower teeth shut inside the upper.
	skinUpperLateral, skinLowerLateral = .75, .59
)

type skinCrown struct {
	base                    maths.Vec
	direction, height, half float64
}

// skinTooth makes a stout marginal crown that curves aft and inward.
func skinTooth(crown skinCrown) skinSolid {
	height, radius := crown.height, crown.half
	keys := []skinKey{
		{0, [skinFields]float64{0, radius, radius * .88, radius * .74, 2.45}},
		{height * .44, [skinFields]float64{
			height * skinToothLean * .20, radius * .78,
			radius * .69, radius * .53, 2.35}},
		{height * .80, [skinFields]float64{
			height * skinToothLean * .65, radius * .37,
			radius * .30, radius * .26, 2.2}},
		{height, [skinFields]float64{
			height * skinToothLean, radius * .045, radius * .045,
			radius * .04, 2}},
	}
	loft := skinLoft{keys: keys, sides: skinToothSides,
		ends:  [2]float64{-skinToothSink, height},
		stops: skinStops(-skinToothSink, height, height/9)}
	axis := maths.V(0, crown.direction, 0)
	rear := maths.V(-1, 0, 0)
	solid := loft.build().place(skinFrame{origin: crown.base, ex: axis, ey: rear,
		ez: axis.Cross(rear)})
	for index, point := range solid.points {
		share := max(0, (point.Y-crown.base.Y)*crown.direction/height)
		point.Z -= math.Copysign(height*.12*share*share, crown.base.Z)
		solid.points[index] = point
	}
	return solid
}

// skinTeeth is every tooth of one jaw, as one surface of separate
// pieces: the upper jaw's point down, the lower jaw's point up.
func skinTeeth(upper bool) skinSolid {
	return skinTeethWithWear(upper, false, 0)
}

// skinTeethWithWear builds one jaw's marginal tooth row with optional wear and blunting.
func skinTeethWithWear(upper, worn bool, seed uint64) skinSolid {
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
		for i := range count {
			row := float64(i) / float64(count-1)
			at := first - float64(i)*gap + .004*math.Sin(float64(i)*2.2)
			offset := lateral * skinBlend(keys, at)[skinKeyHalf]
			// the edge a tooth stands on: the skull's lower edge, or
			// the mandible's upper edge
			height := skinSurfaceHeight(keys, at, offset)
			if upper {
				height = skinLowerEdge(keys, at, offset)
			}
			base := maths.V(at, height, side*offset)
			size := (.058*(1-row) + .033*row + .052*math.Sin(math.Pi*row)) *
				(1 + .075*math.Sin(5*row+float64(i)*1.4))
			if !upper {
				size *= .84
			}
			tooth := skinTooth(skinCrown{
				base: base, direction: direction, height: size, half: .010 + .17*size,
			})
			if worn {
				id := battleToothID(upper, side, i)
				// Remove existing distal rings, leaving the retained crown and
				// its socket in their original positions.
				missing := int(noise.Stirred(seed+id) * 2)
				if (id+3)%11 == 0 || (id+1)%17 == 0 {
					missing = 3 + int(noise.Stirred(seed+id+17)*2)
				}
				if missing > 0 {
					tooth = bluntBattleTooth(tooth, missing)
				}
			}
			teeth = append(teeth, tooth)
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

const (
	skinTongueCentre     = 4.26
	skinTongueHalfLength = .22
)

// skinTongue is the tongue lying on the floor of the mouth: authored.
func skinTongue() skinSolid {
	return skinEllipsoid(maths.V(skinTongueCentre, -.032, 0), maths.V(skinTongueHalfLength, .016, .040))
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
