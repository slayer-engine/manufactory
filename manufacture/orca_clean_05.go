package manufacture

import (
	"math"
	"slices"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/thing"
)

// The axial skeleton: three joints behind the shoulder, each turning the
// skin behind it. The joints and the swing are authored, not measured.
const (
	orcaJointSwing = .10 // largest turn of one joint, in radians
	orcaJointLag   = .42 // phase each joint trails the one before, in radians
	orcaJointReach = .9  // distance behind a joint over which its skin follows
)

// orcaPivots are the x of the three joints, front to back.
var orcaPivots = [3]float64{-.55, -1.35, -2.10}

// orcaPose is rest point p carried to the pose at phase: each joint
// turns the skin behind it about the line through the joint across the
// body, by a share that rises smoothly from the joint to a full turn
// orcaJointReach behind it. Shares are read from the rest place so that
// the skin that moves first does not change what moves it next.
func orcaPose(p maths.Vec, phase float64) maths.Vec {
	rest := p.X
	for joint, pivot := range orcaPivots {
		share := orcaStep(pivot, pivot-orcaJointReach, rest)
		angle := orcaJointSwing * share *
			math.Sin(phase+orcaJointLag*float64(joint))
		ahead := p.X - pivot
		sine, cosine := math.Sin(angle), math.Cos(angle)
		p.X = pivot + ahead*cosine - p.Y*sine
		p.Y = ahead*sine + p.Y*cosine
	}
	return p
}

// OrcaClean05 constructs one closed skin of an adult cow orca and
// carries it through an illustrative three-joint swim at phase. The
// trunk, the falcate dorsal fin, the paddle flippers, the notched
// flukes, the melon, the mouth and teeth, the blowhole, the eyes and
// the belly slits are all one surface, with filleted roots, cut from a
// field. The skin carries ridges, rake marks and scars as geometry, and
// a wet sheen from its material. Neither shape nor movement is measured.
func OrcaClean05(phase float64, at maths.Subspace) ([]thing.Thing, error) {
	rest := orcaRest()
	posed := make([]maths.Vec, len(rest.relieved))
	for i, p := range rest.relieved {
		posed[i] = orcaPose(p, phase)
	}
	faces := slices.Clone(rest.faces)
	normals := orcaVertexNormals(posed, faces)
	skin, err := mesh.NewWithRestPoints(posed, rest.points, faces, normals,
		true)
	if err != nil {
		return nil, err
	}
	return []thing.Thing{{Shape: skin, Material: orcaSkinMaterial(),
		Motion: thing.Still(at)}}, nil
}

// orcaSkinMaterial is wet black and white skin: the colours come from
// the marking by place on the body, the sheen from a clear film of water
// over it. The film's index, the full Fresnel response it gives and the
// width of the highlight are chosen.
func orcaSkinMaterial() *thing.Material {
	const (
		water = 1.34 // refractive index of the film over the skin
		sheen = .12  // roughness of the film; its square is the highlight's width
	)
	return &thing.Material{
		Name:    "orca skin",
		Texture: orca05Paint{},
		Colour:  orcaBlack,
		Gloss:   1,
		Index:   water,
		Satin:   sheen,
	}
}
