package manufacture

import (
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

// animalJointLoft builds a closed surface through the given control joints.
// bend carries each rest-space ring with the part of the animal it follows.
func animalJointLoft(centres []maths.Vec, radii [][2]float64, material *thing.Material,
	at maths.Subspace, bend func(maths.Vec) maths.Vec) (thing.Thing, error) {
	rings := make([][]maths.Vec, 0, len(centres))
	for i, p := range centres {
		axis := centres[min(i+1, len(centres)-1)].Sub(centres[max(i-1, 0)]).Unit()
		a := axis.Cross(maths.V(0, 0, 1))
		if a.Len() < 1e-9 {
			a = axis.Cross(maths.Up)
		}
		a = a.Unit()
		b := axis.Cross(a).Unit()
		rings = append(rings, sealRing(p, a.Scale(radii[i][0]), b.Scale(radii[i][1]), bend))
	}
	return sealPiece(rings, material, at)
}
