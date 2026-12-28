package primates

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// faceMarks are the places of a face by name, on its left, in the paint chart
// and in metres. What is laid on a face is laid beside these, so that it goes
// over to another head with the head's own marks, and its lines stay where a
// face has them.
type faceMarks struct {
	eye, innerCorner, outerCorner              maths.Vec
	browHead, browPeak, browTail               maths.Vec
	glabella                                   maths.Vec // between the brows
	noseRoot, noseBridge, noseTip, noseWing    maths.Vec
	cheekbone, cheekHollow, temple, jowl, chin maths.Vec
	mouthCorner, lowerLip                      maths.Vec
	hairline, ear                              maths.Vec
	// outward is which way the skin is pushed when it stands out at a place.
	outward func(chart maths.Vec) maths.Vec
}

// referenceMarks are the marks of the reference head. Z is not kept to, but
// says how far forward each is, near enough to tell the face from the nape.
func referenceMarks() faceMarks {
	return faceMarks{
		eye:         maths.V(eyeHalfSpacing, eyeHeight, .08),
		innerCorner: maths.V(eyeHalfSpacing-lidHalfWidth, eyeHeight-lidSlant, .08),
		outerCorner: maths.V(eyeHalfSpacing+lidHalfWidth, eyeHeight+lidSlant, .07),
		browHead:    maths.V(.0125, 1.5790, .09),
		browPeak:    maths.V(.0340, 1.5835, .08),
		browTail:    maths.V(.0480, 1.5780, .06),
		glabella:    maths.V(0, 1.5765, .09),
		noseRoot:    maths.V(0, 1.5680, .09),
		noseBridge:  maths.V(0, 1.5525, .10),
		noseTip:     maths.V(0, 1.5365, .11),
		noseWing:    maths.V(.0130, 1.5300, .09),
		cheekbone:   maths.V(.0450, 1.5475, .07),
		cheekHollow: maths.V(.0500, 1.5220, .06),
		temple:      maths.V(.0610, 1.5880, .04),
		jowl:        maths.V(.0400, 1.4940, .06),
		chin:        maths.V(0, 1.4830, .09),
		mouthCorner: maths.V(mouthHalfWidth, 1.5135, .08),
		lowerLip:    maths.V(0, 1.5105, .09),
		hairline:    maths.V(0, 1.6225, .08),
		ear:         maths.V(.0770, 1.5480, -.017),
		outward:     ringOutward,
	}
}

// ringOutward is straight out from the round of the reference head.
func ringOutward(chart maths.Vec) maths.Vec {
	ring := headSection(chart.Y)
	return maths.V(chart.X/(ring.w*ring.w), 0,
		max(0, chart.Z)/(ring.front*ring.front)).Unit()
}

// beside is a place on the left, so far out from a mark and up from it.
func beside(mark maths.Vec, out, up float64) [2]float64 {
	return [2]float64{mark.X + out, mark.Y + up}
}

// around is how near a place is to a mark on either side, from one at the mark
// to nought away from it: wide across and tall up, in metres.
func around(at, mark maths.Vec, wide, tall float64) float64 {
	return bell((math.Abs(at.X)-mark.X)/wide) * bell((at.Y-mark.Y)/tall)
}

// foreheadAt is how far up the forehead a height is, from nought at the brows
// to one at the hairline.
func (marks faceMarks) foreheadAt(y float64) float64 {
	return (y - marks.glabella.Y) / (marks.hairline.Y - marks.glabella.Y)
}

// onFace is whether a place is on the part of the head these marks are for.
func (marks faceMarks) onFace(chart maths.Vec) bool {
	const under, over = .019, .028 // below the jowl, and above the hairline
	return chart.Z > .004 && chart.Y > marks.jowl.Y-under && chart.Y < marks.hairline.Y+over
}
