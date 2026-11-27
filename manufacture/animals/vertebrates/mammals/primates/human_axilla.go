package primates

import (
	"github.com/janearc/slayer/bioforms/skeleton"
	"github.com/janearc/slayer/maths"
)

type axillaryVertex struct {
	index int
	share float64
}

// axillaryPatch retains the lower shoulder rim and adjoining skin on
// each side. The rest surface and its paint coordinates stay intact.
type axillaryPatch [2][]axillaryVertex

func (patch *axillaryPatch) add(index int, signedShare float64) {
	switch {
	case signedShare > 0:
		patch[0] = append(patch[0], axillaryVertex{index, signedShare})
	case signedShare < 0:
		patch[1] = append(patch[1], axillaryVertex{index, -signedShare})
	}
}

// roundAxilla spreads the sharp turn at the mouth of the underarm fold
// as the upper arm opens. The displacement is expressed in the posed
// thorax's axes, so carrying or turning the whole figure has no effect
// on its strength. The offset falls to zero for an overhead arm.
func (human *Human) roundAxilla(pose *skeleton.SkinPose, points []maths.Vec) {
	thorax, _ := pose.Frame("thorax")
	down := thorax.Direction(maths.YAxis.Neg())
	for i, side := range humanSides {
		arm, _ := pose.Frame(side.name("upper-arm"))
		site := proportionSite{part: armPart, attachment: 1, side: side.sign}
		shoulder := human.spec.measure(side.shoulder(), site)
		elbow := human.spec.measure(side.elbow(), site)
		axis := elbow.Sub(shoulder).Unit()
		line := arm.Direction(axis)
		out := thorax.Direction(side.at(1, 0, 0))
		opening := line.Sub(thorax.Direction(axis)).Dot(out)
		share := maths.Smooth(.06, .56, opening) * maths.Smooth(.34, .74, line.Dot(down))
		if share == 0 {
			continue
		}
		// Authored maxima in metres on the reference-scale figure. Lower
		// the apex, with a smaller outward shift into the opening.
		const outward, downward = .007, .016
		offset := out.Scale(outward).Add(down.Scale(downward)).
			Scale(share * human.spec.Stature / humanHeight)
		for _, vertex := range human.axilla[i] {
			points[vertex.index] = points[vertex.index].Add(offset.Scale(vertex.share))
		}
	}
}
