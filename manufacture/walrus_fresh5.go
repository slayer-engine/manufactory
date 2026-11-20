package manufacture

import (
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
)

const (
	// walrusGridX, walrusGridY and walrusGridZ are the cells the field is
	// triangulated on, about thirteen millimetres to a cell.
	walrusGridX, walrusGridY, walrusGridZ = 300, 120, 160
	// walrusEyeRadius and walrusNostrilRadius are the radii of the dark
	// spheres set in the eye hollows and the nostril pits, in metres.
	walrusEyeRadius     = .018
	walrusNostrilRadius = .011
	// walrusNostrilSink is how far a nostril's sphere sits below the hide.
	walrusNostrilSink = .004
)

// WalrusFresh5 builds an adult bull walrus lying on land, as geometry: a
// closed hide with a flat underside where its weight rests, a thick neck
// folded in rings and set with bosses, broad muzzle pads with a bristle in
// every follicle, tusks standing in sockets in the upper jaw, small eyes set
// wide, no external ear, fore flippers and turned-forward hind flippers
// with five digits each, and a short tail in a web of skin. The hide is
// bound to a skeleton: yaw bends the spine, phase is the stroke of the
// flippers, and at zero of each the walrus is at rest. It is an anatomical
// study, not a measured specimen.
func WalrusFresh5(yaw, phase float64) ([]thing.Thing, error) {
	skin := walrusSkin(yaw, phase)
	field := walrusField(walrusMasses())
	hide, err := bioformFieldMeshGrid(field, skin, walrusGridX, walrusGridY, walrusGridZ)
	if err != nil {
		return nil, err
	}
	still := func(at maths.Vec) thing.Motion {
		return thing.Still(maths.NewSubspace(at, maths.Identity, 1))
	}
	coat := &thing.Material{Name: "walrus hide", Colour: walrusCinnamon,
		Texture: walrusHideTexture{}, Gloss: .13, Satin: .59}
	ivory := &thing.Material{Name: "walrus ivory", Colour: maths.RGB(.66, .55, .39),
		Texture: walrusIvoryTexture{}, Gloss: .15, Satin: .42}
	dark := &thing.Material{Name: "eye and nostril", Colour: maths.RGB(.018, .013, .011), Gloss: .4}
	bristle := &thing.Material{Name: "vibrissae", Colour: maths.RGB(.68, .58, .43), Gloss: .08}
	parts := []thing.Thing{{Shape: hide, Material: coat, Motion: still(maths.Vec{})}}
	for _, side := range []float64{-1, 1} {
		eye, nostril := walrusEyeAt(field, side), walrusNostrilAt(field, side)
		tusk, err := walrusTusk(side, skin)
		if err != nil {
			return nil, err
		}
		whiskers, err := walrusVibrissae(side, field, skin)
		if err != nil {
			return nil, err
		}
		parts = append(parts,
			thing.Thing{Shape: shape.Sphere{Radius: walrusEyeRadius}, Material: dark, Motion: still(skin(eye))},
			thing.Thing{Shape: shape.Sphere{Radius: walrusNostrilRadius}, Material: dark, Motion: still(skin(nostril))},
			thing.Thing{Shape: tusk, Material: ivory, Motion: still(maths.Vec{})},
			thing.Thing{Shape: whiskers, Material: bristle, Motion: still(maths.Vec{})})
	}
	return parts, nil
}

// walrusEyeAt is the centre of the eye on one side: on the hide itself,
// at the bottom of the hollow cut for it.
func walrusEyeAt(field func(maths.Vec) float64, side float64) maths.Vec {
	socket := walrusEyeSocket(side)
	z, _ := walrusSurfaceZ(field, socket.X, socket.Y, side)
	return maths.V(socket.X, socket.Y, z)
}

// walrusNostrilAt is the centre of the dark sphere in one nostril, just
// under the hide at the pit cut for it.
func walrusNostrilAt(field func(maths.Vec) float64, side float64) maths.Vec {
	pit := walrusNostril(side)
	y, _ := walrusSurfaceY(field, pit.X, pit.Z)
	return maths.V(pit.X, y-walrusNostrilSink, pit.Z)
}
