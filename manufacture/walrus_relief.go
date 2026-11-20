package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// The relief of the hide, in field units: a depth of one is about
// .6 of a metre of skin at the hide, where the field falls by about
// 1.7 for each metre. Every depth here is chosen, not measured.
const (
	// walrusNeckFoldSpacing is the distance between the rings of skin
	// round the neck.
	walrusNeckFoldSpacing = .115
	// walrusNeckFoldDepth is how deep a neck ring cuts at its deepest.
	walrusNeckFoldDepth = .07
	// walrusFlankFoldDepth is how deep the fold along the flank cuts.
	walrusFlankFoldDepth = .045
	// walrusRootFoldDepth is how deep the fold round a flipper root cuts.
	walrusRootFoldDepth = .05
	// walrusWrinkleDepth is how deep the fine wrinkles cut.
	walrusWrinkleDepth = .022
	// walrusCreaseScale turns the deepest total fold into one.
	walrusCreaseScale = .10
	// walrusBossLift is how far the neck bosses raise the hide, in field units.
	walrusBossLift = .055
	// walrusBossCell is the side of the lattice the bosses sit on.
	walrusBossCell = .085
	// walrusBossRadius is the width of an average boss.
	walrusBossRadius = .036
	// walrusPlaneScale makes the ground plane's distance as steep as the
	// field, so the flat belly meets the body at a clean edge.
	walrusPlaneScale = 2.0
	// walrusFloor is the height of the ground the belly lies on.
	walrusFloor = -.41
	// walrusFloorRound is how round the edge is where the belly meets the
	// floor plane, in field units.
	walrusFloorRound = .05
)

// walrusFoldProfile is a groove at every whole number of u, from one at
// the centre to nothing a few widths away.
func walrusFoldProfile(u, width float64) float64 {
	off := (u - math.Round(u)) / width
	return math.Exp(-off * off)
}

// walrusNeckFolds are the rings of loose skin that wrap the neck. They
// wander with the lie of the body so no two run exactly alike, and are
// deeper over the back and sides than under the throat.
func walrusNeckFolds(p maths.Vec) float64 {
	const (
		start, finish, fadeIn, fadeOut = .45, .65, 1.05, 1.20
		wander, slope, tilt            = .35, 2.2, .45
		width, bellyShare              = .2, .35
		lowest, highest                = -.25, .05
		crinkle, crinkleRate           = .25, 5.
		drift, driftScale              = 1.2, 3.
		unevenLow, unevenSpan          = .45, 1.0
		unevenScale                    = 5.
	)
	zone := maths.Smooth(start, finish, p.X) * (1 - maths.Smooth(fadeIn, fadeOut, p.X))
	if zone == 0 {
		return 0
	}
	u := p.X/walrusNeckFoldSpacing + wander*math.Sin(slope*p.Z+1.1) + tilt*p.Y +
		crinkle*math.Sin(crinkleRate*p.Y+3*p.Z) + drift*walrusNoise(p.Scale(driftScale))
	back := maths.Smooth(lowest, highest, p.Y)
	uneven := unevenLow + unevenSpan*walrusNoise(p.Scale(unevenScale))
	depth := walrusNeckFoldDepth * zone * uneven * (bellyShare + (1-bellyShare)*back)
	return depth * walrusFoldProfile(u, width)
}

// walrusFlankFold is the long crease where the sagging side of the barrel
// folds over the belly.
func walrusFlankFold(p maths.Vec) float64 {
	const (
		rearStart, rearEnd, frontStart, frontEnd = -.9, -.6, .1, .4
		sideStart, sideEnd                       = .15, .3
		height, sway, width                      = -.17, .04, .032
	)
	zone := maths.Smooth(rearStart, rearEnd, p.X) *
		(1 - maths.Smooth(frontStart, frontEnd, p.X)) *
		maths.Smooth(sideStart, sideEnd, math.Abs(p.Z))
	if zone == 0 {
		return 0
	}
	line := (p.Y - height + sway*math.Sin(3*p.X)) / width
	return walrusFlankFoldDepth * zone * math.Exp(-line*line)
}

// walrusRootFolds are the creases where each flipper grows from the body:
// a ring of skin round its root that opens and closes as it swings.
func walrusRootFolds(p maths.Vec) float64 {
	const ringWidth = .03
	total := 0.
	for _, limb := range walrusLimbSet {
		ring := walrusRootRing
		if limb.hind {
			ring = walrusHindRootRing
		}
		off := (p.Sub(limb.root).Len() - ring) / ringWidth
		total += walrusRootFoldDepth * math.Exp(-off*off)
	}
	return total
}

// walrusRootRing and walrusHindRootRing are the radii of the creases round
// a fore and a hind flipper root, in metres.
const (
	walrusRootRing     = .27
	walrusHindRootRing = .26
)

// walrusWrinkles are the fine creases over the whole hide, as a crossed
// pair of shallow grooves that only show where a slow noise lets them.
func walrusWrinkles(p maths.Vec) float64 {
	const (
		longSpacing, crossSpacing = .075, .11
		longWidth, crossWidth     = .22, .25
		longShare                 = .6
		patchLow, patchHigh       = .35, .65
		patchScale                = 6.
	)
	patch := maths.Smooth(patchLow, patchHigh, walrusNoise(p.Scale(patchScale)))
	if patch == 0 {
		return 0
	}
	u := (.8*p.X+.6*p.Z)/longSpacing + .35*math.Sin(4*p.Y+2*p.X)
	v := (-.6*p.X+.8*p.Z)/crossSpacing + .3*math.Sin(5*p.Z)
	grooves := longShare*walrusFoldProfile(u, longWidth) +
		(1-longShare)*walrusFoldProfile(v, crossWidth)
	return walrusWrinkleDepth * patch * grooves
}

// walrusDigitGrooves are the clefts that run down each flipper between its
// five digits, from the wrist to the web's edge, on both faces.
func walrusDigitGrooves(p maths.Vec) float64 {
	const (
		depth, width = .05, .009
		reach, thick = .40, .09
		gaps         = walrusDigitCount - 1
	)
	total := 0.
	up := maths.V(0, 1, 0)
	for _, limb := range walrusLimbSet {
		axis := limb.direction.Unit()
		offset := p.Sub(limb.root)
		along := offset.Dot(axis) - limb.spec.digitStart
		thin := up.Sub(axis.Scale(up.Dot(axis))).Unit()
		if along < 0 || along > reach || math.Abs(offset.Dot(thin)) > thick {
			continue
		}
		wide := offset.Dot(axis.Cross(thin))
		for gap := 0; gap < gaps; gap++ {
			angle := (float64(gap) - float64(gaps-1)/2) * limb.spec.digitSpread
			off := (wide*math.Cos(angle) - along*math.Sin(angle)) / width
			total += depth * math.Exp(-off*off)
		}
	}
	return total
}

// walrusHeadFolds are the creases of the face: rings of wrinkles round each
// eye, and furrows across the cheek and the bridge of the muzzle.
func walrusHeadFolds(p maths.Vec) float64 {
	const (
		start, end                = 1.0, 1.6
		ringDepth, ringWidth      = .035, .007
		ringFirst, ringStep       = .045, .03
		rings                     = 3
		ringReach                 = .14
		furrowSpacing             = .05
		furrowDepth, furrowWidth  = .03, .2
		furrowFrom, furrowTo      = 1.35, 1.55
		furrowWander, furrowSwing = .5, 6.
	)
	if p.X < start || p.X > end {
		return 0
	}
	total := 0.
	for _, side := range []float64{-1, 1} {
		reach := p.Sub(walrusEyeSocket(side)).Len()
		mask := math.Exp(-(reach / ringReach) * (reach / ringReach))
		for ring := 0; ring < rings; ring++ {
			off := (reach - ringFirst - float64(ring)*ringStep) / ringWidth
			total += ringDepth * mask * math.Exp(-off*off)
		}
	}
	zone := maths.Smooth(furrowFrom-.05, furrowFrom, p.X) *
		(1 - maths.Smooth(furrowTo, furrowTo+.05, p.X))
	u := p.X/furrowSpacing + furrowWander*math.Sin(furrowSwing*p.Z)
	return total + furrowDepth*zone*walrusFoldProfile(u, furrowWidth)
}

// walrusFolds is the total depth of every fold and wrinkle at p.
func walrusFolds(p maths.Vec) float64 {
	return walrusNeckFolds(p) + walrusFlankFold(p) + walrusRootFolds(p) +
		walrusWrinkles(p) + walrusDigitGrooves(p) + walrusHeadFolds(p)
}

// walrusCrease is walrusFolds as a share, from nought on smooth hide to
// one in the floor of a deep fold. The hide's colour reads it.
func walrusCrease(p maths.Vec) float64 {
	return math.Min(1, walrusFolds(p)/walrusCreaseScale)
}

// walrusBoss is the height of the bosses on a bull's neck and shoulders at
// p, from nought to one. The bosses sit on a jittered lattice and differ in
// size; they cover the neck and the shoulder and fade out on the back
// and the underside.
func walrusBoss(p maths.Vec) float64 {
	const (
		frontStart, frontEnd = .30, .50
		rearStart, rearEnd   = 1.00, 1.15
		lowest, highest      = -.20, 0.
		reach                = 9.
	)
	zone := maths.Smooth(frontStart, frontEnd, p.X) *
		(1 - maths.Smooth(rearStart, rearEnd, p.X)) *
		maths.Smooth(lowest, highest, p.Y)
	if zone == 0 {
		return 0
	}
	cx, cy, cz := math.Floor(p.X/walrusBossCell), math.Floor(p.Y/walrusBossCell),
		math.Floor(p.Z/walrusBossCell)
	best := 0.
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			for dz := -1; dz <= 1; dz++ {
				best = math.Max(best, walrusBossAt(p, int(cx)+dx, int(cy)+dy,
					int(cz)+dz, reach))
			}
		}
	}
	return zone * best
}

// walrusBossAt is the height at p of the boss in one lattice cell, or
// nothing if p lies more than reach squared radii from it.
func walrusBossAt(p maths.Vec, ix, iy, iz int, reach float64) float64 {
	const (
		margin, spread = .2, .6
		smallest       = .7
		variation      = .6
	)
	centre := maths.V(
		(float64(ix)+margin+spread*walrusHash(ix, iy, iz, 1))*walrusBossCell,
		(float64(iy)+margin+spread*walrusHash(ix, iy, iz, 2))*walrusBossCell,
		(float64(iz)+margin+spread*walrusHash(ix, iy, iz, 3))*walrusBossCell)
	size := walrusBossRadius * (smallest + variation*walrusHash(ix, iy, iz, 4))
	offset := p.Sub(centre)
	far := offset.Dot(offset) / (size * size)
	if far > reach {
		return 0
	}
	return math.Exp(-far)
}
