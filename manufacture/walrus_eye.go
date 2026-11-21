package manufacture

import (
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

// The eye is small and set high on the side of the head, in a hollow over
// the orbit, with an upper and a lower lid of thick skin round it. The
// globe shows as a wet, dark surface. Sizes chosen.
const (
	// walrusLidGap is how far above and below the eye's centre each lid
	// lies along the hide, in metres.
	walrusLidGap = .021
	// walrusCorneaIndex is the refractive index given the wet surface of
	// the eye: that of water, for the tear film over it. Chosen.
	walrusCorneaIndex = 1.333
)

// walrusLids is the upper and lower lid of each eye as masses on the hide:
// each a short roll of skin lying fore and aft, above and below the eye.
func walrusLids() []walrusMass {
	var masses []walrusMass
	for _, side := range []float64{-1, 1} {
		socket := walrusEyeSocket(side)
		out := maths.V(0, 0, side*.012)
		for _, lid := range []float64{-1, 1} {
			centre := socket.Add(out).Add(maths.V(0, lid*walrusLidGap, 0))
			masses = append(masses,
				walrusBlob(centre, maths.V(.034, .009, .014), .9))
		}
	}
	return masses
}

// walrusCorneaMaterial is the eye's surface: dark, wet and glossy, with
// the tear film's index.
func walrusCorneaMaterial() *thing.Material {
	return &thing.Material{Name: "walrus eye", Colour: maths.RGB(.012, .009, .008),
		Gloss: .95, Satin: .1, Index: walrusCorneaIndex}
}
