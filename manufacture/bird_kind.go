package manufacture

import (
	"fmt"
	"github.com/janearc/slayer/manufacture/geometry"
	"math"

	"github.com/janearc/slayer/bioforms/skeleton"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/thing"
)

// A checked species profile and stance make a bird. The seed picks its
// size within the species' ranges and turns each feather at its root.

// birdKind is one species in one stance.
type birdKind struct {
	species, stance string
	profile         *birdSpecies
}

// made is the bird grown from from.
func (kind birdKind) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	var parts []thing.Thing
	var box maths.Box
	var err error
	if kind.profile == nil {
		return good{}, fmt.Errorf("manufacture: missing bird profile %q", kind.species)
	}
	parts, box, err = birdSpeciesThings(*kind.profile, kind.stance, from, maths.Local())
	if err != nil {
		return good{}, err
	}
	return good{native: parts, extent: &box}, nil
}

func birdSpeciesThings(species birdSpecies, stance string, from seed,
	at maths.Subspace) ([]thing.Thing, maths.Box, error) {
	measures, err := measured(species, from.draw(picking, 0, 0))
	if err != nil {
		return nil, maths.Box{}, err
	}
	body, err := newBirdBody(species, measures, from)
	if err != nil {
		return nil, maths.Box{}, err
	}
	frames := body.bones.Frames(body.pose(stance))
	switch stance {
	case birdBones:
		return body.things(body.bonePieces(), frames, at)
	case birdOutlined:
		return body.outlined(body.barePieces(), frames, at)
	}
	return body.outlined(body.skinPieces(), frames, at)
}

// outlined is the outline carried by frames and pieces round it.
func (body *birdBody) outlined(pieces []birdPiece, frames []skeleton.Frame,
	at maths.Subspace) ([]thing.Thing, maths.Box, error) {
	outline, points, err := body.outlineThing(frames, at)
	if err != nil {
		return nil, maths.Box{}, err
	}
	parts, box, err := body.things(pieces, frames, at)
	if err != nil {
		return nil, maths.Box{}, err
	}
	return append([]thing.Thing{outline}, parts...), birdGrown(box, points),
		nil
}

// birdDrawnRegions are the regions in the order their things are made.
var birdDrawnRegions = append(append([]string{}, birdRegions...),
	"plumes", "bone")

// things is pieces carried by frames, a closed mesh for each region
// that has any, and the box round them.
func (body *birdBody) things(pieces []birdPiece, frames []skeleton.Frame,
	at maths.Subspace) ([]thing.Thing, maths.Box, error) {
	parts := []thing.Thing{}
	box := maths.Box{Min: maths.V(math.Inf(1), math.Inf(1), math.Inf(1)),
		Max: maths.V(math.Inf(-1), math.Inf(-1), math.Inf(-1))}
	for _, region := range birdDrawnRegions {
		corners, faces := []maths.Vec{}, [][3]int{}
		for _, piece := range pieces {
			if piece.region != region {
				continue
			}
			bone, _ := body.bones.Find(piece.bone)
			corners, faces = piece.form.Build(corners, faces,
				frames[bone].Apply)
		}
		if len(faces) == 0 {
			continue
		}
		skin, err := mesh.New(corners, faces,
			geometry.UnitNormals(corners, faces), true)
		if err != nil {
			return nil, maths.Box{}, err
		}
		box = birdGrown(box, corners)
		parts = append(parts, thing.Thing{Shape: skin,
			Material: body.material(region), Motion: thing.Still(at)})
	}
	return parts, box, nil
}

// birdGrown is box grown to hold points.
func birdGrown(box maths.Box, points []maths.Vec) maths.Box {
	for _, p := range points {
		box.Min = maths.V(math.Min(box.Min.X, p.X), math.Min(box.Min.Y, p.Y),
			math.Min(box.Min.Z, p.Z))
		box.Max = maths.V(math.Max(box.Max.X, p.X), math.Max(box.Max.Y, p.Y),
			math.Max(box.Max.Z, p.Z))
	}
	return box
}

// birdBoneColour is a cleaned bone's reflectance; picked, as the orca's.
var birdBoneColour = maths.RGB(.62, .58, .50)

// material is region's material: its colour from the row, matte, or
// bone's for the skeleton.
func (body *birdBody) material(region string) *thing.Material {
	if region == "bone" {
		return &thing.Material{Name: "bird bone", Colour: birdBoneColour}
	}
	c := body.species.Plumage[region].Colour
	return &thing.Material{Name: body.species.Name + " " + region,
		Colour: maths.RGB(c[0], c[1], c[2])}
}
