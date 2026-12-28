package manufacture

import (
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// The sampling of the drawn mechanism curves, fine enough that neither the
// foil's nose nor a wire's section shows its flats.
const (
	foilPoints = 48 // points round a blade's section, both faces
	wireSteps  = 32 // lengths a helix turns through in one turn
	wireSides  = 16 // sides of a helix's wire
)

// foilSection is half the thickness of a symmetric foil at a share of its
// chord from the nose, where one is the foil's whole thickness. It is the
// NACA four digit form with its trailing edge closed.
func foilSection(along float64) float64 {
	const (
		scale  = 5.0 // the form is written for a fifth of the chord
		root   = .2969
		first  = -.1260
		second = -.3516
		third  = .2843
		fourth = -.1036 // closes the trailing edge; .1015 leaves it open
	)
	x := min(max(along, 0), 1)
	return max(0, scale*(root*math.Sqrt(x)+x*(first+x*(second+
		x*(third+x*fourth)))))
}

// foilRing is a foil section round: up one face from the nose to the tail
// and back down the other, its points closest at both ends.
func foilRing(height, thick, chord float64) []maths.Vec {
	return bowedRing(foilPoints, height, thick, chord, 0)
}

// How a section's points gather toward its nose, which on a thin blade
// turns right round in a hundredth of the chord. Picked: twelve times
// closer there than at the tail for a thin one, and evenly for a round one.
const (
	bunchMost  = 3.2
	bunchThick = .35 // over the thickness, as a share of chord
)

// bowedRing is a foil section of so many points, its middle line bowed
// sideways as a parabola by a share of the chord.
func bowedRing(points int, height, thick, chord,
	camber float64) []maths.Vec {
	ring := make([]maths.Vec, points)
	// a section of few points has none to spare from its flanks
	most := bunchMost * float64(points) / foilPoints
	bunch := min(most, bunchThick*chord/thick)
	for i := range ring {
		// how far round from the nose, by the nearer way, 0 to 1
		share := 1 - math.Abs(1-2*float64(i)/float64(points))
		angle := math.Pi * math.Sinh(bunch*share) / math.Sinh(bunch)
		along := (1 - math.Cos(angle)) / 2
		side := foilSection(along) * thick
		if i > points/2 {
			side = -side
		}
		side += camber * chord * 4 * along * (1 - along)
		ring[i] = maths.V(side, height, (along-.5)*chord)
	}
	return ring
}

const (
	// bentSpans is the lengths a twisted blade's span is lofted in.
	bentSpans = 3
	// stagePoints is the points round a stage blade's section. An
	// engine has thousands of them, each a few pixels wide.
	stagePoints = 24
	// broadChord is the chord, in metres, past which a blade is seen
	// near enough to take the full section.
	broadChord = .15
)

// blade spans local +Y from its root section to its tapered tip, turning
// about its span by half its twist each way from the middle.
func (solid mechanismSolid) blade() surface {
	thick, span, chord := solid.Size[0], solid.Size[1], solid.Size[2]
	spans, points := 1, foilPoints
	if solid.TwistDeg != 0 {
		spans = bentSpans
	}
	if solid.Camber != 0 && chord <= broadChord {
		points = stagePoints
	}
	rings := make([][]maths.Vec, spans+1)
	for i := range rings {
		up := float64(i) / float64(spans)
		slim := 1 - (1-solid.Taper)*up
		rings[i] = bowedRing(points, span*up, thick*slim, chord*slim,
			solid.Camber)
		turned := maths.NewSubspace(maths.Vec{}, maths.Rotation(
			maths.YAxis, solid.TwistDeg*(up-.5)*maths.Degree), 1)
		for j, point := range rings[i] {
			rings[i][j] = turned.Out(point)
		}
	}
	return outwardMechanismSkin(geometry.Loft[face](rings))
}

// reach is how far a blade stands from its span line, through its thickness
// and along its chord: no more than its size, unless it bows or twists.
func (solid mechanismSolid) reach() (through, along float64) {
	thick, chord := solid.Size[0]/2, solid.Size[2]/2
	thick += math.Abs(solid.Camber) * solid.Size[2]
	turned := math.Sin(math.Abs(solid.TwistDeg) / 2 * maths.Degree)
	return thick + chord*turned, chord + thick*turned
}
