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
// hide laid over a skeleton of the species' bones, with a flat underside
// where its weight rests, a thick neck folded in rings and set with
// bosses, broad muzzle pads with a bristle in every follicle, tusks
// standing in sockets in the upper jaw, small eyes set wide, no external
// ear, fore flippers and turned-forward hind flippers with five digits
// each, and a short tail. The hide is bound to the skeleton: yaw bends the
// loins, phase is the stroke of the flippers, and at zero of each the
// walrus lies at rest. It is an anatomical study, not a measured specimen.
func WalrusFresh5(yaw, phase float64) ([]thing.Thing, error) {
	return walrusFresh5(walrusLying, yaw, phase)
}

// walrusFresh5 builds the walrus in a pose, bent and stroked. Only a
// walrus lying or hauled out has the underside its weight flattens.
func walrusFresh5(pose walrusPose, yaw, phase float64) ([]thing.Thing, error) {
	skin, head, err := walrusSkin(pose, yaw, phase)
	if err != nil {
		return nil, err
	}
	field := walrusField(walrusMasses(), pose != walrusSwimming)
	hide, err := bioformFieldMeshGrid(field, skin, walrusGridX, walrusGridY, walrusGridZ)
	if err != nil {
		return nil, err
	}
	parts := []thing.Thing{{Shape: hide, Material: walrusHideMaterial(),
		Motion: walrusStill(maths.Vec{})}}
	for _, side := range []float64{-1, 1} {
		attached, err := walrusHeadParts(field, head, side)
		if err != nil {
			return nil, err
		}
		parts = append(parts, attached...)
	}
	return parts, nil
}

// walrusFresh5Volumes is the walrus's volumes alone, at rest: the hide the
// masses over the skeleton make before any fold, face cut or boss, in a
// plain grey, for seeing the form.
func walrusFresh5Volumes() ([]thing.Thing, error) {
	rest := func(p maths.Vec) maths.Vec { return p }
	hide, err := bioformFieldMeshGrid(walrusVolumeField(walrusMasses()), rest,
		walrusGridX, walrusGridY, walrusGridZ)
	if err != nil {
		return nil, err
	}
	plain := &thing.Material{Name: "walrus volumes", Colour: maths.Grey(.45),
		Gloss: .1, Satin: .5}
	return []thing.Thing{{Shape: hide, Material: plain,
		Motion: walrusStill(maths.Vec{})}}, nil
}

// walrusHeadParts is the eye, nostril, tusk and bristles of one side,
// each carried rigidly with the head by head.
func walrusHeadParts(field func(maths.Vec) float64, head func(maths.Vec) maths.Vec,
	side float64) ([]thing.Thing, error) {
	ivory := &thing.Material{Name: "walrus ivory", Colour: maths.RGB(.66, .55, .39),
		Texture: walrusIvoryTexture{}, Gloss: .15, Satin: .42}
	dark := &thing.Material{Name: "nostril", Colour: maths.RGB(.018, .013, .011), Gloss: .4}
	bristle := &thing.Material{Name: "vibrissae", Colour: maths.RGB(.68, .58, .43), Gloss: .08}
	eye, nostril := walrusEyeAt(field, side), walrusNostrilAt(field, side)
	tusk, err := walrusTusk(side, head)
	if err != nil {
		return nil, err
	}
	whiskers, err := walrusVibrissae(side, field, head)
	if err != nil {
		return nil, err
	}
	return []thing.Thing{
		{Shape: shape.Sphere{Radius: walrusEyeRadius}, Material: walrusCorneaMaterial(),
			Motion: walrusStill(head(eye))},
		{Shape: shape.Sphere{Radius: walrusNostrilRadius}, Material: dark, Motion: walrusStill(head(nostril))},
		{Shape: tusk, Material: ivory, Motion: walrusStill(maths.Vec{})},
		{Shape: whiskers, Material: bristle, Motion: walrusStill(maths.Vec{})},
	}, nil
}

// walrusHideMaterial is the hide's material: its colour by region, and a
// satin sheen.
func walrusHideMaterial() *thing.Material {
	return &thing.Material{Name: "walrus hide", Colour: walrusCinnamon,
		Texture: walrusHideTexture{}, Gloss: .13, Satin: .59}
}

// walrusStill is a part standing still at a point.
func walrusStill(at maths.Vec) thing.Motion {
	return thing.Still(maths.NewSubspace(at, maths.Identity, 1))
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
