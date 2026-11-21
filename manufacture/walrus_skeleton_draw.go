package manufacture

import (
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

// WalrusFresh5Skeleton is the walrus's skeleton alone, at rest lying on
// land, every bone a closed surface: the study of the bones the hide is
// built over.
func WalrusFresh5Skeleton() ([]thing.Thing, error) {
	body := walrusSkeleton()
	motions, err := body.posed(nil)
	if err != nil {
		return nil, err
	}
	bones, err := body.mesh(motions)
	if err != nil {
		return nil, err
	}
	material := &thing.Material{Name: "walrus bone",
		Colour: maths.RGB(.72, .67, .57), Gloss: .08, Satin: .5}
	return []thing.Thing{{Shape: bones, Material: material,
		Motion: thing.Still(maths.NewSubspace(maths.Vec{}, maths.Identity, 1))}}, nil
}
