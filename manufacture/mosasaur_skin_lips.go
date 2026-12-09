package manufacture

import (
	"math"

	"github.com/janearc/slayer/kernel/maths"
)

// headWithLip applies upper-lip and speech deformation before transforming by the head frame.
func (maker skinMaker) headWithLip(point maths.Vec) maths.Vec {
	return maker.head(maker.upperLip(point))
}

// axialWithLip applies upper-lip and speech deformation before transforming by the axial rig.
func (maker skinMaker) axialWithLip(point maths.Vec) maths.Vec {
	return maker.rig(maker.upperLip(point))
}

// jawWithLip applies lower-lip and speech deformation before transforming by the jaw hinge.
func (maker skinMaker) jawWithLip(point maths.Vec) maths.Vec {
	if maker.options.ExposedDentition {
		return maker.jaw(skinTightMargin(point, true))
	}
	if maker.fixedLipMargins {
		return maker.jaw(skinLowerLip(point, 0))
	}
	shaped := skinLowerLip(point, maker.gape)
	return maker.jaw(maker.speech.lip(shaped, skinJawKeys, 1))
}

// upperLip shapes the upper-jaw margin for exposed dentition, fixed cuffs or speech.
func (maker skinMaker) upperLip(point maths.Vec) maths.Vec {
	if maker.options.ExposedDentition {
		return skinTightMargin(point, false)
	}
	if maker.fixedLipMargins {
		return skinUpperLip(point, 0)
	}
	shaped := skinUpperLip(point, maker.gape)
	return maker.speech.lip(shaped, skinSkullKeys, -1)
}

const (
	skinLipStart   = 3.995
	skinLipsAtRest = .020
	skinLipsLifted = .20
)

// skinUpperLip lowers the outer lip over the crowns as the separate
// mandible closes. The inner palate and hinge retain their rest shape.
func skinUpperLip(point maths.Vec, gape float64) maths.Vec {
	if point.X <= skinLipStart || point.X >= skinSkullTip || gape >= skinLipsLifted {
		return point
	}
	section := skinBlend(skinSkullKeys, point.X)
	side := skinStep(.51, .82, math.Abs(point.Z)/section[skinKeyHalf])
	edge := skinStep(.002, .042, section[skinKeyCentre]-point.Y)
	span := skinStep(skinLipStart, 4.20, point.X) *
		skinStep(skinSkullTip, 5.02, point.X)
	shut := 1 - skinStep(skinLipsAtRest, skinLipsLifted, gape)
	drop := span * side * edge * shut
	tip := skinStep(4.96, 5.045, point.X) * skinStep(skinSkullTip, 5.095, point.X)
	underside := skinStep(.004, .027, section[skinKeyCentre]-point.Y)
	point.Y -= .057*drop + .020*tip*underside*(1-side)*shut
	point.Z += math.Copysign(.007*drop, point.Z)
	return point
}

// skinLowerLip rounds the mandibular cheek out around the teeth as the
// jaw closes. Spreading the whole section keeps the outer contour round
// all the way down to the tips of the upper crowns.
func skinLowerLip(point maths.Vec, gape float64) maths.Vec {
	if point.X <= skinLipStart || point.X >= skinMandibleTip || gape >= skinLipsLifted {
		return point
	}
	section := skinBlend(skinJawKeys, point.X)
	skull := skinBlend(skinSkullKeys, point.X)
	span := skinStep(skinLipStart, 4.23, point.X) *
		skinStep(skinMandibleTip, 5.02, point.X)
	shut := 1 - skinStep(skinLipsAtRest, skinLipsLifted, gape)
	seating := span * shut
	cheek := .93 * skull[skinKeyHalf] / section[skinKeyHalf]
	point.Z *= 1 + (cheek-1)*seating
	rim := skinStep(-.038, .040, point.Y-section[skinKeyCentre])
	tip := skinStep(4.94, 5.07, point.X) * shut
	point.Y += (.019*seating + .013*tip) * rim
	return point
}
